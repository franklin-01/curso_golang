for f in receita compras poema; do
    verifica "$f.txt esta em textos" test -f "textos/$f.txt"
    arquivo_contem indice.txt "^$f\.txt" "indice.txt tem $f.txt"
done
for f in sistema rede; do
    verifica "$f.log esta em registros" test -f "registros/$f.log"
done
verifica "a pasta bagunca foi apagada" nao_existe bagunca
