CREATE TABLE filmes (
    id      INTEGER PRIMARY KEY,
    titulo  TEXT    NOT NULL UNIQUE,
    minutos INTEGER NOT NULL CHECK (minutos > 0)
);

CREATE TABLE sessoes (
    id       INTEGER PRIMARY KEY,
    filme_id INTEGER NOT NULL REFERENCES filmes (id),
    sala     INTEGER NOT NULL,
    inicio   TEXT    NOT NULL, -- como 2026-03-10 19:30
    preco    INTEGER NOT NULL CHECK (preco > 0), -- em centavos
    lugares  INTEGER NOT NULL CHECK (lugares > 0),
    UNIQUE (sala, inicio)
);

CREATE TABLE ingressos (
    id        INTEGER PRIMARY KEY,
    sessao_id INTEGER NOT NULL REFERENCES sessoes (id) ON DELETE CASCADE,
    lugar     INTEGER NOT NULL CHECK (lugar >= 1),
    meia      INTEGER NOT NULL DEFAULT 0 CHECK (meia IN (0, 1)),
    UNIQUE (sessao_id, lugar)
);

CREATE INDEX sessoes_filme ON sessoes (filme_id);

CREATE VIEW bilheteria AS
SELECT s.id AS sessao_id,
       f.titulo,
       s.inicio,
       COUNT(i.id) AS vendidos,
       s.lugares - COUNT(i.id) AS livres,
       SUM(CASE WHEN i.id IS NULL THEN 0
                WHEN i.meia = 1 THEN s.preco / 2
                ELSE s.preco END) AS renda
FROM sessoes s
JOIN filmes f ON f.id = s.filme_id
LEFT JOIN ingressos i ON i.sessao_id = s.id
GROUP BY s.id;
