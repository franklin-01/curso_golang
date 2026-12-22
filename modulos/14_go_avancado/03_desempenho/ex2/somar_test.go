package somar

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestCampos(t *testing.T) {
	for _, linha := range []string{"a;b;c", "", ";", "a;;b;", "sem separador", "ã;é"} {
		var campos []string
		for c := range Campos([]byte(linha), ';') {
			campos = append(campos, string(c))
		}
		if certo := strings.Split(linha, ";"); fmt.Sprintf("%q", campos) != fmt.Sprintf("%q", certo) {
			t.Errorf("Campos(%q) deu %q; o certo e %q", linha, campos, certo)
		}
	}
	for c := range Campos([]byte("a;b"), ';') {
		if string(c) != "a" {
			t.Errorf("depois do break, veio %q", c)
		}
		break
	}
	linha := []byte("um;dois;tres;quatro")
	if n := testing.AllocsPerRun(100, func() {
		for range Campos(linha, ';') {
		}
	}); n > 0 {
		t.Errorf("Campos fez %.0f alocacoes; o certo e nenhuma", n)
	}
}

func TestColuna(t *testing.T) {
	texto := "a;1;x\nb;-20;x\n\nc;300;x"
	if n, err := Coluna(strings.NewReader(texto), 1); n != 281 || err != nil {
		t.Errorf("Coluna(1) devolveu %d e %v; o certo e 281", n, err)
	}
	if n, err := Coluna(strings.NewReader(""), 5); n != 0 || err != nil {
		t.Errorf("de um arquivo vazio, veio %d e %v", n, err)
	}
	for coluna, linha := range map[int]string{0: "linha 1", 3: "linha 1"} {
		if _, err := Coluna(strings.NewReader(texto), coluna); err == nil || !strings.Contains(err.Error(), linha) {
			t.Errorf("Coluna(%d) devolveu o erro %v; ele precisa dizer %q", coluna, err, linha)
		}
	}
	if _, err := Coluna(strings.NewReader("1\n\nx\n"), 0); err == nil || !strings.Contains(err.Error(), "linha 3") {
		t.Errorf("com a linha 3 errada, o erro foi %v", err)
	}
	if n, err := Coluna(strings.NewReader(strings.Repeat("a", 900_000)+";7\n"), 1); n != 7 || err != nil {
		t.Errorf("com uma linha de 900 mil bytes, veio %d e %v", n, err)
	}
}

func TestAlocacoesDaColuna(t *testing.T) {
	medir := func(linhas int) float64 {
		texto := bytes.Repeat([]byte("produto;12345;loja\n"), linhas)
		return testing.AllocsPerRun(5, func() {
			if n, err := Coluna(bytes.NewReader(texto), 1); n != int64(linhas)*12345 || err != nil {
				t.Fatalf("Coluna devolveu %d e %v", n, err)
			}
		})
	}
	if poucas, muitas := medir(10), medir(50_000); muitas > poucas+3 {
		t.Errorf("com 10 linhas, foram %.0f alocacoes; com 50 mil, %.0f", poucas, muitas)
	}
}
