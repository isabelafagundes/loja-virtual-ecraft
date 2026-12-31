-- +goose Up
-- Cada tentativa de entrar. O código secreto nunca é gravado, só o SHA-256 dele.
CREATE TABLE acesso (
  codigo     CHAR(64) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  meio       VARCHAR(10) COLLATE utf8mb4_0900_bin NOT NULL,
  email      VARCHAR(254) COLLATE utf8mb4_0900_bin NOT NULL,
  volta      VARCHAR(300) NOT NULL,
  criado_em  DATETIME(6) NOT NULL,
  vence_em   DATETIME(6) NOT NULL,
  usado_em   DATETIME(6) NULL,
  KEY por_vencimento (vence_em)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE acesso;
