package enquete_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"enquete"
)

func novo(t *testing.T) (h http.Handler, arquivo string) {
	t.Helper()
	arquivo = filepath.Join(t.TempDir(), "dados.json")
	h, err := enquete.Novo(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	return h, arquivo
}

func ver(h http.Handler, caminho string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", caminho, nil))
	return w
}

func mandar(h http.Handler, caminho string, campos ...string) *httptest.ResponseRecorder {
	v := url.Values{}
	for i := 0; i < len(campos); i += 2 {
		v.Set(campos[i], campos[i+1])
	}
	r := httptest.NewRequest("POST", caminho, strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func deve(t *testing.T, w *httptest.ResponseRecorder, status int, textos ...string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("status %d; esperado %d", w.Code, status)
	}
	for _, texto := range textos {
		if !strings.Contains(w.Body.String(), texto) {
			t.Errorf("falta %q em:\n%s", texto, w.Body.String())
		}
	}
}

func TestCriarEVotar(t *testing.T) {
	h, _ := novo(t)
	deve(t, mandar(h, "/enquetes", "pergunta", "Cor?", "opcoes", "azul\r\nverde"), 303)
	for _, cor := range []string{"azul", "azul", "verde"} {
		deve(t, mandar(h, "/enquetes/1/votos", "opcao", cor), 303)
	}
	deve(t, ver(h, "/enquetes/1"), 200, "<h1>Cor?</h1>", "azul: 2 voto(s), 67%", "verde: 1 voto(s), 33%")
}

func TestCriarComErros(t *testing.T) {
	casos := []struct{ nome, pergunta, opcoes, erro string }{
		{"sem pergunta", "", "a\nb", "informe a pergunta"},
		{"uma opcao", "P", "a", "informe de 2 a 5 opcoes"},
		{"seis opcoes", "P", "a\nb\nc\nd\ne\nf", "informe de 2 a 5 opcoes"},
		{"repetidas", "P", "a\na", "opcoes repetidas"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			h, _ := novo(t)
			deve(t, mandar(h, "/enquetes", "pergunta", c.pergunta, "opcoes", c.opcoes), 422, c.erro)
			deve(t, ver(h, "/enquetes/1"), 404)
		})
	}
}

func TestOpcaoInvalida(t *testing.T) {
	h, _ := novo(t)
	mandar(h, "/enquetes", "pergunta", "P", "opcoes", "a\nb")
	deve(t, mandar(h, "/enquetes/1/votos", "opcao", "c"), 422, "opcao invalida")
	deve(t, mandar(h, "/enquetes/2/votos", "opcao", "a"), 404)
}

func TestInicio(t *testing.T) {
	h, _ := novo(t)
	deve(t, ver(h, "/"), 200)
	deve(t, ver(h, "/nova"), 200, "<form")
	mandar(h, "/enquetes", "pergunta", "Velha", "opcoes", "a\nb")
	mandar(h, "/enquetes", "pergunta", "Nova", "opcoes", "a\nb")
	corpo := ver(h, "/").Body.String()
	if strings.Index(corpo, "Nova<") > strings.Index(corpo, "Velha<") {
		t.Error("as mais novas devem vir primeiro")
	}
}

func TestReabrir(t *testing.T) {
	h, arquivo := novo(t)
	mandar(h, "/enquetes", "pergunta", "P", "opcoes", "a\nb")
	mandar(h, "/enquetes/1/votos", "opcao", "a")
	h, err := enquete.Novo(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	deve(t, ver(h, "/enquetes/1"), 200, "a: 1 voto(s), 100%")
}

func TestCorrompido(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(arquivo, []byte("["), 0o600)
	if _, err := enquete.Novo(arquivo); err == nil {
		t.Error("um arquivo corrompido foi aceito")
	}
}
