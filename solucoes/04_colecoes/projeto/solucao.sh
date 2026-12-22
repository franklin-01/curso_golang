gofmt -w main.go
go build -o contador main.go
./contador < texto.txt > resultado.txt
