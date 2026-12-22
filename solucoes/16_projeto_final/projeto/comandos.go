package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/contas"
	"exemplo.com/financas/livro"
	"exemplo.com/financas/planilha"
)

// ambiente do que um comando precisa.
type ambiente struct {
	banco   *banco.Banco
	args    []string
	entrada io.Reader
	saida   io.Writer
}

type comando struct {
	argumentos string // como aparecem na ajuda
	quantos    int
	f          func(ctx context.Context, a ambiente) error
}

var comandos = map[string]comando{
	"conta":     {"NOME", 1, criarConta},
	"importar":  {"NOME ARQUIVO", 2, importar},
	"exportar":  {"NOME AAAA-MM", 2, exportar},
	"limite":    {"NOME CATEGORIA VALOR", 3, limitar},
	"relatorio": {"NOME AAAA-MM", 2, relatorio},
	"copiar":    {"PASTA", 1, copiar},
}

func criarConta(ctx context.Context, a ambiente) error {
	nome := contas.Normalizar(a.args[0])
	if err := contas.ValidarNome(nome); err != nil {
		return err
	}
	linhas := bufio.NewScanner(a.entrada)
	linhas.Scan() // sem nenhuma linha, a senha vazia e recusada
	if err := linhas.Err(); err != nil {
		return err
	}
	senhas, err := contas.NovasSenhas(bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	hash, err := senhas.Gerar(linhas.Text())
	if err != nil {
		return err
	}
	if _, err := a.banco.CriarConta(ctx, nome, hash); err != nil {
		return err
	}
	fmt.Fprintln(a.saida, "conta criada:", nome)
	return nil
}

// dona busca a conta que esta no primeiro argumento.
func (a ambiente) dona(ctx context.Context) (contas.Conta, error) {
	c, _, err := a.banco.Conta(ctx, contas.Normalizar(a.args[0]))
	if err != nil {
		return contas.Conta{}, fmt.Errorf("%s: %w", a.args[0], err)
	}
	return c, nil
}

// donaEMes le os argumentos NOME e AAAA-MM.
func (a ambiente) donaEMes(ctx context.Context) (contas.Conta, livro.Mes, error) {
	mes, err := livro.LerMes(a.args[1])
	if err != nil {
		return contas.Conta{}, "", err
	}
	c, err := a.dona(ctx)
	return c, mes, err
}

func importar(ctx context.Context, a ambiente) error {
	c, err := a.dona(ctx)
	if err != nil {
		return err
	}
	arquivo, err := os.Open(a.args[1])
	if err != nil {
		return err
	}
	defer arquivo.Close()
	novos, repetidos, err := a.banco.Importar(ctx, c.ID, planilha.Ler(arquivo))
	if err != nil {
		return fmt.Errorf("%s: %w", a.args[1], err)
	}
	fmt.Fprintf(a.saida, "novos: %d, repetidos: %d\n", novos, repetidos)
	return nil
}

func exportar(ctx context.Context, a ambiente) error {
	c, mes, err := a.donaEMes(ctx)
	if err != nil {
		return err
	}
	lista, err := a.banco.Lancamentos(ctx, c.ID, mes)
	if err != nil {
		return err
	}
	slices.Reverse(lista)
	return planilha.Escrever(a.saida, lista)
}

func limitar(ctx context.Context, a ambiente) error {
	categoria, err1 := livro.ArrumarCategoria(a.args[1])
	centavos, err2 := livro.LerValor(a.args[2])
	if centavos < 0 {
		err2 = errors.New("o limite nao pode ser negativo")
	}
	if err := errors.Join(err1, err2); err != nil {
		return err
	}
	c, err := a.dona(ctx)
	if err != nil {
		return err
	}
	return a.banco.DefinirLimite(ctx, c.ID, categoria, centavos)
}

func relatorio(ctx context.Context, a ambiente) error {
	c, mes, err := a.donaEMes(ctx)
	if err != nil {
		return err
	}
	r, _, err := a.banco.Resumo(ctx, c.ID, mes)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(a.saida)
	fmt.Fprintf(w, "%s, %s\n", c.Nome, mes)
	fmt.Fprintf(w, "receitas: %s\ndespesas: %s\nsaldo: %s\n", livro.Reais(r.Receitas), livro.Reais(r.Despesas), livro.Reais(r.Saldo()))
	for _, g := range r.Gastos {
		fmt.Fprintf(w, "%s: %s", g.Categoria, livro.Reais(g.Centavos))
		if g.Limite > 0 {
			fmt.Fprintf(w, " de %s", livro.Reais(g.Limite))
		}
		if g.Passou() {
			fmt.Fprint(w, " (passou)")
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}

func copiar(ctx context.Context, a ambiente) error {
	arquivo, err := a.banco.Copiar(ctx, a.args[0], 0)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.saida, arquivo)
	return nil
}
