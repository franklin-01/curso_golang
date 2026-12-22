package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

type gravador struct {
	http.ResponseWriter
	status int
}

func (g *gravador) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gravador) Write(b []byte) (int, error) {
	if g.status == 0 {
		g.status = http.StatusOK
	}
	return g.ResponseWriter.Write(b)
}

func (g *gravador) Unwrap() http.ResponseWriter { return g.ResponseWriter }

func Registrar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		g := &gravador{ResponseWriter: w}
		h.ServeHTTP(g, r)
		log.Println(r.Method, r.URL.Path, g.status, time.Since(inicio))
	})
}

func Recuperar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			e := recover()
			if e == nil {
				return
			}
			if e == http.ErrAbortHandler {
				panic(e)
			}
			log.Println("panic:", e)
			http.Error(w, "erro interno", http.StatusInternalServerError)
		}()
		h.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "tudo certo")
	})
	mux.HandleFunc("GET /panico", func(w http.ResponseWriter, r *http.Request) {
		var lista []int
		fmt.Fprintln(w, lista[5])
	})
	srv := &http.Server{
		Addr:              "localhost:8080",
		Handler:           Registrar(Recuperar(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Println("http://localhost:8080 (Ctrl+C para sair)")
	log.Fatal(srv.ListenAndServe())
}
