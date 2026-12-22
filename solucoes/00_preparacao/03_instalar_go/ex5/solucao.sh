mkdir -p laboratorio/ambiente laboratorio/ajuda
go version > laboratorio/ambiente/versao.txt
go env GOOS GOARCH GOROOT > laboratorio/ambiente/sistema.txt
go doc fmt.Println > laboratorio/ajuda/println.txt
go doc fmt.Print > laboratorio/ajuda/print.txt
# Este texto voce escreve no editor:
echo "go version mostra a versao instalada" > laboratorio/leia.txt
echo "go env mostra as configuracoes do Go" >> laboratorio/leia.txt
echo "go doc mostra a ajuda de uma funcao" >> laboratorio/leia.txt
