-- +goose Up
CREATE TABLE administrador (
  -- Comparação exata, como na conta da cliente.
  email     VARCHAR(254) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  nome      VARCHAR(80) NOT NULL,
  criado_em DATETIME(6) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE administrador;
