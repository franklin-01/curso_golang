// Package config junta a configuracao da loja de varias fontes.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	oculto      = "[oculto]"
	chaveMinima = 16
)

// Segredo e um texto que nao aparece em telas nem em registros.
type Segredo string

// Valor devolve o texto de verdade.
func (s Segredo) Valor() string { return string(s) }

func (s Segredo) String() string   { return oculto }
func (s Segredo) GoString() string { return oculto }

// LogValue e usado pelo slog.
func (s Segredo) LogValue() slog.Value { return slog.StringValue(oculto) }

// MarshalText e usado pelo encoding/json.
func (s Segredo) MarshalText() ([]byte, error) { return []byte(oculto), nil }

// Config da loja.
type Config struct {
	Porta int
	Banco string
	Prazo time.Duration
	Chave Segredo
}

// valor com o lugar de onde veio, para as mensagens de erro.
type valor struct{ texto, origem string }

// nomes das configuracoes, com os valores padrao.
var padroes = map[string]string{"porta": "8080", "banco": "loja.db", "prazo": "10s"}

func doArquivo(caminho string, valores map[string]valor) error {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return err
	}
	var erros []error
	vistos := make(map[string]bool)
	n := 0
	for linha := range strings.Lines(string(dados)) {
		n++
		linha = strings.TrimSpace(linha)
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		origem := fmt.Sprintf("%s: linha %d", caminho, n)
		nome, texto, ok := strings.Cut(linha, "=")
		nome = strings.TrimSpace(nome)
		_, existe := padroes[nome]
		switch {
		case !ok:
			erros = append(erros, fmt.Errorf("%s: use nome = valor", origem))
		case !existe:
			erros = append(erros, fmt.Errorf("%s: %q nao pode ser configurado aqui", origem, nome))
		case vistos[nome]:
			erros = append(erros, fmt.Errorf("%s: %s repetido", origem, nome))
		default:
			vistos[nome] = true
			valores[nome] = valor{strings.TrimSpace(texto), origem}
		}
	}
	return errors.Join(erros...)
}

func doAmbiente(buscar func(string) (string, bool), valores map[string]valor) {
	for chave := range padroes {
		nome := "LOJA_" + strings.ToUpper(chave)
		if v, _ := buscar(nome); v != "" {
			valores[chave] = valor{v, nome}
		}
	}
}

func dasOpcoes(fs *flag.FlagSet, valores map[string]valor) {
	fs.Visit(func(f *flag.Flag) {
		if _, existe := padroes[f.Name]; existe {
			valores[f.Name] = valor{f.Value.String(), "-" + f.Name}
		}
	})
}

func lerChave(buscar func(string) (string, bool)) (Segredo, error) {
	direta, _ := buscar("LOJA_CHAVE")
	caminho, _ := buscar("LOJA_CHAVE_ARQUIVO")
	if direta != "" && caminho != "" {
		return "", errors.New("use LOJA_CHAVE ou LOJA_CHAVE_ARQUIVO, e nao as duas")
	}
	chave, origem := direta, "LOJA_CHAVE"
	if caminho != "" {
		origem = "LOJA_CHAVE_ARQUIVO"
		dados, err := os.ReadFile(caminho)
		if err != nil {
			return "", fmt.Errorf("%s: %w", origem, err)
		}
		chave = strings.TrimSpace(string(dados))
	}
	if len(chave) < chaveMinima {
		return "", fmt.Errorf("%s: precisa ter pelo menos %d bytes", origem, chaveMinima)
	}
	return Segredo(chave), nil
}

// converter transforma os textos que venceram.
func converter(valores map[string]valor) (Config, error) {
	var c Config
	var erros []error
	porta, err := strconv.Atoi(valores["porta"].texto)
	if err != nil || porta < 1 || porta > 65535 {
		erros = append(erros, fmt.Errorf("%s: a porta precisa ser de 1 a 65535", valores["porta"].origem))
	}
	c.Porta = porta
	if c.Banco = valores["banco"].texto; c.Banco == "" {
		erros = append(erros, fmt.Errorf("%s: o banco nao pode ser vazio", valores["banco"].origem))
	}
	c.Prazo, err = time.ParseDuration(valores["prazo"].texto)
	if err != nil || c.Prazo <= 0 {
		erros = append(erros, fmt.Errorf("%s: o prazo precisa ser como 10s, e maior que zero", valores["prazo"].origem))
	}
	return c, errors.Join(erros...)
}

// Carregar junta opcoes, ambiente, arquivo e padroes, nesta ordem.
func Carregar(args []string, buscar func(string) (string, bool)) (Config, error) {
	fs := flag.NewFlagSet("loja", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	padrao, _ := buscar("LOJA_CONFIG")
	arquivo := fs.String("config", padrao, "arquivo de configuracao")
	for nome := range padroes {
		fs.String(nome, "", "")
	}
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("argumento desconhecido: %q", fs.Arg(0))
	}

	valores := make(map[string]valor)
	for nome, texto := range padroes {
		valores[nome] = valor{texto, "padrao"}
	}
	var errArquivo error
	if caminho := *arquivo; caminho != "" {
		errArquivo = doArquivo(caminho, valores)
	}
	doAmbiente(buscar, valores)
	dasOpcoes(fs, valores)

	c, errValores := converter(valores)
	var errChave error
	c.Chave, errChave = lerChave(buscar)
	return c, errors.Join(errArquivo, errValores, errChave)
}
