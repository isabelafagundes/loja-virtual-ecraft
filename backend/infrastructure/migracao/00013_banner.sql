-- +goose Up
CREATE TABLE banner (
  id             VARCHAR(40) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  etiqueta       VARCHAR(40) NOT NULL,
  titulo         VARCHAR(80) NOT NULL,
  destaque       VARCHAR(80) NOT NULL,
  texto          VARCHAR(200) NOT NULL,
  texto_botao    VARCHAR(40) NOT NULL,
  destino        VARCHAR(255) NOT NULL,
  foto           VARCHAR(255) NOT NULL,
  descricao_foto VARCHAR(200) NOT NULL,
  foco_x         INT NOT NULL,
  ordem          INT NOT NULL,
  ativo          BOOLEAN NOT NULL,
  inicio         DATETIME(6) NULL,
  fim            DATETIME(6) NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE banner;
