// Package cliente usa a API de contatos.
package cliente

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const respostaMaxima = 1 << 20

// ErrNaoExiste indica um contato desconhecido.
var ErrNaoExiste = errors.New("contato nao existe")

// ErroAPI e uma resposta com um status inesperado.
type ErroAPI struct {
	Status   int
	Mensagem string
}

func (e *ErroAPI) Error() string {
	return fmt.Sprintf("a API respondeu %d: %s", e.Status, e.Mensagem)
}

// Contato guardado na API.
type Contato struct {
	ID    int      `json:"id"`
	Nome  string   `json:"nome"`
	Email string   `json:"email"`
	Fones []string `json:"fones"`
}

// Cliente fala com a API. Crie com Novo.
type Cliente struct {
	base string
	http *http.Client
}

// Novo cria um cliente para a API que esta em base.
func Novo(base string, h *http.Client) *Cliente {
	if h == nil {
		h = &http.Client{Timeout: 10 * time.Second}
	}
	return &Cliente{base: strings.TrimRight(base, "/"), http: h}
}

func lerErro(resp *http.Response) error {
	if resp.StatusCode == http.StatusNotFound {
		return ErrNaoExiste
	}
	var dados struct {
		Erro string `json:"erro"`
	}
	err := json.NewDecoder(io.LimitReader(resp.Body, respostaMaxima)).Decode(&dados)
	if err != nil || dados.Erro == "" {
		dados.Erro = http.StatusText(resp.StatusCode)
	}
	return &ErroAPI{Status: resp.StatusCode, Mensagem: dados.Erro}
}

func (c *Cliente) tentar(ctx context.Context, metodo, caminho string, corpo any, esperado int, destino any) error {
	var leitor io.Reader
	if corpo != nil {
		dados, err := json.Marshal(corpo)
		if err != nil {
			return err
		}
		leitor = bytes.NewReader(dados)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, c.base+caminho, leitor)
	if err != nil {
		return err
	}
	if corpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != esperado {
		return lerErro(resp)
	}
	if destino == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, respostaMaxima)).Decode(destino)
}

// fazer manda um pedido e poe a resposta em destino. O erro diz qual foi o
// pedido, menos os que a propria API devolveu.
func (c *Cliente) fazer(ctx context.Context, metodo, caminho string, corpo any, esperado int, destino any) error {
	err := c.tentar(ctx, metodo, caminho, corpo, esperado, destino)
	var api *ErroAPI
	if err == nil || errors.Is(err, ErrNaoExiste) || errors.As(err, &api) {
		return err
	}
	return fmt.Errorf("%s %s: %w", metodo, caminho, err)
}

func caminho(id int) string { return fmt.Sprintf("/contatos/%d", id) }

// Criar grava um contato novo.
func (c *Cliente) Criar(ctx context.Context, nome, email string) (Contato, error) {
	var ct Contato
	err := c.fazer(ctx, http.MethodPost, "/contatos", map[string]string{"nome": nome, "email": email}, http.StatusCreated, &ct)
	return ct, err
}

// Ver busca um contato pelo id.
func (c *Cliente) Ver(ctx context.Context, id int) (Contato, error) {
	var ct Contato
	err := c.fazer(ctx, http.MethodGet, caminho(id), nil, http.StatusOK, &ct)
	return ct, err
}

// Listar devolve os contatos que tem o texto no nome.
func (c *Cliente) Listar(ctx context.Context, busca string) ([]Contato, error) {
	var dados struct {
		Itens []Contato `json:"itens"`
	}
	err := c.fazer(ctx, http.MethodGet, "/contatos?"+url.Values{"busca": {busca}}.Encode(), nil, http.StatusOK, &dados)
	return dados.Itens, err
}

// Apagar remove um contato.
func (c *Cliente) Apagar(ctx context.Context, id int) error {
	return c.fazer(ctx, http.MethodDelete, caminho(id), nil, http.StatusNoContent, nil)
}
