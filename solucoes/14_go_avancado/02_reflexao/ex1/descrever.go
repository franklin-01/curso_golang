// Package descrever explica qualquer valor em texto.
package descrever

import (
	"fmt"
	"reflect"
	"strings"
)

// Descrever mostra o tipo e o conteudo de v.
func Descrever(v any) string {
	if v == nil {
		return "nil"
	}
	return descrever(reflect.ValueOf(v))
}

func descrever(v reflect.Value) string {
	t := v.Type()
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%s %d", t, v.Int())
	case reflect.String:
		return fmt.Sprintf("%s %q", t, v.String())
	case reflect.Bool:
		return fmt.Sprintf("%s %t", t, v.Bool())
	case reflect.Slice, reflect.Array, reflect.Map:
		return fmt.Sprintf("%s com %d itens", t, v.Len())
	case reflect.Pointer:
		if v.IsNil() {
			return t.String() + " nil"
		}
		return t.String() + " -> " + descrever(v.Elem())
	case reflect.Struct:
		var campos []string
		for i := range v.NumField() {
			if campo := t.Field(i); campo.IsExported() {
				campos = append(campos, campo.Name+": "+descrever(v.Field(i)))
			}
		}
		return t.String() + " {" + strings.Join(campos, ", ") + "}"
	default:
		return t.String()
	}
}
