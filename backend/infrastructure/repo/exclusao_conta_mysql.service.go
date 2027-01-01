package repo

import (
	"context"
	"database/sql"

	"ecraft/backend/domain/pedido"
	"ecraft/backend/infrastructure/banco"
)

// ExclusaoContaMySQLService fica junto dos repositórios porque divide com eles a mesma transação.
type ExclusaoContaMySQLService struct{ banco *sql.DB }

func NovaExclusaoContaMySQLService(banco *sql.DB) *ExclusaoContaMySQLService {
	return &ExclusaoContaMySQLService{banco: banco}
}

func (servico *ExclusaoContaMySQLService) Excluir(contexto context.Context, id string) error {
	return banco.Transacao(contexto, servico.banco, func(transacao *sql.Tx) error {
		dona, erro := obterCliente(contexto, transacao, "id = ? FOR UPDATE", id)
		if erro != nil {
			return erro
		}
		email := dona.Dados().Email
		if _, erro := transacao.ExecContext(contexto, "UPDATE pedido SET esquecer = TRUE WHERE LOWER(email) COLLATE utf8mb4_0900_bin = ? AND email = ?", email, email); erro != nil {
			return erro
		}
		pedidos, erro := pedidosDoEmail(contexto, transacao, email)
		if erro != nil {
			return erro
		}
		for _, item := range pedidos {
			if erro := esquecer(contexto, transacao, item); erro != nil {
				return erro
			}
		}
		if _, erro := transacao.ExecContext(contexto, "DELETE FROM acesso WHERE email = ?", email); erro != nil {
			return erro
		}
		if _, erro := transacao.ExecContext(contexto, "DELETE FROM mensagem WHERE email = ?", email); erro != nil {
			return erro
		}
		// Sessões, carrinho, endereços e favoritos saem junto.
		_, erro = transacao.ExecContext(contexto, "DELETE FROM cliente WHERE id = ?", id)
		return erro
	})
}

func (servico *ExclusaoContaMySQLService) EsquecerPedidos(contexto context.Context) error {
	valores := []any{}
	for _, situacao := range pedido.Terminadas {
		valores = append(valores, situacao)
	}
	var numeros []int
	erro := percorrer(contexto, servico.banco, "SELECT numero FROM pedido WHERE esquecer AND email <> '' AND situacao IN ("+interrogacoes(len(valores))+")", valores, func(ler func(...any) error) error {
		var numero int
		erro := ler(&numero)
		numeros = append(numeros, numero)
		return erro
	})
	if erro != nil {
		return erro
	}
	for _, numero := range numeros {
		erro := banco.Transacao(contexto, servico.banco, func(transacao *sql.Tx) error {
			if _, erro := transacao.ExecContext(contexto, "SELECT numero FROM pedido WHERE numero = ? FOR UPDATE", numero); erro != nil {
				return erro
			}
			item, erro := umPedido(carregarPedidos(contexto, transacao, "numero = ?", numero))
			if erro != nil {
				return erro
			}
			return esquecer(contexto, transacao, item)
		})
		if erro != nil {
			return erro
		}
	}
	return nil
}

func esquecer(contexto context.Context, transacao *sql.Tx, item *pedido.Pedido) error {
	if !item.Esquecer() {
		return nil
	}
	d := item.Dados()
	_, erro := transacao.ExecContext(contexto, `UPDATE pedido SET nome = ?, email = ?, cpf = ?, telefone = ?,
		cep = ?, rua = ?, numero_endereco = ?, complemento = ?, bairro = ?, cidade = ?, estado = ? WHERE numero = ?`,
		d.Comprador.Nome, d.Comprador.Email, d.Comprador.CPF, d.Comprador.Telefone,
		d.Destino.CEP, d.Destino.Rua, d.Destino.Numero, d.Destino.Complemento, d.Destino.Bairro, d.Destino.Cidade, d.Destino.Estado, d.Numero)
	return erro
}
