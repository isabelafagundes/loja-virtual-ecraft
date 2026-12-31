-- +goose Up
CREATE TABLE cliente (
  id         VARCHAR(40) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  -- Comparação exata: "maria" e "mária" são pessoas diferentes.
  email      VARCHAR(254) COLLATE utf8mb4_0900_bin NOT NULL UNIQUE,
  nome       VARCHAR(120) NOT NULL,
  criado_em  DATETIME(6) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE cliente;
