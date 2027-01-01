package repo

import (
	"context"
	"database/sql"
	"errors"

	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/banco"
)

// FechamentoPedidoMySQLService fica junto dos repositórios porque divide com eles a mesma transação.
type FechamentoPedidoMySQLService struct{ banco *sql.DB }

func NovoFechamentoPedidoMySQLService(banco *sql.DB) *FechamentoPedidoMySQLService {
	return &FechamentoPedidoMySQLService{banco: banco}
}

func (servico *FechamentoPedidoMySQLService) Fechar(contexto context.Context, novo *pedido.Pedido) (*pedido.Pedido, error) {
	var gravado *pedido.Pedido
	erro := banco.Transacao(contexto, servico.banco, func(transacao *sql.Tx) error {
		// Uma cópia: se a transação recomeçar, o número da tentativa anterior não vale mais.
		gravado = pedido.CarregarPedido(novo.Dados())
		d := novo.Dados()
		resultado, erro := transacao.ExecContext(contexto, `INSERT INTO pedido (codigo, chave, situacao, criado_em, vence_em, nome, email, cpf, telefone,
			cep, rua, numero_endereco, complemento, bairro, cidade, estado,
			entrega_servico, entrega_nome, entrega_centavos, entrega_dias_minimos, entrega_dias_maximos, rastreio, parcelas_maximas, dias_para_postar)
			VALUES (`+interrogacoes(24)+`)`,
			d.Codigo, d.Chave, d.Situacao, d.CriadoEm.UTC(), d.VenceEm.UTC(), d.Comprador.Nome, d.Comprador.Email, d.Comprador.CPF, d.Comprador.Telefone,
			d.Destino.CEP, d.Destino.Rua, d.Destino.Numero, d.Destino.Complemento, d.Destino.Bairro, d.Destino.Cidade, d.Destino.Estado,
			d.Entrega.Servico, d.Entrega.Nome, d.Entrega.Valor, d.Entrega.DiasMinimos, d.Entrega.DiasMaximos, d.Entrega.Rastreio, d.ParcelasMaximas, d.DiasParaPostar)
		if erro != nil {
			return erro
		}
		numero, erro := resultado.LastInsertId()
		if erro != nil {
			return erro
		}
		gravado.Numerar(int(numero))
		var itens [][]any
		for posicao, item := range d.Itens {
			itens = append(itens, []any{numero, posicao, item.ProdutoID, item.SKU, item.Endereco, item.Nome, item.RotuloOpcao, item.Opcao, item.Foto.Arquivo, item.Foto.Descricao, item.Preco, item.Quantidade})
		}
		if erro := inserir(contexto, transacao, "pedido_item (pedido, posicao, produto, sku, endereco, nome, rotulo_opcao, opcao, foto, foto_descricao, preco_centavos, quantidade)", itens); erro != nil {
			return erro
		}
		vazio := pedido.CarregarPedido(pedido.Dados{})
		if erro := gravarNovidades(contexto, transacao, vazio, gravado); erro != nil {
			return erro
		}
		return comPrateleira(contexto, transacao, gravado, gravado.Reservar)
	})
	if banco.ChaveRepetida(erro) {
		return NovoPedidoMySQLRepo(servico.banco).ObterPorChave(contexto, novo.Dados().Chave)
	}
	if erro != nil {
		return nil, erro
	}
	return gravado, nil
}

