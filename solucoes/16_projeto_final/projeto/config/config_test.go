package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"exemplo.com/financas/config"
)

func de(m map[string]string) func(string) (string, bool) {
	return func(n string) (string, bool) { v, ok := m[n]; return v, ok }
}

func TestPadroes(t *testing.T) {
	c, err := config.Carregar(de(map[string]string{"FINANCAS_BANCO": "f.db", "FINANCAS_HTTPS": ""}))
	if certo := (config.Config{Endereco: "localhost:8080", Banco: "f.db", CopiasCada: 24 * time.Hour, CopiasManter: 7}); c != certo || err != nil {
		t.Errorf("Carregar = %+v, %v; esperado %+v", c, err, certo)
	}
}

func TestTudo(t *testing.T) {
	c, err := config.Carregar(de(map[string]string{
		"FINANCAS_BANCO": "f.db", "FINANCAS_ENDERECO": ":1", "FINANCAS_HTTPS": "true", "FINANCAS_PROXY": "1", "FINANCAS_NIVEL": "warn",
		"FINANCAS_ESPERA": "5s", "FINANCAS_COPIAS": "/c", "FINANCAS_COPIAS_CADA": "1h", "FINANCAS_COPIAS_MANTER": "3",
	}))
	if certo := (config.Config{":1", "f.db", true, true, slog.LevelWarn, 5 * time.Second, "/c", time.Hour, 3}); c != certo || err != nil {
		t.Errorf("Carregar = %+v, %v; esperado %+v", c, err, certo)
	}
}

func TestTodosOsErros(t *testing.T) {
	ruins := map[string]string{"FINANCAS_BANCO": "", "FINANCAS_HTTPS": "sim", "FINANCAS_PROXY": "x", "FINANCAS_NIVEL": "x", "FINANCAS_ESPERA": "-1s", "FINANCAS_COPIAS_CADA": "0s", "FINANCAS_COPIAS_MANTER": "0"}
	_, err := config.Carregar(de(ruins))
	if err == nil {
		t.Fatal("Carregar nao deu erro")
	}
	for nome := range ruins {
		if !strings.Contains(err.Error(), nome+": ") {
			t.Errorf("o erro nao fala de %s:\n%v", nome, err)
		}
	}
}
