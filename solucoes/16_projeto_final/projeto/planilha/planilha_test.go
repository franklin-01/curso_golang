package planilha_test

import (
	"reflect"
	"strings"
	"testing"

	"exemplo.com/financas/livro"
	"exemplo.com/financas/planilha"
)

func ler(texto string) (lista []livro.Lancamento, erro error) {
	for l, err := range planilha.Ler(strings.NewReader(texto)) {
		if err != nil {
			return lista, err
		}
		lista = append(lista, l)
	}
	return lista, nil
}

const arquivo = "data;descricao;categoria;valor\n2026-03-05;\"feira; frutas\";mercado;-1.034,56\n2026-03-06;salário;trabalho;0,05\n"

func TestIdaEVolta(t *testing.T) {
	lista, err := ler(arquivo)
	if err != nil || len(lista) != 2 || lista[0].Centavos != -103456 || lista[0].Descricao != "feira; frutas" {
		t.Fatalf("Ler = %+v, %v", lista, err)
	}
	var b strings.Builder
	if err := planilha.Escrever(&b, lista); err != nil || b.String() != arquivo {
		t.Errorf("Escrever = %v, com\n%s", err, b.String())
	}
}

func TestArquivoDoWindows(t *testing.T) {
	certo, _ := ler(arquivo)
	lista, err := ler("\xef\xbb\xbf" + strings.ReplaceAll(arquivo, "\n", "\r\n"))
	if err != nil || !reflect.DeepEqual(lista, certo) {
		t.Errorf("Ler = %+v, %v", lista, err)
	}
}

func TestErrosDizemALinha(t *testing.T) {
	for _, linha := range []string{"2026-02-30;a;b;1", "2026-03-01;a;b;x", "2026-03-01;;b;1", "2026-03-01;a;b", "2026-03-01;a\"b;c;1"} {
		lista, err := ler(arquivo + linha + "\n")
		if err == nil || !strings.Contains(err.Error(), "linha 4: ") || len(lista) != 2 {
			t.Errorf("com %q, Ler = %d itens, %v; esperado um erro na linha 4", linha, len(lista), err)
		}
	}
}

func TestCabecalho(t *testing.T) {
	for _, texto := range []string{"", "data;valor\n", "2026-03-05;a;b;1\n"} {
		if _, err := ler(texto); err == nil {
			t.Errorf("Ler(%q) nao deu erro", texto)
		}
	}
}
