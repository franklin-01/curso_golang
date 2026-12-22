# $(go env GOROOT) coloca no comando a pasta onde o Go esta. Voce
# tambem pode digitar o caminho que o go env GOROOT mostrou.
mkdir copia
cp "$(go env GOROOT)/VERSION" copia/
ls "$(go env GOROOT)/src/fmt" > lista.txt
echo "Fim da lista" >> lista.txt
