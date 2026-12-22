package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// O site tem tres falhas. Ache-as e conserte.
func site(pasta string, saldo *int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /busca", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<p>Voce buscou: %s</p>", r.FormValue("q"))
	})
	mux.HandleFunc("GET /arquivo", func(w http.ResponseWriter, r *http.Request) {
		conteudo, err := os.ReadFile(filepath.Join(pasta, r.FormValue("nome")))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(conteudo)
	})
	mux.HandleFunc("POST /gastar", func(w http.ResponseWriter, r *http.Request) {
		*saldo -= 10
		fmt.Fprintln(w, "gastou")
	})
	return mux
}

func pedir(h http.Handler, metodo, url string) string {
	r := httptest.NewRequest(metodo, url, nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site") // como se viesse de outro site
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	corpo, _ := io.ReadAll(w.Body)
	return string(corpo)
}

func mostrar(ataque string, funcionou bool) {
	resultado := "nao funcionou: o site esta protegido"
	if funcionou {
		resultado = "FUNCIONOU"
	}
	fmt.Printf("%-24s %s\n", ataque, resultado)
}

func main() {
	base, err := os.MkdirTemp("", "ataque")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	defer os.RemoveAll(base)
	pasta := filepath.Join(base, "publico")
	os.Mkdir(pasta, 0o755)
	os.WriteFile(filepath.Join(base, "segredo.txt"), []byte("a senha do banco"), 0o600)

	saldo := 100
	h := site(pasta, &saldo)

	q := url.QueryEscape("<script>roubar()</script>")
	mostrar("XSS na busca", strings.Contains(pedir(h, "GET", "/busca?q="+q), "<script>"))
	mostrar("sair da pasta", strings.Contains(pedir(h, "GET", "/arquivo?nome=../segredo.txt"), "senha"))
	pedir(h, "POST", "/gastar")
	mostrar("CSRF", saldo != 100)
}
