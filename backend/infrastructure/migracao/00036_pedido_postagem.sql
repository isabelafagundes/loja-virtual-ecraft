-- +goose Up
-- O prazo de postagem prometido na compra. Mudar a configuração não muda pedidos antigos.
ALTER TABLE pedido ADD COLUMN dias_para_postar INT NOT NULL DEFAULT 2;

-- +goose Down
ALTER TABLE pedido DROP COLUMN dias_para_postar;
