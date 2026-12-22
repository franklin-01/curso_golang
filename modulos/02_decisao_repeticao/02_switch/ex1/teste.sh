compila
i=1
for nome in Domingo Segunda Terca Quarta Quinta Sexta Sabado; do
    caso "dia $i" $i "$nome"
    i=$((i + 1))
done
caso "dia 0" 0 "Dia invalido"
caso "dia 8" 8 "Dia invalido"
