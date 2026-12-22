package main

import (
	"bytes"
	"embed"
	"encoding/csv"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

//go:embed *.html
var arquivos embed.FS

var paginas = template.Must(template.ParseFS(arquivos, "*.html"))

type Nota struct {
	Materia string
	Valor   float64
}

type Aluno struct {
	Nome  string
	Notas []Nota
}

func (a Aluno) Media() float64 {
	soma := 0.0
	for _, n := range a.Notas {
		soma += n.Valor
	}
	return soma / float64(len(a.Notas))
}

func (a Aluno) Situacao() string {
	if a.Media() >= 6 {
		return "aprovado"
	}
	return "reprovado"
}

// carregar le o CSV e devolve os alunos em ordem alfabetica.
func carregar(r io.Reader) ([]Aluno, error) {
	leitor := csv.NewReader(r)
	leitor.FieldsPerRecord = 3
	linhas, err := leitor.ReadAll()
	if err != nil {
		return nil, err
	}
	notas := make(map[string][]Nota)
	for i, l := range linhas {
		if i == 0 {
			continue // cabecalho
		}
		valor, err := strconv.ParseFloat(l[2], 64)
		if err != nil || valor < 0 || valor > 10 {
			return nil, fmt.Errorf("linha %d: nota invalida: %q", i+1, l[2])
		}
		notas[l[0]] = append(notas[l[0]], Nota{Materia: l[1], Valor: valor})
	}
	var alunos []Aluno
	for nome, lista := range notas {
		alunos = append(alunos, Aluno{Nome: nome, Notas: lista})
	}
	slices.SortFunc(alunos, func(a, b Aluno) int { return strings.Compare(a.Nome, b.Nome) })
	return alunos, nil
}

func mostrar(w http.ResponseWriter, nome string, dados any) {
	var buf bytes.Buffer
	if err := paginas.ExecuteTemplate(&buf, nome, dados); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}

func rotas(notas io.Reader) (http.Handler, error) {
	alunos, err := carregar(notas)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		mostrar(w, "inicio.html", alunos)
	})
	mux.HandleFunc("GET /alunos/{nome}", func(w http.ResponseWriter, r *http.Request) {
		i := slices.IndexFunc(alunos, func(a Aluno) bool { return a.Nome == r.PathValue("nome") })
		if i == -1 {
			http.NotFound(w, r)
			return
		}
		mostrar(w, "aluno.html", alunos[i])
	})
	return mux, nil
}

func executar() error {
	f, err := os.Open("notas.csv")
	if err != nil {
		return err
	}
	defer f.Close()
	h, err := rotas(f)
	if err != nil {
		return fmt.Errorf("notas.csv: %w", err)
	}
	return http.ListenAndServe("localhost:8080", h)
}

func main() {
	if err := executar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
