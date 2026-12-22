package publicar_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"publicar"
)

func TestCorretor(t *testing.T) {
	pasta := filepath.Join(t.TempDir(), "opt")
	exe := filepath.Join(t.TempDir(), "loja")
	historia := ""
	var errReiniciar, errPronto error
	falhas := 0
	link := func() string {
		s, err := os.Readlink(filepath.Join(pasta, "atual"))
		if err != nil {
			return "-"
		}
		b, err := os.ReadFile(filepath.Join(pasta, "atual", "loja"))
		if err != nil {
			return s + "(quebrado)"
		}
		return s + "=" + string(b)
	}
	p := publicar.Publicador{Pasta: pasta, Tentativas: 3, Espera: time.Millisecond,
		Reiniciar: func(ctx context.Context) error {
			historia += "R " + link() + "\n"
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errReiniciar
		},
		Pronto: func(context.Context) error {
			historia += "P\n"
			if falhas > 0 {
				falhas--
				return errors.New("ainda nao")
			}
			return errPronto
		},
	}
	ver := func(quando, certoAtual, certoHistoria, versoes string) {
		t.Helper()
		if a, err := p.Atual(); a != certoAtual || err != nil {
			t.Errorf("%s: Atual devolveu %q e %v; o certo e %q", quando, a, err, certoAtual)
		}
		if historia != certoHistoria {
			t.Errorf("%s: a ordem foi\n%s\no certo e\n%s", quando, historia, certoHistoria)
		}
		historia = ""
		lista, _ := os.ReadDir(filepath.Join(pasta, "versoes"))
		s := ""
		for _, e := range lista {
			s += e.Name() + " "
		}
		if s != versoes {
			t.Errorf("%s: em versoes ha %q; o certo e %q", quando, s, versoes)
		}
	}
	gravar := func(s string) {
		if err := os.WriteFile(exe, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	ver("no comeco", "", "", "")
	if err := p.Voltar(ctx); err == nil {
		t.Errorf("Voltar sem nenhuma versao nao deu erro")
	}
	historia = ""
	gravar("um")
	errPronto = errors.New("banco fora")
	if err := p.Publicar(ctx, "0.9", exe); !errors.Is(err, errPronto) {
		t.Errorf("a primeira, com falha, deu %v", err)
	}
	if historia = strings.Replace(historia, "R -\n", "", 1); link() != "-" {
		t.Errorf("a primeira falhou, mas o link ficou em %s", link())
	}
	ver("a primeira falhou", "", "R versoes/0.9=um\nP\nP\nP\n", "")
	errPronto, falhas = nil, 2
	if err := p.Publicar(ctx, "1.0", exe); err != nil {
		t.Errorf("Publicar(1.0) deu %v", err)
	}
	ver("1.0 no ar", "1.0", "R versoes/1.0=um\nP\nP\nP\n", "1.0 ")
	if info, err := os.Stat(filepath.Join(pasta, "atual", "loja")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("o executavel nao tem a permissao 755: %v", err)
	}
	if err := p.Voltar(ctx); err == nil {
		t.Errorf("Voltar com uma versao so nao deu erro")
	}
	historia = ""
	gravar("dois")
	if err := p.Publicar(ctx, "1.1-beta", exe); err != nil {
		t.Errorf("Publicar(1.1-beta) deu %v", err)
	}
	ver("1.1-beta no ar", "1.1-beta", "R versoes/1.1-beta=dois\nP\n", "1.0 1.1-beta ")
	gravar("tres")
	errReiniciar = errors.New("systemctl falhou")
	if err := p.Publicar(ctx, "1.2", exe); !errors.Is(err, errReiniciar) {
		t.Errorf("com Reiniciar falhando, Publicar deu %v", err)
	}
	ver("1.2 nao reinicia", "1.1-beta", "R versoes/1.2=tres\nR versoes/1.1-beta=dois\n", "1.0 1.1-beta ")
	errReiniciar = nil
	comCancel, cancel := context.WithCancel(ctx)
	pronto := p.Pronto
	p.Pronto = func(context.Context) error { historia += "C\n"; cancel(); return errors.New("nao") }
	p.Espera = 5 * time.Second
	inicio := time.Now()
	if err := p.Publicar(comCancel, "1.3", exe); !errors.Is(err, context.Canceled) || time.Since(inicio) > 2*time.Second {
		t.Errorf("com o contexto cancelado, Publicar deu %v, em %v", err, time.Since(inicio))
	}
	ver("cancelado", "1.1-beta", "R versoes/1.3=tres\nC\nR versoes/1.1-beta=dois\n", "1.0 1.1-beta ")
	p.Pronto, p.Espera = pronto, time.Millisecond
	for _, v := range []string{"", ".", "..", "../x", "a/b", ".x", "a b", "ã", "1.0"} {
		if err := p.Publicar(ctx, v, exe); err == nil {
			t.Errorf("Publicar aceitou a versao %q", v)
		}
	}
	if err := p.Publicar(ctx, "9", exe+"nao-existe"); err == nil {
		t.Errorf("Publicar aceitou um executavel que nao existe")
	}
	ver("depois dos erros", "1.1-beta", "", "1.0 1.1-beta ")
	if err := p.Voltar(ctx); err != nil {
		t.Errorf("Voltar deu %v", err)
	}
	ver("Voltar", "1.0", "R versoes/1.0=um\nP\n", "1.0 1.1-beta ")
	if err := p.Voltar(ctx); err != nil {
		t.Errorf("Voltar de novo deu %v", err)
	}
	ver("Voltar de novo", "1.1-beta", "R versoes/1.1-beta=dois\nP\n", "1.0 1.1-beta ")
}
