dependencias
compila
b=$TMP/g.db
espera "grava com o dia" "gasto 1 gravado" -banco "$b" novo -dia 2026-03-12 transporte 8
espera "grava com descricao" "gasto 2 gravado" -banco "$b" novo -dia 2026-03-10 mercado 52,90 pao e leite
espera "aceita o ponto" "gasto 3 gravado" -banco "$b" novo -dia 2026-03-10 mercado 0.5 "copo d'agua"
espera "outro mes" "gasto 4 gravado" -banco "$b" novo -dia 2026-04-01 lazer 100,00
espera "o mes" $'2  2026-03-10  mercado        52,90  pao e leite\n3  2026-03-10  mercado         0,50  copo d\'agua\n1  2026-03-12  transporte      8,00\ntotal: 61,40' -banco "$b" mes 2026-03
espera "o resumo" $'mercado: 53,40 (2)\ntransporte: 8,00 (1)' -banco "$b" resumo 2026-03
espera "um mes vazio" "nenhum gasto" -banco "$b" mes 2025-01
espera "um resumo vazio" "nenhum gasto" -banco "$b" resumo 2025-01
roda -banco "$b" apagar 2
verifica "apagar da certo" test "$CODIGO" = 0
espera_erro "apagar de novo" 1 '^Erro: ' -banco "$b" apagar 2
roda -banco "$b" novo cafe 7
espera "o dia padrao e hoje" "cafe: 7,00 (1)" -banco "$b" resumo "$(date +%Y-%m)"
if command -v sqlite3 >/dev/null; then
    verifica "os centavos sao inteiros, e a descricao vazia e NULL" test "$(sqlite3 "$b" 'SELECT * FROM gastos WHERE descricao IS NULL' | grep -c '|800|')" = 1
fi
for v in 0 -3 abc 1,234 '1,' 1,2,3 ''; do
    espera_erro "o valor '$v' e invalido" 2 '^Erro: ' -banco "$b" novo -dia 2026-01-01 -- x "$v"
done
espera_erro "dia invalido" 2 '^Erro: ' -banco "$b" novo -dia 2026-02-30 x 1
espera_erro "mes invalido" 2 '^Erro: ' -banco "$b" mes 2026-13
espera_erro "mes com curinga" 2 '^Erro: ' -banco "$b" mes %
espera_erro "sem comando" 2 '^Erro: ' -banco "$b"
espera_erro "comando desconhecido" 2 '^Erro: ' -banco "$b" somar
espera_erro "banco impossivel" 1 '^Erro: ' -banco /nao/existe/g.db mes 2026-03
