-- +goose Up
CREATE TABLE configuracao (
  -- Só existe uma linha.
  id                            TINYINT PRIMARY KEY,
  frete_gratis_minimo_centavos  BIGINT NOT NULL,
  -- Siglas separadas por vírgula. Vazio vale para o Brasil todo.
  frete_gratis_estados          VARCHAR(120) NOT NULL,
  parcelamento_minimo_centavos  BIGINT NOT NULL,
  parcelas_maximas              INT NOT NULL,
  reserva_pix_segundos          INT NOT NULL,
  reserva_boleto_segundos       INT NOT NULL,
  dias_para_postar              INT NOT NULL,
  estoque_baixo                 INT NOT NULL,
  CHECK (id = 1)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE configuracao;
