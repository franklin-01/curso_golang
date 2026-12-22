package chaves_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"chaves"
)

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "c.db")
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	c, err := chaves.Abrir(arquivo, func() time.Time { return hora })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	ana, err := c.Criar(ctx, "ana", "robo", []string{"reler", "escrever"}, time.Hour)
	if err != nil || !strings.HasPrefix(ana, "curso_") || len(ana) < 32 {
		t.Fatalf("Criar devolveu %q e %v", ana, err)
	}
	ana2, _ := c.Criar(ctx, "ana", "outro", []string{"ler"}, 48*time.Hour)
	bia, _ := c.Criar(ctx, "bia", "robo", []string{"ler"}, time.Hour)
	conferir := func(chave, permissao, dono string, certo error) {
		t.Helper()
		if d, err := c.Conferir(ctx, chave, permissao); d != dono || !errors.Is(err, certo) {
			t.Errorf("Conferir com %q devolveu %q e %v; o certo e %q e %v", permissao, d, err, dono, certo)
		}
	}
	conferir(ana, "ler", "", chaves.ErrPermissao)
	hora = hora.Add(time.Minute)
	conferir(ana, "reler", "ana", nil)
	conferir(bia, "ler", "bia", nil)
	conferir("curso_x", "ler", "", chaves.ErrChave)
	conferir("", "ler", "", chaves.ErrChave)

	lista, err := c.Listar(ctx, "ana")
	certo := fmt.Sprintf("[{ID:1 Nome:robo Inicio:%s Permissoes:[escrever reler] Vence:2026-03-10 13:00:00 +0000 UTC Usada:2026-03-10 12:01:00 +0000 UTC} {ID:2 Nome:outro Inicio:%s Permissoes:[ler] Vence:2026-03-12 12:00:00 +0000 UTC Usada:0001-01-01 00:00:00 +0000 UTC}]", ana[:10], ana2[:10])
	if s := fmt.Sprintf("%+v", lista); s != certo || err != nil {
		t.Errorf("Listar devolveu\n%s\n%v; o certo e\n%s", s, err, certo)
	}

	h := c.Exigir("ler", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "dono:", chaves.Dono(r.Context())) }))
	for cabecalho, status := range map[string]int{"Bearer " + bia: 200, "bearer " + bia: 200, "Bearer " + ana: 403, "Bearer x": 401, bia: 401, "": 401} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", cabecalho)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || (status == 200) != (w.Body.String() == "dono:bia") {
			t.Errorf("Exigir com %q respondeu %d, %q; o status certo e %d", cabecalho, w.Code, w.Body, status)
		}
	}

	if err := c.Revogar(ctx, "bia", 1); !errors.Is(err, chaves.ErrNaoExiste) {
		t.Errorf("Revogar a chave de outra pessoa devolveu %v", err)
	}
	conferir(ana, "reler", "ana", nil)
	if err := c.Revogar(ctx, "ana", 2); err != nil {
		t.Errorf("Revogar devolveu %v", err)
	}
	conferir(ana2, "ler", "", chaves.ErrChave)
	hora = time.Date(2026, 3, 10, 12, 59, 59, 0, time.UTC)
	conferir(ana, "reler", "ana", nil)
	hora = hora.Add(time.Second)
	conferir(ana, "reler", "", chaves.ErrChave)
	c.Fechar()
	arquivos, _ := filepath.Glob(arquivo + "*")
	for _, nome := range arquivos {
		if conteudo, _ := os.ReadFile(nome); bytes.Contains(conteudo, []byte(ana)) {
			t.Errorf("a chave esta gravada no arquivo; guarde so o hash")
		}
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+bia)
	h.ServeHTTP(w, r)
	if w.Code != 500 || strings.Contains(w.Body.String(), "sql") {
		t.Errorf("com o banco fechado, Exigir respondeu %d, %q", w.Code, w.Body)
	}
}
