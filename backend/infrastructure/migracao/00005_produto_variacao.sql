-- +goose Up
CREATE TABLE produto_variacao (
  sku            VARCHAR(40) COLLATE utf8mb4_0900_as_ci PRIMARY KEY,
  produto_id     VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao        INT NOT NULL,
  opcao          VARCHAR(60) NOT NULL,
  preco_centavos BIGINT NOT NULL,
  peso_gramas    INT NOT NULL,
  largura_mm     INT NOT NULL,
  altura_mm      INT NOT NULL,
  comprimento_mm INT NOT NULL,
  principal      BOOLEAN NOT NULL,
  FOREIGN KEY (produto_id) REFERENCES produto (id) ON DELETE CASCADE,
  CHECK (preco_centavos > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE produto_variacao;
