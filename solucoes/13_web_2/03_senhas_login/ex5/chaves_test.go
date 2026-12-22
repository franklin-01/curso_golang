package chaves_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"chaves"
)

type bancada struct {
	*chaves.Chaves
	t    *testing.T
	hora time.Time
}

func nova(t *testing.T) *bancada {
	t.Helper()
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	var err error
	b.Chaves, err = chaves.Abrir(filepath.Join(t.TempDir(), "c.db"), func() time.Time { return b.hora })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Fechar() })
	return b
}

func (b *bancada) criar(dono string, permissoes ...string) string {
	b.t.Helper()
	chave, err := b.Criar(b.t.Context(), dono, "robo", permissoes, time.Hour)
	if err != nil {
		b.t.Fatal(err)
	}
	return chave
}

func (b *bancada) deve(chave, permissao string, certo error) {
	b.t.Helper()
	if _, err := b.Conferir(b.t.Context(), chave, permissao); !errors.Is(err, certo) {
		b.t.Errorf("Conferir(%q) = %v; esperado %v", permissao, err, certo)
	}
}

func TestConferir(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "ler", "apagar")
	if dono, err := b.Conferir(t.Context(), c, "apagar"); dono != "ana" || err != nil {
		t.Errorf("Conferir = %q, %v; esperado ana", dono, err)
	}
	b.deve("curso_outra", "ler", chaves.ErrChave)
}

func TestPermissao(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "reler")
	b.deve(c, "escrever", chaves.ErrPermissao)
	b.deve(c, "ler", chaves.ErrPermissao)
}

func TestVence(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "ler")
	b.hora = b.hora.Add(time.Hour)
	b.deve(c, "ler", chaves.ErrChave)
}

func TestRevogar(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "ler")
	if err := b.Revogar(t.Context(), "ana", 1); err != nil {
		t.Fatal(err)
	}
	b.deve(c, "ler", chaves.ErrChave)
}

func TestRevogarDeOutro(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "ler")
	if err := b.Revogar(t.Context(), "bia", 1); !errors.Is(err, chaves.ErrNaoExiste) {
		t.Errorf("Revogar = %v; esperado ErrNaoExiste", err)
	}
	b.deve(c, "ler", nil)
}

func TestListar(t *testing.T) {
	b := nova(t)
	c := b.criar("ana", "ler", "apagar")
	b.criar("bia", "ler")
	b.deve(c, "ler", nil)
	lista, err := b.Listar(t.Context(), "ana")
	certo := []chaves.Info{{ID: 1, Nome: "robo", Inicio: c[:10], Permissoes: []string{"apagar", "ler"}, Vence: b.hora.Add(time.Hour), Usada: b.hora}}
	if err != nil || !reflect.DeepEqual(lista, certo) {
		t.Errorf("Listar = %+v, %v; esperado %+v", lista, err, certo)
	}
}

func TestDadosErrados(t *testing.T) {
	b := nova(t)
	for _, permissoes := range [][]string{{""}, {"a b"}, {" a"}} {
		if _, err := b.Criar(t.Context(), "ana", "robo", permissoes, time.Hour); err == nil {
			t.Errorf("Criar aceitou as permissoes %q", permissoes)
		}
	}
	if _, err := b.Criar(t.Context(), "ana", "robo", nil, 0); err == nil {
		t.Error("Criar aceitou uma validade zero")
	}
}

func TestExigir(t *testing.T) {
	b := nova(t)
	h := b.Exigir("ler", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chaves.Dono(r.Context()))
	}))
	for _, c := range []struct {
		cabecalho string
		status    int
	}{{"Bearer " + b.criar("ana", "ler"), 200}, {"Bearer " + b.criar("ana", "x"), 403}, {"Bearer x", 401}, {"", 401}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", c.cabecalho)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status || (w.Code == 200 && w.Body.String() != "ana") {
			t.Errorf("com %q: %d, %q; esperado %d", c.cabecalho, w.Code, w.Body, c.status)
		}
	}
}
