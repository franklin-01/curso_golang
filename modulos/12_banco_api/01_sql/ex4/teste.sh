compila
roda_csv() {
    SAIDA=$(printf '%b' "$2" | timeout 5 "$TMP/programa" "$1" 2>"$TMP/stderr")
    CODIGO=$?
}
timeout 5 "$TMP/programa" pessoas <dados.csv >"$TMP/p.sql" 2>"$TMP/stderr"
banco "$TMP/p.sql"
consulta "os tipos das colunas" $'nome|TEXT\nidade|INTEGER\naltura|REAL\nobs|TEXT\ncep|TEXT' "SELECT name, type FROM pragma_table_info('pessoas');"
consulta "os dados" $'Ana|30|1.65||01310\nJoana D\'Arc|19|1.6|heroina, da Franca|00200\nRui||2.0||' "SELECT * FROM pessoas;"
consulta "as celulas vazias sao NULL" "2" "SELECT COUNT(*) FROM pessoas WHERE obs IS NULL;"
arquivo_contem "$TMP/p.sql" '^BEGIN;' "tem BEGIN"
arquivo_contem "$TMP/p.sql" '^COMMIT;' "tem COMMIT"
roda_csv t "a\n'); DROP TABLE t; --\n"
printf '%s\n' "$SAIDA" >"$TMP/t.sql"
banco "$TMP/t.sql"
consulta "um texto perigoso e so um texto" "'); DROP TABLE t; --" "SELECT a FROM t;"
roda_csv t 'a,b\nNaN,\nInf,\n'
printf '%s\n' "$SAIDA" >"$TMP/t.sql"
banco "$TMP/t.sql"
consulta "NaN e Inf sao textos; uma coluna vazia tambem" $'a|TEXT\nb|TEXT' "SELECT name, type FROM pragma_table_info('t');"
for caso in 't;x|a\n1\n' 't|a b\n1\n' 't|1a\n1\n' 't|a,b\n1\n' 't|'; do
    roda_csv "${caso%%|*}" "${caso#*|}"
    if [[ $CODIGO -eq 1 && -z $SAIDA && -s $TMP/stderr ]]; then
        ok "recusa a tabela ${caso%%|*} com o CSV ${caso#*|}"
    else
        falha "a tabela ${caso%%|*} com o CSV ${caso#*|} deveria dar um erro, com codigo 1 e sem SQL"
    fi
done
espera_erro "sem o nome da tabela" 2 'uso: csv2sql tabela'
