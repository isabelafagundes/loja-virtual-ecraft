package repo

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"ecraft/backend/domain/produto"
	"ecraft/backend/infrastructure/banco"

	"github.com/go-sql-driver/mysql"
)

type ProdutoMySQLRepo struct{ banco *sql.DB }

func NovoProdutoMySQLRepo(banco *sql.DB) *ProdutoMySQLRepo { return &ProdutoMySQLRepo{banco: banco} }

func (repo *ProdutoMySQLRepo) ObterTodos(contexto context.Context) ([]*produto.Produto, error) {
	return repo.carregar(contexto, "TRUE")
}

func (repo *ProdutoMySQLRepo) ObterPorID(contexto context.Context, id string) (*produto.Produto, error) {
	return repo.obterUm(contexto, "p.id = ?", id)
}

func (repo *ProdutoMySQLRepo) ObterPorEndereco(contexto context.Context, endereco string) (*produto.Produto, error) {
	return repo.obterUm(contexto, "p.endereco = ?", endereco)
}

func (repo *ProdutoMySQLRepo) ObterPorSKUs(contexto context.Context, skus []string) ([]*produto.Produto, error) {
	if len(skus) == 0 {
		return nil, nil
	}
	var valores []any
	for _, sku := range skus {
		valores = append(valores, sku)
	}
	return repo.carregar(contexto, "p.id IN (SELECT produto_id FROM produto_variacao WHERE sku IN ("+interrogacoes(len(skus))+"))", valores...)
}

func (repo *ProdutoMySQLRepo) obterUm(contexto context.Context, filtro, valor string) (*produto.Produto, error) {
	achados, erro := repo.carregar(contexto, filtro, valor)
	if erro != nil {
		return nil, erro
	}
	if len(achados) == 0 {
		return nil, produto.NovoProdutoNaoEncontrado()
	}
	return achados[0], nil
}

const contemPalavra = `(p.nome LIKE ? ESCAPE '!' OR p.marca LIKE ? ESCAPE '!'
	OR p.codigo COLLATE utf8mb4_0900_ai_ci LIKE ? ESCAPE '!'
	OR EXISTS (SELECT 1 FROM produto_variacao v WHERE v.produto_id = p.id AND v.sku COLLATE utf8mb4_0900_ai_ci LIKE ? ESCAPE '!')
	OR EXISTS (SELECT 1 FROM produto_departamento pd
		JOIN departamento d ON d.id = SUBSTRING_INDEX(pd.chave, '/', 1)
		LEFT JOIN subdepartamento s ON pd.sub AND s.departamento_id = d.id AND s.id = SUBSTRING_INDEX(pd.chave, '/', -1)
		WHERE pd.produto_id = p.id AND (d.nome LIKE ? ESCAPE '!' OR s.nome LIKE ? ESCAPE '!')))`

var semCuringas = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")

func (repo *ProdutoMySQLRepo) Buscar(contexto context.Context, texto string) ([]*produto.Produto, error) {
	palavras := strings.Fields(texto)
	if len(palavras) == 0 {
		return nil, nil
	}
	var condicoes []string
	var valores []any
	for _, palavra := range palavras {
		condicoes = append(condicoes, contemPalavra)
		for range strings.Count(contemPalavra, "?") {
			valores = append(valores, "%"+semCuringas.Replace(palavra)+"%")
		}
	}
	return repo.carregar(contexto, strings.Join(condicoes, " AND "), valores...)
}

