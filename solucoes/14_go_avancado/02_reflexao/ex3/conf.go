// Package conf le configuracoes em texto para uma struct.
package conf

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Ler preenche a struct apontada por destino. Devolve todos os erros.
func Ler(texto string, destino any) error {
	p := reflect.ValueOf(destino)
	if p.Kind() != reflect.Pointer || p.IsNil() || p.Elem().Kind() != reflect.Struct {
		return errors.New("conf: o destino precisa ser um ponteiro para struct")
	}
	valores, erros := separar(texto)
	l := leitor{valores: valores, erros: erros}
	l.preencher("", p.Elem())
	for _, chave := range slices.Sorted(maps.Keys(l.valores)) { // sobraram
		l.erros = append(l.erros, fmt.Errorf("%s: chave desconhecida", chave))
	}
	return errors.Join(l.erros...)
}

func separar(texto string) (map[string]string, []error) {
	valores := make(map[string]string)
	var erros []error
	n := 0
	for linha := range strings.Lines(texto) {
		n++
		linha = strings.TrimSpace(linha)
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		chave, valor, ok := strings.Cut(linha, "=")
		chave = strings.TrimSpace(chave)
		if !ok || chave == "" {
			erros = append(erros, fmt.Errorf("linha %d: use chave = valor", n))
			continue
		}
		if _, repetida := valores[chave]; repetida {
			erros = append(erros, fmt.Errorf("linha %d: %s repetida", n, chave))
			continue
		}
		valores[chave] = strings.TrimSpace(valor)
	}
	return valores, erros
}

type leitor struct {
	valores map[string]string // o que ainda nao foi usado
	erros   []error
}

func (l *leitor) preencher(prefixo string, v reflect.Value) {
	for i := range v.NumField() {
		campo := v.Type().Field(i)
		etiqueta, existe := campo.Tag.Lookup("conf")
		if !existe || !campo.IsExported() {
			continue
		}
		nome, opcao, _ := strings.Cut(etiqueta, ",")
		chave := prefixo + nome
		if campo.Type.Kind() == reflect.Struct {
			l.preencher(chave+".", v.Field(i))
			continue
		}
		valor, veio := l.valores[chave]
		delete(l.valores, chave)
		if !veio {
			valor, veio = campo.Tag.Lookup("padrao")
		}
		if !veio && opcao == "obrigatorio" {
			l.erros = append(l.erros, fmt.Errorf("%s: falta este valor", chave))
			continue
		}
		if err := converter(v.Field(i), valor, veio); err != nil {
			l.erros = append(l.erros, fmt.Errorf("%s: %w", chave, err))
		}
	}
}

// converter confere o tipo sempre, mas so grava quando ha um valor.
func converter(v reflect.Value, valor string, gravar bool) error {
	var err error
	novo := reflect.New(v.Type()).Interface()
	switch p := novo.(type) {
	case *string:
		*p = valor
	case *int:
		*p, err = strconv.Atoi(valor)
	case *bool:
		*p, err = strconv.ParseBool(valor)
	case *float64:
		*p, err = strconv.ParseFloat(valor, 64)
	case *time.Duration:
		*p, err = time.ParseDuration(valor)
	case *[]string:
		if valor != "" {
			for item := range strings.SplitSeq(valor, ",") {
				*p = append(*p, strings.TrimSpace(item))
			}
		}
	default:
		return fmt.Errorf("o tipo %s nao tem suporte", v.Type())
	}
	if !gravar {
		return nil
	}
	if err != nil {
		return err
	}
	v.Set(reflect.ValueOf(novo).Elem())
	return nil
}
