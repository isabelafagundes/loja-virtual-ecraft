-- +goose Up
-- Só o que a família escreveu. O texto padrão fica no programa.
CREATE TABLE ajuda_texto (
  id          VARCHAR(40) COLLATE utf8mb4_0900_bin PRIMARY KEY,
  corpo       TEXT NOT NULL,
  mudado_em   DATETIME(6) NOT NULL,
  responsavel VARCHAR(120) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

-- +goose Down
DROP TABLE ajuda_texto;
