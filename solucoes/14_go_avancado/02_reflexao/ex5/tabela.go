// Package tabela le e escreve slices de structs em CSV.
package tabela

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"reflect"
	"strconv"
	"time"
)

// coluna liga um campo da struct a um nome no cabecalho.
type coluna struct {
	indice int
	nome   string
}

func temSuporte(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch reflect.New(t).Interface().(type) {
	case *string, *int, *int64, *float64, *bool, *time.Time:
		return true
	}
	return false
}

func colunas(t reflect.Type) ([]coluna, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("tabela: %s nao e uma struct", t)
	}
	var cols []coluna
	for i := range t.NumField() {
		campo := t.Field(i)
		etiqueta := campo.Tag.Get("csv")
		if !campo.IsExported() || etiqueta == "-" {
			continue
		}
		if !temSuporte(campo.Type) {
			return nil, fmt.Errorf("tabela: %s.%s: o tipo %s nao tem suporte", t, campo.Name, campo.Type)
		}
		if etiqueta == "" {
			etiqueta = campo.Name
		}
		cols = append(cols, coluna{i, etiqueta})
	}
	return cols, nil
}

func paraTexto(v reflect.Value) string {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	switch x := v.Interface().(type) {
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(x)
	}
}

// deTexto grava em v, que pode ser mudado, o valor escrito em s.
func deTexto(s string, v reflect.Value) error {
	if v.Kind() == reflect.Pointer {
		if s == "" {
			return nil // continua nil
		}
		v.Set(reflect.New(v.Type().Elem()))
		v = v.Elem()
	}
	var err error
	switch p := v.Addr().Interface().(type) {
	case *string:
		*p = s
	case *int:
		*p, err = strconv.Atoi(s)
	case *int64:
		*p, err = strconv.ParseInt(s, 10, 64)
	case *float64:
		*p, err = strconv.ParseFloat(s, 64)
	case *bool:
		*p, err = strconv.ParseBool(s)
	case *time.Time:
		*p, err = time.Parse(time.RFC3339, s)
	}
	return err
}

// Escrever grava um cabecalho e uma linha por item.
func Escrever[T any](w io.Writer, itens []T) error {
	cols, err := colunas(reflect.TypeFor[T]())
	if err != nil {
		return err
	}
	c := csv.NewWriter(w)
	linha := make([]string, len(cols))
	for i, col := range cols {
		linha[i] = col.nome
	}
	c.Write(linha) // os erros ficam guardados ate o c.Error
	for i := range itens {
		v := reflect.ValueOf(&itens[i]).Elem()
		for j, col := range cols {
			linha[j] = paraTexto(v.Field(col.indice))
		}
		c.Write(linha)
	}
	c.Flush()
	return c.Error()
}

// ordenar diz a que coluna de cols corresponde cada uma do cabecalho.
func ordenar(cols []coluna, cabecalho []string) ([]coluna, error) {
	porNome := make(map[string]*coluna)
	for i := range cols {
		porNome[cols[i].nome] = &cols[i]
	}
	ordem := make([]coluna, len(cabecalho))
	vistas := make(map[string]bool)
	for i, nome := range cabecalho {
		c, existe := porNome[nome]
		if !existe {
			return nil, fmt.Errorf("tabela: coluna desconhecida: %q", nome)
		}
		if vistas[nome] {
			return nil, fmt.Errorf("tabela: coluna repetida: %q", nome)
		}
		vistas[nome] = true
		ordem[i] = *c
	}
	if len(vistas) < len(cols) {
		for _, c := range cols {
			if !vistas[c.nome] {
				return nil, fmt.Errorf("tabela: falta a coluna %q", c.nome)
			}
		}
	}
	return ordem, nil
}

// Ler entrega um item por linha. Um erro encerra a sequencia.
func Ler[T any](r io.Reader) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		cols, err := colunas(reflect.TypeFor[T]())
		if err != nil {
			yield(zero, err)
			return
		}
		c := csv.NewReader(r)
		cabecalho, err := c.Read()
		if err != nil {
			yield(zero, fmt.Errorf("tabela: cabecalho: %w", err))
			return
		}
		ordem, err := ordenar(cols, cabecalho)
		if err != nil {
			yield(zero, err)
			return
		}
		for {
			item, err := lerLinha[T](c, ordem)
			if errors.Is(err, io.EOF) {
				return
			}
			if !yield(item, err) || err != nil {
				return
			}
		}
	}
}

func lerLinha[T any](c *csv.Reader, ordem []coluna) (T, error) {
	var item, zero T
	linha, err := c.Read()
	if err != nil {
		return zero, err
	}
	v := reflect.ValueOf(&item).Elem()
	for i, col := range ordem {
		if err := deTexto(linha[i], v.Field(col.indice)); err != nil {
			n, _ := c.FieldPos(i)
			return zero, fmt.Errorf("tabela: linha %d, coluna %s: %w", n, col.nome, err)
		}
	}
	return item, nil
}
