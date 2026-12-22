// Package web serve as paginas e a API do controle financeiro.
package web

import (
	"bytes"
	"cmp"
	"context"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/contas"
	"exemplo.com/financas/livro"
	"exemplo.com/financas/pedidos"
	"exemplo.com/financas/planilha"
)

const corpoMaximo = 10 << 10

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
	agora   func() time.Time
	paginas map[string]*template.Template
}

// Novo cria o site e a API sobre um banco.
func Novo(b *banco.Banco, c Config) (http.Handler, error) {
	senhas, err := contas.NovasSenhas(c.Custo)
	if err != nil {
		return nil, err
	}
	s := &site{banco: b, senhas: senhas, tranca: novaTranca(c.Agora), https: c.HTTPS, proxy: c.Proxy, agora: c.Agora, paginas: make(map[string]*template.Template)}
	for _, nome := range []string{"mes", "cadastro", "entrar", "conta"} {
		s.paginas[nome], err = template.New("").Funcs(template.FuncMap{"reais": livro.Reais}).ParseFS(arquivos, "paginas/layout.html", "paginas/"+nome+".html")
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
	mux.HandleFunc("GET /cadastro", s.formulario("cadastro"))
	mux.HandleFunc("POST /cadastro", s.cadastrar)
	mux.HandleFunc("GET /entrar", s.formulario("entrar"))
	mux.HandleFunc("POST /entrar", s.entrar)
	mux.HandleFunc("POST /sair", s.sair)
	mux.HandleFunc("GET /{$}", s.exigeLogin(s.mes))
	mux.HandleFunc("POST /lancamentos", s.exigeLogin(s.incluir))
	mux.HandleFunc("POST /lancamentos/{id}/apagar", s.exigeLogin(s.apagar))
	mux.HandleFunc("POST /limites", s.exigeLogin(s.limitar))
	mux.HandleFunc("GET /exportar", s.exigeLogin(s.exportar))
	mux.HandleFunc("GET /conta", s.exigeLogin(s.formulario("conta")))
	mux.HandleFunc("POST /conta", s.exigeLogin(s.trocarSenha))
	mux.HandleFunc("POST /tokens", s.exigeLogin(s.criarToken))
	mux.HandleFunc("POST /tokens/apagar", s.exigeLogin(s.apagarTokens))

	tudo := http.NewServeMux()
	tudo.Handle("/", proteger(c.HTTPS, limitarCorpo(s.identificar(mux))))
	tudo.Handle("/api/", s.api())
	return tudo, nil
}

// campos do formulario de um lancamento.
type campos struct{ Data, Descricao, Categoria, Valor, Tipo string }

// dados que as paginas usam.
type dados struct {
	Conta  contas.Conta
	Erro   string
	Nome   string // do formulario de entrar
	Token  string // recem-criado
	Campos campos

	Mes, Anterior, Seguinte livro.Mes
	Resumo                  livro.Resumo
	Lista                   []livro.Lancamento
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

func registrar(r *http.Request, err error) {
	if !errors.Is(err, context.Canceled) {
		pedidos.Logger(r.Context()).Error("falha", "erro", err)
	}
}

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, livro.ErrNaoExiste) {
		http.NotFound(w, r)
		return
	}
	registrar(r, err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

// mesDe le o mes do endereco; sem ele, o atual.
func (s *site) mesDe(r *http.Request) (livro.Mes, error) {
	return livro.LerMes(cmp.Or(r.URL.Query().Get("mes"), string(livro.MesDe(s.agora()))))
}

// mostrarMes mostra um mes inteiro. d ja tem os erros do formulario.
func (s *site) mostrarMes(w http.ResponseWriter, r *http.Request, status int, mes livro.Mes, d dados) {
	var err error
	if d.Resumo, d.Lista, err = s.banco.Resumo(r.Context(), conta(r.Context()).ID, mes); err != nil {
		falhar(w, r, err)
		return
	}
	d.Mes, d.Anterior, d.Seguinte = mes, mes.Somar(-1), mes.Somar(1)
	if d.Campos.Data == "" {
		d.Campos.Data = s.agora().Format(time.DateOnly)
	}
	s.mostrar(w, r, status, "mes", d)
}

func (s *site) mes(w http.ResponseWriter, r *http.Request) {
	mes, err := s.mesDe(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.mostrarMes(w, r, http.StatusOK, mes, dados{})
}

func (c campos) lancamento() (livro.Lancamento, error) {
	valor := strings.TrimSpace(c.Valor)
	if strings.HasPrefix(valor, "-") {
		return livro.Lancamento{}, errors.New("escreva o valor sem sinal, e escolha despesa ou receita")
	}
	switch c.Tipo {
	case "receita":
	case "despesa":
		valor = "-" + valor
	default:
		return livro.Lancamento{}, errors.New("escolha despesa ou receita")
	}
	return planilha.Interpretar(c.Data, c.Descricao, c.Categoria, valor)
}

func (s *site) incluir(w http.ResponseWriter, r *http.Request) {
	c := campos{r.PostFormValue("data"), r.PostFormValue("descricao"), r.PostFormValue("categoria"), r.PostFormValue("valor"), r.PostFormValue("tipo")}
	l, err := c.lancamento()
	if err != nil {
		s.mostrarMes(w, r, http.StatusUnprocessableEntity, livro.MesDe(s.agora()), dados{Erro: err.Error(), Campos: c})
		return
	}
	if _, err := s.banco.Incluir(r.Context(), conta(r.Context()).ID, l); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/?mes="+string(livro.MesDe(l.Data)), http.StatusSeeOther)
}

// idDe devolve 0, que nenhum lancamento tem, para um numero invalido.
func idDe(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// voltar vai para o mes do formulario, ou para o atual.
func voltar(w http.ResponseWriter, r *http.Request) {
	destino := "/"
	if mes, err := livro.LerMes(r.PostFormValue("mes")); err == nil {
		destino += "?mes=" + string(mes)
	}
	http.Redirect(w, r, destino, http.StatusSeeOther)
}

func (s *site) apagar(w http.ResponseWriter, r *http.Request) {
	if err := s.banco.Apagar(r.Context(), conta(r.Context()).ID, idDe(r)); err != nil {
		falhar(w, r, err)
		return
	}
	voltar(w, r)
}

func (s *site) limitar(w http.ResponseWriter, r *http.Request) {
	categoria, err1 := livro.ArrumarCategoria(r.PostFormValue("categoria"))
	centavos, err2 := livro.LerValor(cmp.Or(r.PostFormValue("valor"), "0"))
	if centavos < 0 {
		err2 = errors.New("o limite nao pode ser negativo")
	}
	if err := errors.Join(err1, err2); err != nil {
		s.mostrarMes(w, r, http.StatusUnprocessableEntity, livro.MesDe(s.agora()), dados{Erro: err.Error()})
		return
	}
	if err := s.banco.DefinirLimite(r.Context(), conta(r.Context()).ID, categoria, centavos); err != nil {
		falhar(w, r, err)
		return
	}
	voltar(w, r)
}

func (s *site) exportar(w http.ResponseWriter, r *http.Request) {
	mes, err := s.mesDe(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	lista, err := s.banco.Lancamentos(r.Context(), conta(r.Context()).ID, mes)
	if err != nil {
		falhar(w, r, err)
		return
	}
	slices.Reverse(lista)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="financas-`+string(mes)+`.csv"`)
	if err := planilha.Escrever(w, lista); err != nil {
		registrar(r, err)
	}
}

func (s *site) criarToken(w http.ResponseWriter, r *http.Request) {
	token, err := s.banco.CriarToken(r.Context(), conta(r.Context()).ID)
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	s.mostrar(w, r, http.StatusOK, "conta", dados{Token: token})
}

func (s *site) apagarTokens(w http.ResponseWriter, r *http.Request) {
	if err := s.banco.ApagarTokens(r.Context(), conta(r.Context()).ID); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/conta", http.StatusSeeOther)
}
