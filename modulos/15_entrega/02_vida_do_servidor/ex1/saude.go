// Package saude diz se um servidor esta vivo e pronto.
package saude

import (
	"context"
	"fmt"
	"net/http"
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
}

// Nova da a cada conferencia no maximo o prazo.
func Nova(prazo time.Duration) *Saude { return &Saude{prazo: prazo} }

// Acrescentar inclui uma conferencia em Pronto.
func (s *Saude) Acrescentar(nome string, f func(context.Context) error) {
	s.conferencias = append(s.conferencias, conferencia{nome, f})
}

// Encerrar faz Pronto responder 503.
func (s *Saude) Encerrar() {
	// complete
}

// Vivo responde 200 enquanto o processo funciona.
func (s *Saude) Vivo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

// Pronto diz se o servidor pode receber pedidos.
func (s *Saude) Pronto(w http.ResponseWriter, r *http.Request) {
	// complete
}
