package main

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// Segredo nao aparece em textos nem em registros.
type Segredo string

func (Segredo) String() string       { return "[oculto]" }
func (Segredo) LogValue() slog.Value { return slog.StringValue("[oculto]") }

type Config struct {
	Formato string
	Nivel   slog.Level
	Chave   Segredo
}

func carregar(buscar func(string) (string, bool)) (Config, error) {
	ler := func(nome, padrao string) string {
		valor, _ := buscar(nome)
		return cmp.Or(valor, padrao)
	}
	c := Config{Formato: ler("OLA_FORMATO", "texto"), Chave: Segredo(ler("OLA_CHAVE", ""))}
	var erros []error
	if err := c.Nivel.UnmarshalText([]byte(ler("OLA_NIVEL", "info"))); err != nil {
		erros = append(erros, fmt.Errorf("OLA_NIVEL: %w", err))
	}
	if c.Formato != "texto" && c.Formato != "json" {
		erros = append(erros, fmt.Errorf("OLA_FORMATO: use texto ou json, e nao %q", c.Formato))
	}
	return c, errors.Join(erros...)
}

func main() {
	c, err := carregar(os.LookupEnv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	opcoes := &slog.HandlerOptions{Level: c.Nivel}
	var h slog.Handler = slog.NewTextHandler(os.Stderr, opcoes)
	if c.Formato == "json" {
		h = slog.NewJSONHandler(os.Stderr, opcoes)
	}
	slog.SetDefault(slog.New(h))

	slog.Info("comecou", "config", fmt.Sprintf("%+v", c), "chave", c.Chave)
	inicio := time.Now()
	l := slog.With("pedido", "K7X")
	l.Debug("so aparece com OLA_NIVEL=debug")
	l.Info("terminou", "ms", time.Since(inicio).Milliseconds())
	l.Error("um exemplo de erro", "erro", errors.New("disco cheio"))
}
