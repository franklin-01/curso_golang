// Package cliente usa a API de tarefas.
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
	"strconv"
	"strings"
	"time"

	"exemplo.com/tarefas/tarefa"
)

const respostaMaxima = 10 << 20

// Cliente fala com a API que esta em Base.
type Cliente struct {
	base string
	http *http.Client
}

// Novo cria um cliente com um prazo de 10 segundos por pedido.
func Novo(base string) *Cliente {
	return &Cliente{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Cliente) fazer(ctx context.Context, metodo, caminho string, corpo any, esperado int, destino any) error {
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
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	limitado := json.NewDecoder(io.LimitReader(resp.Body, respostaMaxima))
	if resp.StatusCode != esperado {
		var e struct {
			Erro string `json:"erro"`
		}
		if limitado.Decode(&e) != nil || e.Erro == "" {
			return fmt.Errorf("a API respondeu %s", resp.Status)
		}
		if resp.StatusCode == http.StatusNotFound {
			return tarefa.ErrNaoExiste
		}
		return errors.New(e.Erro)
	}
	if destino == nil {
		return nil
	}
	return limitado.Decode(destino)
}

func caminho(id int64) string { return fmt.Sprintf("/tarefas/%d", id) }

// Criar grava uma tarefa nova.
func (c *Cliente) Criar(ctx context.Context, titulo, prazo string, etiquetas []string) (tarefa.Tarefa, error) {
	var t tarefa.Tarefa
	corpo := map[string]any{"titulo": titulo, "prazo": prazo, "etiquetas": append([]string{}, etiquetas...)}
	err := c.fazer(ctx, http.MethodPost, "/tarefas", corpo, http.StatusCreated, &t)
	return t, err
}

// Feita marca a tarefa como feita.
func (c *Cliente) Feita(ctx context.Context, id int64) error {
	return c.fazer(ctx, http.MethodPatch, caminho(id), map[string]bool{"feita": true}, http.StatusOK, nil)
}

// Apagar remove a tarefa.
func (c *Cliente) Apagar(ctx context.Context, id int64) error {
	return c.fazer(ctx, http.MethodDelete, caminho(id), nil, http.StatusNoContent, nil)
}

// Listar percorre todas as paginas. Do filtro, usa Feita e Etiqueta.
func (c *Cliente) Listar(ctx context.Context, f tarefa.Filtro) ([]tarefa.Tarefa, error) {
	q := url.Values{"limite": {"100"}}
	if f.Feita != nil {
		q.Set("feita", strconv.FormatBool(*f.Feita))
	}
	if f.Etiqueta != "" {
		q.Set("etiqueta", f.Etiqueta)
	}
	var todas []tarefa.Tarefa
	for depois := int64(0); ; {
		q.Set("depois", strconv.FormatInt(depois, 10))
		var pagina struct {
			Itens   []tarefa.Tarefa `json:"itens"`
			Proximo int64           `json:"proximo"`
		}
		if err := c.fazer(ctx, http.MethodGet, "/tarefas?"+q.Encode(), nil, http.StatusOK, &pagina); err != nil {
			return nil, err
		}
		todas = append(todas, pagina.Itens...)
		if pagina.Proximo <= depois {
			return todas, nil
		}
		depois = pagina.Proximo
	}
}
