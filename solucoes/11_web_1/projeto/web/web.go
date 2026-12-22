// Package web mostra um mural no navegador.
package web

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"exemplo.com/mural/mural"
)

const (
	porPagina   = 5
	corpoMaximo = 10 << 10
)

//go:embed paginas estatico
var arquivos embed.FS

var paginaInicio = template.Must(template.ParseFS(arquivos, "paginas/layout.html", "paginas/inicio.html"))

type servidor struct {
	armazem mural.Armazem
	agora   func() time.Time
}

// Novo cria o site sobre um armazem.
func Novo(a mural.Armazem, agora func() time.Time) http.Handler {
	s := &servidor{armazem: a, agora: agora}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("POST /recados", s.criar)
	mux.HandleFunc("POST /recados/{id}/apagar", s.apagar)
	mux.Handle("GET /estatico/", http.FileServerFS(arquivos))
	return mux
}

func falhar(w http.ResponseWriter, err error) {
	log.Println("web:", err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

type pagina struct {
	Recados        []mural.Recado
	Busca          string
	Novos, Antigos string // enderecos das outras paginas
	Autor, Texto   string // como foram digitados
	Erros          map[string]string
}

func endereco(busca string, numero int) string {
	q := url.Values{"pagina": {strconv.Itoa(numero)}}
	if busca != "" {
		q.Set("busca", busca)
	}
	return "/?" + q.Encode()
}

// mostrar completa a pagina p com os recados e a envia.
func (s *servidor) mostrar(w http.ResponseWriter, r *http.Request, status, numero int, p pagina) {
	var total int
	var err error
	p.Recados, total, err = s.armazem.Listar(p.Busca, numero, porPagina)
	if err != nil {
		falhar(w, err)
		return
	}
	ultima := max(1, (total+porPagina-1)/porPagina)
	if numero > ultima {
		http.NotFound(w, r)
		return
	}
	if numero > 1 {
		p.Novos = endereco(p.Busca, numero-1)
	}
	if numero < ultima {
		p.Antigos = endereco(p.Busca, numero+1)
	}
	var buf bytes.Buffer
	if err := paginaInicio.ExecuteTemplate(&buf, "layout.html", p); err != nil {
		falhar(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	numero := 1
	if texto := q.Get("pagina"); texto != "" {
		var err error
		if numero, err = strconv.Atoi(texto); err != nil || numero < 1 {
			http.NotFound(w, r)
			return
		}
	}
	s.mostrar(w, r, http.StatusOK, numero, pagina{Busca: q.Get("busca")})
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, corpoMaximo)
	if err := r.ParseForm(); err != nil {
		status := http.StatusBadRequest
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			status = http.StatusRequestEntityTooLarge
		}
		http.Error(w, "formulario invalido", status)
		return
	}
	autor, texto := r.PostForm.Get("autor"), r.PostForm.Get("texto")
	recado, err := mural.Validar(autor, texto)
	var erros mural.Erros
	if errors.As(err, &erros) {
		s.mostrar(w, r, http.StatusUnprocessableEntity, 1, pagina{Autor: autor, Texto: texto, Erros: erros.PorCampo()})
		return
	}
	recado.Criado = s.agora()
	if _, err := s.armazem.Incluir(recado); err != nil {
		falhar(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *servidor) apagar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = s.armazem.Apagar(id)
	switch {
	case errors.Is(err, mural.ErrNaoExiste):
		http.NotFound(w, r)
	case err != nil:
		falhar(w, err)
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
