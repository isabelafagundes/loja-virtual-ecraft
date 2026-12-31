-- +goose Up
CREATE TABLE produto (
  id           VARCHAR(40) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  codigo       VARCHAR(40) COLLATE utf8mb4_0900_as_ci NOT NULL,
  endereco     VARCHAR(150) COLLATE utf8mb4_0900_bin NOT NULL,
  nome         VARCHAR(120) NOT NULL,
  descricao    TEXT NOT NULL,
  marca        VARCHAR(60) NOT NULL,
  rotulo_opcao VARCHAR(40) NOT NULL,
  saldao       BOOLEAN NOT NULL,
  situacao     VARCHAR(20) NOT NULL,
  publicado_em DATETIME(6) NULL,
  UNIQUE KEY codigo_unico (codigo),
  UNIQUE KEY endereco_unico (endereco)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE produto;
