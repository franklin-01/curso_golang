-- Execute com: sqlite3 loja.db, e depois .read exemplos/loja.sql
PRAGMA foreign_keys = ON;
DROP TABLE IF EXISTS pedidos;
DROP TABLE IF EXISTS clientes;

CREATE TABLE clientes (
    id   INTEGER PRIMARY KEY,
    nome TEXT NOT NULL UNIQUE
);
CREATE TABLE pedidos (
    id         INTEGER PRIMARY KEY,
    cliente_id INTEGER NOT NULL REFERENCES clientes (id),
    dia        TEXT    NOT NULL,
    total      INTEGER NOT NULL CHECK (total > 0)
);
INSERT INTO clientes (nome) VALUES ('Ana'), ('Rui'), ('Bia');
INSERT INTO pedidos (cliente_id, dia, total) VALUES
    (1, '2026-01-10', 5000), (1, '2026-02-03', 1250), (2, '2026-02-04', 800);

-- Os pedidos de fevereiro.
SELECT * FROM pedidos WHERE dia BETWEEN '2026-02-01' AND '2026-02-28';

-- Quanto cada cliente gastou, inclusive quem nao comprou.
SELECT c.nome, COUNT(p.id) AS pedidos, COALESCE(SUM(p.total), 0) AS total
FROM clientes c LEFT JOIN pedidos p ON p.cliente_id = c.id
GROUP BY c.id
ORDER BY total DESC;
