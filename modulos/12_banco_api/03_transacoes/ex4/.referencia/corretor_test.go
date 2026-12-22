package armazem_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"armazem"
)

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "a.db")
	s, err := armazem.AbrirSQLite(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	var a armazem.Armazem = s
	ver := func(marcador, certo string) {
		t.Helper()
		if l, err := a.Buscar(marcador); fmt.Sprint(l) != certo || err != nil {
			t.Errorf("Buscar(%q) devolveu %v e %v; o certo e %s", marcador, l, err, certo)
		}
	}
	ver("", "[]")
	if l, err := a.Incluir(armazem.Livro{ID: 9, Titulo: "Go", Marcadores: []string{"web", "a,b", "web"}}); fmt.Sprint(l) != "{1 Go [a,b web]}" || err != nil {
		t.Errorf("Incluir devolveu %v e %v", l, err)
	}
	a.Incluir(armazem.Livro{Titulo: "Vazio"})
	a.Incluir(armazem.Livro{Titulo: "D'agua", Marcadores: []string{"web"}})
	ver("", "[{1 Go [a,b web]} {2 Vazio []} {3 D'agua [web]}]")
	ver("a,b", "[{1 Go [a,b web]}]")
	ver("a", "[]")
	if err := a.Mudar(armazem.Livro{ID: 1, Titulo: "Go 2", Marcadores: []string{"z", "b"}}); err != nil {
		t.Errorf("Mudar devolveu %v", err)
	}
	ver("web", "[{3 D'agua [web]}]")
	ver("z", "[{1 Go 2 [b z]}]")
	if err := a.Apagar(3); err != nil {
		t.Errorf("Apagar devolveu %v", err)
	}
	if err := a.Apagar(3); !errors.Is(err, armazem.ErrNaoExiste) {
		t.Errorf("Apagar de novo devolveu %v", err)
	}
	if err := a.Mudar(armazem.Livro{ID: 3}); !errors.Is(err, armazem.ErrNaoExiste) {
		t.Errorf("Mudar um apagado devolveu %v", err)
	}
	if l, _ := a.Incluir(armazem.Livro{Titulo: "Novo"}); l.ID != 4 {
		t.Errorf("depois de apagar o 3, o novo ID foi %d; o certo e 4", l.ID)
	}
	ver("web", "[]")
	s.Fechar()
	if s, err = armazem.AbrirSQLite(arquivo); err != nil {
		t.Fatalf("abrir de novo devolveu %v", err)
	}
	defer s.Fechar()
	a = s
	ver("", "[{1 Go 2 [b z]} {2 Vazio []} {4 Novo []}]")
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := a.Incluir(armazem.Livro{Titulo: "x", Marcadores: []string{"j", "k"}}); err != nil {
				t.Errorf("com varias goroutines, Incluir devolveu %v", err)
			}
		})
	}
	wg.Wait()
	if l, _ := a.Buscar("k"); len(l) != 20 {
		t.Errorf("de 20 livros juntos, ficaram %d", len(l))
	}
}
