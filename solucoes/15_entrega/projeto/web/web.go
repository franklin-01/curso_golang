// Package web serve as paginas do mural.
package web

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/contas"
	"exemplo.com/mural/mural"
	"exemplo.com/mural/pedidos"
)

const (
	porPagina   = 5
	corpoMaximo = 10 << 10
)

//go:embed paginas estatico
var arquivos embed.FS

// Config do site.
type Config struct {
	Custo int  // do bcrypt
	HTTPS bool // o visitante usa HTTPS
	Proxy bool // ha um intermediario de confianca na frente
	Agora func() time.Time
}

type site struct {
	banco   *banco.Banco
	senhas  *contas.Senhas
	tranca  *tranca
	https   bool
	proxy   bool
	paginas map[string]*template.Template
}

// Novo cria o site sobre um banco.
func Novo(b *banco.Banco, c Config) (http.Handler, error) {
	senhas, err := contas.NovasSenhas(c.Custo)
	if err != nil {
		return nil, err
	}
	s := &site{banco: b, senhas: senhas, tranca: novaTranca(c.Agora), https: c.HTTPS, proxy: c.Proxy, paginas: make(map[string]*template.Template)}
	for _, nome := range []string{"inicio", "cadastro", "entrar"} {
		s.paginas[nome], err = template.ParseFS(arquivos, "paginas/layout.html", "paginas/"+nome+".html")
		if err != nil {
			return nil, err
		}
	}
	estatico, err := fs.Sub(arquivos, "estatico")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /estatico/", http.StripPrefix("/estatico/", http.FileServerFS(estatico)))
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("GET /cadastro", s.formulario("cadastro"))
	mux.HandleFunc("POST /cadastro", s.cadastrar)
	mux.HandleFunc("GET /entrar", s.formulario("entrar"))
	mux.HandleFunc("POST /entrar", s.entrar)
	mux.HandleFunc("POST /sair", s.sair)
	mux.HandleFunc("POST /recados", s.exigeLogin(s.incluir))
	mux.HandleFunc("POST /recados/{id}/apagar", s.exigeLogin(s.apagar))
	mux.HandleFunc("POST /senha", s.exigeLogin(s.trocarSenha))
	return proteger(c.HTTPS, limitarCorpo(s.identificar(mux))), nil
}

// dados que as paginas usam.
type dados struct {
	Conta          contas.Conta
	Erro, ErroNova string
	Nome           string // do formulario
	Texto          string // do formulario
	Busca          string
	Recados        []item
	Novos, Antigos string
}

type item struct {
	mural.Recado
	PodeApagar bool
}

func (s *site) mostrar(w http.ResponseWriter, r *http.Request, status int, pagina string, d dados) {
	d.Conta = conta(r.Context())
	var b bytes.Buffer
	if err := s.paginas[pagina].ExecuteTemplate(&b, "layout.html", d); err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	b.WriteTo(w)
}

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, mural.ErrNaoExiste) {
		http.NotFound(w, r)
		return
	}
	if !errors.Is(err, context.Canceled) {
		pedidos.Logger(r.Context()).Error("falha", "erro", err)
	}
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

func endereco(busca string, pagina int) string {
	return "/?" + url.Values{"busca": {busca}, "pagina": {strconv.Itoa(pagina)}}.Encode()
}

// listar mostra a pagina inicial. d ja tem os erros do formulario.
func (s *site) listar(w http.ResponseWriter, r *http.Request, status int, d dados) {
	pagina := 1
	if texto := r.URL.Query().Get("pagina"); texto != "" {
		var err error
		if pagina, err = strconv.Atoi(texto); err != nil || pagina < 1 || pagina > 1_000_000 {
			http.NotFound(w, r)
			return
		}
	}
	d.Busca = r.URL.Query().Get("busca")
	recados, total, err := s.banco.Recados(r.Context(), d.Busca, pagina, porPagina)
	if err != nil {
		falhar(w, r, err)
		return
	}
	if pagina > 1 && len(recados) == 0 {
		http.NotFound(w, r)
		return
	}
	for _, rec := range recados {
		d.Recados = append(d.Recados, item{rec, mural.PodeApagar(conta(r.Context()), rec)})
	}
	if pagina > 1 {
		d.Novos = endereco(d.Busca, pagina-1)
	}
	if pagina*porPagina < total {
		d.Antigos = endereco(d.Busca, pagina+1)
	}
	s.mostrar(w, r, status, "inicio", d)
}

func (s *site) inicio(w http.ResponseWriter, r *http.Request) {
	s.listar(w, r, http.StatusOK, dados{})
}

func (s *site) incluir(w http.ResponseWriter, r *http.Request) {
	texto, err := mural.Validar(r.PostFormValue("texto"))
	if err != nil {
		s.listar(w, r, http.StatusUnprocessableEntity, dados{Erro: err.Error(), Texto: r.PostFormValue("texto")})
		return
	}
	if err := s.banco.IncluirRecado(r.Context(), conta(r.Context()).ID, texto); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *site) apagar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	rec, err := s.banco.Recado(r.Context(), id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	if !mural.PodeApagar(conta(r.Context()), rec) {
		http.Error(w, "este recado nao e seu", http.StatusForbidden)
		return
	}
	if err := s.banco.ApagarRecado(r.Context(), id); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
