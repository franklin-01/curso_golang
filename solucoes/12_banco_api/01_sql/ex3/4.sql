SELECT a.nome
FROM alunos a
LEFT JOIN matriculas m ON m.aluno_id = a.id
WHERE m.aluno_id IS NULL;
