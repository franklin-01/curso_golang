package limite

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPermitir(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	l := Novo(30, 3, func() time.Time { return hora }) // uma ficha a cada 2s
	ver := func(chave string, certo bool, espera time.Duration) {
		t.Helper()
		ok, d := l.Permitir(chave)
		if ok != certo || (d-espera).Abs() > time.Millisecond {
			t.Errorf("Permitir(%q) devolveu %v e %v; o certo e %v e %v", chave, ok, d, certo, espera)
		}
	}
	for range 3 {
		ver("a", true, 0)
	}
	ver("a", false, 2*time.Second)
	ver("b", true, 0)
	hora = hora.Add(500 * time.Millisecond)
	ver("a", false, 1500*time.Millisecond)
	hora = hora.Add(1501 * time.Millisecond)
	ver("a", true, 0)
	ver("a", false, 2*time.Second)
	if n := l.Limpar(); n != 1 {
		t.Errorf("Limpar devolveu %d; o certo e 1: so o balde b esta cheio", n)
	}
	ver("a", false, 2*time.Second)
	hora = hora.Add(time.Hour)
	for range 3 {
		ver("a", true, 0)
	}
	ver("a", false, 2*time.Second)
}

func TestProteger(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	h := Novo(4, 1, func() time.Time { return hora }).Proteger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	pedirDe := func(ip string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = ip
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		confere(t, "um pedido de "+ip, w, status)
		return w
	}
	pedirDe("10.0.0.1:5000", 200)
	pedirDe("10.0.0.2:5000", 200)
	pedirDe("[::1]:5000", 200)
	hora = hora.Add(100 * time.Millisecond)
	if s := pedirDe("10.0.0.1:6000", 429).Header().Get("Retry-After"); s != "15" {
		t.Errorf("faltando 14,9 segundos, o Retry-After e %q; o certo e 15", s)
	}
	pedirDe("[::1]:7000", 429)
	hora = hora.Add(15 * time.Second)
	pedirDe("10.0.0.1:7000", 200)
}

func TestJuntos(t *testing.T) {
	l := Novo(1, 50, time.Now)
	var certos atomic.Int64
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if ok, _ := l.Permitir("a"); ok {
				certos.Add(1)
			}
			l.Limpar()
		})
	}
	wg.Wait()
	if certos.Load() != 50 {
		t.Errorf("com 50 fichas e 200 pedidos juntos, %d passaram", certos.Load())
	}
}
