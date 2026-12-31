-- +goose Up
CREATE TABLE home (
  -- Só existe uma linha.
  id           TINYINT PRIMARY KEY,
  como_comprar BOOLEAN NOT NULL,
  CHECK (id = 1)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE home;
