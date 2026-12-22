package main

import "fmt"

const limiteSMS = 10

type Avisador interface {
	Avisar(mensagem string) string
}

type Email struct{ Endereco string }

func (e Email) Avisar(mensagem string) string {
	return fmt.Sprintf("Email para %s: %s", e.Endereco, mensagem)
}

type SMS struct{ Numero string }

func (s SMS) Avisar(mensagem string) string {
	letras := []rune(mensagem)
	if len(letras) > limiteSMS {
		letras = letras[:limiteSMS]
	}
	return fmt.Sprintf("SMS para %s: %s", s.Numero, string(letras))
}

func avisarTodos(lista []Avisador, mensagem string) []string {
	var enviados []string
	for _, a := range lista {
		enviados = append(enviados, a.Avisar(mensagem))
	}
	return enviados
}

func main() {
	lista := []Avisador{Email{Endereco: "ana@x.com"}, SMS{Numero: "9999"}}
	for _, texto := range avisarTodos(lista, "Reuniao as 10h") {
		fmt.Println(texto)
	}
}
