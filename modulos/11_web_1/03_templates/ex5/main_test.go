package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

var link = regexp.MustCompile(`<li><a href="/posts/([^"]*)">([^<]*)</a> \(([0-9/]*)\)</li>`)

func lista(corpo string) string {
	var r []string
	for _, m := range link.FindAllStringSubmatch(corpo, -1) {
		r = append(r, strings.Join(m[1:], "|"))
	}
	return strings.Join(r, " ")
}

func pasta() fstest.MapFS {
	fs := fstest.MapFS{"leia-me.txt": {Data: []byte("nada")}, "2026-01-01-x.md": {Data: []byte("nada")}, "rascunho-2026-01-01-y.txt": {}}
	for i := range 7 {
		fs[fmt.Sprintf("2026-01-1%d-t%d.txt", i, i)] = &fstest.MapFile{Data: []byte(fmt.Sprintf("Titulo %d\n\nTexto um <b>.\ncontinua\n\nTexto dois %d.\n", i, i%2))}
	}
	return fs
}

func TestBlog(t *testing.T) {
	h, err := novoBlog(pasta())
	if err != nil {
		t.Fatal(err)
	}
	for url, certo := range map[string]string{
		"/":                        "t6|Titulo 6|16/01/2026 t5|Titulo 5|15/01/2026 t4|Titulo 4|14/01/2026",
		"/?pagina=3":               "t0|Titulo 0|10/01/2026",
		"/?busca=titulo+2":         "t2|Titulo 2|12/01/2026",
		"/?busca=DOIS+0.&pagina=2": "t0|Titulo 0|10/01/2026",
	} {
		w := pedir(h, "GET", url, "")
		confere(t, "GET "+url, w, 200)
		if r := lista(w.Body.String()); r != certo {
			t.Errorf("GET %s: os textos foram %q; o certo e %q", url, r, certo)
		}
	}
	links := func(url string, novos, antigos string) {
		t.Helper()
		corpo := pedir(h, "GET", url, "").Body.String()
		for texto, destino := range map[string]string{"mais novos": novos, "mais antigos": antigos} {
			completo := fmt.Sprintf(`<a href="%s">%s</a>`, destino, texto)
			if destino == "" && strings.Contains(corpo, texto) {
				t.Errorf("GET %s: nao deveria haver o link %q", url, texto)
			}
			if destino != "" && !strings.Contains(corpo, completo) {
				t.Errorf("GET %s: falta %s em:\n%s", url, completo, corpo)
			}
		}
	}
	links("/", "", "/?pagina=2")
	links("/?pagina=2", "/?pagina=1", "/?pagina=3")
	links("/?pagina=3", "/?pagina=2", "")
	links("/?busca=dois+0", "", "/?busca=dois&#43;0&amp;pagina=2")
	for _, url := range []string{"/?pagina=0", "/?pagina=4", "/?pagina=x", "/posts/nada", "/xyz"} {
		confere(t, "GET "+url, pedir(h, "GET", url, ""), 404)
	}
	w := pedir(h, "GET", "/posts/t1", "")
	confere(t, "GET /posts/t1", w, 200, "<h1>Titulo 1</h1>", "11/01/2026", "Texto um &lt;b&gt;.", "<p>Texto dois 1.</p>")
	if n := strings.Count(w.Body.String(), "<p>Texto"); n != 2 {
		t.Errorf("GET /posts/t1: ha %d paragrafos; o certo e 2", n)
	}
	confere(t, "busca sem resultado", pedir(h, "GET", "/?busca=zzz", ""), 200, "<p>Nenhum texto.</p>")
}

func TestErros(t *testing.T) {
	for nome, texto := range map[string]string{"2026-02-30-a.txt": "T\n\nx", "2026-02-20-b.txt": "\n\nx"} {
		if _, err := novoBlog(fstest.MapFS{nome: {Data: []byte(texto)}}); err == nil || !strings.Contains(err.Error(), nome) {
			t.Errorf("com o arquivo %s, o erro foi %v; ele deve citar o arquivo", nome, err)
		}
	}
	h, err := novoBlog(fstest.MapFS{"2026-01-01-b.txt": {Data: []byte("B\n\nx")}, "2026-01-01-a.txt": {Data: []byte("A")}})
	if err != nil {
		t.Fatal(err)
	}
	if r := lista(pedir(h, "GET", "/", "").Body.String()); r != "a|A|01/01/2026 b|B|01/01/2026" {
		t.Errorf("no mesmo dia, a ordem foi %q", r)
	}
	h, err = novoBlog(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	confere(t, "blog vazio", pedir(h, "GET", "/", ""), 200, "<p>Nenhum texto.</p>")
}
