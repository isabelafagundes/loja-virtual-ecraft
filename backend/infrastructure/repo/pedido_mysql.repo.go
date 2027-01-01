package repo

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"strings"
	"time"

	"ecraft/backend/domain/pedido"
)

type PedidoMySQLRepo struct{ banco *sql.DB }

func NovoPedidoMySQLRepo(banco *sql.DB) *PedidoMySQLRepo { return &PedidoMySQLRepo{banco: banco} }

func (repo *PedidoMySQLRepo) ObterPorCodigo(contexto context.Context, codigo string) (*pedido.Pedido, error) {
	return umPedido(carregarPedidos(contexto, repo.banco, "codigo = ?", codigo))
}

func (repo *PedidoMySQLRepo) ObterPorNumero(contexto context.Context, numero int) (*pedido.Pedido, error) {
	return umPedido(carregarPedidos(contexto, repo.banco, "numero = ?", numero))
}

func (repo *PedidoMySQLRepo) ObterPorChave(contexto context.Context, chave string) (*pedido.Pedido, error) {
	return umPedido(carregarPedidos(contexto, repo.banco, "chave = ?", chave))
}

func (repo *PedidoMySQLRepo) ObterPorEmail(contexto context.Context, email string) ([]*pedido.Pedido, error) {
	achados, erro := pedidosDoEmail(contexto, repo.banco, email)
	achados = slices.DeleteFunc(achados, func(item *pedido.Pedido) bool { return item.Dados().Esquecer })
	slices.SortFunc(achados, func(a, b *pedido.Pedido) int { return cmp.Compare(b.Dados().Numero, a.Dados().Numero) })
	return achados, erro
}

// pedidosDoEmail compara de novo aqui: para o banco, "maria" e "mária" são iguais, e são pessoas diferentes.
func pedidosDoEmail(contexto context.Context, origem leitor, email string) ([]*pedido.Pedido, error) {
	achados, erro := carregarPedidos(contexto, origem, "email = ?", email)
	return slices.DeleteFunc(achados, func(item *pedido.Pedido) bool { return strings.ToLower(item.Dados().Comprador.Email) != email }), erro
}

func (repo *PedidoMySQLRepo) ObterEsperando(contexto context.Context) ([]*pedido.Pedido, error) {
	return carregarPedidos(contexto, repo.banco, "situacao = ?", pedido.AguardandoPagamento)
}

func (repo *PedidoMySQLRepo) ObterParaSeparar(contexto context.Context) ([]*pedido.Pedido, error) {
	achados, erro := carregarPedidos(contexto, repo.banco, "situacao = ?", pedido.Pago)
	slices.SortFunc(achados, func(a, b *pedido.Pedido) int { return cmp.Compare(a.Dados().Numero, b.Dados().Numero) })
	return achados, erro
}

func (repo *PedidoMySQLRepo) ObterDevolvendo(contexto context.Context) ([]*pedido.Pedido, error) {
	return carregarPedidos(contexto, repo.banco, "numero IN (SELECT pedido FROM pedido_reembolso WHERE situacao = ?)", pedido.ReembolsoAndando)
}

// O mesmo que Pedido.ADevolver: o que ficou de um pedido que não foi vendido, ou que passa do total de um vendido.
var comDinheiroADevolver = `(SELECT COALESCE(SUM(g.valor_centavos - g.devolvido_centavos), 0) FROM pedido_pagamento g WHERE g.pedido = numero AND g.situacao = 'aprovado')
	> IF(situacao IN (` + interrogacoes(len(pedido.Vendidas)) + `), entrega_centavos + (SELECT SUM(i.preco_centavos * i.quantidade) FROM pedido_item i WHERE i.pedido = numero), 0)`

