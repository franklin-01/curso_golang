# Depois de completar o main.go no editor:
gofmt -w main.go
go build -o bilhete main.go
./bilhete > bilhete.txt
