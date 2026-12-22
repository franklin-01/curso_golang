package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Pilha struct {
	itens []string
}

func (p *Pilha) Empilhar(texto string) {
	p.itens = append(p.itens, texto)
}

func (p *Pilha) Topo() (string, bool) {
	if len(p.itens) == 0 {
		return "", false
	}
	return p.itens[len(p.itens)-1], true
}

func (p *Pilha) Desempilhar() (string, bool) {
	texto, ok := p.Topo()
	if ok {
		p.itens = p.itens[:len(p.itens)-1]
	}
	return texto, ok
}

func (p *Pilha) Tamanho() int {
	return len(p.itens)
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	var anteriores Pilha
	atual := ""
	for leitor.Scan() {
		linha := leitor.Text()
		if texto, ok := strings.CutPrefix(linha, "escrever "); ok {
			anteriores.Empilhar(atual)
			atual += texto
			continue
		}
		switch linha {
		case "desfazer":
			anterior, ok := anteriores.Desempilhar()
			if !ok {
				fmt.Println("Nada para desfazer")
				continue
			}
			atual = anterior
		case "mostrar":
			fmt.Printf("[%s]\n", atual)
		default:
			fmt.Println("Comando invalido")
		}
	}
}
