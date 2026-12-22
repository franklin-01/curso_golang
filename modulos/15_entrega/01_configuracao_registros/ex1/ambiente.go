// Package ambiente le a configuracao da loja.
package ambiente

import (
	"log/slog"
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
	var c Config
	c.Banco, _ = buscar("LOJA_BANCO")
	// complete
	return c, nil
}
