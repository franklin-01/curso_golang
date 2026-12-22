// Package porteiro controla quem usa uma API.
package porteiro

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
)

// Middleware poe um comportamento em volta de um handler.
type Middleware func(http.Handler) http.Handler

// Encadear junta os middlewares; o primeiro fica por fora.
func Encadear(ms ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for _, m := range slices.Backward(ms) {
			h = m(h)
		}
		return h
	}
}

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

type chave int

const chaveQuem chave = 0

// Quem devolve o nome do programa que fez o pedido, ou "".
func Quem(ctx context.Context) string {
	nome, _ := ctx.Value(chaveQuem).(string)
	return nome
}

// ExigirChave so deixa passar quem tem uma das chaves.
func ExigirChave(chaves map[string]string) Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tipo, valor, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			nome, ok := chaves[valor]
			if !ok || !strings.EqualFold(tipo, "Bearer") {
				w.Header().Set("WWW-Authenticate", "Bearer")
				responderErro(w, http.StatusUnauthorized, "chave invalida")
				return
			}
			h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveQuem, nome)))
		})
	}
}

// Permitir so deixa passar os programas com esses nomes.
func Permitir(nomes ...string) Middleware {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !slices.Contains(nomes, Quem(r.Context())) {
				responderErro(w, http.StatusForbidden, "sem permissao")
				return
			}
			h.ServeHTTP(w, r)
		})
	}
}

// SemCache pede que ninguem guarde a resposta.
func SemCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

// API tem uma rota aberta, uma com chave e uma so para o chefe.
func API(chaves map[string]string) http.Handler {
	comChave := Encadear(SemCache, ExigirChave(chaves))
	soChefe := Encadear(comChave, Permitir("chefe"))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saude", func(w http.ResponseWriter, r *http.Request) {
		responder(w, http.StatusOK, map[string]bool{"ok": true})
	})
	mux.Handle("GET /eu", comChave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		responder(w, http.StatusOK, map[string]string{"nome": Quem(r.Context())})
	})))
	mux.Handle("GET /relatorio", soChefe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		responder(w, http.StatusOK, map[string]int{"total": 42})
	})))
	return mux
}
