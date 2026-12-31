-- +goose Up
CREATE TABLE subdepartamento (
  departamento_id VARCHAR(60) COLLATE utf8mb4_0900_bin NOT NULL,
  id              VARCHAR(60) COLLATE utf8mb4_0900_bin NOT NULL,
  nome            VARCHAR(60) NOT NULL,
  posicao         INT NOT NULL,
  PRIMARY KEY (departamento_id, id),
  FOREIGN KEY (departamento_id) REFERENCES departamento (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE subdepartamento;
