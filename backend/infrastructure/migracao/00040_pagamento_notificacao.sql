-- +goose Up
-- Os avisos do provedor, para a família investigar um problema. São apagados depois de 90 dias.
CREATE TABLE pagamento_notificacao (
  -- O do aviso. Os sem assinatura dividem uma linha por hora, para ninguém encher o banco.
  id          VARCHAR(64) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  pagamento   VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL,
  pedido      INT NOT NULL,
  resultado   VARCHAR(20) COLLATE utf8mb4_0900_bin NOT NULL,
  detalhe     VARCHAR(255) NOT NULL,
  vezes       INT NOT NULL,
  primeira_em DATETIME(6) NOT NULL,
  ultima_em   DATETIME(6) NOT NULL,
  KEY por_data (ultima_em)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE pagamento_notificacao;
