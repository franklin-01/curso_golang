// Package sessao guarda na memoria os dados de cada visitante.
package sessao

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

// achar devolve a sessao do pedido, ja renovada, ou nil. Precisa de mu.
func (g *Gerente[T]) achar(r *http.Request) *item[T] {
	c, err := r.Cookie(nomeCookie)
	if err != nil {
		return nil
	}
	i, ok := g.itens[c.Value]
	if !ok || !g.agora().Before(i.vence) {
		return nil
	}
	i.vence = g.agora().Add(g.prazo)
	return i
}

// Ler devolve o valor da sessao do pedido.
func (g *Gerente[T]) Ler(r *http.Request) (T, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if i := g.achar(r); i != nil {
		return i.valor, true
	}
	var zero T
	return zero, false
}

// Mudar chama f com o valor da sessao, protegido de outros pedidos.
func (g *Gerente[T]) Mudar(r *http.Request, f func(*T)) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	i := g.achar(r)
	if i == nil {
		return false
	}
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

// Limpar tira as sessoes vencidas da memoria.
func (g *Gerente[T]) Limpar() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	agora, n := g.agora(), 0
	for codigo, i := range g.itens {
		if !agora.Before(i.vence) {
			delete(g.itens, codigo)
			n++
		}
	}
	return n
}
