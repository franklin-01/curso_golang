package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

func carregar(arquivo string) (map[string]string, error) {
	config := make(map[string]string)
	f, err := os.Open(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	leitor := bufio.NewScanner(f)
	for numero := 1; leitor.Scan(); numero++ {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		chave, valor, ok := strings.Cut(linha, "=")
		if !ok {
			return nil, fmt.Errorf("linha %d: falta o sinal =", numero)
		}
		config[strings.TrimSpace(chave)] = strings.TrimSpace(valor)
	}
	return config, leitor.Err()
}

func salvar(arquivo string, config map[string]string) error {
	var chaves []string
	for chave := range config {
		chaves = append(chaves, chave)
	}
	slices.Sort(chaves)

	var texto strings.Builder
	for _, chave := range chaves {
		texto.WriteString(chave + "=" + config[chave] + "\n")
	}
	return os.WriteFile(arquivo, []byte(texto.String()), 0o644)
}

func aplicar(config map[string]string, linha string) {
	p := strings.Fields(linha)
	switch {
	case len(p) == 3 && p[0] == "definir":
		config[p[1]] = p[2]
	case len(p) == 2 && p[0] == "mostrar":
		valor, ok := config[p[1]]
		if !ok {
			fmt.Println(p[1], "nao definida")
			return
		}
		fmt.Println(valor)
	default:
		fmt.Println("Comando invalido")
	}
}

func main() {
	config, err := carregar("config.txt")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		aplicar(config, leitor.Text())
	}
	if err := salvar("config.txt", config); err != nil {
		fmt.Println("Erro:", err)
	}
}
