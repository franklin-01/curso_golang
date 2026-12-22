package caixapreta

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

type segredo string

func (segredo) LogValue() slog.Value { return slog.StringValue("oculto") }

type pessoa struct{ nome string }

func (p pessoa) LogValue() slog.Value { return slog.GroupValue(slog.String("nome", p.nome)) }

func ver(c *Caixa) string {
	s := ""
	for _, l := range c.Ultimas() {
		s += fmt.Sprintf("%s %s %v\n", l.Nivel, l.Texto, l.Campos)
	}
	return s
}

func TestCaixa(t *testing.T) {
	var b strings.Builder
	c := Nova(slog.NewTextHandler(&b, &slog.HandlerOptions{ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if a.Key == "time" && len(g) == 0 {
			return slog.Attr{}
		}
		return a
	}}), 4)
	l := slog.New(c)
	l.Debug("um", "a", 1)
	l.Info("dois", "a", 1, slog.Group("g", "b", true, slog.Group("h", "c", 2.5)), slog.Group("", "solto", "x"), slog.Attr{})
	filho := l.With("x", 1).WithGroup("pedido")
	neto1, neto2 := filho.With("y", 1), filho.With("y", 2)
	neto1.Warn("tres", "z", segredo("abc"), "quem", pessoa{"Ana"})
	neto2.Debug("quatro")
	certo := "DEBUG um map[a:1]\nINFO dois map[a:1 g.b:true g.h.c:2.5 solto:x]\nWARN tres map[pedido.quem.nome:Ana pedido.y:1 pedido.z:oculto x:1]\nDEBUG quatro map[pedido.y:2 x:1]\n"
	if s := ver(c); s != certo {
		t.Errorf("Ultimas deu\n%s\no certo e\n%s", s, certo)
	}
	if s := b.String(); s != "level=INFO msg=dois a=1 g.b=true g.h.c=2.5 solto=x\nlevel=WARN msg=tres x=1 pedido.y=1 pedido.z=oculto pedido.quem.nome=Ana\n" {
		t.Errorf("o registro normal recebeu\n%s", s)
	}
	l.WithGroup("").Info("cinco", "a", 1)
	if s := ver(c); strings.HasPrefix(s, "DEBUG um") || !strings.HasSuffix(s, "INFO cinco map[a:1]\n") || strings.Count(s, "\n") != 4 {
		t.Errorf("com maximo 4, depois da quinta, ficou\n%s", s)
	}
	antes := ver(c)
	u := c.Ultimas()
	u[0].Texto, u[1].Campos["novo"] = "mudou", "x"
	if ver(c) != antes {
		t.Errorf("mudar o que Ultimas devolveu mudou a caixa")
	}
	if c.Ultimas()[0].Hora.IsZero() {
		t.Errorf("a hora esta vazia")
	}
}

type quebrado struct{ slog.Handler }

func (quebrado) Handle(context.Context, slog.Record) error { return errors.New("disco cheio") }
func (q quebrado) WithAttrs([]slog.Attr) slog.Handler      { return q }
func (q quebrado) WithGroup(string) slog.Handler           { return q }

func TestErroEJuntos(t *testing.T) {
	c := Nova(quebrado{slog.DiscardHandler}, 2)
	r := slog.NewRecord(c0, slog.LevelError, "x", 0)
	if err := c.Handle(t.Context(), r); err != nil {
		t.Errorf("o proximo nao aceita nada, mas Handle devolveu %v", err)
	}
	c = Nova(quebrado{slog.NewTextHandler(&strings.Builder{}, nil)}, 50)
	if err := c.Handle(t.Context(), r); err == nil {
		t.Errorf("o erro do proximo sumiu")
	}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			l := slog.New(c).With("i", i)
			for range 50 {
				l.Debug("x")
				c.Ultimas()
			}
		})
	}
	wg.Wait()
	if n := len(c.Ultimas()); n != 50 {
		t.Errorf("no fim, ha %d linhas; o certo e 50", n)
	}
}
