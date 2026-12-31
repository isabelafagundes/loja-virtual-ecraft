-- +goose Up
-- Sem chave estrangeira para a variação: o histórico fica mesmo se a opção sair do produto.
CREATE TABLE estoque (
  sku   VARCHAR(40) COLLATE utf8mb4_0900_as_ci PRIMARY KEY,
  saldo INT NOT NULL,
  CHECK (saldo >= 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE estoque;
