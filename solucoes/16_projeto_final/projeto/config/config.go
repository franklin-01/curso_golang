// Package config le a configuracao do programa.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config do programa.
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
		Endereco:   l.texto("FINANCAS_ENDERECO", "localhost:8080"),
		Banco:      l.texto("FINANCAS_BANCO", ""),
		HTTPS:      l.booleano("FINANCAS_HTTPS"),
		Proxy:      l.booleano("FINANCAS_PROXY"),
		Espera:     l.duracao("FINANCAS_ESPERA", "0s", 0),
		Copias:     l.texto("FINANCAS_COPIAS", ""),
		CopiasCada: l.duracao("FINANCAS_COPIAS_CADA", "24h", time.Second),
	}
	if c.Banco == "" {
		l.anotar("FINANCAS_BANCO", errors.New("obrigatoria"))
	}
	l.anotar("FINANCAS_NIVEL", c.Nivel.UnmarshalText([]byte(l.texto("FINANCAS_NIVEL", "info"))))
	var err error
	c.CopiasManter, err = strconv.Atoi(l.texto("FINANCAS_COPIAS_MANTER", "7"))
	if err == nil && c.CopiasManter < 1 {
		err = errors.New("precisa ser pelo menos 1")
	}
	l.anotar("FINANCAS_COPIAS_MANTER", err)
	return c, errors.Join(l.erros...)
}