func (servico *FechamentoPedidoMySQLService) Alterar(contexto context.Context, codigo string, mudar func(*pedido.Pedido, pedido.Prateleira) error) (*pedido.Pedido, error) {
	var alterado *pedido.Pedido
	erro := banco.Transacao(contexto, servico.banco, func(transacao *sql.Tx) error {
		// Trava o pedido primeiro: dois avisos ao mesmo tempo entram um de cada vez.
		var numero int
		erro := transacao.QueryRowContext(contexto, "SELECT numero FROM pedido WHERE codigo = ? FOR UPDATE", codigo).Scan(&numero)
		if errors.Is(erro, sql.ErrNoRows) {
			return pedido.NovoPedidoNaoEncontrado()
		}
		if erro != nil {
			return erro
		}
		if alterado, erro = umPedido(carregarPedidos(contexto, transacao, "numero = ?", numero)); erro != nil {
			return erro
		}
		antes := pedido.CarregarPedido(alterado.Dados())
		if erro := comPrateleira(contexto, transacao, alterado, func(prateleira pedido.Prateleira) error { return mudar(alterado, prateleira) }); erro != nil {
			return erro
		}
		d := alterado.Dados()
		if _, erro := transacao.ExecContext(contexto, "UPDATE pedido SET situacao = ?, vence_em = ?, rastreio = ?, etiqueta = ?, nota_numero = ?, nota_arquivo = ? WHERE numero = ?",
			d.Situacao, d.VenceEm.UTC(), d.Entrega.Rastreio, d.Entrega.Etiqueta, d.Nota.Numero, d.Nota.Arquivo, numero); erro != nil {
			return erro
		}
		for posicao, pagamento := range d.Pagamentos {
			if _, erro := transacao.ExecContext(contexto, `INSERT INTO pedido_pagamento (pedido, id, posicao, forma, situacao, valor_centavos, devolvido_centavos, criado_em)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?) AS novo ON DUPLICATE KEY UPDATE situacao = novo.situacao, devolvido_centavos = novo.devolvido_centavos`,
				numero, pagamento.ID, posicao, pagamento.Forma, pagamento.Situacao, pagamento.Valor, pagamento.Devolvido, pagamento.CriadoEm.UTC()); erro != nil {
				return erro
			}
		}
		for posicao, reembolso := range d.Reembolsos {
			if _, erro := transacao.ExecContext(contexto, `INSERT INTO pedido_reembolso (pedido, id, posicao, pagamento, valor_centavos, motivo, responsavel, em, voltam_pecas, situacao, recusa)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) AS novo ON DUPLICATE KEY UPDATE situacao = novo.situacao, recusa = novo.recusa`,
				numero, reembolso.ID, posicao, reembolso.Pagamento, reembolso.Valor, reembolso.Motivo, reembolso.Responsavel, reembolso.Em.UTC(), reembolso.VoltamPecas, reembolso.Situacao, reembolso.Recusa); erro != nil {
				return erro
			}
		}
		return gravarNovidades(contexto, transacao, antes, alterado)
	})
	if erro != nil {
		return nil, erro
	}
	return alterado, nil
}

// comPrateleira trava os estoques do pedido, deixa o domínio decidir e grava o resultado.
func comPrateleira(contexto context.Context, transacao *sql.Tx, dono *pedido.Pedido, decidir func(pedido.Prateleira) error) error {
	prateleira, erro := travarEstoques(contexto, transacao, dono.SKUs())
	if erro != nil {
		return erro
	}
	if erro := decidir(prateleira); erro != nil {
		return erro
	}
	for _, item := range prateleira {
		if erro := gravarEstoque(contexto, transacao, item.Dados()); erro != nil {
			return erro
		}
	}
	return nil
}

// gravarNovidades acrescenta ao histórico o que mudou e põe na fila os e-mails disso.
func gravarNovidades(contexto context.Context, transacao *sql.Tx, antes, depois *pedido.Pedido) error {
	d, jaGravadas := depois.Dados(), len(antes.Dados().Historico)
	var linhas [][]any
	for posicao, mudanca := range d.Historico[jaGravadas:] {
		linhas = append(linhas, []any{d.Numero, jaGravadas + posicao, mudanca.Situacao, mudanca.Em.UTC(), mudanca.Responsavel, mudanca.Observacao})
	}
	if erro := inserir(contexto, transacao, "pedido_historico (pedido, posicao, situacao, em, responsavel, observacao)", linhas); erro != nil {
		return erro
	}
	return enfileirar(contexto, transacao, antes, depois)
}
