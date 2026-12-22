// Package paginas percorre os produtos de uma API paginada.
package paginas

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

const respostaMaxima = 10 << 20

// Produto da API.
type Produto struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Preco int    `json:"preco"`
}

// Cliente da API que esta em Base. Limite e o tamanho de cada pagina.
type Cliente struct {
	HTTP   *http.Client
	Base   string
	Limite int
}

type pagina struct {
	Itens   []Produto `json:"itens"`
	Proximo int64     `json:"proximo"`
}

func (c Cliente) buscar(ctx context.Context, depois int64) (pagina, error) {
	q := url.Values{"limite": {strconv.Itoa(c.Limite)}}
	if depois > 0 {
		q.Set("depois", strconv.FormatInt(depois, 10))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/produtos?"+q.Encode(), nil)
	if err != nil {
		return pagina{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return pagina{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return pagina{}, fmt.Errorf("a API respondeu %s", resp.Status)
	}
	var p pagina
	if err := json.NewDecoder(io.LimitReader(resp.Body, respostaMaxima)).Decode(&p); err != nil {
		return pagina{}, fmt.Errorf("resposta invalida: %w", err)
	}
	if p.Proximo != 0 && p.Proximo <= depois {
		return pagina{}, fmt.Errorf("a API repetiu o cursor %d", p.Proximo)
	}
	return p, nil
}

// Produtos percorre todos os produtos, e pede as paginas quando precisa.
// Um erro encerra a sequencia.
func (c Cliente) Produtos(ctx context.Context) iter.Seq2[Produto, error] {
	return func(yield func(Produto, error) bool) {
		var depois int64
		for {
			p, err := c.buscar(ctx, depois)
			if err != nil {
				yield(Produto{}, err)
				return
			}
			for _, produto := range p.Itens {
				if !yield(produto, nil) {
					return
				}
			}
			if p.Proximo == 0 {
				return
			}
			depois = p.Proximo
		}
	}
}
