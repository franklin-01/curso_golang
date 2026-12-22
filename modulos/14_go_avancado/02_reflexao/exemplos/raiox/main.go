package main

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

type Reais int

type Autor struct{ Nome string }

type Livro struct {
	Titulo string `json:"titulo" validar:"obrigatorio"`
	Preco  Reais  `json:"preco"`
	Autor  Autor
	Leitor map[string]time.Time
	notas  string
}

// mostrar desce por dentro do valor, um nivel de cada vez.
func mostrar(nome string, v reflect.Value, nivel int) {
	recuo := strings.Repeat("  ", nivel)
	fmt.Printf("%s%s: tipo %s, kind %s\n", recuo, nome, v.Type(), v.Kind())
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			campo := v.Type().Field(i)
			if !campo.IsExported() {
				fmt.Printf("%s  %s: nao exportado\n", recuo, campo.Name)
				continue
			}
			if campo.Tag != "" {
				fmt.Printf("%s  (etiqueta: %s)\n", recuo, campo.Tag)
			}
			mostrar(campo.Name, v.Field(i), nivel+1)
		}
	case reflect.Pointer:
		if !v.IsNil() {
			mostrar("*"+nome, v.Elem(), nivel+1)
		}
	}
}

func main() {
	livro := Livro{Titulo: "Go", Preco: 50}
	for _, v := range []any{42, "ola", []int{1, 2}, &livro} {
		mostrar("valor", reflect.ValueOf(v), 0)
	}

	reflect.ValueOf(&livro).Elem().FieldByName("Preco").SetInt(99)
	fmt.Println("o preco mudou para", livro.Preco, "e as notas sao", len(livro.notas))
}
