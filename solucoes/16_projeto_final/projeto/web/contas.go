package web

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/contas"
)

const nomeCookie = "sessao"

func (s *site) gravarCookie(w http.ResponseWriter, codigo string, prazo int) {
	http.SetCookie(w, &http.Cookie{Name: nomeCookie, Value: codigo, Path: "/", MaxAge: prazo, HttpOnly: true, Secure: s.https, SameSite: http.SameSiteLaxMode})
}

func codigoDe(r *http.Request) string {
	c, err := r.Cookie(nomeCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

type chave int

const chaveConta chave = 0

// conta devolve quem fez o pedido, ou a conta zero.
func conta(ctx context.Context) contas.Conta {
	c, _ := ctx.Value(chaveConta).(contas.Conta)
	return c
}

// identificar poe a conta da sessao no contexto.
func (s *site) identificar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		original := r
		if codigo := codigoDe(r); codigo != "" {
			c, err := s.banco.Sessao(r.Context(), codigo)
			if err != nil && !errors.Is(err, banco.ErrSessao) {
				falhar(w, r, err)
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), chaveConta, c))
		}
		h.ServeHTTP(w, r)
		original.Pattern = r.Pattern // para o registro do pedido
	})
}

func (s *site) exigeLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if conta(r.Context()).ID == 0 {
			http.Redirect(w, r, "/entrar", http.StatusSeeOther)
			return
		}
		h(w, r)
	}
}

func (s *site) formulario(pagina string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mostrar(w, r, http.StatusOK, pagina, dados{})
	}
}

// comecarSessao troca a sessao antiga por uma nova, e vai para o inicio.
func (s *site) comecarSessao(w http.ResponseWriter, r *http.Request, id int64) {
	if err := s.banco.EncerrarSessao(r.Context(), codigoDe(r)); err != nil {
		falhar(w, r, err)
		return
	}
	codigo, err := s.banco.CriarSessao(r.Context(), id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	s.gravarCookie(w, codigo, 7*24*60*60)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// recusado diz se o erro e do visitante, e nao do programa.
func recusado(err error) bool {
	return errors.Is(err, contas.ErrNome) || errors.Is(err, contas.ErrSenha) || errors.Is(err, contas.ErrExiste) || errors.Is(err, contas.ErrLogin)
}

func (s *site) cadastrar(w http.ResponseWriter, r *http.Request) {
	nome := contas.Normalizar(r.PostFormValue("nome"))
	var c contas.Conta
	err := contas.ValidarNome(nome)
	if err == nil {
		var hash string
		if hash, err = s.senhas.Gerar(r.PostFormValue("senha")); err == nil {
			c, err = s.banco.CriarConta(r.Context(), nome, hash)
		}
	}
	if recusado(err) {
		s.mostrar(w, r, http.StatusUnprocessableEntity, "cadastro", dados{Erro: err.Error(), Nome: nome})
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	s.comecarSessao(w, r, c.ID)
}

func (s *site) conferir(ctx context.Context, nome, senha string) (contas.Conta, error) {
	c, hash, err := s.banco.Conta(ctx, nome)
	if err != nil && !errors.Is(err, contas.ErrNaoExiste) {
		return contas.Conta{}, err
	}
	return c, s.senhas.Conferir(hash, senha)
}

// ip devolve o endereco do visitante. O cabecalho so vale quando quem o
// escreveu foi o intermediario; ele acrescenta o endereco no fim.
func (s *site) ip(r *http.Request) string {
	if s.proxy {
		lista := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if ip := net.ParseIP(strings.TrimSpace(lista[len(lista)-1])); ip != nil {
			return ip.String()
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func (s *site) entrar(w http.ResponseWriter, r *http.Request) {
	nome, ip := contas.Normalizar(r.PostFormValue("nome")), s.ip(r)
	if espera := s.tranca.espera(nome, ip); espera > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(espera.Seconds()))))
		s.mostrar(w, r, http.StatusTooManyRequests, "entrar", dados{Erro: "tentativas demais; espere um pouco", Nome: nome})
		return
	}
	c, err := s.conferir(r.Context(), nome, r.PostFormValue("senha"))
	if errors.Is(err, contas.ErrLogin) {
		s.tranca.falhou(nome, ip)
		s.mostrar(w, r, http.StatusUnprocessableEntity, "entrar", dados{Erro: err.Error(), Nome: nome})
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	s.tranca.acertou(nome, ip)
	s.comecarSessao(w, r, c.ID)
}

func (s *site) sair(w http.ResponseWriter, r *http.Request) {
	if err := s.banco.EncerrarSessao(r.Context(), codigoDe(r)); err != nil {
		falhar(w, r, err)
		return
	}
	s.gravarCookie(w, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *site) trocarSenha(w http.ResponseWriter, r *http.Request) {
	c, err := s.conferir(r.Context(), conta(r.Context()).Nome, r.PostFormValue("atual"))
	if err == nil {
		var hash string
		if hash, err = s.senhas.Gerar(r.PostFormValue("nova")); err == nil {
			err = s.banco.TrocarSenha(r.Context(), c.ID, hash, codigoDe(r))
		}
	}
	if recusado(err) {
		s.mostrar(w, r, http.StatusUnprocessableEntity, "conta", dados{Erro: err.Error()})
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
