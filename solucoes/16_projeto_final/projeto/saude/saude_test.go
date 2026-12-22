package saude

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func pronto(t *testing.T, s *Saude, status int, certo string) time.Duration {
	t.Helper()
	w := httptest.NewRecorder()
	inicio := time.Now()
	s.Pronto(w, httptest.NewRequest("GET", "/pronto", nil))
	if w.Code != status || strings.TrimSpace(w.Body.String()) != certo {
		t.Errorf("Pronto respondeu %d e %s; o certo e %d e %s", w.Code, w.Body, status, certo)
	}
	if w.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Errorf("os cabecalhos sao %v", w.Header())
	}
	return time.Since(inicio)
}

func bom(context.Context) error { return nil }

func TestPronto(t *testing.T) {
	s := Nova(200 * time.Millisecond)
	pronto(t, s, 200, `{"itens":{},"pronto":true}`)
	s.Acrescentar("disco", bom)
	s.Acrescentar("banco", bom)
	pronto(t, s, 200, `{"itens":{"banco":"ok","disco":"ok"},"pronto":true}`)
	s.Acrescentar("api", func(context.Context) error { return errors.New("senha errada em 10.0.0.3") })
	pronto(t, s, 503, `{"itens":{"api":"falhou","banco":"ok","disco":"ok"},"pronto":false}`)
}

func TestPrazo(t *testing.T) {
	s := Nova(200 * time.Millisecond)
	s.Acrescentar("a", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() })
	s.Acrescentar("b", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() })
	s.Acrescentar("c", func(context.Context) error { time.Sleep(3 * time.Second); return nil })
	s.Acrescentar("d", bom)
	if d := pronto(t, s, 503, `{"itens":{"a":"falhou","b":"falhou","c":"falhou","d":"ok"},"pronto":false}`); d > time.Second {
		t.Errorf("com um prazo de 200ms, Pronto levou %v", d)
	}
}

func TestEncerrar(t *testing.T) {
	s := Nova(time.Second)
	vezes := 0
	s.Acrescentar("a", func(context.Context) error { vezes++; return nil })
	s.Encerrar()
	pronto(t, s, 503, `{"itens":{},"pronto":false}`)
	if vezes != 0 {
		t.Errorf("depois de Encerrar, as conferencias continuam")
	}
	w := httptest.NewRecorder()
	s.Vivo(w, httptest.NewRequest("GET", "/vivo", nil))
	if w.Code != 200 {
		t.Errorf("depois de Encerrar, Vivo respondeu %d", w.Code)
	}
}
