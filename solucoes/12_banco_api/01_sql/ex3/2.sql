SELECT c.nome, COUNT(m.aluno_id)
FROM cursos c
LEFT JOIN matriculas m ON m.curso_id = c.id
GROUP BY c.id
ORDER BY c.nome;
