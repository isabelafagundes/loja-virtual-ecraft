-- +goose Up
CREATE TABLE departamento (
  id    VARCHAR(60) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  nome  VARCHAR(60) NOT NULL,
  frase VARCHAR(200) NOT NULL,
  foto  VARCHAR(255) NOT NULL,
  ordem INT NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE departamento;
