// Package saude diz se um servidor esta vivo e pronto.
package saude

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

type conferencia struct {
	nome string
	f    func(context.Context) error
}

// Saude do servidor. Crie com Nova, e acrescente antes de servir.
type Saude struct {
	prazo        time.Duration
	conferencias []conferencia
	encerrando   atomic.Bool
}

// Nova da a cada conferencia no maximo o prazo.
func Nova(prazo time.Duration) *Saude { return &Saude{prazo: prazo} }

// Acrescentar inclui uma conferencia em Pronto.
func (s *Saude) Acrescentar(nome string, f func(context.Context) error) {
	s.conferencias = append(s.conferencias, conferencia{nome, f})
}

// Encerrar faz Pronto responder 503.
func (s *Saude) Encerrar() { s.encerrando.Store(true) }

// Vivo responde 200 enquanto o processo funciona.
func (s *Saude) Vivo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

// conferir devolve os erros, na ordem de s.conferencias.
func (s *Saude) conferir(ctx context.Context) []error {
	ctx, cancel := context.WithTimeout(ctx, s.prazo)
	defer cancel()
	canais := make([]chan error, len(s.conferencias))
	for i, c := range s.conferencias {
		canais[i] = make(chan error, 1)
		go func() { canais[i] <- c.f(ctx) }()
	}
	erros := make([]error, len(canais))
	for i, canal := range canais {
		select {
		case erros[i] = <-canal:
		case <-ctx.Done():
			select {
			case erros[i] = <-canal: // terminou junto com o prazo
			default:
				erros[i] = ctx.Err()
			}
		}
	}
	return erros
}

// Pronto diz se o servidor pode receber pedidos.
func (s *Saude) Pronto(w http.ResponseWriter, r *http.Request) {
	itens := make(map[string]string)
	pronto := !s.encerrando.Load()
	if pronto {
		for i, err := range s.conferir(r.Context()) {
			nome := s.conferencias[i].nome
			itens[nome] = "ok"
			if err != nil {
				slog.Error("conferencia falhou", "item", nome, "erro", err)
				itens[nome] = "falhou"
				pronto = false
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !pronto {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(map[string]any{"itens": itens, "pronto": pronto})
}
