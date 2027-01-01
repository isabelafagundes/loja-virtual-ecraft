-- +goose Up
-- Serviço vazio: o frete grátis vale para o mais barato. Formas de pagamento separadas por vírgula.
ALTER TABLE configuracao ADD COLUMN frete_gratis_servico VARCHAR(40) NOT NULL DEFAULT '', ADD COLUMN formas VARCHAR(80) NOT NULL DEFAULT 'pix,cartao,boleto,saldo';

-- +goose Down
ALTER TABLE configuracao DROP COLUMN frete_gratis_servico, DROP COLUMN formas;
