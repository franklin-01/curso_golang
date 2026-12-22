SELECT a.nome, AVG(m.nota) AS media
FROM alunos a
JOIN matriculas m ON m.aluno_id = a.id
GROUP BY a.id
HAVING media >= 7
ORDER BY media DESC;
