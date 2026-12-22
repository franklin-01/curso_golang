package trabalhos_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"trabalhos"
)

func pedir(t *testing.T, s *trabalhos.Servidor, metodo, url, corpo string, status int, textos ...string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(metodo, url, strings.NewReader(corpo)))
	if w.Code != status {
		t.Errorf("%s %s: status %d; esperado %d", metodo, url, w.Code, status)
	}
	for _, texto := range textos {
		if !strings.Contains(w.Body.String(), texto) {
			t.Errorf("%s %s: falta %s em %s", metodo, url, texto, w.Body.String())
		}
	}
	return w
}

// esperar pergunta ate o trabalho chegar ao estado.
func esperar(t *testing.T, s *trabalhos.Servidor, url, estado string) {
	t.Helper()
	for limite := time.Now().Add(2 * time.Second); time.Now().Before(limite); time.Sleep(time.Millisecond) {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if strings.Contains(w.Body.String(), `"estado":"`+estado+`"`) {
			return
		}
	}
	t.Fatalf("%s nao chegou a %s", url, estado)
}

func novo(t *testing.T, fila int, f trabalhos.Executar) *trabalhos.Servidor {
	s := trabalhos.Novo(1, fila, f)
	t.Cleanup(s.Encerrar)
	return s
}

func eco(_ context.Context, texto string) (string, error) { return texto + "!", nil }

// teimoso so termina com o contexto, e devolve um resultado.
func teimoso(ctx context.Context, texto string) (string, error) {
	<-ctx.Done()
	return texto, nil
}

func TestPronto(t *testing.T) {
	s := novo(t, 1, eco)
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202, `"id":1`)
	esperar(t, s, "/trabalhos/1", "pronto")
	pedir(t, s, "GET", "/trabalhos/1", "", 200, `"resultado":"a!"`)
	pedir(t, s, "GET", "/trabalhos", "", 200, `[{"id":1`)
	pedir(t, s, "DELETE", "/trabalhos/1", "", 409)
}

func TestFalhou(t *testing.T) {
	s := novo(t, 1, func(context.Context, string) (string, error) { return "", errors.New("quebrou") })
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	esperar(t, s, "/trabalhos/1", "falhou")
	pedir(t, s, "GET", "/trabalhos/1", "", 200, `"erro":"quebrou"`)
}

func TestPanic(t *testing.T) {
	s := novo(t, 1, func(context.Context, string) (string, error) { panic("ops") })
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	esperar(t, s, "/trabalhos/1", "falhou")
}

func TestFilaCheia(t *testing.T) {
	s := novo(t, 1, teimoso)
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	esperar(t, s, "/trabalhos/1", "executando")
	pedir(t, s, "POST", "/trabalhos", `{"texto":"b"}`, 202)
	w := pedir(t, s, "POST", "/trabalhos", `{"texto":"c"}`, 503)
	if w.Header().Get("Retry-After") != "1" {
		t.Error("falta o Retry-After")
	}
}

func TestCancelarExecutando(t *testing.T) {
	acabou := make(chan struct{})
	s := novo(t, 1, func(ctx context.Context, texto string) (string, error) {
		defer close(acabou)
		return teimoso(ctx, texto)
	})
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	esperar(t, s, "/trabalhos/1", "executando")
	pedir(t, s, "DELETE", "/trabalhos/1", "", 204)
	select {
	case <-acabou:
	case <-time.After(2 * time.Second):
		t.Fatal("o contexto nao foi cancelado")
	}
	s.Encerrar()
	pedir(t, s, "GET", "/trabalhos/1", "", 200, "cancelado")
}

func TestCancelarEsperando(t *testing.T) {
	var executados []string // so o trabalhador escreve
	soltar := make(chan struct{})
	s := novo(t, 2, func(_ context.Context, texto string) (string, error) {
		executados = append(executados, texto)
		if texto == "a" {
			<-soltar
		}
		return "", nil
	})
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	esperar(t, s, "/trabalhos/1", "executando")
	pedir(t, s, "POST", "/trabalhos", `{"texto":"b"}`, 202)
	pedir(t, s, "POST", "/trabalhos", `{"texto":"c"}`, 202)
	pedir(t, s, "DELETE", "/trabalhos/2", "", 204)
	close(soltar)
	esperar(t, s, "/trabalhos/3", "pronto")
	s.Encerrar()
	if strings.Join(executados, "") != "ac" {
		t.Errorf("foram executados %v; esperado a e c", executados)
	}
}

func TestPedidosErrados(t *testing.T) {
	s := novo(t, 1, eco)
	pedir(t, s, "POST", "/trabalhos", `{"texto":""}`, 422)
	pedir(t, s, "POST", "/trabalhos", `{`, 400)
	pedir(t, s, "GET", "/trabalhos/1", "", 404)
	pedir(t, s, "DELETE", "/trabalhos/x", "", 404)
}

func TestEncerrar(t *testing.T) {
	s := trabalhos.Novo(1, 5, teimoso)
	pedir(t, s, "POST", "/trabalhos", `{"texto":"a"}`, 202)
	pedir(t, s, "POST", "/trabalhos", `{"texto":"b"}`, 202)
	s.Encerrar()
	pedir(t, s, "GET", "/trabalhos/2", "", 200, "cancelado")
	pedir(t, s, "POST", "/trabalhos", `{"texto":"c"}`, 503)
}
