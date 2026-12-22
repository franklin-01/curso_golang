package pedido_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"pedido"
)

// espiao faz os dois papeis e anota tudo, na ordem.
type espiao struct {
	chamadas  []string
	erroCobro error
}

func (e *espiao) Cobrar(cliente string, valor int) error {
	e.chamadas = append(e.chamadas, fmt.Sprintf("cobrar %s %d", cliente, valor))
	return e.erroCobro
}

func (e *espiao) Enviar(cliente, mensagem string) error {
	e.chamadas = append(e.chamadas, fmt.Sprintf("enviar %s %s", cliente, mensagem))
	return nil
}

func TestFechar(t *testing.T) {
	e := &espiao{}
	if err := pedido.Nova(e, e).Fechar("Ana", 50); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.chamadas, []string{"cobrar Ana 50", "enviar Ana Pago: 50"}) {
		t.Errorf("chamadas = %q", e.chamadas)
	}
}

func TestSemPagamentoNaoAvisa(t *testing.T) {
	falha := errors.New("sem conexao")
	e := &espiao{erroCobro: falha}
	if err := pedido.Nova(e, e).Fechar("Ana", 50); !errors.Is(err, falha) {
		t.Errorf("Fechar devolveu %v; esperado %v", err, falha)
	}
	if len(e.chamadas) != 1 {
		t.Errorf("nada deveria acontecer depois da falha: %q", e.chamadas)
	}
}
