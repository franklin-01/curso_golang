package reservas_test

import (
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reservas"
)

func reserva(sala int, inicio, fim string) string {
	return fmt.Sprintf(`{"sala_id":%d,"quem":"Ana","inicio":"2026-03-10T%s","fim":"2026-03-10T%s"}`, sala, inicio, fim)
}

func TestCorretor(t *testing.T) {
	a, err := reservas.Novo(filepath.Join(t.TempDir(), "r.db"), func() time.Time { return time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC) })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fechar()
	azul, verde, rosa := `{"id":1,"nome":"azul","lugares":8}`, `{"id":2,"nome":"verde","lugares":4}`, `{"id":3,"nome":"rosa","lugares":4}`
	confere(t, "POST /salas", pedir(a, "POST", "/salas", `{"nome":"azul","lugares":8}`), 201, azul)
	pedir(a, "POST", "/salas", `{"nome":"verde","lugares":4}`)
	pedir(a, "POST", "/salas", `{"nome":"rosa","lugares":4}`)
	confere(t, "sala repetida", pedir(a, "POST", "/salas", `{"nome":"azul","lugares":1}`), 409, "erro")
	confere(t, "sala sem lugares", pedir(a, "POST", "/salas", `{"nome":"x","lugares":0}`), 422, "erro")

	confere(t, "reserva em outro fuso", pedir(a, "POST", "/reservas", reserva(1, "14:00:00-03:00", "15:00:00-03:00")), 201,
		`{"id":1,"sala_id":1,"quem":"Ana","inicio":"2026-03-10T17:00:00Z","fim":"2026-03-10T18:00:00Z"}`)
	for _, c := range []struct {
		sala        int
		inicio, fim string
		status      int
	}{
		{1, "17:00:00Z", "18:00:00Z", 409}, {1, "16:30:00Z", "17:30:00Z", 409}, {1, "17:30:00Z", "18:30:00Z", 409}, {1, "17:15:00Z", "17:20:00Z", 409}, {1, "16:00:00Z", "19:00:00Z", 409},
		{1, "18:00:00Z", "19:00:00Z", 201}, {1, "16:00:00Z", "17:00:00Z", 201}, {2, "17:00:00Z", "18:00:00Z", 201},
		{1, "20:00:00Z", "20:00:00Z", 422}, {1, "21:00:00Z", "20:00:00Z", 422}, {1, "11:59:00Z", "12:30:00Z", 422}, {3, "13:00:00Z", "21:00:01Z", 422}, {3, "13:00:00Z", "21:00:00Z", 201},
		{9, "20:00:00Z", "21:00:00Z", 422}, {1, "20:00", "21:00:00Z", 400},
	} {
		certo := ""
		if c.status != 201 {
			certo = "erro"
		}
		confere(t, fmt.Sprintf("reserva da sala %d, de %s a %s", c.sala, c.inicio, c.fim), pedir(a, "POST", "/reservas", reserva(c.sala, c.inicio, c.fim)), c.status, certo)
	}
	confere(t, "sem quem", pedir(a, "POST", "/reservas", `{"sala_id":1,"quem":"","inicio":"2026-03-11T10:00:00Z","fim":"2026-03-11T11:00:00Z"}`), 422, "erro")
	pedir(a, "POST", "/reservas", `{"sala_id":1,"quem":"Rui","inicio":"2026-03-10T22:00:00-03:00","fim":"2026-03-10T23:00:00-03:00"}`)
	confere(t, "GET /reservas de outro dia", pedir(a, "GET", "/reservas?dia=2026-03-11", ""), 200, `[{"id":6,"sala_id":1,"quem":"Rui","inicio":"2026-03-11T01:00:00Z","fim":"2026-03-11T02:00:00Z"}]`)
	r := func(id, sala int, de, ate string) string {
		return fmt.Sprintf(`{"id":%d,"sala_id":%d,"quem":"Ana","inicio":"2026-03-10T%s:00:00Z","fim":"2026-03-10T%s:00:00Z"}`, id, sala, de, ate)
	}
	confere(t, "GET /reservas", pedir(a, "GET", "/reservas?dia=2026-03-10", ""), 200, "["+r(5, 3, "13", "21")+","+r(3, 1, "16", "17")+","+r(1, 1, "17", "18")+","+r(4, 2, "17", "18")+","+r(2, 1, "18", "19")+"]")
	confere(t, "GET de um dia vazio", pedir(a, "GET", "/reservas?dia=2025-01-01", ""), 200, "[]")
	confere(t, "GET de um dia errado", pedir(a, "GET", "/reservas?dia=ontem", ""), 400, "erro")

	livres := func(de, ate, resto string, certo string) {
		t.Helper()
		url := "/salas/livres?inicio=2026-03-10T" + de + ":00Z&fim=2026-03-10T" + ate + ":00Z" + resto
		confere(t, "GET "+url, pedir(a, "GET", url, ""), 200, certo)
	}
	livres("22:00", "23:00", "", "["+rosa+","+verde+","+azul+"]")
	livres("22:00", "23:00", "&lugares=5", "["+azul+"]")
	livres("17:30", "17:40", "", "[]")
	livres("19:00", "20:00", "", "["+verde+","+azul+"]")
	confere(t, "livres sem periodo", pedir(a, "GET", "/salas/livres", ""), 400, "erro")
	confere(t, "DELETE", pedir(a, "DELETE", "/reservas/5", ""), 204, "")
	confere(t, "DELETE de novo", pedir(a, "DELETE", "/reservas/5", ""), 404, "erro")
	confere(t, "reservar o horario apagado", pedir(a, "POST", "/reservas", reserva(3, "14:00:00Z", "15:00:00Z")), 201, "")

	var certas atomic.Int64
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			switch w := pedir(a, "POST", "/reservas", reserva(2, "22:00:00Z", "23:00:00Z")); w.Code {
			case 201:
				certas.Add(1)
			case 409:
			default:
				t.Errorf("uma reserva ao mesmo tempo respondeu %d: %s", w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	if certas.Load() != 1 {
		t.Errorf("com 20 pedidos juntos, %d conseguiram a sala", certas.Load())
	}
}

func TestCorretorJaComecou(t *testing.T) {
	agora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	a, err := reservas.Novo(filepath.Join(t.TempDir(), "r.db"), func() time.Time { return agora })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fechar()
	pedir(a, "POST", "/salas", `{"nome":"azul","lugares":8}`)
	pedir(a, "POST", "/reservas", reserva(1, "13:00:00Z", "14:00:00Z"))
	agora = agora.Add(90 * time.Minute)
	confere(t, "DELETE de uma que ja comecou", pedir(a, "DELETE", "/reservas/1", ""), 409, "erro")
}
