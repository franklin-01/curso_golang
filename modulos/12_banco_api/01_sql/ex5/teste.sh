banco esquema.sql
cat >"$TMP/dados.sql" <<'FIM'
INSERT INTO filmes (id, titulo, minutos) VALUES (1, 'Alfa', 90), (2, 'Beta', 120), (3, 'Gama', 80), (4, 'Aaa', 80);
INSERT INTO sessoes (id, filme_id, sala, inicio, preco, lugares) VALUES
    (1, 1, 1, '2026-03-10 19:30', 2001, 2), (2, 1, 2, '2026-03-10 19:30', 1000, 5),
    (3, 2, 1, '2026-03-11 20:00', 3000, 1), (4, 2, 1, '2026-03-12 20:00', 3000, 10);
INSERT INTO ingressos (sessao_id, lugar, meia) VALUES (1, 1, 0), (1, 2, 1), (2, 5, 1), (3, 1, 0);
FIM
banco esquema.sql "$TMP/dados.sql"
consulta "a visao bilheteria" $'1|Alfa|2026-03-10 19:30|2|0|3001\n2|Alfa|2026-03-10 19:30|1|4|500\n3|Beta|2026-03-11 20:00|1|0|3000\n4|Beta|2026-03-12 20:00|0|10|0' \
    "SELECT sessao_id, titulo, inicio, vendidos, livres, renda FROM bilheteria ORDER BY sessao_id;"
consulta "1: renda por filme" $'Alfa|3501\nBeta|3000\nAaa|0\nGama|0' 1.sql
consulta "2: sessoes lotadas" $'Alfa|2026-03-10 19:30\nBeta|2026-03-11 20:00' 2.sql
consulta "3: vendas por dia" $'2026-03-10|3\n2026-03-11|1' 3.sql
recusa "titulo repetido" "INSERT INTO filmes (titulo, minutos) VALUES ('Alfa', 10);"
recusa "filme de 0 minutos" "INSERT INTO filmes (titulo, minutos) VALUES ('X', 0);"
recusa "filme sem titulo" "INSERT INTO filmes (minutos) VALUES (10);"
s="INSERT INTO sessoes (filme_id, sala, inicio, preco, lugares) VALUES"
recusa "mesma sala e mesmo inicio" "$s (3, 1, '2026-03-10 19:30', 1, 1);"
recusa "sessao de um filme que nao existe" "$s (9, 3, 'x', 1, 1);"
recusa "sessao de graca" "$s (1, 3, 'x', 0, 1);"
recusa "sessao sem lugares" "$s (1, 3, 'x', 1, 0);"
recusa "sessao sem sala" "$s (1, NULL, 'x', 1, 1);"
recusa "lugar vendido duas vezes" "INSERT INTO ingressos (sessao_id, lugar) VALUES (1, 1);"
recusa "lugar 0" "INSERT INTO ingressos (sessao_id, lugar) VALUES (4, 0);"
recusa "meia = 2" "INSERT INTO ingressos (sessao_id, lugar, meia) VALUES (4, 1, 2);"
recusa "ingresso de uma sessao que nao existe" "INSERT INTO ingressos (sessao_id, lugar) VALUES (9, 1);"
recusa "apagar um filme com sessoes" "DELETE FROM filmes WHERE id = 1;"
consulta "apagar a sessao apaga os ingressos" "2" "DELETE FROM sessoes WHERE id = 1; SELECT COUNT(*) FROM ingressos;"
consulta "meia comeca em 0" "0" "INSERT INTO ingressos (sessao_id, lugar) VALUES (4, 3); SELECT meia FROM ingressos WHERE sessao_id = 4;"
