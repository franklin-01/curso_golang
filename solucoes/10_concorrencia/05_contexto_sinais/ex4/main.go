package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const arquivo = "progresso.json"

type progresso struct {
	Atual int `json:"atual"`
}

func carregar() (progresso, error) {
	var p progresso
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(dados, &p); err != nil {
		return p, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return p, nil
}

func gravar(p progresso) error {
	dados, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o600)
}

func apagar() error {
	err := os.Remove(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// contar devolve o ultimo numero mostrado.
func contar(ctx context.Context, atual, ate int, intervalo time.Duration) int {
	for atual < ate {
		select {
		case <-time.After(intervalo):
			atual++
			fmt.Println(atual)
		case <-ctx.Done():
			return atual
		}
	}
	return atual
}

func executar(ate int, intervalo time.Duration) error {
	p, err := carregar()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	p.Atual = contar(ctx, p.Atual, ate, intervalo)
	if p.Atual < ate {
		if err := gravar(p); err != nil {
			return err
		}
		fmt.Println("Pausado em", p.Atual)
		return nil
	}
	fmt.Println("Terminado")
	return apagar()
}

func main() {
	ate := flag.Int("ate", 0, "ate que numero contar")
	intervalo := flag.Duration("intervalo", time.Second, "tempo entre os numeros")
	flag.Parse()
	if *ate < 1 {
		fmt.Fprintln(os.Stderr, "Erro: -ate deve ser maior que zero")
		os.Exit(2)
	}
	if err := executar(*ate, *intervalo); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
