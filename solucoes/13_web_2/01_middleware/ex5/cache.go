// Package cache guarda respostas prontas por algum tempo.
package cache

import (
	"bytes"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

type copia struct {
	cabecalhos http.Header
	corpo      []byte
	hora       time.Time
}

// Cache de respostas. Crie com Novo.
type Cache struct {
	prazo  time.Duration
	maximo int
	agora  func() time.Time

	mu     sync.Mutex
	copias map[string]copia // protegido por mu
	ordem  []string         // as chaves, da mais antiga para a mais nova
}

// Novo cria um cache com ate maximo respostas, que valem por prazo.
func Novo(prazo time.Duration, maximo int, agora func() time.Time) *Cache {
	return &Cache{prazo: prazo, maximo: maximo, agora: agora, copias: make(map[string]copia)}
}

func (c *Cache) achar(chave string) (copia, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.copias[chave]
	if !ok || c.agora().Sub(p.hora) >= c.prazo {
		return copia{}, false
	}
	return p, true
}

func (c *Cache) guardar(chave string, p copia) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if i := slices.Index(c.ordem, chave); i >= 0 {
		c.ordem = slices.Delete(c.ordem, i, i+1)
	}
	c.copias[chave] = p
	c.ordem = append(c.ordem, chave)
	if len(c.ordem) > c.maximo {
		delete(c.copias, c.ordem[0])
		c.ordem = slices.Delete(c.ordem, 0, 1)
	}
}

func (c *Cache) limpar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.copias)
	c.ordem = nil
}

// gravador repassa a resposta e fica com uma copia.
type gravador struct {
	http.ResponseWriter
	status     int
	cabecalhos http.Header
	corpo      bytes.Buffer
}

func (g *gravador) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
		g.cabecalhos = g.Header().Clone()
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gravador) Write(b []byte) (int, error) {
	if g.status == 0 {
		g.WriteHeader(http.StatusOK)
	}
	g.corpo.Write(b)
	return g.ResponseWriter.Write(b)
}

func podeGuardar(g *gravador) bool {
	if g.status != http.StatusOK || g.cabecalhos.Get("Set-Cookie") != "" {
		return false
	}
	return !strings.Contains(g.cabecalhos.Get("Cache-Control"), "no-store")
}

func pessoal(r *http.Request) bool {
	return r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != ""
}

// Guardar responde com as copias, quando pode, no lugar de h.
func (c *Cache) Guardar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if pessoal(r) {
				h.ServeHTTP(w, r)
				return
			}
			c.atender(h, w, r)
		case http.MethodHead, http.MethodOptions:
			h.ServeHTTP(w, r)
		default:
			g := &gravador{ResponseWriter: w}
			h.ServeHTTP(g, r)
			if g.status < 400 { // 0 quer dizer 200
				c.limpar()
			}
		}
	})
}

func (c *Cache) atender(h http.Handler, w http.ResponseWriter, r *http.Request) {
	chave := r.URL.RequestURI()
	if p, ok := c.achar(chave); ok {
		maps.Copy(w.Header(), p.cabecalhos)
		w.Header().Set("X-Cache", "HIT")
		w.Write(p.corpo)
		return
	}
	w.Header().Set("X-Cache", "MISS")
	g := &gravador{ResponseWriter: w}
	h.ServeHTTP(g, r)
	if g.status == 0 {
		g.WriteHeader(http.StatusOK)
	}
	if podeGuardar(g) {
		c.guardar(chave, copia{g.cabecalhos, g.corpo.Bytes(), c.agora()})
	}
}
