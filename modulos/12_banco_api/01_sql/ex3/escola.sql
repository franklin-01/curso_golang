CREATE TABLE alunos (id INTEGER PRIMARY KEY, nome TEXT NOT NULL);
CREATE TABLE cursos (
    id    INTEGER PRIMARY KEY,
    nome  TEXT    NOT NULL,
    horas INTEGER NOT NULL
);
CREATE TABLE matriculas (
    aluno_id INTEGER NOT NULL REFERENCES alunos (id),
    curso_id INTEGER NOT NULL REFERENCES cursos (id),
    nota     REAL, -- NULL: ainda nao fez a prova
    PRIMARY KEY (aluno_id, curso_id)
);
INSERT INTO alunos (id, nome) VALUES (1, 'Rui'), (2, 'Ana'), (3, 'Bia'), (4, 'Leo');
INSERT INTO cursos (id, nome, horas) VALUES (1, 'SQL', 20), (2, 'Go', 40), (3, 'Linux', 30);
INSERT INTO matriculas (aluno_id, curso_id, nota) VALUES
    (2, 2, 9), (2, 1, 8), (1, 2, 5), (3, 1, NULL), (3, 2, 7);
