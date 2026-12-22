package config_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"config"
)

const chave = "chave-de-teste-comprida"

// carregar usa um ambiente com a chave e os pares nome=valor.
func carregar(args string, pares ...string) (config.Config, error) {
	m := map[string]string{"LOJA_CHAVE": chave}
	for _, p := range pares {
		nome, valor, _ := strings.Cut(p, "=")
		m[nome] = valor
	}
	return config.Carregar(strings.Fields(args), func(n string) (string, bool) { v, ok := m[n]; return v, ok })
}

func gravar(t *testing.T, texto string) string {
	t.Helper()
	a := filepath.Join(t.TempDir(), "arquivo")
	if err := os.WriteFile(a, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return a
}

func deve(t *testing.T, porta int, banco string, prazo time.Duration, args string, pares ...string) {
	t.Helper()
	c, err := carregar(args, pares...)
	if err != nil || c != (config.Config{Porta: porta, Banco: banco, Prazo: prazo, Chave: chave}) {
		t.Errorf("Carregar(%q, %q) = %+v, %v", args, pares, c, err)
	}
}

func falha(t *testing.T, trecho, args string, pares ...string) {
	t.Helper()
	_, err := carregar(args, pares...)
	if err == nil || !strings.Contains(err.Error(), trecho) {
		t.Errorf("Carregar(%q, %q) deu o erro %v; esperado %q", args, pares, err, trecho)
	}
}

func TestPadroes(t *testing.T) { deve(t, 8080, "loja.db", 10*time.Second, "") }

func TestArquivo(t *testing.T) {
	a := gravar(t, "# x\nporta = 1\n\nbanco = a.db\nprazo = 1s\n")
	deve(t, 1, "a.db", time.Second, "", "LOJA_CONFIG="+a)
	deve(t, 1, "a.db", time.Second, "-config "+a)
}

func TestOrdem(t *testing.T) {
	a := gravar(t, "porta = 1\nbanco = a.db\nprazo = 1s\n")
	deve(t, 3, "b.db", time.Second, "-porta 3", "LOJA_CONFIG="+a, "LOJA_PORTA=2", "LOJA_BANCO=b.db")
}

func TestVariavelVazia(t *testing.T) { deve(t, 8080, "loja.db", 10*time.Second, "", "LOJA_PORTA=") }

func TestValoresErrados(t *testing.T) {
	falha(t, "-porta", "-porta 0")
	falha(t, "-porta", "-porta 65536")
	falha(t, "LOJA_PORTA", "", "LOJA_PORTA=x")
	falha(t, "-banco", "-banco=")
	falha(t, "LOJA_PRAZO", "", "LOJA_PRAZO=-1s")
}

func TestArquivoErrado(t *testing.T) {
	a := gravar(t, "porta 1\nchave = x\nporta = 1\nporta = 2\n")
	for _, linha := range []string{"linha 1", "linha 2", "linha 4"} {
		falha(t, linha, "-config "+a)
	}
	falha(t, "/nao/existe", "-config /nao/existe")
}

func TestOpcoesErradas(t *testing.T) {
	falha(t, "cor", "-cor azul")
	falha(t, "sobra", "sobra")
}

func TestChave(t *testing.T) {
	falha(t, "LOJA_CHAVE", "", "LOJA_CHAVE=")
	falha(t, "LOJA_CHAVE", "", "LOJA_CHAVE=curta")
	falha(t, "LOJA_CHAVE_ARQUIVO", "", "LOJA_CHAVE_ARQUIVO="+gravar(t, chave))
	falha(t, "LOJA_CHAVE_ARQUIVO", "", "LOJA_CHAVE=", "LOJA_CHAVE_ARQUIVO=/nao/existe")
}

func TestChaveEmArquivo(t *testing.T) {
	c, err := carregar("", "LOJA_CHAVE=", "LOJA_CHAVE_ARQUIVO="+gravar(t, " outra-chave-comprida\n"))
	if err != nil || c.Chave.Valor() != "outra-chave-comprida" {
		t.Errorf("a chave veio %q, com o erro %v", c.Chave.Valor(), err)
	}
}

func TestSegredoNaoAparece(t *testing.T) {
	c, err := carregar("")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	slog.New(slog.NewTextHandler(&b, nil)).Info("x", "chave", c.Chave)
	j, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{b.String(), string(j), fmt.Sprint(c), fmt.Sprintf("%+v %#v %s", c, c, c.Chave)} {
		if strings.Contains(s, chave) || !strings.Contains(s, "[oculto]") {
			t.Errorf("a chave aparece em %s", s)
		}
	}
}
