package acesso

import (
	"crypto/rand"
	"net/http"
	"sync"
	"time"
)

const nomeCookie = "sessao"

type item[T any] struct {
	valor T
	vence time.Time
}

// Gerente cuida das sessoes.
type Gerente[T any] struct {
	prazo time.Duration
	agora func() time.Time

	mu    sync.Mutex
	itens map[string]*item[T] // por codigo; protegido por mu
}

func novoGerente[T any](prazo time.Duration, agora func() time.Time) *Gerente[T] {
	return &Gerente[T]{prazo: prazo, agora: agora, itens: make(map[string]*item[T])}
}

func gravar(w http.ResponseWriter, valor string, prazo int) {
	http.SetCookie(w, &http.Cookie{Name: nomeCookie, Value: valor, Path: "/", MaxAge: prazo, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// Criar encerra a sessao antiga e comeca outra, com um codigo novo.
func (g *Gerente[T]) Criar(w http.ResponseWriter, r *http.Request, valor T) {
	codigo := rand.Text()
	g.mu.Lock()
	defer g.mu.Unlock()
	if c, err := r.Cookie(nomeCookie); err == nil {
		delete(g.itens, c.Value)
	}
	g.itens[codigo] = &item[T]{valor: valor, vence: g.agora().Add(g.prazo)}
	gravar(w, codigo, 0)
}

// Ler devolve o valor da sessao do pedido.
func (g *Gerente[T]) Ler(r *http.Request) (T, bool) {
	var zero T
	c, err := r.Cookie(nomeCookie)
	if err != nil {
		return zero, false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	i, ok := g.itens[c.Value]
	if !ok || !g.agora().Before(i.vence) {
		return zero, false
	}
	i.vence = g.agora().Add(g.prazo)
	return i.valor, true
}

// Encerrar apaga a sessao e o cookie.
func (g *Gerente[T]) Encerrar(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(nomeCookie); err == nil {
		g.mu.Lock()
		delete(g.itens, c.Value)
		g.mu.Unlock()
	}
	gravar(w, "", -1)
}
