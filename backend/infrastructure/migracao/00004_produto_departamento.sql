-- +goose Up
-- Sem chave estrangeira para departamento: são agregados diferentes, ligados só pela chave.
CREATE TABLE produto_departamento (
  produto_id VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao    INT NOT NULL,
  -- "departamento", ou "departamento/sub" quando é um subdepartamento.
  chave      VARCHAR(121) COLLATE utf8mb4_0900_bin NOT NULL,
  sub        BOOLEAN NOT NULL,
  PRIMARY KEY (produto_id, sub, posicao),
  KEY por_chave (chave),
  FOREIGN KEY (produto_id) REFERENCES produto (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE produto_departamento;
