// Package limite controla a velocidade de cada visitante.
package limite

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type balde struct {
	fichas float64
	hora   time.Time // da ultima conta
}

// Limite tem um balde de fichas por chave. Crie com Novo.
type Limite struct {
	porSegundo float64
	rajada     float64
	agora      func() time.Time

	mu     sync.Mutex
	baldes map[string]balde // protegido por mu
}

// Novo cria um limite de porMinuto, com rajadas de ate rajada pedidos.
func Novo(porMinuto, rajada int, agora func() time.Time) *Limite {
	return &Limite{porSegundo: float64(porMinuto) / 60, rajada: float64(rajada), agora: agora, baldes: make(map[string]balde)}
}

// encher devolve o balde como ele esta agora.
func (l *Limite) encher(b balde, agora time.Time) balde {
	novas := agora.Sub(b.hora).Seconds() * l.porSegundo
	return balde{fichas: min(b.fichas+novas, l.rajada), hora: agora}
}

// Permitir gasta uma ficha, ou diz quanto falta para haver uma.
func (l *Limite) Permitir(chave string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora := l.agora()
	b, existe := l.baldes[chave]
	if !existe {
		b = balde{l.rajada, agora}
	}
	b = l.encher(b, agora)
	if b.fichas < 1 {
		l.baldes[chave] = b
		return false, time.Duration((1 - b.fichas) / l.porSegundo * float64(time.Second))
	}
	b.fichas--
	l.baldes[chave] = b
	return true, 0
}

// Limpar esquece os baldes cheios.
func (l *Limite) Limpar() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora, n := l.agora(), 0
	for chave, b := range l.baldes {
		if l.encher(b, agora).fichas >= l.rajada {
			delete(l.baldes, chave)
			n++
		}
	}
	return n
}

// Proteger limita os pedidos de cada endereco IP.
func (l *Limite) Proteger(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		ok, espera := l.Permitir(ip)
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(espera.Seconds()))))
			http.Error(w, "pedidos demais; espere um pouco", http.StatusTooManyRequests)
			return
		}
		h.ServeHTTP(w, r)
	})
}
