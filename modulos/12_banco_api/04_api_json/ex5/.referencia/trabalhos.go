// Package trabalhos e uma API que executa trabalhos demorados em uma fila.
package trabalhos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
)

const (
	esperando  = "esperando"
	executando = "executando"
	pronto     = "pronto"
	falhou     = "falhou"
	cancelado  = "cancelado"
)

// Executar faz o trabalho. Deve parar se ctx for cancelado.
type Executar func(ctx context.Context, texto string) (string, error)

type trabalho struct {
	ID        int    `json:"id"`
	Estado    string `json:"estado"`
	Resultado string `json:"resultado,omitempty"`
	Erro      string `json:"erro,omitempty"`

	texto    string
	ctx      context.Context
	cancelar context.CancelFunc
}

// Servidor recebe e executa trabalhos. Crie com Novo.
type Servidor struct {
	mux      *http.ServeMux
	executar Executar
	ctx      context.Context
	cancelar context.CancelFunc
	wg       sync.WaitGroup

	mu        sync.Mutex // protege o que vem abaixo e cada trabalho
	fila      chan *trabalho
	fechado   bool
	trabalhos []*trabalho // o de id n esta na posicao n-1
}

// Novo inicia n trabalhadores. Chame Encerrar no fim.
func Novo(n, fila int, executar Executar) *Servidor {
	ctx, cancelar := context.WithCancel(context.Background())
	s := &Servidor{mux: http.NewServeMux(), executar: executar, ctx: ctx, cancelar: cancelar, fila: make(chan *trabalho, fila)}
	s.mux.HandleFunc("POST /trabalhos", s.criar)
	s.mux.HandleFunc("GET /trabalhos", s.listar)
	s.mux.HandleFunc("GET /trabalhos/{id}", s.ver)
	s.mux.HandleFunc("DELETE /trabalhos/{id}", s.apagar)
	for range n {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			for t := range s.fila {
				if s.comecar(t) {
					resultado, err := s.proteger(t)
					s.concluir(t, resultado, err)
				}
			}
		}()
	}
	return s
}

func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// Encerrar cancela o que falta e espera os trabalhadores.
func (s *Servidor) Encerrar() {
	s.mu.Lock()
	if !s.fechado {
		s.fechado = true
		close(s.fila)
		for _, t := range s.trabalhos {
			s.cancelarTrabalho(t)
		}
		s.cancelar()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func (s *Servidor) comecar(t *trabalho) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.Estado != esperando {
		return false
	}
	t.Estado = executando
	return true
}

// proteger transforma um panic em erro.
func (s *Servidor) proteger(t *trabalho) (resultado string, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return s.executar(t.ctx, t.texto)
}

func (s *Servidor) concluir(t *trabalho, resultado string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer t.cancelar() // libera o contexto
	if t.Estado != executando {
		return // foi cancelado no meio
	}
	if err != nil {
		t.Estado = falhou
		t.Erro = err.Error()
		return
	}
	t.Estado, t.Resultado = pronto, resultado
}

// cancelarTrabalho precisa de mu. Devolve false se ele ja tinha acabado.
func (s *Servidor) cancelarTrabalho(t *trabalho) bool {
	if t.Estado != esperando && t.Estado != executando {
		return false
	}
	t.Estado = cancelado
	t.cancelar()
	return true
}

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func falhar(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func ler(w http.ResponseWriter, r *http.Request, destino any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		return err
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return errors.New("ha mais de um valor")
	}
	return nil
}

// enfileirar devolve nil se a fila esta cheia ou fechada.
func (s *Servidor) enfileirar(texto string) *trabalho {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fechado {
		return nil
	}
	t := &trabalho{ID: len(s.trabalhos) + 1, Estado: esperando, texto: texto}
	t.ctx, t.cancelar = context.WithCancel(s.ctx)
	select {
	case s.fila <- t:
		s.trabalhos = append(s.trabalhos, t)
		copia := *t
		return &copia
	default:
		t.cancelar()
		return nil
	}
}

func (s *Servidor) criar(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Texto string `json:"texto"`
	}
	if err := ler(w, r, &dados); err != nil {
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	if dados.Texto == "" {
		falhar(w, http.StatusUnprocessableEntity, "informe o texto")
		return
	}
	t := s.enfileirar(dados.Texto)
	if t == nil {
		w.Header().Set("Retry-After", "1")
		falhar(w, http.StatusServiceUnavailable, "a fila esta cheia; tente de novo")
		return
	}
	w.Header().Set("Location", "/trabalhos/"+strconv.Itoa(t.ID))
	responder(w, http.StatusAccepted, t)
}

func (s *Servidor) listar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []trabalho{}
	for _, t := range s.trabalhos {
		lista = append(lista, *t)
	}
	responder(w, http.StatusOK, lista)
}

// buscar precisa de mu. Se nao achar, ja responde.
func (s *Servidor) buscar(w http.ResponseWriter, r *http.Request) *trabalho {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > len(s.trabalhos) {
		falhar(w, http.StatusNotFound, "trabalho nao encontrado")
		return nil
	}
	return s.trabalhos[id-1]
}

func (s *Servidor) ver(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.buscar(w, r); t != nil {
		responder(w, http.StatusOK, t)
	}
}

func (s *Servidor) apagar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.buscar(w, r)
	if t == nil {
		return
	}
	if !s.cancelarTrabalho(t) {
		falhar(w, http.StatusConflict, "o trabalho ja acabou")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
