package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/config"
)

func rodar(t *testing.T, arquivo string, args ...string) (string, error) {
	t.Helper()
	var b strings.Builder
	err := executar(args, func(n string) (string, bool) {
		if n == "MURAL_BANCO" {
			return arquivo, true
		}
		return "", false
	}, &b)
	return b.String(), err
}

func TestVersao(t *testing.T) {
	if s, err := rodar(t, "", "versao"); err != nil || !strings.HasPrefix(s, "mural desenvolvimento go") {
		t.Errorf("versao = %q, %v", s, err)
	}
}

func TestComandosErrados(t *testing.T) {
	for _, args := range [][]string{{"x"}, {"admin"}, {"copiar"}, {"versao", "x"}, {"copiar", "a", "b"}} {
		if _, err := rodar(t, "x.db", args...); err == nil || !strings.HasPrefix(err.Error(), "use:") {
			t.Errorf("%q deu o erro %v", args, err)
		}
	}
	if _, err := rodar(t, "", "admin", "ana"); err == nil || !strings.Contains(err.Error(), "MURAL_BANCO") {
		t.Errorf("sem MURAL_BANCO, o erro foi %v", err)
	}
}

func TestAdminECopiar(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "m.db")
	if _, err := rodar(t, arquivo, "admin", "ana"); err == nil {
		t.Error("admin de uma conta que nao existe nao deu erro")
	}
	b, err := banco.Abrir(arquivo, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	if _, err := b.CriarConta(t.Context(), "ana", "h"); err != nil {
		t.Fatal(err)
	}
	if s, err := rodar(t, arquivo, "admin", "ana"); err != nil || s != "ana agora administra o mural\n" {
		t.Errorf("admin = %q, %v", s, err)
	}
	s, err := rodar(t, arquivo, "copiar", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSpace(s)); err != nil {
		t.Errorf("a copia nao existe: %v", err)
	}
}

func TestEncerraDepoisDaEspera(t *testing.T) {
	b, err := banco.Abrir(filepath.Join(t.TempDir(), "m.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fim := make(chan error, 1)
	go func() { fim <- atender(ctx, l, b, config.Config{Espera: 300 * time.Millisecond}) }()
	status := func(caminho string, certo int) {
		t.Helper()
		resp, err := http.Get("http://" + l.Addr().String() + caminho)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != certo {
			t.Errorf("%s respondeu %d; esperado %d", caminho, resp.StatusCode, certo)
		}
	}
	status("/pronto", 200)
	cancel()
	time.Sleep(50 * time.Millisecond)
	status("/pronto", 503)
	status("/", 200)
	if err := <-fim; err != nil {
		t.Errorf("atender = %v", err)
	}
}
