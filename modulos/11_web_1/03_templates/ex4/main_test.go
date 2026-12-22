package main

import (
	"regexp"
	"strings"
	"testing"
)

func junto(s string) string { return regexp.MustCompile(`\s*(<[^>]*>)\s*`).ReplaceAllString(s, "$1") }

func TestBoletim(t *testing.T) {
	h, err := rotas(strings.NewReader("aluno,materia,nota\nRui,Mat,4\nAna,Mat,9\nAna,His,8\nRui,His,7.5\nMaria Clara,Mat,6\n"))
	if err != nil {
		t.Fatal(err)
	}
	w := pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200)
	corpo := junto(w.Body.String())
	posicao := 0
	for _, linha := range []string{
		`<tr class="aprovado"><td><a href="/alunos/Ana">Ana</a></td><td>8.5</td></tr>`,
		`<tr class="aprovado"><td><a href="/alunos/Maria%20Clara">Maria Clara</a></td><td>6.0</td></tr>`,
		`<tr class="reprovado"><td><a href="/alunos/Rui">Rui</a></td><td>5.8</td></tr>`,
	} {
		i := strings.Index(corpo, linha)
		if i < posicao {
			t.Errorf("GET /: falta, ou esta fora de ordem, a linha:\n%s\nna pagina:\n%s", linha, corpo)
			continue
		}
		posicao = i
	}
	corpo = junto(pedir(h, "GET", "/alunos/Rui", "").Body.String())
	if !strings.Contains(corpo, "<h1>Rui</h1>") || !strings.Contains(corpo, "<li>Mat: 4.0</li><li>His: 7.5</li>") {
		t.Errorf("GET /alunos/Rui:\n%s", corpo)
	}
	confere(t, "GET /alunos/Maria%20Clara", pedir(h, "GET", "/alunos/Maria%20Clara", ""), 200, "<h1>Maria Clara</h1>")
	confere(t, "GET /alunos/Ze", pedir(h, "GET", "/alunos/Ze", ""), 404)
}

func TestErros(t *testing.T) {
	for csv, linha := range map[string]string{
		"aluno,materia,nota\nAna,Mat,9\nRui,Mat,dez\n": "linha 3",
		"aluno,materia,nota\nAna,Mat,11\n":             "linha 2",
		"aluno,materia,nota\nAna,Mat,-1\n":             "linha 2",
	} {
		if _, err := rotas(strings.NewReader(csv)); err == nil || !strings.Contains(err.Error(), linha) {
			t.Errorf("com o CSV %q, o erro foi %v; ele deve dizer %q", csv, err, linha)
		}
	}
	if _, err := rotas(strings.NewReader("aluno,materia,nota\nAna,Mat\n")); err == nil {
		t.Errorf("uma linha com colunas a menos foi aceita")
	}
}
