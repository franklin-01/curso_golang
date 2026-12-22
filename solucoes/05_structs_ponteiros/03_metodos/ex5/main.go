package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	primeiraHora = 10
	horaExtra    = 4
)

type Vaga struct {
	Placa   string
	Entrada int
}

type Estacionamento struct {
	vagas    []Vaga
	recebido int
}

func NovoEstacionamento(vagas int) *Estacionamento {
	return &Estacionamento{vagas: make([]Vaga, vagas)}
}

// procurar devolve o indice da vaga, ou -1. A placa "" acha a primeira
// vaga livre.
func (e *Estacionamento) procurar(placa string) int {
	for i, v := range e.vagas {
		if v.Placa == placa {
			return i
		}
	}
	return -1
}

func (e *Estacionamento) Entrar(placa string, hora int) string {
	if e.procurar(placa) != -1 {
		return placa + " ja esta estacionado"
	}
	i := e.procurar("")
	if i == -1 {
		return "Lotado"
	}
	e.vagas[i] = Vaga{Placa: placa, Entrada: hora}
	return fmt.Sprintf("%s na vaga %d", placa, i+1)
}

func (e *Estacionamento) Sair(placa string, hora int) string {
	i := e.procurar(placa)
	if i == -1 {
		return placa + " nao encontrado"
	}
	horas := hora - e.vagas[i].Entrada
	if horas < 0 {
		return "Hora invalida"
	}
	valor := primeiraHora
	if horas > 1 {
		valor += (horas - 1) * horaExtra
	}
	e.recebido += valor
	e.vagas[i] = Vaga{}
	return fmt.Sprintf("%s pagou %d", placa, valor)
}

func (e *Estacionamento) Mapa() string {
	var linhas []string
	for i, v := range e.vagas {
		placa := v.Placa
		if placa == "" {
			placa = "livre"
		}
		linhas = append(linhas, fmt.Sprintf("%d: %s", i+1, placa))
	}
	return strings.Join(linhas, "\n")
}

func (e *Estacionamento) Recebido() int {
	return e.recebido
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	leitor.Scan()
	vagas, _ := strconv.Atoi(strings.TrimSpace(leitor.Text()))
	patio := NovoEstacionamento(vagas)

	for leitor.Scan() {
		p := strings.Fields(leitor.Text())
		if len(p) == 1 && p[0] == "mapa" {
			fmt.Println(patio.Mapa())
			continue
		}
		if len(p) != 3 {
			fmt.Println("Comando invalido")
			continue
		}
		hora, _ := strconv.Atoi(p[2])
		switch p[0] {
		case "entrar":
			fmt.Println(patio.Entrar(p[1], hora))
		case "sair":
			fmt.Println(patio.Sair(p[1], hora))
		default:
			fmt.Println("Comando invalido")
		}
	}
	fmt.Println("Recebido:", patio.Recebido())
}
