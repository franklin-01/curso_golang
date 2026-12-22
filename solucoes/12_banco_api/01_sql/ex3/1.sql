SELECT a.nome, c.nome, m.nota
FROM matriculas m
JOIN alunos a ON a.id = m.aluno_id
JOIN cursos c ON c.id = m.curso_id
WHERE m.nota IS NOT NULL
ORDER BY a.nome, c.nome;
