package main

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	senha := []byte("um cavalo na chuva")
	for custo := 8; custo <= 13; custo++ {
		inicio := time.Now()
		hash, err := bcrypt.GenerateFromPassword(senha, custo)
		if err != nil {
			fmt.Println("Erro:", err)
			return
		}
		fmt.Printf("custo %2d: %6v  %s\n", custo, time.Since(inicio).Round(time.Millisecond), hash)
	}

	a, _ := bcrypt.GenerateFromPassword(senha, 8)
	b, _ := bcrypt.GenerateFromPassword(senha, 8)
	fmt.Println("dois hashes iguais?", string(a) == string(b))
	fmt.Println("senha certa: ", bcrypt.CompareHashAndPassword(a, senha))
	fmt.Println("senha errada:", bcrypt.CompareHashAndPassword(a, []byte("outra")))
}
