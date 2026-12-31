-- +goose Up
-- Fila de e-mails. O texto só é montado no envio, com a situação daquele momento.
CREATE TABLE email (
  id          BIGINT AUTO_INCREMENT PRIMARY KEY,
  pedido      INT NOT NULL,
  tipo        VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  -- O que causou o e-mail. Impede que a mesma mudança mande dois.
  referencia  VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL,
  tentar_em   DATETIME(6) NOT NULL,
  tentativas  INT NOT NULL DEFAULT 0,
  enviado_em  DATETIME(6) NULL,
  UNIQUE KEY uma_vez (pedido, tipo, referencia),
  KEY na_fila (enviado_em, tentar_em),
  FOREIGN KEY (pedido) REFERENCES pedido (numero) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE email;