// carregar monta os produtos com uma consulta por tabela, e não uma por produto.
// O filtro é sempre texto fixo deste arquivo. O que vem de fora vai em valores.
func (repo *ProdutoMySQLRepo) carregar(contexto context.Context, filtro string, valores ...any) ([]*produto.Produto, error) {
	// Numa foto única do banco, um produto salvo no meio da leitura não vem misturado.
	leitura, erro := repo.banco.BeginTx(contexto, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if erro != nil {
		return nil, erro
	}
	defer leitura.Rollback()

	var todos []*produto.Dados
	porID := map[string]*produto.Dados{}
	erro = percorrer(contexto, leitura, `SELECT p.id, p.codigo, p.endereco, p.nome, p.descricao, p.marca, p.rotulo_opcao, p.saldao, p.situacao, p.publicado_em, p.versao
		FROM produto p WHERE `+filtro+` ORDER BY p.codigo`, valores, func(ler func(...any) error) error {
		dados, publicadoEm := &produto.Dados{}, sql.NullTime{}
		if erro := ler(&dados.ID, &dados.Codigo, &dados.Endereco, &dados.Nome, &dados.Descricao, &dados.Marca, &dados.RotuloOpcao, &dados.Saldao, &dados.Situacao, &publicadoEm, &dados.Versao); erro != nil {
			return erro
		}
		dados.PublicadoEm = publicadoEm.Time
		todos, porID[dados.ID] = append(todos, dados), dados
		return nil
	})
	if erro != nil || len(todos) == 0 {
		return nil, erro
	}

	ids := make([]any, 0, len(todos))
	for _, dados := range todos {
		ids = append(ids, dados.ID)
	}
	deles := " WHERE produto_id IN (" + interrogacoes(len(ids)) + ") ORDER BY produto_id, "
	for _, parte := range []struct {
		consulta string
		juntar   func(ler func(...any) error) error
	}{
		{"SELECT produto_id, chave, sub FROM produto_departamento" + deles + "sub, posicao", func(ler func(...any) error) error {
			var id, chave string
			var sub bool
			if erro := ler(&id, &chave, &sub); erro != nil {
				return erro
			}
			if sub {
				porID[id].Subdepartamentos = append(porID[id].Subdepartamentos, chave)
			} else {
				porID[id].Departamentos = append(porID[id].Departamentos, chave)
			}
			return nil
		}},
		{"SELECT produto_id, sku, opcao, preco_centavos, peso_gramas, largura_mm, altura_mm, comprimento_mm, principal FROM produto_variacao" + deles + "posicao", func(ler func(...any) error) error {
			var id string
			var v produto.Variacao
			if erro := ler(&id, &v.SKU, &v.Opcao, &v.Preco, &v.PesoGramas, &v.LarguraMM, &v.AlturaMM, &v.ComprimentoMM, &v.Principal); erro != nil {
				return erro
			}
			porID[id].Variacoes = append(porID[id].Variacoes, v)
			return nil
		}},
		{"SELECT produto_id, arquivo, descricao FROM produto_foto" + deles + "posicao", func(ler func(...any) error) error {
			var id string
			var foto produto.Foto
			if erro := ler(&id, &foto.Arquivo, &foto.Descricao); erro != nil {
				return erro
			}
			porID[id].Fotos = append(porID[id].Fotos, foto)
			return nil
		}},
		{"SELECT produto_id, nome, valor FROM produto_caracteristica" + deles + "posicao", func(ler func(...any) error) error {
			var id string
			var caracteristica produto.Caracteristica
			if erro := ler(&id, &caracteristica.Nome, &caracteristica.Valor); erro != nil {
				return erro
			}
			porID[id].Caracteristicas = append(porID[id].Caracteristicas, caracteristica)
			return nil
		}},
	} {
		if erro := percorrer(contexto, leitura, parte.consulta, ids, parte.juntar); erro != nil {
			return nil, erro
		}
	}

	produtos := make([]*produto.Produto, 0, len(todos))
	for _, dados := range todos {
		produtos = append(produtos, produto.CarregarProduto(*dados))
	}
	return produtos, nil
}

func (repo *ProdutoMySQLRepo) Salvar(contexto context.Context, novo *produto.Produto) error {
	return banco.Transacao(contexto, repo.banco, func(transacao *sql.Tx) error { return salvarProduto(contexto, transacao, novo.Dados()) })
}

func salvarProduto(contexto context.Context, transacao *sql.Tx, dados produto.Dados) error {
	erro := gravarProduto(contexto, transacao, dados)
	for _, tabela := range []string{"produto_departamento", "produto_variacao", "produto_foto", "produto_caracteristica"} {
		if erro == nil {
			_, erro = transacao.ExecContext(contexto, "DELETE FROM "+tabela+" WHERE produto_id = ?", dados.ID)
		}
	}
	if erro == nil {
		erro = gravarPartes(contexto, transacao, dados)
	}
	if banco.ChaveRepetida(erro) {
		return produto.NovoCodigoRepetido(valorRepetido(erro))
	}
	return erro
}

// gravarProduto não usa ON DUPLICATE KEY: com um código repetido, ele mudaria o outro produto.
func gravarProduto(contexto context.Context, transacao *sql.Tx, dados produto.Dados) error {
	var guardada int
	erro := transacao.QueryRowContext(contexto, "SELECT versao FROM produto WHERE id = ? FOR UPDATE", dados.ID).Scan(&guardada)
	if erro != nil && !errors.Is(erro, sql.ErrNoRows) {
		return erro
	}
	// Fica zero quando o produto é novo.
	if guardada != dados.Versao {
		return produto.NovoProdutoMudou()
	}
	comando := `UPDATE produto SET codigo = ?, endereco = ?, nome = ?, descricao = ?, marca = ?, rotulo_opcao = ?, saldao = ?, situacao = ?, publicado_em = ?, versao = ? WHERE id = ?`
	if guardada == 0 {
		comando = `INSERT INTO produto (codigo, endereco, nome, descricao, marca, rotulo_opcao, saldao, situacao, publicado_em, versao, id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	}
	_, erro = transacao.ExecContext(contexto, comando, dados.Codigo, dados.Endereco, dados.Nome, dados.Descricao, dados.Marca,
		dados.RotuloOpcao, dados.Saldao, dados.Situacao, dataOuNulo(dados.PublicadoEm), guardada+1, dados.ID)
	return erro
}

func gravarPartes(contexto context.Context, transacao *sql.Tx, dados produto.Dados) error {
	var departamentos, variacoes, fotos, caracteristicas [][]any
	for posicao, chave := range dados.Departamentos {
		departamentos = append(departamentos, []any{dados.ID, posicao, chave, false})
	}
	for posicao, chave := range dados.Subdepartamentos {
		departamentos = append(departamentos, []any{dados.ID, posicao, chave, true})
	}
	for posicao, v := range dados.Variacoes {
		variacoes = append(variacoes, []any{v.SKU, dados.ID, posicao, v.Opcao, v.Preco, v.PesoGramas, v.LarguraMM, v.AlturaMM, v.ComprimentoMM, v.Principal})
	}
	for posicao, foto := range dados.Fotos {
		fotos = append(fotos, []any{dados.ID, posicao, foto.Arquivo, foto.Descricao})
	}
	for posicao, caracteristica := range dados.Caracteristicas {
		caracteristicas = append(caracteristicas, []any{dados.ID, posicao, caracteristica.Nome, caracteristica.Valor})
	}
	for _, parte := range []struct {
		destino string
		linhas  [][]any
	}{
		{"produto_departamento (produto_id, posicao, chave, sub)", departamentos},
		{"produto_variacao (sku, produto_id, posicao, opcao, preco_centavos, peso_gramas, largura_mm, altura_mm, comprimento_mm, principal)", variacoes},
		{"produto_foto (produto_id, posicao, arquivo, descricao)", fotos},
		{"produto_caracteristica (produto_id, posicao, nome, valor)", caracteristicas},
	} {
		// Para no primeiro erro: depois de uma trava cruzada a transação já não existe,
		// e o comando seguinte gravaria sozinho.
		if erro := inserir(contexto, transacao, parte.destino, parte.linhas); erro != nil {
			return erro
		}
	}
	return nil
}

func (repo *ProdutoMySQLRepo) Excluir(contexto context.Context, id string) error {
	return excluir(contexto, repo.banco, "DELETE FROM produto WHERE id = ?", id, produto.NovoProdutoNaoEncontrado())
}

var mensagemRepetida = regexp.MustCompile(`(?s)^Duplicate entry '(.*)' for key '`)

func valorRepetido(erro error) string {
	var erroMySQL *mysql.MySQLError
	if errors.As(erro, &erroMySQL) {
		if partes := mensagemRepetida.FindStringSubmatch(erroMySQL.Message); partes != nil {
			return partes[1]
		}
	}
	return "informado"
}

func dataOuNulo(data time.Time) sql.NullTime {
	return sql.NullTime{Time: data.UTC(), Valid: !data.IsZero()}
}
