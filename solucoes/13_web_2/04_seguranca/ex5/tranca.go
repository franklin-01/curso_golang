// Package tranca atrasa quem tenta adivinhar senhas.
package tranca

import (
	"strings"
	"sync"
	"time"
)

const (
	falhasDoPar  = 5
	falhasDoIP   = 20
	primeira     = time.Minute
	esperaMaxima = time.Hour
	esquecer     = 24 * time.Hour
	janelaDoIP   = 10 * time.Minute
)

type par struct{ nome, ip string }

type falhas struct {
	quantas int
	ultima  time.Time
	ate     time.Time // trancado ate esta hora
}

type janela struct {
	quantas        int
	inicio, ultima time.Time
}

// Tranca conta as falhas de login. Crie com Nova.
type Tranca struct {
	maximo int
	agora  func() time.Time

	mu    sync.Mutex
	pares map[par]falhas    // protegido por mu
	ips   map[string]janela // protegido por mu
}

// Nova cria uma tranca que lembra de ate maximo pares e maximo IPs.
func Nova(maximo int, agora func() time.Time) *Tranca {
	return &Tranca{maximo: maximo, agora: agora, pares: make(map[par]falhas), ips: make(map[string]janela)}
}

func chaveDe(nome, ip string) par {
	return par{strings.ToLower(strings.TrimSpace(nome)), ip}
}

// Espera diz quanto falta para que o par possa tentar; 0: agora.
func (t *Tranca) Espera(nome, ip string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	agora := t.agora()
	espera := t.pares[chaveDe(nome, ip)].ate.Sub(agora)
	if j := t.ips[ip]; j.quantas >= falhasDoIP {
		espera = max(espera, j.inicio.Add(janelaDoIP).Sub(agora))
	}
	return max(espera, 0)
}

// trancarPor diz a espera depois de tantas falhas seguidas.
func trancarPor(quantas int) time.Duration {
	if quantas < falhasDoPar {
		return 0
	}
	espera := primeira
	for i := falhasDoPar; i < quantas && espera < esperaMaxima; i++ {
		espera *= 2
	}
	return min(espera, esperaMaxima)
}

// Falhou anota uma senha errada.
func (t *Tranca) Falhou(nome, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	agora := t.agora()

	chave := chaveDe(nome, ip)
	f := t.pares[chave]
	if agora.Sub(f.ultima) >= esquecer {
		f = falhas{}
	}
	f.quantas++
	f.ultima = agora
	f.ate = agora.Add(trancarPor(f.quantas))
	t.pares[chave] = f
	reduzir(t.pares, t.maximo, func(f falhas) time.Time { return f.ultima })

	j := t.ips[ip]
	if agora.Sub(j.inicio) >= janelaDoIP {
		j = janela{inicio: agora}
	}
	j.quantas++
	j.ultima = agora
	t.ips[ip] = j
	reduzir(t.ips, t.maximo, func(j janela) time.Time { return j.ultima })
}

// Acertou zera as falhas do par.
func (t *Tranca) Acertou(nome, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	chave := chaveDe(nome, ip)
	delete(t.pares, chave) // zera
}

// Tamanho diz quantos pares e IPs estao na memoria.
func (t *Tranca) Tamanho() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.pares) + len(t.ips)
}

// reduzir tira os itens mais antigos ate sobrarem no maximo maximo.
func reduzir[K comparable, V any](m map[K]V, maximo int, hora func(V) time.Time) {
	for len(m) > maximo {
		var antiga K
		var menor time.Time
		primeiro := true
		for k, v := range m {
			if h := hora(v); primeiro || h.Before(menor) {
				antiga, menor, primeiro = k, h, false
			}
		}
		delete(m, antiga)
	}
}
