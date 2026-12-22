SELECT substr(inicio, 1, 10) AS dia, SUM(vendidos)
FROM bilheteria
GROUP BY dia
HAVING SUM(vendidos) > 0
ORDER BY dia;
