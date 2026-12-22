package tabela_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"tabela"
)

type conta struct {
	Nome   string    `csv:"nome"`
	Saldo  float64   `csv:"saldo"`
	Desde  time.Time `csv:"desde"`
	Limite *int
	Senha  string `csv:"-"`
}

func ler(texto string) (lista []conta, erro error) {
	for c, err := range tabela.Ler[conta](strings.NewReader(texto)) {
		if err != nil {
			return lista, err
		}
		lista = append(lista, c)
	}
	return lista, nil
}

var (
	limite = 5
	dia    = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	contas = []conta{{Nome: "Ana, a primeira", Saldo: -1.5, Desde: dia, Limite: &limite}, {Nome: "Bia", Desde: dia}}
)

const arquivo = `nome,saldo,desde,Limite
"Ana, a primeira",-1.5,2026-01-02T03:04:05Z,5
Bia,0,2026-01-02T03:04:05Z,
`

func TestEscrever(t *testing.T) {
	var b strings.Builder
	if err := tabela.Escrever(&b, contas); err != nil || b.String() != arquivo {
		t.Errorf("Escrever = %v, com\n%s", err, b.String())
	}
}

func TestLer(t *testing.T) {
	if lista, err := ler(arquivo); err != nil || !reflect.DeepEqual(lista, contas) {
		t.Errorf("Ler = %+v, %v", lista, err)
	}
}

func TestOutraOrdem(t *testing.T) {
	lista, err := ler("Limite,desde,nome,saldo\n,2026-01-02T03:04:05Z,Bia,2\n")
	if err != nil || len(lista) != 1 || lista[0].Nome != "Bia" || lista[0].Saldo != 2 {
		t.Errorf("Ler = %+v, %v", lista, err)
	}
}

func TestCabecalhoErrado(t *testing.T) {
	for _, texto := range []string{"", "nome,saldo,desde\n", "nome,saldo,desde,Limite,x\n", "nome,saldo,desde,Limite,nome\n", "nome,saldo,desde,Limite,Senha\n"} {
		if _, err := ler(texto); err == nil {
			t.Errorf("Ler(%q) nao deu erro", texto)
		}
	}
}

func TestValorErrado(t *testing.T) {
	lista, err := ler(arquivo + "Leo,x,2026-01-02T03:04:05Z,\n")
	if len(lista) != 2 || err == nil || !strings.Contains(err.Error(), "linha 4") || !strings.Contains(err.Error(), "saldo") {
		t.Errorf("Ler = %d itens, %v; esperado 2 e um erro na linha 4, coluna saldo", len(lista), err)
	}
}

func TestTiposErrados(t *testing.T) {
	var b strings.Builder
	if err := tabela.Escrever(&b, []struct{ C chan int }{}); err == nil {
		t.Error("Escrever aceitou um chan")
	}
	if err := tabela.Escrever(&b, []string{"a"}); err == nil {
		t.Error("Escrever aceitou []string")
	}
}

type cheio struct{}

func (cheio) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestErroDeGravacao(t *testing.T) {
	if err := tabela.Escrever(cheio{}, contas); err == nil {
		t.Error("o erro de gravacao sumiu")
	}
}

func TestBreak(t *testing.T) {
	n := 0
	for range tabela.Ler[conta](strings.NewReader(arquivo)) {
		n++
		break
	}
	if n != 1 {
		t.Errorf("foram %d voltas; esperado 1", n)
	}
}
