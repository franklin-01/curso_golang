package banco_test

import (
	"errors"
	"iter"
	"testing"
	"time"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/livro"
)

func lanc(data, descricao, categoria string, centavos int64) livro.Lancamento {
	d, err := time.Parse(time.DateOnly, data)
	if err != nil {
		panic(err)
	}
	return livro.Lancamento{Data: d, Descricao: descricao, Categoria: categoria, Centavos: centavos}
}

func (b *bancada) incluir(conta int64, l livro.Lancamento) livro.Lancamento {
	b.t.Helper()
	l, err := b.Incluir(b.t.Context(), conta, l)
	if err != nil {
		b.t.Fatal(err)
	}
	return l
}

// tem confere quantos lancamentos ha no mes.
func (b *bancada) tem(conta int64, mes livro.Mes, certo int) []livro.Lancamento {
	b.t.Helper()
	lista, err := b.Lancamentos(b.t.Context(), conta, mes)
	if err != nil || len(lista) != certo {
		b.t.Errorf("em %s ha %d lancamentos, %v; esperado %d", mes, len(lista), err, certo)
	}
	return lista
}

func TestMes(t *testing.T) {
	b := nova(t)
	b.incluir(b.ana.ID, lanc("2026-02-28", "a", "x", -1))
	primeiro := b.incluir(b.ana.ID, lanc("2026-03-01", "b", "x", -1))
	ultimo := b.incluir(b.ana.ID, lanc("2026-03-31", "c", "x", 1))
	b.incluir(b.ana.ID, lanc("2026-04-01", "d", "x", -1))
	b.incluir(b.bia.ID, lanc("2026-03-10", "e", "x", -1))
	if l := b.tem(b.ana.ID, "2026-03", 2); l[0] != ultimo || l[1] != primeiro {
		t.Errorf("veio %+v", l)
	}
}

func TestApagarSoODaConta(t *testing.T) {
	b := nova(t)
	l := b.incluir(b.ana.ID, lanc("2026-03-01", "a", "x", -1))
	if err := b.Apagar(t.Context(), b.bia.ID, l.ID); !errors.Is(err, livro.ErrNaoExiste) {
		t.Errorf("a bia apagou um da ana: %v", err)
	}
	b.tem(b.ana.ID, "2026-03", 1)
	if err := b.Apagar(t.Context(), b.ana.ID, l.ID); err != nil {
		t.Error(err)
	}
	b.tem(b.ana.ID, "2026-03", 0)
}

func sequencia(erro error, lista ...livro.Lancamento) iter.Seq2[livro.Lancamento, error] {
	return func(yield func(livro.Lancamento, error) bool) {
		for _, l := range lista {
			if !yield(l, nil) {
				return
			}
		}
		if erro != nil {
			yield(livro.Lancamento{}, erro)
		}
	}
}

func (b *bancada) importar(novos, repetidos int, lista ...livro.Lancamento) {
	b.t.Helper()
	n, r, err := b.Importar(b.t.Context(), b.ana.ID, sequencia(nil, lista...))
	if n != novos || r != repetidos || err != nil {
		b.t.Errorf("Importar = %d, %d, %v; esperado %d, %d", n, r, err, novos, repetidos)
	}
}

func TestImportarSemRepetir(t *testing.T) {
	b := nova(t)
	cafe, pao := lanc("2026-03-01", "cafe", "lazer", -700), lanc("2026-03-01", "pao", "mercado", -500)
	b.incluir(b.bia.ID, cafe)
	b.importar(3, 0, cafe, pao, cafe)
	b.importar(0, 3, cafe, pao, cafe)
	b.importar(0, 1, cafe)
	b.importar(1, 2, cafe, cafe, cafe)
	b.tem(b.ana.ID, "2026-03", 4)
}

func TestImportarTudoOuNada(t *testing.T) {
	b, ruim := nova(t), errors.New("linha 3")
	n, r, err := b.Importar(t.Context(), b.ana.ID, sequencia(ruim, lanc("2026-03-01", "a", "x", -1)))
	if n != 0 || r != 0 || !errors.Is(err, ruim) {
		t.Errorf("Importar = %d, %d, %v", n, r, err)
	}
	b.tem(b.ana.ID, "2026-03", 0)
}

func TestLimites(t *testing.T) {
	b := nova(t)
	b.incluir(b.ana.ID, lanc("2026-03-01", "a", "casa", -500))
	limite := func(conta int64, centavos, certo int64) {
		t.Helper()
		if err := b.DefinirLimite(t.Context(), conta, "casa", centavos); err != nil {
			t.Fatal(err)
		}
		r, lista, err := b.Resumo(t.Context(), b.ana.ID, "2026-03")
		if err != nil || len(lista) != 1 || len(r.Gastos) != 1 || r.Gastos[0].Limite != certo {
			t.Errorf("Resumo = %+v, %v; esperado o limite %d", r, err, certo)
		}
	}
	limite(b.ana.ID, 400, 400)
	limite(b.ana.ID, 600, 600)
	limite(b.bia.ID, 1, 600)
	limite(b.ana.ID, 0, 0)
}

func TestTokens(t *testing.T) {
	b := nova(t)
	token, err := b.CriarToken(t.Context(), b.ana.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := b.ContaDoToken(t.Context(), token); c != b.ana || err != nil {
		t.Errorf("ContaDoToken = %+v, %v", c, err)
	}
	if err := errors.Join(b.ApagarTokens(t.Context(), b.bia.ID), b.ApagarTokens(t.Context(), b.ana.ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ContaDoToken(t.Context(), token); !errors.Is(err, banco.ErrToken) {
		t.Errorf("depois de apagar, ContaDoToken = %v", err)
	}
}
