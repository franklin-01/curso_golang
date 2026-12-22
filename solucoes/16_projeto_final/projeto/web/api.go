package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/livro"
)

// lancamentoJSON e a forma de um lancamento na API.
type lancamentoJSON struct {
	ID        int64  `json:"id"`
	Data      string `json:"data"`
	Descricao string `json:"descricao"`
	Categoria string `json:"categoria"`
	Centavos  int64  `json:"centavos"`
}

func paraJSON(l livro.Lancamento) lancamentoJSON {
	return lancamentoJSON{l.ID, l.Data.Format(time.DateOnly), l.Descricao, l.Categoria, l.Centavos}
}

type gastoJSON struct {
	Categoria string `json:"categoria"`
	Centavos  int64  `json:"centavos"`
	Limite    int64  `json:"limite"`
}

type resumoJSON struct {
	Receitas int64       `json:"receitas"`
	Despesas int64       `json:"despesas"`
	Saldo    int64       `json:"saldo"`
	Gastos   []gastoJSON `json:"gastos"`
}

func responder(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func recusar(w http.ResponseWriter, status int, texto string) {
	responder(w, status, map[string]string{"erro": texto})
}

func falharAPI(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, livro.ErrNaoExiste) {
		recusar(w, http.StatusNotFound, err.Error())
		return
	}
	registrar(r, err)
	recusar(w, http.StatusInternalServerError, "erro interno")
}

// daConta recebe tambem o ID de quem tem o token.
type daConta func(w http.ResponseWriter, r *http.Request, conta int64)

func (s *site) comToken(h daConta) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		c, err := s.banco.ContaDoToken(r.Context(), token)
		if errors.Is(err, banco.ErrToken) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			recusar(w, http.StatusUnauthorized, err.Error())
			return
		}
		if err != nil {
			falharAPI(w, r, err)
			return
		}
		h(w, r, c.ID)
	}
}

func (s *site) api() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/lancamentos", s.comToken(s.apiListar))
	mux.HandleFunc("POST /api/lancamentos", s.comToken(s.apiIncluir))
	mux.HandleFunc("DELETE /api/lancamentos/{id}", s.comToken(s.apiApagar))
	mux.HandleFunc("GET /api/resumo", s.comToken(s.apiResumo))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		recusar(w, http.StatusNotFound, "endereco desconhecido")
	})
	return mux
}

func (s *site) apiListar(w http.ResponseWriter, r *http.Request, conta int64) {
	mes, err := s.mesDe(r)
	if err != nil {
		recusar(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lista, err := s.banco.Lancamentos(r.Context(), conta, mes)
	if err != nil {
		falharAPI(w, r, err)
		return
	}
	itens := make([]lancamentoJSON, 0, len(lista)) // [] e nao null
	for _, l := range lista {
		itens = append(itens, paraJSON(l))
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens})
}

func (s *site) apiResumo(w http.ResponseWriter, r *http.Request, conta int64) {
	mes, err := s.mesDe(r)
	if err != nil {
		recusar(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	resumo, _, err := s.banco.Resumo(r.Context(), conta, mes)
	if err != nil {
		falharAPI(w, r, err)
		return
	}
	gastos := make([]gastoJSON, 0, len(resumo.Gastos))
	for _, g := range resumo.Gastos {
		gastos = append(gastos, gastoJSON(g))
	}
	responder(w, http.StatusOK, resumoJSON{resumo.Receitas, resumo.Despesas, resumo.Saldo(), gastos})
}

func (s *site) apiIncluir(w http.ResponseWriter, r *http.Request, conta int64) {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaximo))
	d.DisallowUnknownFields()
	var j lancamentoJSON
	if err := d.Decode(&j); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			recusar(w, http.StatusRequestEntityTooLarge, "o pedido e grande demais")
			return
		}
		recusar(w, http.StatusBadRequest, "o corpo precisa ser um lancamento em JSON")
		return
	}
	data, err := time.Parse(time.DateOnly, j.Data)
	if err != nil {
		recusar(w, http.StatusUnprocessableEntity, "a data precisa ser AAAA-MM-DD")
		return
	}
	l, err := livro.Lancamento{Data: data, Descricao: j.Descricao, Categoria: j.Categoria, Centavos: j.Centavos}.Validar()
	if err != nil {
		recusar(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if l, err = s.banco.Incluir(r.Context(), conta, l); err != nil {
		falharAPI(w, r, err)
		return
	}
	responder(w, http.StatusCreated, paraJSON(l))
}

func (s *site) apiApagar(w http.ResponseWriter, r *http.Request, conta int64) {
	if err := s.banco.Apagar(r.Context(), conta, idDe(r)); err != nil {
		falharAPI(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
