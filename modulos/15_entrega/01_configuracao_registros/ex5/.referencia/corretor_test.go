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

const segredo = "0123456789abcdef"

func ambiente(pares ...string) func(string) (string, bool) {
	m := map[string]string{"LOJA_CHAVE": segredo}
	for _, p := range pares {
		nome, valor, _ := strings.Cut(p, "=")
		m[nome] = valor
	}
	return func(n string) (string, bool) { v, ok := m[n]; return v, ok }
}

func arquivo(t *testing.T, texto string) string {
	a := filepath.Join(t.TempDir(), "loja.conf")
	if err := os.WriteFile(a, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestCorretor(t *testing.T) {
	conf := arquivo(t, "# loja\n\nporta = 1\n banco = do arquivo.db \nprazo=1s\n")
	outro := arquivo(t, "porta = 2\n")
	chave := arquivo(t, "\n  chave do arquivo 123 \n")
	for _, c := range []struct {
		args  string
		amb   []string
		certo config.Config
	}{
		{"", nil, config.Config{Porta: 8080, Banco: "loja.db", Prazo: 10 * time.Second, Chave: segredo}},
		{"", []string{"LOJA_CONFIG=" + conf}, config.Config{Porta: 1, Banco: "do arquivo.db", Prazo: time.Second, Chave: segredo}},
		{"-config " + outro, []string{"LOJA_CONFIG=" + conf, "LOJA_PRAZO="}, config.Config{Porta: 2, Banco: "loja.db", Prazo: 10 * time.Second, Chave: segredo}},
		{"-porta 4", []string{"LOJA_CONFIG=" + conf, "LOJA_PORTA=ruim", "LOJA_BANCO=amb.db"}, config.Config{Porta: 4, Banco: "amb.db", Prazo: time.Second, Chave: segredo}},
		{"-banco x -prazo 1m", []string{"LOJA_CHAVE=", "LOJA_CHAVE_ARQUIVO=" + chave}, config.Config{Porta: 8080, Banco: "x", Prazo: time.Minute, Chave: "chave do arquivo 123"}},
	} {
		if r, err := config.Carregar(strings.Fields(c.args), ambiente(c.amb...)); r != c.certo || err != nil {
			t.Errorf("com %q e %q, veio %d %q %v %q, e o erro %v; o certo e %d %q %v %q", c.args, c.amb, r.Porta, r.Banco, r.Prazo, r.Chave.Valor(), err, c.certo.Porta, c.certo.Banco, c.certo.Prazo, c.certo.Chave.Valor())
		}
	}
	ruim := arquivo(t, "porta = x\nnada\ncor = azul\nprazo = 1s\nprazo = 2s\n")
	comChave := arquivo(t, "chave = "+segredo+"\n")
	curta := arquivo(t, "curtinha\n")
	for _, c := range []struct {
		args   string
		amb    []string
		partes []string
	}{
		{"-porta 0", nil, []string{"-porta"}}, {"-porta 65536", nil, []string{"-porta"}}, {"", []string{"LOJA_PORTA=x"}, []string{"LOJA_PORTA"}},
		{"-banco=", nil, []string{"-banco"}}, {"-prazo 0s", nil, []string{"-prazo"}}, {"", []string{"LOJA_PRAZO=5"}, []string{"LOJA_PRAZO"}},
		{"-cor azul", nil, []string{"cor"}}, {"sobra", nil, []string{"sobra"}}, {"-config /nao/existe", nil, []string{"/nao/existe"}},
		{"", []string{"LOJA_CONFIG=" + ruim}, []string{ruim, "linha 1", "linha 2", "linha 3", "linha 5"}},
		{"", []string{"LOJA_CONFIG=" + comChave}, []string{"linha 1"}},
		{"", []string{"LOJA_CHAVE="}, []string{"LOJA_CHAVE"}}, {"", []string{"LOJA_CHAVE=curtinha"}, []string{"LOJA_CHAVE"}},
		{"", []string{"LOJA_CHAVE=", "LOJA_CHAVE_ARQUIVO=" + curta}, []string{"LOJA_CHAVE_ARQUIVO"}},
		{"", []string{"LOJA_CHAVE=", "LOJA_CHAVE_ARQUIVO=/nao/existe"}, []string{"LOJA_CHAVE_ARQUIVO"}},
		{"", []string{"LOJA_CHAVE_ARQUIVO=" + chave}, []string{"LOJA_CHAVE_ARQUIVO"}},
		{"-porta 0 -prazo x", []string{"LOJA_CHAVE=curtinha", "LOJA_CONFIG=" + ruim}, []string{"-porta", "-prazo", "LOJA_CHAVE", "linha 3"}},
	} {
		_, err := config.Carregar(strings.Fields(c.args), ambiente(c.amb...))
		if err == nil {
			t.Errorf("com %q e %q, nao houve erro", c.args, c.amb)
			continue
		}
		for _, p := range c.partes {
			if !strings.Contains(err.Error(), p) {
				t.Errorf("com %q e %q, o erro nao fala de %q:\n%v", c.args, c.amb, p, err)
			}
		}
		if strings.Contains(err.Error(), "curtinha") || strings.Contains(err.Error(), segredo) {
			t.Errorf("o erro mostra a chave:\n%v", err)
		}
	}
	c := config.Config{Chave: segredo}
	var b strings.Builder
	slog.New(slog.NewJSONHandler(&b, nil)).Info("x", "chave", c.Chave, "config", c)
	slog.New(slog.NewTextHandler(&b, nil)).Info("x", "chave", c.Chave, "config", c)
	j, _ := json.Marshal(c)
	b.WriteString(string(j) + fmt.Sprintf("%v %+v %#v %s %q %v", c, c, c, c.Chave, c.Chave, &c))
	if strings.Contains(b.String(), segredo) || !strings.Contains(string(j), "[oculto]") || c.Chave.Valor() != segredo {
		t.Errorf("a chave aparece, ou o [oculto] falta, em\n%s", b.String())
	}
}
