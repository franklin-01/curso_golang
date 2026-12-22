package lembrete_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"lembrete"
)

var errSinal = errors.New("sem sinal")

type espiao struct {
	avisos []string
	falhas map[string]error
}

func (e *espiao) Avisar(telefone, mensagem string) error {
	e.avisos = append(e.avisos, telefone+"|"+mensagem)
	return e.falhas[telefone]
}

func consultas() []lembrete.Consulta {
	return []lembrete.Consulta{
		{Paciente: "Ana", Telefone: "1", Data: "2026-03-10", Hora: "09:00"},
		{Paciente: "Rui", Telefone: "2", Data: "2026-03-11", Hora: "10:00"},
		{Paciente: "Bia", Telefone: "3", Data: "2026-03-10", Hora: "14:30"},
	}
}

func TestSoAData(t *testing.T) {
	e := &espiao{}
	n, err := lembrete.Enviar(e, consultas(), "2026-03-10")
	if n != 2 || err != nil {
		t.Errorf("Enviar = %d, %v; esperado 2, nil", n, err)
	}
	esperado := []string{"1|Consulta amanha as 09:00", "3|Consulta amanha as 14:30"}
	if !slices.Equal(e.avisos, esperado) {
		t.Errorf("avisos = %q; esperado %q", e.avisos, esperado)
	}
}

func TestNinguem(t *testing.T) {
	e := &espiao{}
	if n, err := lembrete.Enviar(e, consultas(), "2030-01-01"); n != 0 || err != nil || len(e.avisos) != 0 {
		t.Errorf("Enviar = %d, %v, com os avisos %q; esperado nada", n, err, e.avisos)
	}
}

func TestContinuaDepoisDaFalha(t *testing.T) {
	e := &espiao{falhas: map[string]error{"1": errSinal}}
	n, err := lembrete.Enviar(e, consultas(), "2026-03-10")
	if n != 1 || len(e.avisos) != 2 {
		t.Errorf("Enviar = %d, com %d avisos; esperado 1 e 2", n, len(e.avisos))
	}
	if !errors.Is(err, errSinal) {
		t.Errorf("o erro foi %v; esperado %v", err, errSinal)
	}
}

func TestTodosOsErros(t *testing.T) {
	e := &espiao{falhas: map[string]error{"1": errSinal, "3": errSinal}}
	_, err := lembrete.Enviar(e, consultas(), "2026-03-10")
	if err == nil || !strings.Contains(err.Error(), "Ana: sem sinal") || !strings.Contains(err.Error(), "Bia: sem sinal") {
		t.Errorf("o erro foi %v; esperado Ana e Bia", err)
	}
}
