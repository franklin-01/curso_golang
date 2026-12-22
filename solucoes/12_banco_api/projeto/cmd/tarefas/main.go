// O programa tarefas usa a API na linha de comando.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"exemplo.com/tarefas/cliente"
	"exemplo.com/tarefas/tarefa"
)

var errUso = errors.New("uso: tarefas [-api endereco] nova|listar|feita|apagar ...")

func usoErrado(texto string) error { return fmt.Errorf("%s\n%w", texto, errUso) }

type comando func(ctx context.Context, c *cliente.Cliente, args []string, saida io.Writer) error

func opcoes(nome string) *flag.FlagSet {
	fs := flag.NewFlagSet(nome, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func nova(ctx context.Context, c *cliente.Cliente, args []string, saida io.Writer) error {
	fs := opcoes("nova")
	prazo := fs.String("prazo", "", "data, como 2026-03-10")
	var etiquetas []string
	fs.Func("etiqueta", "pode ser repetida", func(s string) error {
		etiquetas = append(etiquetas, s)
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return usoErrado(err.Error())
	}
	if fs.NArg() == 0 {
		return usoErrado("informe o titulo")
	}
	t, err := c.Criar(ctx, strings.Join(fs.Args(), " "), *prazo, etiquetas)
	if err != nil {
		return err
	}
	fmt.Fprintf(saida, "tarefa %d criada\n", t.ID)
	return nil
}

func linha(t tarefa.Tarefa) string {
	marca := " "
	if t.Feita {
		marca = "x"
	}
	s := fmt.Sprintf("%d [%s] %s", t.ID, marca, t.Titulo)
	if t.Prazo != "" {
		s += " (" + t.Prazo + ")"
	}
	for _, e := range t.Etiquetas {
		s += " #" + e
	}
	return s
}

func listar(ctx context.Context, c *cliente.Cliente, args []string, saida io.Writer) error {
	fs := opcoes("listar")
	todas := fs.Bool("todas", false, "mostra as feitas tambem")
	etiqueta := fs.String("etiqueta", "", "so as que tem a etiqueta")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		return usoErrado("opcoes invalidas")
	}
	f := tarefa.Filtro{Etiqueta: *etiqueta}
	if !*todas {
		f.Feita = new(bool)
	}
	lista, err := c.Listar(ctx, f)
	if err != nil {
		return err
	}
	if len(lista) == 0 {
		fmt.Fprintln(saida, "nenhuma tarefa")
	}
	for _, t := range lista {
		fmt.Fprintln(saida, linha(t))
	}
	return nil
}

// comID cria um comando que age em uma tarefa.
func comID(acao func(*cliente.Cliente, context.Context, int64) error, feito string) comando {
	return func(ctx context.Context, c *cliente.Cliente, args []string, saida io.Writer) error {
		if len(args) != 1 {
			return usoErrado("informe o numero da tarefa")
		}
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return usoErrado("numero invalido: " + args[0])
		}
		if err := acao(c, ctx, id); err != nil {
			return err
		}
		fmt.Fprintf(saida, "tarefa %d %s\n", id, feito)
		return nil
	}
}

var comandos = map[string]comando{
	"nova":   nova,
	"listar": listar,
	"feita":  comID((*cliente.Cliente).Feita, "feita"),
	"apagar": comID((*cliente.Cliente).Apagar, "apagada"),
}

func executar(ctx context.Context, args []string, saida io.Writer) error {
	fs := opcoes("tarefas")
	endereco := fs.String("api", "http://localhost:8080", "endereco da API")
	if err := fs.Parse(args); err != nil {
		return usoErrado(err.Error())
	}
	f, ok := comandos[fs.Arg(0)]
	if !ok {
		return usoErrado("comando desconhecido: " + strconv.Quote(fs.Arg(0)))
	}
	return f(ctx, cliente.Novo(*endereco), fs.Args()[1:], saida)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := executar(ctx, os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "Erro:", err)
	if errors.Is(err, errUso) {
		os.Exit(2)
	}
	os.Exit(1)
}
