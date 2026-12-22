# Depois de escrever main.go e leia.txt no editor:
cd ola
gofmt -w main.go
go build -o ola main.go
./ola > saida.txt
