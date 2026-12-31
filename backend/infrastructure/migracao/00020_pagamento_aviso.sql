-- +goose Up
-- Avisos já tratados. O mesmo aviso pode chegar várias vezes.
CREATE TABLE pagamento_aviso (
  id           VARCHAR(64) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  recebido_em  DATETIME(6) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pagamento_aviso;
