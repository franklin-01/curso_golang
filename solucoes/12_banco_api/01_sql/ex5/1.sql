SELECT f.titulo, COALESCE(SUM(b.renda), 0) AS total
FROM filmes f
LEFT JOIN bilheteria b ON b.titulo = f.titulo
GROUP BY f.id
ORDER BY total DESC, f.titulo;
