// Package deposito controla o estoque e o guarda em um arquivo JSON.
package deposito

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

// Deposito guarda a quantidade de cada produto. Crie com Carregar.
type Deposito struct {
	itens map[string]int
}

// Item e a quantidade de um produto.
type Item struct {
	Produto    string
	Quantidade int
}

// Carregar le o arquivo. Se ele nao existe, devolve um deposito vazio.
func Carregar(arquivo string) (*Deposito, error) {
	d := &Deposito{itens: make(map[string]int)}
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dados, &d.itens); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	if d.itens == nil { // o arquivo continha null
		d.itens = make(map[string]int)
	}
	return d, nil
}

// Salvar grava o deposito no arquivo.
func (d *Deposito) Salvar(arquivo string) error {
	dados, err := json.MarshalIndent(d.itens, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o644)
}

// Entrar soma n unidades e devolve a nova quantidade.
func (d *Deposito) Entrar(produto string, n int) int {
	d.itens[produto] += n
	return d.itens[produto]
}

// Sair tira n unidades e devolve a nova quantidade.
func (d *Deposito) Sair(produto string, n int) (int, error) {
	tem, ok := d.itens[produto]
	if !ok {
		return 0, fmt.Errorf("produto desconhecido: %s", produto)
	}
	if n > tem {
		return tem, fmt.Errorf("so ha %d de %s", tem, produto)
	}
	if n == tem {
		delete(d.itens, produto)
		return 0, nil
	}
	d.itens[produto] = tem - n
	return tem - n, nil
}

// Listar devolve os itens em ordem alfabetica.
func (d *Deposito) Listar() []Item {
	var nomes []string
	for nome := range d.itens {
		nomes = append(nomes, nome)
	}
	slices.Sort(nomes)
	var lista []Item
	for _, nome := range nomes {
		lista = append(lista, Item{Produto: nome, Quantidade: d.itens[nome]})
	}
	return lista
}
