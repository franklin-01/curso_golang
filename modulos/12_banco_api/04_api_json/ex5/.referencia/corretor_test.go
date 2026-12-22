package trabalhos_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"trabalhos"
)

func ate(t *testing.T, oque string, f func() bool) {
	t.Helper()
	for limite := time.Now().Add(3 * time.Second); !f(); time.Sleep(time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatalf("esperei 3 segundos por: %s", oque)
		}
	}
}

func estado(s *trabalhos.Servidor, id, certo string) func() bool {
	return func() bool {
		return strings.Contains(pedir(s, "GET", "/trabalhos/"+id, "").Body.String(), `"estado":"`+certo+`"`)
	}
}

func TestCorretor(t *testing.T) {
	soltar := make(chan struct{})
	s := trabalhos.Novo(1, 2, func(ctx context.Context, texto string) (string, error) {
		switch texto {
		case "erro":
			return "", errors.New("quebrou")
		case "panic":
			panic("ops")
		case "teimoso":
			<-ctx.Done()
			return "terminei mesmo assim", nil
		case "preso":
			select {
			case <-soltar:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		return strings.ToUpper(texto), nil
	})
	confere(t, "lista vazia", pedir(s, "GET", "/trabalhos", ""), 200, `[]`)
	w := pedir(s, "POST", "/trabalhos", `{"texto":"preso"}`)
	confere(t, "POST", w, 202, `{"id":1,"estado":"esperando"}`)
	if l := w.Header().Get("Location"); l != "/trabalhos/1" {
		t.Errorf("o Location e %q", l)
	}
	ate(t, "o trabalho 1 executando", estado(s, "1", "executando"))
	confere(t, "POST 2", pedir(s, "POST", "/trabalhos", `{"texto":"ola"}`), 202, `{"id":2,"estado":"esperando"}`)
	confere(t, "POST 3", pedir(s, "POST", "/trabalhos", `{"texto":"erro"}`), 202, "")
	w = pedir(s, "POST", "/trabalhos", `{"texto":"x"}`)
	confere(t, "POST com a fila cheia", w, 503, "erro")
	if w.Header().Get("Retry-After") != "1" {
		t.Errorf("com a fila cheia, falta o Retry-After: 1")
	}
	confere(t, "GET /trabalhos", pedir(s, "GET", "/trabalhos", ""), 200, `[{"id":1,"estado":"executando"},{"id":2,"estado":"esperando"},{"id":3,"estado":"esperando"}]`)
	confere(t, "cancelar o que espera", pedir(s, "DELETE", "/trabalhos/2", ""), 204, "")
	close(soltar)
	ate(t, "o trabalho 3 falhar", estado(s, "3", "falhou"))
	confere(t, "o trabalho 1", pedir(s, "GET", "/trabalhos/1", ""), 200, `{"id":1,"estado":"pronto","resultado":"PRESO"}`)
	confere(t, "o cancelado", pedir(s, "GET", "/trabalhos/2", ""), 200, `{"id":2,"estado":"cancelado"}`)
	confere(t, "o que falhou", pedir(s, "GET", "/trabalhos/3", ""), 200, `{"id":3,"estado":"falhou","erro":"quebrou"}`)
	confere(t, "cancelar um pronto", pedir(s, "DELETE", "/trabalhos/1", ""), 409, "erro")

	pedir(s, "POST", "/trabalhos", `{"texto":"teimoso"}`)
	ate(t, "o trabalho 4 executando", estado(s, "4", "executando"))
	confere(t, "cancelar o que executa", pedir(s, "DELETE", "/trabalhos/4", ""), 204, "")
	pedir(s, "POST", "/trabalhos", `{"texto":"panic"}`)
	ate(t, "o trabalho com panic falhar", estado(s, "5", "falhou"))
	confere(t, "o teimoso", pedir(s, "GET", "/trabalhos/4", ""), 200, `{"id":4,"estado":"cancelado"}`)

	for corpo, status := range map[string]int{`{"texto":""}`: 422, `{`: 400, `{"x":1}`: 400} {
		confere(t, "POST com "+corpo, pedir(s, "POST", "/trabalhos", corpo), status, "erro")
	}
	confere(t, "GET 99", pedir(s, "GET", "/trabalhos/99", ""), 404, "erro")
	confere(t, "DELETE 99", pedir(s, "DELETE", "/trabalhos/99", ""), 404, "erro")

	pedir(s, "POST", "/trabalhos", `{"texto":"teimoso"}`)
	ate(t, "o trabalho 6 executando", estado(s, "6", "executando"))
	pedir(s, "POST", "/trabalhos", `{"texto":"na fila"}`)
	fim := make(chan struct{})
	go func() { s.Encerrar(); close(fim) }()
	select {
	case <-fim:
	case <-time.After(3 * time.Second):
		t.Fatal("Encerrar nao terminou")
	}
	confere(t, "depois de Encerrar", pedir(s, "GET", "/trabalhos/6", ""), 200, `{"id":6,"estado":"cancelado"}`)
	confere(t, "o da fila, depois de Encerrar", pedir(s, "GET", "/trabalhos/7", ""), 200, `{"id":7,"estado":"cancelado"}`)
	confere(t, "POST depois de Encerrar", pedir(s, "POST", "/trabalhos", `{"texto":"x"}`), 503, "erro")
	s.Encerrar()
}

func TestCorretorJuntos(t *testing.T) {
	s := trabalhos.Novo(3, 100, func(_ context.Context, texto string) (string, error) { return texto, nil })
	for range 5 {
		go func() {
			for range 10 {
				pedir(s, "POST", "/trabalhos", `{"texto":"a"}`)
				pedir(s, "DELETE", "/trabalhos/3", "")
				pedir(s, "GET", "/trabalhos", "")
			}
		}()
	}
	ate(t, "50 trabalhos", func() bool {
		return strings.Count(pedir(s, "GET", "/trabalhos", "").Body.String(), `"pronto"`) >= 49
	})
	s.Encerrar()
}
