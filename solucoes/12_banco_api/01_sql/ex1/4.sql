SELECT nome, preco * estoque AS valor
FROM produtos
WHERE estoque > 0
ORDER BY valor DESC;
