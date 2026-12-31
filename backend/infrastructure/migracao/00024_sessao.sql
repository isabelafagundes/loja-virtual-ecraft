-- +goose Up
-- Também guarda só o SHA-256 do que está no cookie.
CREATE TABLE sessao (
  codigo     CHAR(64) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  cliente    VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  criada_em  DATETIME(6) NOT NULL,
  vence_em   DATETIME(6) NOT NULL,
  KEY por_vencimento (vence_em),
  FOREIGN KEY (cliente) REFERENCES cliente (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE sessao;
