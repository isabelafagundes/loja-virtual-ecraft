-- +goose Up
-- O que chega pelo formulário "Falar com a gente".
CREATE TABLE mensagem (
  id            BIGINT AUTO_INCREMENT PRIMARY KEY,
  nome          VARCHAR(120) NOT NULL,
  email         VARCHAR(254) NOT NULL,
  telefone      VARCHAR(20) NOT NULL,
  assunto       VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  -- Escrito por quem mandou, sem conferir. Zero quando não informou.
  pedido        INT NOT NULL,
  texto         TEXT NOT NULL,
  criada_em     DATETIME(6) NOT NULL,
  -- Quando a loja mandou o e-mail avisando a família.
  avisada_em    DATETIME(6) NULL,
  respondida_em DATETIME(6) NULL,
  responsavel   VARCHAR(120) NOT NULL DEFAULT '',
  KEY na_lista (respondida_em, id),
  KEY da_pessoa (email),
  KEY por_avisar (avisada_em, criada_em)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE mensagem;