func (repo *PedidoMySQLRepo) Buscar(contexto context.Context, filtro pedido.Filtro) ([]*pedido.Pedido, error) {
	condicoes, valores := []string{"TRUE"}, []any{}
	filtrar := func(condicao string, novos ...any) {
		condicoes, valores = append(condicoes, condicao), append(valores, novos...)
	}
	if filtro.Situacao != "" {
		filtrar("situacao = ?", filtro.Situacao)
	}
	if filtro.ComDinheiroADevolver {
		var vendidas []any
		for _, situacao := range pedido.Vendidas {
			vendidas = append(vendidas, situacao)
		}
		filtrar(comDinheiroADevolver, vendidas...)
	}
	if filtro.Numero > 0 {
		filtrar("numero = ?", filtro.Numero)
	}
	if filtro.Documento != "" {
		filtrar("(cpf = ? OR telefone = ?)", filtro.Documento, filtro.Documento)
	}
	if filtro.Texto != "" {
		parte := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(filtro.Texto) + "%"
		filtrar("(nome LIKE ? ESCAPE '!' OR email LIKE ? ESCAPE '!')", parte, parte)
	}
	if filtro.AntesDe > 0 {
		filtrar("numero < ?", filtro.AntesDe)
	}
	var numeros []any
	erro := percorrer(contexto, repo.banco, "SELECT numero FROM pedido WHERE "+strings.Join(condicoes, " AND ")+" ORDER BY numero DESC LIMIT ?", append(valores, filtro.Limite), func(ler func(...any) error) error {
		var numero int
		erro := ler(&numero)
		numeros = append(numeros, numero)
		return erro
	})
	if erro != nil || len(numeros) == 0 {
		return nil, erro
	}
	achados, erro := carregarPedidos(contexto, repo.banco, "numero IN ("+interrogacoes(len(numeros))+")", numeros...)
	slices.SortFunc(achados, func(a, b *pedido.Pedido) int { return cmp.Compare(b.Dados().Numero, a.Dados().Numero) })
	return achados, erro
}

func (repo *PedidoMySQLRepo) ContarPorProduto(contexto context.Context, desde time.Time) (map[string]int, error) {
	valores := []any{desde.UTC()}
	for _, situacao := range pedido.Vendidas {
		valores = append(valores, situacao)
	}
	vendas := map[string]int{}
	erro := percorrer(contexto, repo.banco, `SELECT i.produto, SUM(i.quantidade) FROM pedido p JOIN pedido_item i ON i.pedido = p.numero
		WHERE p.criado_em >= ? AND p.situacao IN (`+interrogacoes(len(pedido.Vendidas))+`) GROUP BY i.produto`, valores, func(ler func(...any) error) error {
		var produto string
		var quantidade int
		erro := ler(&produto, &quantidade)
		vendas[produto] = quantidade
		return erro
	})
	return vendas, erro
}

func umPedido(achados []*pedido.Pedido, erro error) (*pedido.Pedido, error) {
	if erro != nil {
		return nil, erro
	}
	if len(achados) == 0 {
		return nil, pedido.NovoPedidoNaoEncontrado()
	}
	return achados[0], nil
}

