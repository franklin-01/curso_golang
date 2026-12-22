package armazem_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"armazem"
)

func deve(t *testing.T, a armazem.Armazem, marcador, certo string) {
	t.Helper()
	lista, err := a.Buscar(marcador)
	if s := fmt.Sprint(lista); s != certo || err != nil {
		t.Errorf("Buscar(%q) = %s, %v; esperado %s", marcador, s, err, certo)
	}
}

func testarArmazem(t *testing.T, novo func(t *testing.T) armazem.Armazem) {
	t.Run("incluir", func(t *testing.T) {
		a := novo(t)
		l, err := a.Incluir(armazem.Livro{ID: 7, Titulo: "A", Marcadores: []string{"y", "x", "y"}})
		if s := fmt.Sprint(l); s != "{1 A [x y]}" || err != nil {
			t.Errorf("Incluir = %s, %v", s, err)
		}
		deve(t, a, "", "[{1 A [x y]}]")
	})
	t.Run("buscar", func(t *testing.T) {
		a := novo(t)
		a.Incluir(armazem.Livro{Titulo: "A", Marcadores: []string{"x"}})
		a.Incluir(armazem.Livro{Titulo: "B"})
		deve(t, a, "x", "[{1 A [x]}]")
		deve(t, a, "", "[{1 A [x]} {2 B []}]")
		deve(t, a, "nada", "[]")
	})
	t.Run("mudar", func(t *testing.T) {
		a := novo(t)
		a.Incluir(armazem.Livro{Titulo: "A", Marcadores: []string{"x"}})
		if err := a.Mudar(armazem.Livro{ID: 1, Titulo: "B", Marcadores: []string{"z"}}); err != nil {
			t.Error(err)
		}
		deve(t, a, "", "[{1 B [z]}]")
		if err := a.Mudar(armazem.Livro{ID: 2}); !errors.Is(err, armazem.ErrNaoExiste) {
			t.Errorf("Mudar(2) = %v", err)
		}
	})
	t.Run("apagar", func(t *testing.T) {
		a := novo(t)
		a.Incluir(armazem.Livro{Titulo: "A", Marcadores: []string{"x"}})
		if err := a.Apagar(1); err != nil {
			t.Error(err)
		}
		if err := a.Apagar(1); !errors.Is(err, armazem.ErrNaoExiste) {
			t.Errorf("Apagar de novo = %v", err)
		}
		if l, _ := a.Incluir(armazem.Livro{Titulo: "B"}); l.ID != 2 {
			t.Errorf("o ID %d foi usado de novo", l.ID)
		}
	})
}

func TestMemoria(t *testing.T) {
	testarArmazem(t, func(*testing.T) armazem.Armazem { return &armazem.Memoria{} })
}

func abrir(t *testing.T, arquivo string) *armazem.SQLite {
	t.Helper()
	s, err := armazem.AbrirSQLite(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Fechar() })
	return s
}

func TestSQLite(t *testing.T) {
	testarArmazem(t, func(t *testing.T) armazem.Armazem { return abrir(t, filepath.Join(t.TempDir(), "a.db")) })
}

func TestReabrir(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "a.db")
	s := abrir(t, arquivo)
	s.Incluir(armazem.Livro{Titulo: "A", Marcadores: []string{"x"}})
	s.Fechar()
	deve(t, abrir(t, arquivo), "x", "[{1 A [x]}]")
}
