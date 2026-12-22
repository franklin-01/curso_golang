package reservas_test

import (
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reservas"
)

type api struct {
	*reservas.API
	t     *testing.T
	agora time.Time
}

// nova cria uma API com as salas 1 (azul, 8 lugares) e 2 (verde, 4), no
// dia 2026-01-02, as 8:00 UTC.
func nova(t *testing.T) *api {
	t.Helper()
	a := &api{t: t, agora: time.Date(2026, 1, 2, 8, 0, 0, 0, time.UTC)}
	var err error
	a.API, err = reservas.Novo(filepath.Join(t.TempDir(), "r.db"), func() time.Time { return a.agora })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Fechar() })
	a.pedir("POST /salas", `{"nome":"azul","lugares":8}`, 201)
	a.pedir("POST /salas", `{"nome":"verde","lugares":4}`, 201)
	return a
}

func (a *api) pedir(pedido, corpo string, status int) string {
	a.t.Helper()
	metodo, url, _ := strings.Cut(pedido, " ")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest(metodo, url, strings.NewReader(corpo)))
	if w.Code != status {
		a.t.Errorf("%s com %s: status %d; esperado %d", pedido, corpo, w.Code, status)
	}
	return strings.TrimSpace(w.Body.String())
}

func (a *api) reservar(sala int, inicio, fim string, status int) {
	a.t.Helper()
	a.pedir("POST /reservas", fmt.Sprintf(`{"sala_id":%d,"quem":"Ana","inicio":"2026-01-02T%s:00Z","fim":"2026-01-02T%s:00Z"}`, sala, inicio, fim), status)
}

func TestSalas(t *testing.T) {
	a := nova(t)
	a.pedir("POST /salas", `{"nome":"azul","lugares":2}`, 409)
	a.pedir("POST /salas", `{"nome":"","lugares":2}`, 422)
	a.pedir("POST /salas", `{`, 400)
}

func TestCruzadas(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	a.reservar(1, "11:00", "13:00", 409)
	a.reservar(1, "09:00", "11:00", 409)
	a.reservar(1, "10:30", "11:00", 409)
	a.reservar(1, "09:00", "13:00", 409)
}

func TestEncostadas(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	a.reservar(1, "12:00", "13:00", 201)
	a.reservar(1, "09:00", "10:00", 201)
}

func TestOutraSala(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	a.reservar(2, "10:00", "12:00", 201)
	a.reservar(3, "10:00", "12:00", 422)
}

func TestPeriodosInvalidos(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "10:00", 422)
	a.reservar(1, "07:00", "09:00", 422)
	a.reservar(1, "09:00", "17:01", 422)
	a.reservar(1, "09:00", "17:00", 201)
}

func TestLivres(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	periodo := "GET /salas/livres?inicio=2026-01-02T%s:00Z&fim=2026-01-02T%s:00Z&lugares=%d"
	if s := a.pedir(fmt.Sprintf(periodo, "11:00", "13:00", 1), "", 200); s != `[{"id":2,"nome":"verde","lugares":4}]` {
		t.Errorf("as salas livres foram %s", s)
	}
	if s := a.pedir(fmt.Sprintf(periodo, "12:00", "13:00", 5), "", 200); s != `[{"id":1,"nome":"azul","lugares":8}]` {
		t.Errorf("as salas livres com 5 lugares foram %s", s)
	}
	a.pedir("GET /salas/livres", "", 400)
}

func TestListar(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	certo := `[{"id":1,"sala_id":1,"quem":"Ana","inicio":"2026-01-02T10:00:00Z","fim":"2026-01-02T12:00:00Z"}]`
	if s := a.pedir("GET /reservas?dia=2026-01-02", "", 200); s != certo {
		t.Errorf("as reservas foram %s", s)
	}
	if s := a.pedir("GET /reservas?dia=2026-01-03", "", 200); s != "[]" {
		t.Errorf("em outro dia, vieram %s", s)
	}
	a.pedir("GET /reservas?dia=x", "", 400)
}

func TestApagar(t *testing.T) {
	a := nova(t)
	a.reservar(1, "10:00", "12:00", 201)
	a.reservar(1, "13:00", "14:00", 201)
	a.agora = a.agora.Add(3 * time.Hour)
	a.pedir("DELETE /reservas/1", "", 409)
	a.pedir("DELETE /reservas/2", "", 204)
	a.pedir("DELETE /reservas/2", "", 404)
}
