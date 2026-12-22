package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"exemplo.com/mural/config"
)

func de(m map[string]string) func(string) (string, bool) {
	return func(n string) (string, bool) { v, ok := m[n]; return v, ok }
}

func TestPadroes(t *testing.T) {
	c, err := config.Carregar(de(map[string]string{"MURAL_BANCO": "m.db", "MURAL_HTTPS": ""}))
	if certo := (config.Config{Endereco: "localhost:8080", Banco: "m.db", CopiasCada: 24 * time.Hour, CopiasManter: 7}); c != certo || err != nil {
		t.Errorf("Carregar = %+v, %v; esperado %+v", c, err, certo)
	}
}

func TestTudo(t *testing.T) {
	c, err := config.Carregar(de(map[string]string{
		"MURAL_BANCO": "m.db", "MURAL_ENDERECO": ":1", "MURAL_HTTPS": "true", "MURAL_PROXY": "1", "MURAL_NIVEL": "warn",
		"MURAL_ESPERA": "5s", "MURAL_COPIAS": "/c", "MURAL_COPIAS_CADA": "1h", "MURAL_COPIAS_MANTER": "3",
	}))
	if certo := (config.Config{":1", "m.db", true, true, slog.LevelWarn, 5 * time.Second, "/c", time.Hour, 3}); c != certo || err != nil {
		t.Errorf("Carregar = %+v, %v; esperado %+v", c, err, certo)
	}
}

func TestTodosOsErros(t *testing.T) {
	ruins := map[string]string{"MURAL_BANCO": "", "MURAL_HTTPS": "sim", "MURAL_PROXY": "x", "MURAL_NIVEL": "x", "MURAL_ESPERA": "-1s", "MURAL_COPIAS_CADA": "0s", "MURAL_COPIAS_MANTER": "0"}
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
