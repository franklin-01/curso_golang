CREATE TABLE livros (
    id      INTEGER PRIMARY KEY,
    titulo  TEXT    NOT NULL,
    autor   TEXT    NOT NULL,
    ano     INTEGER CHECK (ano > 0),
    paginas INTEGER NOT NULL CHECK (paginas > 0),
    lido    INTEGER NOT NULL DEFAULT 0 CHECK (lido IN (0, 1)),
    UNIQUE (autor, titulo)
);

INSERT INTO livros (titulo, autor, ano, paginas) VALUES
    ('Dom Casmurro', 'Machado de Assis', 1899, 256),
    ('Vidas Secas', 'Graciliano Ramos', 1938, 176),
    ('Livro dos Dias', 'Autor Desconhecido', NULL, 90),
    ('Copo d''agua', 'Autor Desconhecido', 2001, 40);

UPDATE livros SET lido = 1 WHERE ano < 1950;
UPDATE livros SET paginas = paginas + 10 WHERE titulo = 'Livro dos Dias';
DELETE FROM livros WHERE paginas < 50;
