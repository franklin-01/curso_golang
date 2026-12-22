SELECT a.nome, COALESCE(SUM(c.horas), 0) AS total
FROM alunos a
LEFT JOIN matriculas m ON m.aluno_id = a.id
LEFT JOIN cursos c ON c.id = m.curso_id
GROUP BY a.id
ORDER BY total DESC, a.nome;
