-- +goose Up
CREATE TABLE pedido (
  -- Curto, para a família e a cliente falarem do pedido.
  numero                INT AUTO_INCREMENT PRIMARY KEY,
  -- Longo e secreto: é o link de acompanhamento.
  codigo                VARCHAR(40) COLLATE utf8mb4_0900_bin NOT NULL UNIQUE,
  -- Vem do navegador. Repetir o envio não cria outro pedido.
  chave                 VARCHAR(64) COLLATE utf8mb4_0900_bin NOT NULL UNIQUE,
  situacao              VARCHAR(30) COLLATE utf8mb4_0900_bin NOT NULL,
  criado_em             DATETIME(6) NOT NULL,
  vence_em              DATETIME(6) NOT NULL,
  nome                  VARCHAR(120) NOT NULL,
  email                 VARCHAR(254) NOT NULL,
  cpf                   CHAR(11) NOT NULL,
  telefone              VARCHAR(11) NOT NULL,
  cep                   CHAR(8) NOT NULL,
  rua                   VARCHAR(120) NOT NULL,
  numero_endereco       VARCHAR(10) NOT NULL,
  complemento           VARCHAR(80) NOT NULL,
  bairro                VARCHAR(80) NOT NULL,
  cidade                VARCHAR(80) NOT NULL,
  estado                CHAR(2) NOT NULL,
  entrega_servico       VARCHAR(40) NOT NULL,
  entrega_nome          VARCHAR(80) NOT NULL,
  entrega_centavos      BIGINT NOT NULL,
  entrega_dias_minimos  INT NOT NULL,
  entrega_dias_maximos  INT NOT NULL,
  rastreio              VARCHAR(60) NOT NULL,
  parcelas_maximas      INT NOT NULL,
  KEY por_vencimento (situacao, vence_em),
  KEY por_email (email),
  CHECK (entrega_centavos >= 0)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci AUTO_INCREMENT = 1001;

-- +goose Down
DROP TABLE pedido;
