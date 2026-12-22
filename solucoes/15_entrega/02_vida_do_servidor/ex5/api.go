package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
)

const corpoMaximo = 64 << 10

type api struct {
	http.Handler
	fila       *fila
	encerrando atomic.Bool
}

func novaAPI(f *fila) *api {
	a := &api{fila: f}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /avisos", a.receber)
	mux.HandleFunc("GET /vivo", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("GET /pronto", a.pronto)
	mux.HandleFunc("GET /metricas", a.metricas)
	a.Handler = mux
	return a
}

func responder(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func falhar(w http.ResponseWriter, status int, texto string) {
	responder(w, status, map[string]string{"erro": texto})
}

func (a *api) receber(w http.ResponseWriter, r *http.Request) {
	var av aviso
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaximo)).Decode(&av); err != nil {
		falhar(w, http.StatusBadRequest, "o corpo nao e um JSON valido")
		return
	}
	if av.Para == "" || av.Texto == "" {
		falhar(w, http.StatusUnprocessableEntity, "para e texto sao obrigatorios")
		return
	}
	id, ok := a.fila.aceitar(av)
	if !ok {
		w.Header().Set("Retry-After", "5")
		falhar(w, http.StatusServiceUnavailable, "ha avisos demais na fila")
		return
	}
	responder(w, http.StatusAccepted, map[string]int{"id": id})
}

func (a *api) pronto(w http.ResponseWriter, r *http.Request) {
	if a.encerrando.Load() {
		falhar(w, http.StatusServiceUnavailable, "encerrando")
		return
	}
	fmt.Fprintln(w, "ok")
}

func (a *api) metricas(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "avisos_na_fila %d\navisos_enviados %d\n", len(a.fila.canal), a.fila.enviados.Load())
}
