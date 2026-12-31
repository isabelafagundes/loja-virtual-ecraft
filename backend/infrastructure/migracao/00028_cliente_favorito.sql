-- +goose Up
CREATE TABLE cliente_favorito (
  cliente  VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  produto  VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao  INT NOT NULL,
  PRIMARY KEY (cliente, produto),
  FOREIGN KEY (cliente) REFERENCES cliente (id) ON DELETE CASCADE,
  FOREIGN KEY (produto) REFERENCES produto (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE cliente_favorito;
