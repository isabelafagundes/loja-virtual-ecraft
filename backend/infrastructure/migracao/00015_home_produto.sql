-- +goose Up
-- Produtos fixados nas vitrines da página inicial.
CREATE TABLE home_produto (
  vitrine    ENUM('novidades', 'mais_vendidos') NOT NULL,
  posicao    INT NOT NULL,
  produto_id VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  PRIMARY KEY (vitrine, posicao),
  FOREIGN KEY (produto_id) REFERENCES produto (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE home_produto;
