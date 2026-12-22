cd app
go mod init exemplo.com/app
go mod edit -replace exemplo.com/texto=../texto
go mod tidy
