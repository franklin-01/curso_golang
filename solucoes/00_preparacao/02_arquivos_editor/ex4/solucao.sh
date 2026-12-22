mkdir textos registros
mv bagunca/*.txt textos/
mv bagunca/*.log registros/
rm bagunca/lixo.tmp
ls -a bagunca
rm bagunca/.velho.tmp
rm -r bagunca
ls textos > indice.txt
