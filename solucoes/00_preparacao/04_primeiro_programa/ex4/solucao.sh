# Antes de consertar:
cp main.go quebrado.txt
# Depois de consertar o main.go no editor:
go build -o conserto main.go
./conserto > saida.txt
