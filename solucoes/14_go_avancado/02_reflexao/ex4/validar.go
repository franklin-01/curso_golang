// Package validar confere structs pelas regras das etiquetas.
package validar

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Erros nos dados: do caminho do campo para a mensagem.
type Erros map[string]string

func (e Erros) Error() string {
	var linhas []string
	for _, caminho := range slices.Sorted(maps.Keys(e)) {
		linhas = append(linhas, caminho+": "+e[caminho])
	}
	return strings.Join(linhas, "\n")
}

// Validar confere uma struct, ou um ponteiro para uma.
func Validar(v any) error {
	valor := reflect.ValueOf(v)
	if valor.Kind() == reflect.Pointer {
		valor = valor.Elem()
	}
	if valor.Kind() != reflect.Struct {
		return fmt.Errorf("validar: %T nao e uma struct", v)
	}
	erros := make(Erros)
	if err := conferirStruct("", valor, erros); err != nil {
		return err
	}
	if len(erros) > 0 {
		return erros
	}
	return nil
}

func nomeDe(campo reflect.StructField) string {
	if nome, _, _ := strings.Cut(campo.Tag.Get("json"), ","); nome != "" && nome != "-" {
		return nome
	}
	return campo.Name
}

func conferirStruct(prefixo string, v reflect.Value, erros Erros) error {
	for i := range v.NumField() {
		campo := v.Type().Field(i)
		if !campo.IsExported() {
			continue
		}
		caminho := prefixo + nomeDe(campo)
		if regras := campo.Tag.Get("validar"); regras != "" {
			mensagem, err := conferirRegras(regras, v.Field(i))
			if err != nil {
				return fmt.Errorf("validar: %s.%s: %w", v.Type(), campo.Name, err)
			}
			if mensagem != "" {
				erros[caminho] = mensagem
			}
		}
		if err := entrar(caminho, v.Field(i), erros); err != nil {
			return err
		}
	}
	return nil
}

// entrar confere o que ha dentro de structs, ponteiros e slices.
func entrar(caminho string, v reflect.Value, erros Erros) error {
	switch v.Kind() {
	case reflect.Struct:
		return conferirStruct(caminho+".", v, erros)
	case reflect.Pointer:
		if !v.IsNil() {
			return entrar(caminho, v.Elem(), erros)
		}
	case reflect.Slice:
		for i := range v.Len() {
			if err := entrar(fmt.Sprintf("%s[%d]", caminho, i), v.Index(i), erros); err != nil {
				return err
			}
		}
	}
	return nil
}

// conferirRegras devolve a mensagem da primeira regra que falha. Olha
// todas, para achar as que estao mal escritas.
func conferirRegras(regras string, v reflect.Value) (string, error) {
	primeira := ""
	for regra := range strings.SplitSeq(regras, ",") {
		mensagem, err := conferirRegra(regra, v)
		if err != nil {
			return "", err
		}
		if primeira == "" {
			primeira = mensagem
		}
	}
	return primeira, nil
}

func conferirRegra(regra string, v reflect.Value) (string, error) {
	nome, valor, _ := strings.Cut(regra, "=")
	if nome == "obrigatorio" {
		if v.IsZero() {
			return "obrigatorio", nil
		}
		return "", nil
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return "", nil
		}
		v = v.Elem()
	}
	switch nome {
	case "min", "max":
		limite, err := strconv.Atoi(valor)
		if err != nil {
			return "", err
		}
		n, err := medida(v)
		if err != nil {
			return "", err
		}
		if nome == "min" && n < limite {
			return fmt.Sprintf("minimo de %d", limite), nil
		}
		if nome == "max" && n > limite {
			return fmt.Sprintf("maximo de %d", limite), nil
		}
		return "", nil
	case "um":
		if v.Kind() != reflect.String {
			return "", errors.New("a regra um so serve para string")
		}
		opcoes := strings.Split(valor, "|")
		if !slices.Contains(opcoes, v.String()) {
			return "deve ser um destes: " + strings.Join(opcoes, ", "), nil
		}
		return "", nil
	}
	return "", fmt.Errorf("regra desconhecida: %q", regra)
}

// medida devolve o numero, ou o tamanho do texto ou do slice.
func medida(v reflect.Value) (int, error) {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(v.Int()), nil
	case reflect.String:
		return utf8.RuneCountInString(v.String()), nil
	case reflect.Slice:
		return v.Len(), nil
	}
	return 0, fmt.Errorf("min e max nao servem para %s", v.Type())
}
