package sessoes_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sessoes"
)

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "s.db")
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	agora := func() time.Time { return hora }
	s, err := sessoes.Abrir(arquivo, agora)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	criar := func(usuario string) string {
		t.Helper()
		c, err := s.Criar(ctx, usuario)
		if err != nil || len(c) < 26 {
			t.Fatalf("Criar devolveu %q e %v", c, err)
		}
		return c
	}
	ver := func(nome, codigo, certo string) {
		t.Helper()
		u, err := s.Usuario(ctx, codigo)
		if u != certo || (certo == "") != errors.Is(err, sessoes.ErrSessao) {
			t.Errorf("%s: Usuario devolveu %q e %v; o certo e %q", nome, u, err, certo)
		}
	}
	a, a2, b := criar("ana"), criar("ana"), criar("bia")
	if a == a2 {
		t.Errorf("duas sessoes com o mesmo codigo")
	}
	ver("ana", a, "ana")
	ver("bia", b, "bia")
	ver("um codigo inventado", "x", "")
	ver("sem codigo", "", "")
	s.Fechar()
	arquivos, _ := filepath.Glob(arquivo + "*")
	for _, nome := range arquivos {
		if conteudo, _ := os.ReadFile(nome); bytes.Contains(conteudo, []byte(a)) {
			t.Errorf("o codigo da sessao esta gravado no arquivo; guarde so o hash")
		}
	}
	if s, err = sessoes.Abrir(arquivo, agora); err != nil {
		t.Fatal(err)
	}
	defer s.Fechar()
	ver("ana, depois de reabrir", a, "ana")

	hora = hora.Add(29 * time.Minute)
	ver("ana, depois de 29 minutos", a, "ana")
	hora = hora.Add(time.Minute)
	ver("bia, 30 minutos sem uso", b, "")
	hora = hora.Add(28 * time.Minute)
	ver("ana, que renovou", a, "ana")
	if n, err := s.Limpar(ctx); n != 2 || err != nil {
		t.Errorf("Limpar devolveu %d e %v; o certo e 2", n, err)
	}
	criar("ana")
	criar("ana")
	b = criar("bia")
	if n, err := s.EncerrarOutras(ctx, a); n != 2 || err != nil {
		t.Errorf("EncerrarOutras devolveu %d e %v; o certo e 2", n, err)
	}
	ver("ana, que ficou", a, "ana")
	ver("bia, que nao tem nada com isso", b, "bia")
	if _, err := s.EncerrarOutras(ctx, "x"); !errors.Is(err, sessoes.ErrSessao) {
		t.Errorf("EncerrarOutras com um codigo inventado devolveu %v", err)
	}
	if err := errors.Join(s.Encerrar(ctx, b), s.Encerrar(ctx, b)); err != nil {
		t.Errorf("Encerrar devolveu %v", err)
	}
	ver("bia, que saiu", b, "")

	hora = time.Date(2026, 3, 10, 12, 58, 0, 0, time.UTC)
	for hora.Before(time.Date(2026, 3, 11, 11, 59, 0, 0, time.UTC)) {
		ver("ana, sempre em uso", a, "ana")
		hora = hora.Add(20 * time.Minute)
	}
	hora = time.Date(2026, 3, 11, 12, 0, 0, 0, time.UTC)
	ver("ana, 24 horas depois", a, "")
}
