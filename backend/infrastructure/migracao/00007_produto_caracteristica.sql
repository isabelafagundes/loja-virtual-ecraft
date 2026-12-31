-- +goose Up
CREATE TABLE produto_caracteristica (
  produto_id VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao    INT NOT NULL,
  nome       VARCHAR(60) NOT NULL,
  valor      VARCHAR(255) NOT NULL,
  PRIMARY KEY (produto_id, posicao),
  FOREIGN KEY (produto_id) REFERENCES produto (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE produto_caracteristica;
