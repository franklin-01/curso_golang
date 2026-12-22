// Package visitas conta as visitas de cada pessoa, so com cookies.
package visitas

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const (
	trintaDias = 30 * 24 * 60 * 60 // em segundos
	maximo     = 1_000_000
)

// Novo cria o site.
func Novo(agora func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		hora := agora()
		n, ok1 := lerNumero(r, "visitas")
		ultima, ok2 := lerNumero(r, "ultima")
		if !ok1 || !ok2 || n < 1 || n > maximo {
			n = 0
		}
		gravar(w, "visitas", strconv.FormatInt(n+1, 10), trintaDias)
		gravar(w, "ultima", strconv.FormatInt(hora.Unix(), 10), trintaDias)
		if n == 0 {
			fmt.Fprintln(w, "Bem-vindo!")
			return
		}
		fmt.Fprintf(w, "Visita %d. A anterior foi em %s.\n", n+1, time.Unix(ultima, 0).UTC().Format("02/01/2006 15:04"))
	})
	mux.HandleFunc("POST /esquecer", func(w http.ResponseWriter, r *http.Request) {
		gravar(w, "visitas", "", -1)
		gravar(w, "ultima", "", -1)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	return mux
}

func lerNumero(r *http.Request, nome string) (int64, bool) {
	c, err := r.Cookie(nome)
	if err != nil {
		return 0, false
	}
	n, err := strconv.ParseInt(c.Value, 10, 64)
	return n, err == nil
}

func gravar(w http.ResponseWriter, nome, valor string, prazo int) {
	http.SetCookie(w, &http.Cookie{Name: nome, Value: valor, Path: "/", MaxAge: prazo, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}
