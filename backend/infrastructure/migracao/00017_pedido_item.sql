-- +goose Up
-- Cópia do que foi vendido, sem ligação com o produto: mudar o catálogo não muda o pedido.
CREATE TABLE pedido_item (
  pedido          INT NOT NULL,
  posicao         INT NOT NULL,
  produto         VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  sku             VARCHAR(40) COLLATE utf8mb4_0900_as_ci NOT NULL,
  endereco        VARCHAR(150) NOT NULL,
  nome            VARCHAR(120) NOT NULL,
  rotulo_opcao    VARCHAR(40) NOT NULL,
  opcao           VARCHAR(60) NOT NULL,
  foto            VARCHAR(255) NOT NULL,
  foto_descricao  VARCHAR(255) NOT NULL,
  preco_centavos  BIGINT NOT NULL,
  quantidade      INT NOT NULL,
  PRIMARY KEY (pedido, posicao),
  FOREIGN KEY (pedido) REFERENCES pedido (numero) ON DELETE CASCADE,
  CHECK (preco_centavos > 0),
  CHECK (quantidade > 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pedido_item;
