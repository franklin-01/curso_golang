package ambiente

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func de(m map[string]string) func(string) (string, bool) {
	return func(nome string) (string, bool) { v, ok := m[nome]; return v, ok }
}

func TestCerto(t *testing.T) {
	for _, c := range []struct {
		m     map[string]string
		certo Config
	}{
		{map[string]string{"LOJA_BANCO": "a.db"}, Config{"a.db", "localhost:8080", 10 * time.Second, slog.LevelInfo, false}},
		{map[string]string{"LOJA_BANCO": "a.db", "LOJA_ENDERECO": "", "LOJA_PRAZO": "", "LOJA_NIVEL": "", "LOJA_HTTPS": ""}, Config{"a.db", "localhost:8080", 10 * time.Second, slog.LevelInfo, false}},
		{map[string]string{"LOJA_BANCO": "/x/b.db", "LOJA_ENDERECO": ":9", "LOJA_PRAZO": "1m30s", "LOJA_NIVEL": "debug", "LOJA_HTTPS": "true"}, Config{"/x/b.db", ":9", 90 * time.Second, slog.LevelDebug, true}},
	} {
		if r, err := Carregar(de(c.m)); r != c.certo || err != nil {
			t.Errorf("Carregar(%v) deu %+v e %v; o certo e %+v", c.m, r, err, c.certo)
		}
	}
}

func TestErros(t *testing.T) {
	for nome, valor := range map[string]string{"LOJA_BANCO": "", "LOJA_PRAZO": "10", "LOJA_NIVEL": "alto", "LOJA_HTTPS": "sim"} {
		m := map[string]string{"LOJA_BANCO": "a.db"}
		m[nome] = valor
		_, err := Carregar(de(m))
		if err == nil || !strings.Contains(err.Error(), nome) {
			t.Errorf("com %s=%q, o erro foi %v; ele precisa dizer o nome", nome, valor, err)
		} else if strings.Count(err.Error(), "LOJA_") != 1 {
			t.Errorf("com so %s errada, os erros foram:\n%v", nome, err)
		}
	}
	for _, prazo := range []string{"0s", "-5s"} {
		if _, err := Carregar(de(map[string]string{"LOJA_BANCO": "a", "LOJA_PRAZO": prazo})); err == nil {
			t.Errorf("LOJA_PRAZO=%s foi aceito", prazo)
		}
	}
	_, err := Carregar(de(map[string]string{"LOJA_PRAZO": "x", "LOJA_NIVEL": "x", "LOJA_HTTPS": "x"}))
	for _, nome := range []string{"LOJA_BANCO", "LOJA_PRAZO", "LOJA_NIVEL", "LOJA_HTTPS"} {
		if err == nil || !strings.Contains(err.Error(), nome) {
			t.Errorf("com quatro erros, faltou falar de %s:\n%v", nome, err)
		}
	}
}
