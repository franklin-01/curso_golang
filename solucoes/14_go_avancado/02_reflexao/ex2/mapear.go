// Package mapear converte structs em maps, e de volta.
package mapear

import (
	"errors"
	"fmt"
	"reflect"
)

// chaveDe devolve o nome do campo no map, ou "" se ele fica de fora.
func chaveDe(campo reflect.StructField) string {
	etiqueta := campo.Tag.Get("mapa")
	if !campo.IsExported() || etiqueta == "-" {
		return ""
	}
	if etiqueta == "" {
		return campo.Name
	}
	return etiqueta
}

// ParaMap devolve os campos exportados de uma struct.
func ParaMap(v any) (map[string]any, error) {
	valor := reflect.ValueOf(v)
	if valor.Kind() == reflect.Pointer {
		valor = valor.Elem() // de um ponteiro nil, da um valor invalido
	}
	if valor.Kind() != reflect.Struct {
		return nil, fmt.Errorf("mapear: %T nao e uma struct", v)
	}
	m := make(map[string]any)
	for i := range valor.NumField() {
		if chave := chaveDe(valor.Type().Field(i)); chave != "" {
			m[chave] = valor.Field(i).Interface()
		}
	}
	return m, nil
}

// DeMap preenche a struct apontada por destino. Com um erro, nada muda.
func DeMap(m map[string]any, destino any) error {
	p := reflect.ValueOf(destino)
	if p.Kind() != reflect.Pointer || p.IsNil() || p.Elem().Kind() != reflect.Struct {
		return errors.New("mapear: o destino precisa ser um ponteiro para struct")
	}
	original := p.Elem()
	copia := reflect.New(original.Type()).Elem()
	copia.Set(original)

	campos := make(map[string]reflect.Value)
	for i := range copia.NumField() {
		if chave := chaveDe(copia.Type().Field(i)); chave != "" {
			campos[chave] = copia.Field(i)
		}
	}
	for chave, valor := range m {
		campo, existe := campos[chave]
		if !existe {
			return fmt.Errorf("mapear: chave desconhecida: %s", chave)
		}
		if reflect.TypeOf(valor) != campo.Type() {
			return fmt.Errorf("mapear: %s precisa ser %s, e nao %T", chave, campo.Type(), valor)
		}
		campo.Set(reflect.ValueOf(valor))
	}
	original.Set(copia)
	return nil
}
