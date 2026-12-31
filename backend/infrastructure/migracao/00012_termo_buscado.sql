-- +goose Up
-- A chave ignora acentos e maiúsculas: "coracao" e "Coração" contam juntos.
CREATE TABLE termo_buscado (
  texto     VARCHAR(60) PRIMARY KEY,
  vezes     INT NOT NULL,
  oculto    BOOLEAN NOT NULL,
  ultima_em DATETIME(6) NOT NULL,
  KEY por_vezes (vezes)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE termo_buscado;
