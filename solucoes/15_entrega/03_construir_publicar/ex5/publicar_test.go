package publicar_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"publicar"
)

var errNao = errors.New("nao esta pronto")

type teste struct {
	publicar.Publicador
	executavel          string
	reinicios, prontos  int
	falhas              int // quantas vezes Pronto ainda vai falhar
	errAoReiniciar      error
	contextoNoReiniciar error
}

func novo(t *testing.T) *teste {
	t.Helper()
	x := &teste{executavel: filepath.Join(t.TempDir(), "loja")}
	if err := os.WriteFile(x.executavel, []byte("programa"), 0o600); err != nil {
		t.Fatal(err)
	}
	x.Publicador = publicar.Publicador{
		Pasta: t.TempDir(), Tentativas: 3, Espera: time.Millisecond,
		Reiniciar: func(ctx context.Context) error {
			x.reinicios++
			x.contextoNoReiniciar = ctx.Err()
			return x.errAoReiniciar
		},
		Pronto: func(context.Context) error {
			x.prontos++
			if x.falhas > 0 {
				x.falhas--
				return errNao
			}
			return nil
		},
	}
	return x
}

func (x *teste) publicar(t *testing.T, versao string) {
	t.Helper()
	if err := x.Publicar(t.Context(), versao, x.executavel); err != nil {
		t.Fatalf("Publicar(%s) = %v", versao, err)
	}
}

func (x *teste) atual(t *testing.T, certo string) {
	t.Helper()
	if v, err := x.Atual(); v != certo || err != nil {
		t.Errorf("Atual = %q, %v; esperado %q", v, err, certo)
	}
}

func (x *teste) semPasta(t *testing.T, versao string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(x.Pasta, "versoes", versao)); err == nil {
		t.Errorf("a pasta da versao %s ficou", versao)
	}
}

func TestPublicar(t *testing.T) {
	x := novo(t)
	x.atual(t, "")
	x.publicar(t, "1.0")
	x.atual(t, "1.0")
	info, err := os.Stat(filepath.Join(x.Pasta, "atual", "loja"))
	if err != nil || info.Mode().Perm() != 0o755 || info.Size() != 8 {
		t.Errorf("o executavel instalado: %v, %v", info, err)
	}
	if x.reinicios != 1 || x.prontos != 1 {
		t.Errorf("foram %d reinicios e %d conferencias", x.reinicios, x.prontos)
	}
}

func TestInsiste(t *testing.T) {
	x := novo(t)
	x.falhas = 2
	x.publicar(t, "1.0")
	if x.prontos != 3 {
		t.Errorf("foram %d conferencias; esperado 3", x.prontos)
	}
}

func TestVoltaSozinho(t *testing.T) {
	x := novo(t)
	x.publicar(t, "1.0")
	x.falhas = 3
	if err := x.Publicar(t.Context(), "2.0", x.executavel); !errors.Is(err, errNao) {
		t.Errorf("Publicar = %v", err)
	}
	x.atual(t, "1.0")
	x.semPasta(t, "2.0")
	if x.reinicios != 3 {
		t.Errorf("foram %d reinicios; esperado 3", x.reinicios)
	}
}

func TestPrimeiraComFalha(t *testing.T) {
	x := novo(t)
	x.errAoReiniciar = errNao
	if err := x.Publicar(t.Context(), "1.0", x.executavel); !errors.Is(err, errNao) {
		t.Errorf("Publicar = %v", err)
	}
	x.atual(t, "")
	x.semPasta(t, "1.0")
}

func TestCancelado(t *testing.T) {
	x := novo(t)
	x.publicar(t, "1.0")
	x.falhas, x.Espera = 9, time.Hour
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if err := x.Publicar(ctx, "2.0", x.executavel); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Publicar = %v", err)
	}
	x.atual(t, "1.0")
	if x.contextoNoReiniciar != nil {
		t.Error("o ultimo reinicio recebeu um contexto cancelado")
	}
}

func TestVersoesRecusadas(t *testing.T) {
	x := novo(t)
	x.publicar(t, "1.0")
	for _, v := range []string{"", ".", "..", "../x", "a/b", "a b", "1.0"} {
		if err := x.Publicar(t.Context(), v, x.executavel); err == nil {
			t.Errorf("a versao %q foi aceita", v)
		}
	}
	if err := x.Publicar(t.Context(), "2.0", "/nao/existe"); err == nil {
		t.Error("um executavel que nao existe foi aceito")
	}
	x.atual(t, "1.0")
}

func TestVoltar(t *testing.T) {
	x := novo(t)
	x.publicar(t, "1.0")
	x.publicar(t, "2.0")
	for _, certo := range []string{"1.0", "2.0", "1.0"} {
		if err := x.Voltar(t.Context()); err != nil {
			t.Fatal(err)
		}
		x.atual(t, certo)
	}
}

func TestVoltarSemAnterior(t *testing.T) {
	x := novo(t)
	if err := x.Voltar(t.Context()); err == nil {
		t.Error("sem versoes, Voltar nao deu erro")
	}
	x.publicar(t, "1.0")
	if err := x.Voltar(t.Context()); err == nil {
		t.Error("com uma versao, Voltar nao deu erro")
	}
}
