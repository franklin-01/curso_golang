// Package ambiente le a configuracao da loja.
package ambiente

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config da loja.
type Config struct {
	Banco    string
	Endereco string
	Prazo    time.Duration
	Nivel    slog.Level
	HTTPS    bool
}

// Carregar le as variaveis com buscar, que funciona como os.LookupEnv.
func Carregar(buscar func(string) (string, bool)) (Config, error) {
	ler := func(nome, padrao string) string {
		if valor, _ := buscar(nome); valor != "" {
			return valor
		}
		return padrao
	}
	var erros []error
	anotar := func(nome string, err error) {
		if err != nil {
			erros = append(erros, fmt.Errorf("%s: %w", nome, err))
		}
	}
	c := Config{Banco: ler("LOJA_BANCO", ""), Endereco: ler("LOJA_ENDERECO", "localhost:8080")}
	if c.Banco == "" {
		anotar("LOJA_BANCO", errors.New("obrigatoria"))
	}
	var err error
	c.Prazo, err = time.ParseDuration(ler("LOJA_PRAZO", "10s"))
	if err == nil && c.Prazo <= 0 {
		err = errors.New("precisa ser maior que zero")
	}
	anotar("LOJA_PRAZO", err)
	anotar("LOJA_NIVEL", c.Nivel.UnmarshalText([]byte(ler("LOJA_NIVEL", "info"))))
	c.HTTPS, err = strconv.ParseBool(ler("LOJA_HTTPS", "false"))
	anotar("LOJA_HTTPS", err)
	return c, errors.Join(erros...)
}
