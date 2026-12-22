CREATE TABLE produtos (
    id        INTEGER PRIMARY KEY,
    nome      TEXT    NOT NULL,
    categoria TEXT    NOT NULL,
    preco     INTEGER NOT NULL, -- em centavos
    estoque   INTEGER NOT NULL
);
INSERT INTO produtos (nome, categoria, preco, estoque) VALUES
    ('cafe', 'alimento', 1590, 40),
    ('caneca', 'casa', 2500, 0),
    ('leite', 'alimento', 620, 12),
    ('queijo', 'alimento', 4200, 5),
    ('lampada', 'casa', 1800, 30),
    ('caderno', 'papelaria', 1200, 0),
    ('caneta', 'papelaria', 300, 200);
