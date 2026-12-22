// Package busca acha produtos por varios filtros.
package busca

import (
	"database/sql"
	"fmt"
	"strings"
)

// So estes textos entram no comando; o resto vai com ?.
var ordens = map[string]string{
	"":       "nome",
	"nome":   "nome",
	"preco":  "preco, nome",
	"-preco": "preco DESC, nome",
}

// montar devolve o comando e os valores de cada ?.
func montar(f Filtro) (string, []any, error) {
	ordem, ok := ordens[f.Ordem]
	if !ok {
		return "", nil, fmt.Errorf("ordem invalida: %q", f.Ordem)
	}
	var condicoes []string
	var valores []any
	incluir := func(condicao string, v ...any) {
		condicoes = append(condicoes, condicao)
		valores = append(valores, v...)
	}
	if f.Nome != "" {
		incluir("instr(nome, ?) > 0", f.Nome)
	}
	if f.Minimo != nil {
		incluir("preco >= ?", *f.Minimo)
	}
	if f.Maximo != nil {
		incluir("preco <= ?", *f.Maximo)
	}
	if n := len(f.Categorias); n > 0 {
		var v []any
		for _, c := range f.Categorias {
			v = append(v, c)
		}
		incluir("categoria IN ("+strings.Repeat("?, ", n-1)+"?)", v...)
	}
	if f.SemCategoria {
		incluir("categoria IS NULL")
	}
	comando := "SELECT id, nome, COALESCE(categoria, ''), preco FROM produtos"
	if len(condicoes) > 0 {
		comando += " WHERE " + strings.Join(condicoes, " AND ")
	}
	comando += " ORDER BY " + ordem
	if f.Limite > 0 {
		comando += " LIMIT ?"
		valores = append(valores, f.Limite)
	}
	return comando, valores, nil
}

// Buscar devolve os produtos que passam por todos os filtros.
func Buscar(db *sql.DB, f Filtro) ([]Produto, error) {
	comando, valores, err := montar(f)
	if err != nil {
		return nil, err
	}
	linhas, err := db.Query(comando, valores...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Produto
	for linhas.Next() {
		var p Produto
		if err := linhas.Scan(&p.ID, &p.Nome, &p.Categoria, &p.Preco); err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, linhas.Err()
}
