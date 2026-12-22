// Package config le a configuracao do mural.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config do mural.
type Config struct {
	Endereco     string
	Banco        string
	HTTPS        bool // o visitante usa HTTPS
	Proxy        bool // ha um intermediario de confianca na frente
	Nivel        slog.Level
	Espera       time.Duration // entre o sinal e o fechamento da porta
	Copias       string        // pasta; vazia, sem copias
	CopiasCada   time.Duration
	CopiasManter int
}

// leitor junta os erros de todas as variaveis.
type leitor struct {
	buscar func(string) (string, bool)
	erros  []error
}

func (l *leitor) texto(nome, padrao string) string {
	if valor, _ := l.buscar(nome); valor != "" {
		return valor
	}
	return padrao
}

func (l *leitor) anotar(nome string, err error) {
	if err != nil {
		l.erros = append(l.erros, fmt.Errorf("%s: %w", nome, err))
	}
}

func (l *leitor) booleano(nome string) bool {
	v, err := strconv.ParseBool(l.texto(nome, "false"))
	l.anotar(nome, err)
	return v
}

func (l *leitor) duracao(nome, padrao string, minimo time.Duration) time.Duration {
	d, err := time.ParseDuration(l.texto(nome, padrao))
	if err == nil && d < minimo {
		err = fmt.Errorf("precisa ser pelo menos %v", minimo)
	}
	l.anotar(nome, err)
	return d
}

// Carregar usa buscar como o os.LookupEnv.
func Carregar(buscar func(string) (string, bool)) (Config, error) {
	l := &leitor{buscar: buscar}
	c := Config{
		Endereco:   l.texto("MURAL_ENDERECO", "localhost:8080"),
		Banco:      l.texto("MURAL_BANCO", ""),
		HTTPS:      l.booleano("MURAL_HTTPS"),
		Proxy:      l.booleano("MURAL_PROXY"),
		Espera:     l.duracao("MURAL_ESPERA", "0s", 0),
		Copias:     l.texto("MURAL_COPIAS", ""),
		CopiasCada: l.duracao("MURAL_COPIAS_CADA", "24h", time.Second),
	}
	if c.Banco == "" {
		l.anotar("MURAL_BANCO", errors.New("obrigatoria"))
	}
	l.anotar("MURAL_NIVEL", c.Nivel.UnmarshalText([]byte(l.texto("MURAL_NIVEL", "info"))))
	var err error
	c.CopiasManter, err = strconv.Atoi(l.texto("MURAL_COPIAS_MANTER", "7"))
	if err == nil && c.CopiasManter < 1 {
		err = errors.New("precisa ser pelo menos 1")
	}
	l.anotar("MURAL_COPIAS_MANTER", err)
	return c, errors.Join(l.erros...)
}
