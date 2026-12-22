// Package descrever explica qualquer valor em texto.
package descrever

import (
	"fmt"
	"reflect"
)

// Descrever mostra o tipo e o conteudo de v.
func Descrever(v any) string {
	return descrever(reflect.ValueOf(v)) // complete: e o nil?
}

func descrever(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%s %d", v.Type(), v.Int())
	// complete os outros casos
	default:
		return v.Type().String()
	}
}
