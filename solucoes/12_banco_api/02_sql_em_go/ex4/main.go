package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var errUso = errors.New("uso: gastos [-banco arquivo] novo|mes|resumo|apagar ...")

func usoErrado(formato string, valores ...any) error {
	return fmt.Errorf("%w\n%w", fmt.Errorf(formato, valores...), errUso)
}

// lerValor converte 52,90 ou 52.9 em centavos.
func lerValor(s string) (int, error) {
	inteiros, decimais, tem := strings.Cut(strings.Replace(s, ".", ",", 1), ",")
	if tem && (len(decimais) < 1 || len(decimais) > 2) {
		return 0, usoErrado("valor invalido: %q", s)
	}
	n, err := strconv.ParseUint(inteiros+(decimais + "00")[:2], 10, 40)
	if err != nil || n == 0 || inteiros == "" {
		return 0, usoErrado("valor invalido: %q", s)
	}
	return int(n), nil
}

func formatar(centavos int) string { return fmt.Sprintf("%d,%02d", centavos/100, centavos%100) }

func abrir(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS gastos (
		id        INTEGER PRIMARY KEY,
		dia       TEXT    NOT NULL,
		categoria TEXT    NOT NULL,
		centavos  INTEGER NOT NULL CHECK (centavos > 0),
		descricao TEXT
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func novo(db *sql.DB, args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("novo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dia := fs.String("dia", time.Now().Format(time.DateOnly), "dia do gasto")
	if err := fs.Parse(args); err != nil {
		return usoErrado("%v", err)
	}
	if _, err := time.Parse(time.DateOnly, *dia); err != nil {
		return usoErrado("dia invalido: %q", *dia)
	}
	if fs.NArg() < 2 {
		return usoErrado("informe a categoria e o valor")
	}
	valor, err := lerValor(fs.Arg(1))
	if err != nil {
		return err
	}
	var descricao *string
	if d := strings.Join(fs.Args()[2:], " "); d != "" {
		descricao = &d
	}
	r, err := db.Exec("INSERT INTO gastos (dia, categoria, centavos, descricao) VALUES (?, ?, ?, ?)", *dia, fs.Arg(0), valor, descricao)
	if err != nil {
		return err
	}
	id, err := r.LastInsertId()
	if err != nil {
		return err
	}
	fmt.Fprintf(saida, "gasto %d gravado\n", id)
	return nil
}

func lerMes(args []string) (string, error) {
	if len(args) != 1 {
		return "", usoErrado("informe o mes, como 2026-03")
	}
	if _, err := time.Parse("2006-01", args[0]); err != nil {
		return "", usoErrado("mes invalido: %q", args[0])
	}
	return args[0] + "-%", nil
}

func mes(db *sql.DB, args []string, saida io.Writer) error {
	padrao, err := lerMes(args)
	if err != nil {
		return err
	}
	linhas, err := db.Query("SELECT id, dia, categoria, centavos, COALESCE(descricao, '') FROM gastos WHERE dia LIKE ? ORDER BY dia, id", padrao)
	if err != nil {
		return err
	}
	defer linhas.Close()
	total := 0
	for linhas.Next() {
		var id, centavos int
		var dia, categoria, descricao string
		if err := linhas.Scan(&id, &dia, &categoria, &centavos, &descricao); err != nil {
			return err
		}
		total += centavos
		linha := fmt.Sprintf("%d  %s  %-10s  %8s  %s", id, dia, categoria, formatar(centavos), descricao)
		fmt.Fprintln(saida, strings.TrimRight(linha, " "))
	}
	if err := linhas.Err(); err != nil {
		return err
	}
	if total == 0 {
		fmt.Fprintln(saida, "nenhum gasto")
		return nil
	}
	fmt.Fprintln(saida, "total:", formatar(total))
	return nil
}

func resumo(db *sql.DB, args []string, saida io.Writer) error {
	padrao, err := lerMes(args)
	if err != nil {
		return err
	}
	linhas, err := db.Query(`SELECT categoria, SUM(centavos) AS total, COUNT(*) FROM gastos
		WHERE dia LIKE ? GROUP BY categoria ORDER BY total DESC, categoria`, padrao)
	if err != nil {
		return err
	}
	defer linhas.Close()
	vazio := true
	for linhas.Next() {
		var categoria string
		var total, n int
		if err := linhas.Scan(&categoria, &total, &n); err != nil {
			return err
		}
		vazio = false
		fmt.Fprintf(saida, "%s: %s (%d)\n", categoria, formatar(total), n)
	}
	if err := linhas.Err(); err != nil {
		return err
	}
	if vazio {
		fmt.Fprintln(saida, "nenhum gasto")
	}
	return nil
}

func apagar(db *sql.DB, args []string, _ io.Writer) error {
	if len(args) != 1 {
		return usoErrado("informe o numero do gasto")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return usoErrado("numero invalido: %q", args[0])
	}
	r, err := db.Exec("DELETE FROM gastos WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, fmt.Errorf("o gasto %d nao existe", id))
	}
	return nil
}

func executar(args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("gastos", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	arquivo := fs.String("banco", "gastos.db", "arquivo do banco")
	if err := fs.Parse(args); err != nil {
		return usoErrado("%v", err)
	}
	comandos := map[string]func(*sql.DB, []string, io.Writer) error{"novo": novo, "mes": mes, "resumo": resumo, "apagar": apagar}
	comando, ok := comandos[fs.Arg(0)]
	if !ok {
		return usoErrado("comando desconhecido: %q", fs.Arg(0))
	}
	db, err := abrir(*arquivo)
	if err != nil {
		return err
	}
	defer db.Close()
	return comando(db, fs.Args()[1:], saida)
}

func main() {
	err := executar(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "Erro:", err)
	if errors.Is(err, errUso) {
		os.Exit(2)
	}
	os.Exit(1)
}
