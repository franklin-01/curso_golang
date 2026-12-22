package loja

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

// Gerente cuida das sessoes. Crie com Novo.
type Gerente[T any] struct {
	prazo time.Duration
	agora func() time.Time

	mu    sync.Mutex
	itens map[string]*item[T] // por codigo; protegido por mu
}

// Novo cria um gerente. As sessoes vencem depois de prazo sem uso.
func Novo[T any](prazo time.Duration, agora func() time.Time) *Gerente[T] {
	return &Gerente[T]{prazo: prazo, agora: agora, itens: make(map[string]*item[T])}
}

func gravar(w http.ResponseWriter, valor string, prazo int) {
	http.SetCookie(w, &http.Cookie{Name: nomeCookie, Value: valor, Path: "/", MaxAge: prazo, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// Criar comeca uma sessao e manda o cookie.
func (g *Gerente[T]) Criar(w http.ResponseWriter, valor T) {
	codigo := rand.Text()
	g.mu.Lock()
	g.itens[codigo] = &item[T]{valor: valor, vence: g.agora().Add(g.prazo)}
	g.mu.Unlock()
	gravar(w, codigo, 0)
}

// Mudar chama f com o valor da sessao, protegido de outros pedidos.
func (g *Gerente[T]) Mudar(r *http.Request, f func(*T)) bool {
	c, err := r.Cookie(nomeCookie)
	if err != nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	i, ok := g.itens[c.Value]
	if !ok || !g.agora().Before(i.vence) {
		return false
	}
	i.vence = g.agora().Add(g.prazo)
	f(&i.valor)
	return true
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
