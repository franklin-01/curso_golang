package enquete_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"enquete"
)

func campos(p, o string) string { return url.Values{"pergunta": {p}, "opcoes": {o}}.Encode() }

func TestCorretor(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "e.json")
	h, err := enquete.Novo(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	confere(t, "GET /nova", pedir(h, "GET", "/nova", ""), 200, `name="pergunta"`, `name="opcoes"`)
	w := pedir(h, "POST", "/enquetes", campos(" Cafe ou <cha>? ", "Cafe\r\n\r\n Cha \r\nAgua"))
	confere(t, "criar", w, 303)
	if l := w.Header().Get("Location"); l != "/enquetes/1" {
		t.Errorf("o Location e %q; o certo e /enquetes/1", l)
	}
	confere(t, "sem votos", pedir(h, "GET", "/enquetes/1", ""), 200, "<h1>Cafe ou &lt;cha&gt;?</h1>", "<li>Cafe: 0 voto(s), 0%</li>", "<li>Cha: 0 voto(s), 0%</li>", `name="opcao"`)
	for _, v := range []string{"Cafe", "Cafe", "Cha"} {
		w = pedir(h, "POST", "/enquetes/1/votos", "opcao="+v)
		confere(t, "votar", w, 303)
		if l := w.Header().Get("Location"); l != "/enquetes/1" {
			t.Errorf("depois do voto, o Location e %q", l)
		}
	}
	certo := []string{"<li>Cafe: 2 voto(s), 67%</li>", "<li>Cha: 1 voto(s), 33%</li>", "<li>Agua: 0 voto(s), 0%</li>"}
	confere(t, "resultado", pedir(h, "GET", "/enquetes/1", ""), 200, certo...)
	confere(t, "opcao invalida", pedir(h, "POST", "/enquetes/1/votos", "opcao=Suco"), 422, "opcao invalida")
	confere(t, "enquete 9", pedir(h, "GET", "/enquetes/9", ""), 404)
	confere(t, "votar na enquete 9", pedir(h, "POST", "/enquetes/9/votos", "opcao=Cafe"), 404)
	confere(t, "enquete x", pedir(h, "GET", "/enquetes/x", ""), 404)
	for _, c := range []struct{ p, o, erro string }{
		{" ", "a\nb", "informe a pergunta"}, {"P", "a\n\n", "informe de 2 a 5 opcoes"}, {"P", "a\nb\nc\nd\ne\nf", "informe de 2 a 5 opcoes"}, {"P", "a\nb\n a ", "opcoes repetidas"},
	} {
		w := pedir(h, "POST", "/enquetes", campos(c.p, c.o))
		confere(t, "criar com erro", w, 422, c.erro, "<textarea")
		if c.p == "P" && !strings.Contains(w.Body.String(), `value="P"`) {
			t.Errorf("a pergunta digitada deveria voltar no campo")
		}
	}
	confere(t, "5 opcoes", pedir(h, "POST", "/enquetes", campos("Dois", "a\nb\nc\nd\ne")), 303)

	h, err = enquete.Novo(arquivo)
	if err != nil {
		t.Fatalf("reabrir devolveu %v", err)
	}
	confere(t, "depois de reabrir", pedir(h, "GET", "/enquetes/1", ""), 200, certo...)
	if w := pedir(h, "POST", "/enquetes", campos("Tres", "a\nb")); w.Header().Get("Location") != "/enquetes/3" {
		t.Errorf("depois de reabrir, a nova enquete ficou em %q; o certo e /enquetes/3", w.Header().Get("Location"))
	}
	corpo := pedir(h, "GET", "/", "").Body.String()
	a, b := strings.Index(corpo, `<a href="/enquetes/3">Tres</a>`), strings.Index(corpo, `<a href="/enquetes/2">Dois</a>`)
	if a < 0 || b < a {
		t.Errorf("a pagina inicial deve ter as enquetes, das mais novas para as mais antigas:\n%s", corpo)
	}
}

func TestCorretorJuntos(t *testing.T) {
	h, err := enquete.Novo(filepath.Join(t.TempDir(), "e.json"))
	if err != nil {
		t.Fatal(err)
	}
	pedir(h, "POST", "/enquetes", campos("P", "a\nb"))
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() { pedir(h, "POST", "/enquetes/1/votos", "opcao=a"); pedir(h, "GET", "/enquetes/1", "") })
	}
	wg.Wait()
	confere(t, "40 votos juntos", pedir(h, "GET", "/enquetes/1", ""), 200, "<li>a: 40 voto(s), 100%</li>")
}

func TestCorretorCorrompido(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "e.json")
	os.WriteFile(arquivo, []byte("{"), 0o600)
	if _, err := enquete.Novo(arquivo); err == nil {
		t.Error("um arquivo corrompido foi aceito")
	}
}
