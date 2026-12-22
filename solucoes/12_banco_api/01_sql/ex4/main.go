package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var nomeValido = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func inteiro(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && strconv.FormatInt(n, 10) == s // 007 nao e
}

func numero(s string) bool {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return false
	}
	return inteiro(s) || strings.ContainsAny(s, ".eE")
}

// tipo decide o tipo da coluna i.
func tipo(linhas [][]string, i int) string {
	inteiros, numeros, algum := true, true, false
	for _, l := range linhas {
		if l[i] == "" {
			continue
		}
		algum = true
		inteiros = inteiros && inteiro(l[i])
		numeros = numeros && numero(l[i])
	}
	switch {
	case algum && inteiros:
		return "INTEGER"
	case algum && numeros:
		return "REAL"
	}
	return "TEXT"
}

func valor(s, tipo string) string {
	switch {
	case s == "":
		return "NULL"
	case tipo == "TEXT":
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	return s
}

func converter(tabela string, r io.Reader) (string, error) {
	linhas, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return "", err
	}
	if len(linhas) == 0 {
		return "", errors.New("o CSV esta vazio")
	}
	nomes, dados := linhas[0], linhas[1:]
	for _, nome := range append([]string{tabela}, nomes...) {
		if !nomeValido.MatchString(nome) {
			return "", fmt.Errorf("nome invalido: %q", nome)
		}
	}
	tipos := make([]string, len(nomes))
	colunas := make([]string, len(nomes))
	for i, nome := range nomes {
		tipos[i] = tipo(dados, i)
		colunas[i] = nome + " " + tipos[i]
	}
	var sql strings.Builder
	fmt.Fprintf(&sql, "BEGIN;\nCREATE TABLE %s (%s);\n", tabela, strings.Join(colunas, ", "))
	for _, linha := range dados {
		valores := make([]string, len(linha))
		for i, v := range linha {
			valores[i] = valor(v, tipos[i])
		}
		fmt.Fprintf(&sql, "INSERT INTO %s VALUES (%s);\n", tabela, strings.Join(valores, ", "))
	}
	sql.WriteString("COMMIT;\n")
	return sql.String(), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: csv2sql tabela")
		os.Exit(2)
	}
	sql, err := converter(os.Args[1], os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	fmt.Print(sql)
}
