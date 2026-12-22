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

	"exemplo.com/financas/banco"
	"exemplo.com/financas/config"
)

// terminal executa comandos sobre um mesmo banco.
type terminal struct {
	t       *testing.T
	arquivo string
}

func (x terminal) rodar(entrada string, args ...string) (string, error) {
	x.t.Helper()
	var b strings.Builder
	buscar := func(nome string) (string, bool) {
		if nome != "FINANCAS_BANCO" {
			return "", false
		}
		return x.arquivo, true
	}
	err := executar(args, buscar, strings.NewReader(entrada), &b)
	return b.String(), err
}

func (x terminal) mostra(certo, entrada string, args ...string) {
	x.t.Helper()
	if s, err := x.rodar(entrada, args...); s != certo || err != nil {
		x.t.Errorf("%q mostrou\n%s%v\nesperado\n%s", args, s, err, certo)
	}
}

func (x terminal) falha(trecho, entrada string, args ...string) {
	x.t.Helper()
	if _, err := x.rodar(entrada, args...); err == nil || !strings.Contains(err.Error(), trecho) {
		x.t.Errorf("%q deu o erro %v; esperado %q", args, err, trecho)
	}
}

func comConta(t *testing.T) terminal {
	t.Helper()
	x := terminal{t, filepath.Join(t.TempDir(), "f.db")}
	x.mostra("conta criada: ana\n", "cavalo na chuva\n", "conta", "Ana")
	return x
}

func (x terminal) arquivoCSV(linhas string) string {
	x.t.Helper()
	a := filepath.Join(x.t.TempDir(), "x.csv")
	if err := os.WriteFile(a, []byte("data;descricao;categoria;valor\n"+linhas), 0o600); err != nil {
		x.t.Fatal(err)
	}
	return a
}

func TestContas(t *testing.T) {
	x := comConta(t)
	x.falha("em uso", "outra senha boa", "conta", "ana")
	x.falha("senha", "curta", "conta", "bia")
	x.falha("senha", "", "conta", "bia")
	x.falha("nome", "outra senha boa", "conta", "b")
}

func TestImportarERelatorio(t *testing.T) {
	x := comConta(t)
	a := x.arquivoCSV("2026-03-05;aluguel;casa;-1.000,00\n2026-03-01;trabalho;salario;1500\n")
	x.mostra("novos: 2, repetidos: 0\n", "", "importar", "ana", a)
	x.mostra("novos: 0, repetidos: 2\n", "", "importar", "ana", a)
	x.mostra("", "", "limite", "ana", "Casa", "900")
	x.mostra("ana, 2026-03\nreceitas: R$ 1.500,00\ndespesas: R$ 1.000,00\nsaldo: R$ 500,00\ncasa: R$ 1.000,00 de R$ 900,00 (passou)\n", "", "relatorio", "ana", "2026-03")
	x.mostra("data;descricao;categoria;valor\n2026-03-01;trabalho;salario;1.500,00\n2026-03-05;aluguel;casa;-1.000,00\n", "", "exportar", "ana", "2026-03")
}

func TestArgumentosErrados(t *testing.T) {
	x := comConta(t)
	x.falha("linha 2", "", "importar", "ana", x.arquivoCSV("x;y;z;1\n"))
	x.falha("no such file", "", "importar", "ana", "/nao/existe")
	x.falha("nao existe", "", "relatorio", "bia", "2026-03")
	x.falha("mes", "", "relatorio", "ana", "marco")
	x.falha("valor", "", "limite", "ana", "casa", "x")
	x.falha("negativo", "", "limite", "ana", "casa", "-1")
	x.falha("use:", "", "dancar")
	x.falha("use:", "", "relatorio", "ana")
	x.arquivo = ""
	x.falha("FINANCAS_BANCO", "", "relatorio", "ana", "2026-03")
}

func TestVersaoECopia(t *testing.T) {
	x := comConta(t)
	if s, err := x.rodar("", "versao"); err != nil || !strings.HasPrefix(s, "financas desenvolvimento go") {
		t.Errorf("versao = %q, %v", s, err)
	}
	s, err := x.rodar("", "copiar", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	copia := terminal{t, strings.TrimSpace(s)}
	copia.mostra("ana, 2026-03\nreceitas: R$ 0,00\ndespesas: R$ 0,00\nsaldo: R$ 0,00\n", "", "relatorio", "ana", "2026-03")
}

func TestEncerraDepoisDaEspera(t *testing.T) {
	b, err := banco.Abrir(filepath.Join(t.TempDir(), "f.db"), time.Now)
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
	status("/entrar", 200)
	if err := <-fim; err != nil {
		t.Errorf("atender = %v", err)
	}
}
