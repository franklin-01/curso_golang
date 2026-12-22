package main

import "fmt"

var versao = "desenvolvimento"

func dobro(n int) int { return 2 * n }

func main() { fmt.Println("loja", versao, dobro(21)) }
