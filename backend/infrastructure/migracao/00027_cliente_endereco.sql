-- +goose Up
CREATE TABLE cliente_endereco (
  cliente          VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  id               VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL,
  posicao          INT NOT NULL,
  principal        BOOLEAN NOT NULL,
  cep              CHAR(8) NOT NULL,
  rua              VARCHAR(120) NOT NULL,
  numero_endereco  VARCHAR(10) NOT NULL,
  complemento      VARCHAR(80) NOT NULL,
  bairro           VARCHAR(80) NOT NULL,
  cidade           VARCHAR(80) NOT NULL,
  estado           CHAR(2) NOT NULL,
  PRIMARY KEY (cliente, id),
  FOREIGN KEY (cliente) REFERENCES cliente (id) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE cliente_endereco;
