-- +goose Up
CREATE TABLE contato (
  -- Só existe uma linha.
  id           TINYINT PRIMARY KEY,
  whatsapp     VARCHAR(11) NOT NULL,
  email        VARCHAR(254) NOT NULL,
  horario      VARCHAR(120) NOT NULL,
  razao_social VARCHAR(120) NOT NULL,
  cnpj         VARCHAR(14) NOT NULL,
  endereco     VARCHAR(200) NOT NULL,
  CHECK (id = 1)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE contato;
