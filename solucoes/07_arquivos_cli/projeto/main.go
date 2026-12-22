// O programa tarefas organiza tarefas pelo terminal.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"exemplo.com/tarefas/lista"
)

const uso = `Uso: tarefas COMANDO [opcoes]
  adicionar [-prioridade alta|media|baixa] [-vence DATA] TEXTO...
  listar [-todas] [-json] [-hoje DATA]
  feito ID
  remover ID`

var errUso = errors.New("uso incorreto")

func caminho() (string, error) {
	if arquivo := os.Getenv("TAREFAS_ARQUIVO"); arquivo != "" {
		return arquivo, nil
	}
	casa, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(casa, ".tarefas.json"), nil
}

func adicionar(l *lista.Lista, args []string) (string, error) {
	fs := flag.NewFlagSet("adicionar", flag.ExitOnError)
	prioridade := fs.String("prioridade", lista.Media, "alta, media ou baixa")
	vence := fs.String("vence", "", "data no formato 2026-03-10")
	fs.Parse(args)
	texto := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if texto == "" {
		return "", errUso
	}
	id, err := l.Adicionar(texto, *prioridade, *vence)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Tarefa %d adicionada", id), nil
}

func linha(t lista.Tarefa, hoje time.Time) string {
	marca := " "
	if t.Feita {
		marca = "x"
	}
	texto := fmt.Sprintf("%3d  [%s]  %-5s  %s", t.ID, marca, t.Prioridade, t.Texto)
	switch {
	case t.Feita || t.Vence == "":
		return texto
	case t.Atrasada(hoje):
		return texto + " (atrasada: " + t.Vence + ")"
	}
	return texto + " (vence: " + t.Vence + ")"
}

func listar(l *lista.Lista, args []string) (string, error) {
	fs := flag.NewFlagSet("listar", flag.ExitOnError)
	todas := fs.Bool("todas", false, "mostra tambem as concluidas")
	emJSON := fs.Bool("json", false, "mostra em JSON")
	texto := fs.String("hoje", time.Now().Format(time.DateOnly), "data a considerar")
	fs.Parse(args)
	if fs.NArg() != 0 {
		return "", errUso
	}
	hoje, err := lista.LerData(*texto)
	if err != nil {
		return "", err
	}

	tarefas := l.Tarefas(*todas)
	if *emJSON {
		dados, err := json.MarshalIndent(tarefas, "", "  ")
		return string(dados), err
	}
	var linhas []string
	for _, t := range tarefas {
		linhas = append(linhas, linha(t, hoje))
	}
	linhas = append(linhas, fmt.Sprintf("%d pendente(s)", l.Pendentes()))
	return strings.Join(linhas, "\n"), nil
}

// comID executa uma acao que recebe um ID e descreve o resultado.
func comID(args []string, acao func(int) error, resultado string) (string, error) {
	if len(args) != 1 {
		return "", errUso
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return "", fmt.Errorf("id invalido: %q", args[0])
	}
	if err := acao(id); err != nil {
		return "", err
	}
	return fmt.Sprintf("Tarefa %d %s", id, resultado), nil
}

func executar(args []string) error {
	if len(args) == 0 {
		return errUso
	}
	arquivo, err := caminho()
	if err != nil {
		return err
	}
	l, err := lista.Carregar(arquivo)
	if err != nil {
		return err
	}

	var resposta string
	mudou := true
	switch args[0] {
	case "adicionar":
		resposta, err = adicionar(l, args[1:])
	case "listar":
		resposta, err = listar(l, args[1:])
		mudou = false
	case "feito":
		resposta, err = comID(args[1:], l.Concluir, "concluida")
	case "remover":
		resposta, err = comID(args[1:], l.Remover, "removida")
	default:
		return errUso
	}
	if err != nil {
		return err
	}
	if mudou {
		if err := l.Salvar(arquivo); err != nil {
			return err
		}
	}
	fmt.Println(resposta)
	return nil
}

func main() {
	err := executar(os.Args[1:])
	if errors.Is(err, errUso) {
		fmt.Fprintln(os.Stderr, uso)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
