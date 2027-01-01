-- +goose Up
ALTER TABLE pedido_pagamento
  ADD COLUMN devolvido_centavos BIGINT NOT NULL DEFAULT 0,
  ADD CONSTRAINT devolvido_ate_o_valor CHECK (devolvido_centavos BETWEEN 0 AND valor_centavos);

-- +goose Down
ALTER TABLE pedido_pagamento DROP CHECK devolvido_ate_o_valor, DROP COLUMN devolvido_centavos;