// carregarPedidos recebe a condição escrita aqui no código. O valor vai sempre separado.
func carregarPedidos(contexto context.Context, origem leitor, condicao string, valores ...any) ([]*pedido.Pedido, error) {
	var todos []pedido.Dados
	posicoes, numeros := map[int]int{}, []any{}
	erro := percorrer(contexto, origem, `SELECT numero, codigo, chave, situacao, criado_em, vence_em, nome, email, cpf, telefone,
		cep, rua, numero_endereco, complemento, bairro, cidade, estado,
		entrega_servico, entrega_nome, entrega_centavos, entrega_dias_minimos, entrega_dias_maximos, rastreio, parcelas_maximas, dias_para_postar, esquecer, etiqueta, nota_numero, nota_arquivo
		FROM pedido WHERE `+condicao+` ORDER BY vence_em, numero`, valores, func(ler func(...any) error) error {
		var d pedido.Dados
		if erro := ler(&d.Numero, &d.Codigo, &d.Chave, &d.Situacao, &d.CriadoEm, &d.VenceEm, &d.Comprador.Nome, &d.Comprador.Email, &d.Comprador.CPF, &d.Comprador.Telefone,
			&d.Destino.CEP, &d.Destino.Rua, &d.Destino.Numero, &d.Destino.Complemento, &d.Destino.Bairro, &d.Destino.Cidade, &d.Destino.Estado,
			&d.Entrega.Servico, &d.Entrega.Nome, &d.Entrega.Valor, &d.Entrega.DiasMinimos, &d.Entrega.DiasMaximos, &d.Entrega.Rastreio, &d.ParcelasMaximas, &d.DiasParaPostar, &d.Esquecer, &d.Entrega.Etiqueta, &d.Nota.Numero, &d.Nota.Arquivo); erro != nil {
			return erro
		}
		posicoes[d.Numero] = len(todos)
		numeros, todos = append(numeros, d.Numero), append(todos, d)
		return nil
	})
	if erro != nil || len(todos) == 0 {
		return nil, erro
	}
	desses := " WHERE pedido IN (" + interrogacoes(len(numeros)) + ") ORDER BY pedido, posicao"
	erro = percorrer(contexto, origem, `SELECT pedido, produto, sku, endereco, nome, rotulo_opcao, opcao, foto, foto_descricao, preco_centavos, quantidade
		FROM pedido_item`+desses, numeros, func(ler func(...any) error) error {
		var numero int
		var item pedido.Item
		if erro := ler(&numero, &item.ProdutoID, &item.SKU, &item.Endereco, &item.Nome, &item.RotuloOpcao, &item.Opcao, &item.Foto.Arquivo, &item.Foto.Descricao, &item.Preco, &item.Quantidade); erro != nil {
			return erro
		}
		dono := &todos[posicoes[numero]]
		dono.Itens = append(dono.Itens, item)
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	erro = percorrer(contexto, origem, "SELECT pedido, situacao, em, responsavel, observacao FROM pedido_historico"+desses, numeros, func(ler func(...any) error) error {
		var numero int
		var mudanca pedido.Mudanca
		if erro := ler(&numero, &mudanca.Situacao, &mudanca.Em, &mudanca.Responsavel, &mudanca.Observacao); erro != nil {
			return erro
		}
		dono := &todos[posicoes[numero]]
		dono.Historico = append(dono.Historico, mudanca)
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	erro = percorrer(contexto, origem, "SELECT pedido, id, forma, situacao, valor_centavos, devolvido_centavos, criado_em FROM pedido_pagamento"+desses, numeros, func(ler func(...any) error) error {
		var numero int
		var pagamento pedido.Pagamento
		if erro := ler(&numero, &pagamento.ID, &pagamento.Forma, &pagamento.Situacao, &pagamento.Valor, &pagamento.Devolvido, &pagamento.CriadoEm); erro != nil {
			return erro
		}
		dono := &todos[posicoes[numero]]
		dono.Pagamentos = append(dono.Pagamentos, pagamento)
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	erro = percorrer(contexto, origem, "SELECT pedido, id, pagamento, valor_centavos, motivo, responsavel, em, voltam_pecas, situacao, recusa FROM pedido_reembolso"+desses, numeros, func(ler func(...any) error) error {
		var numero int
		var reembolso pedido.Reembolso
		if erro := ler(&numero, &reembolso.ID, &reembolso.Pagamento, &reembolso.Valor, &reembolso.Motivo, &reembolso.Responsavel, &reembolso.Em, &reembolso.VoltamPecas, &reembolso.Situacao, &reembolso.Recusa); erro != nil {
			return erro
		}
		dono := &todos[posicoes[numero]]
		dono.Reembolsos = append(dono.Reembolsos, reembolso)
		return nil
	})
	if erro != nil {
		return nil, erro
	}
	pedidos := make([]*pedido.Pedido, 0, len(todos))
	for _, dados := range todos {
		pedidos = append(pedidos, pedido.CarregarPedido(dados))
	}
	return pedidos, nil
}
