package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

type aviso struct {
	ID    int    `json:"id"`
	Para  string `json:"para"`
	Texto string `json:"texto"`
}

// fila envia os avisos um de cada vez.
type fila struct {
	destino  io.Writer
	demora   time.Duration
	canal    chan aviso
	enviados atomic.Int64

	mu     sync.Mutex
	ultimo int // protegido por mu
}

func novaFila(destino io.Writer, tamanho int, demora time.Duration) *fila {
	return &fila{destino: destino, demora: demora, canal: make(chan aviso, tamanho)}
}

// aceitar da um numero ao aviso. Devolve false se a fila esta cheia.
func (f *fila) aceitar(a aviso) (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a.ID = f.ultimo + 1
	select {
	case f.canal <- a:
		f.ultimo++
		return a.ID, true
	default:
		return 0, false
	}
}

// fechar avisa que nao vira mais nada. aceitar nao pode mais ser usada.
func (f *fila) fechar() { close(f.canal) }

// enviar so volta quando a fila esta fechada e vazia.
func (f *fila) enviar() {
	e := json.NewEncoder(f.destino)
	for a := range f.canal {
		time.Sleep(f.demora)
		if err := e.Encode(a); err != nil {
			slog.Error("aviso perdido", "id", a.ID, "erro", err)
			continue
		}
		f.enviados.Add(1)
	}
}
