package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const porPagina = 3

//go:embed *.html
var arquivos embed.FS

var (
	paginas     = template.Must(template.ParseFS(arquivos, "*.html"))
	nomeArquivo = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})-(.+)\.txt$`)
)

type Post struct {
	Nome       string
	Titulo     string
	Data       time.Time
	Paragrafos []string
	texto      string // tudo em minusculas, para a busca
}

func (p Post) Dia() string { return p.Data.Format("02/01/2006") }

func lerPost(data, nome, conteudo string) (Post, error) {
	dia, err := time.Parse(time.DateOnly, data)
	if err != nil {
		return Post{}, err
	}
	conteudo = strings.ReplaceAll(conteudo, "\r\n", "\n")
	titulo, texto, _ := strings.Cut(conteudo, "\n")
	p := Post{Nome: nome, Titulo: strings.TrimSpace(titulo), Data: dia, texto: strings.ToLower(conteudo)}
	if p.Titulo == "" {
		return Post{}, errors.New("falta o titulo")
	}
	for _, par := range strings.Split(texto, "\n\n") {
		if par = strings.TrimSpace(par); par != "" {
			p.Paragrafos = append(p.Paragrafos, par)
		}
	}
	return p, nil
}

// carregar devolve os textos, do mais novo para o mais antigo.
func carregar(pasta fs.FS) ([]Post, error) {
	nomes, err := fs.Glob(pasta, "*.txt")
	if err != nil {
		return nil, err
	}
	var posts []Post
	for _, arquivo := range nomes { // o Glob ja devolve em ordem
		m := nomeArquivo.FindStringSubmatch(arquivo)
		if m == nil {
			continue
		}
		conteudo, err := fs.ReadFile(pasta, arquivo)
		if err != nil {
			return nil, err
		}
		p, err := lerPost(m[1], m[2], string(conteudo))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", arquivo, err)
		}
		posts = append(posts, p)
	}
	slices.SortStableFunc(posts, func(a, b Post) int { return b.Data.Compare(a.Data) })
	return posts, nil
}

type blog struct {
	posts []Post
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

func (b *blog) buscar(texto string) []Post {
	var r []Post
	for _, p := range b.posts {
		if strings.Contains(p.texto, strings.ToLower(texto)) {
			r = append(r, p)
		}
	}
	return r
}

func endereco(busca string, pagina int) string {
	q := url.Values{"pagina": {strconv.Itoa(pagina)}}
	if busca != "" {
		q.Set("busca", busca)
	}
	return "/?" + q.Encode()
}

func (b *blog) lista(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pagina := 1
	if q.Get("pagina") != "" {
		pagina, _ = strconv.Atoi(q.Get("pagina")) // invalida vira 0
	}
	busca := q.Get("busca")
	posts := b.buscar(busca)
	ultima := max(1, (len(posts)+porPagina-1)/porPagina)
	if pagina < 1 || pagina > ultima {
		http.NotFound(w, r)
		return
	}
	var dados struct {
		Posts          []Post
		Novos, Antigos string
	}
	inicio := (pagina - 1) * porPagina
	dados.Posts = posts[inicio:min(inicio+porPagina, len(posts))]
	if pagina > 1 {
		dados.Novos = endereco(busca, pagina-1)
	}
	if pagina < ultima {
		dados.Antigos = endereco(busca, pagina+1)
	}
	mostrar(w, "lista.html", dados)
}

func (b *blog) post(w http.ResponseWriter, r *http.Request) {
	i := slices.IndexFunc(b.posts, func(p Post) bool { return p.Nome == r.PathValue("nome") })
	if i == -1 {
		http.NotFound(w, r)
		return
	}
	mostrar(w, "post.html", b.posts[i])
}

func novoBlog(pasta fs.FS) (http.Handler, error) {
	posts, err := carregar(pasta)
	if err != nil {
		return nil, err
	}
	b := &blog{posts: posts}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", b.lista)
	mux.HandleFunc("GET /posts/{nome}", b.post)
	return mux, nil
}

func executar(pasta string, porta int) error {
	h, err := novoBlog(os.DirFS(pasta))
	if err != nil {
		return err
	}
	return http.ListenAndServe(fmt.Sprintf("localhost:%d", porta), h)
}

func main() {
	pasta := flag.String("pasta", "posts", "pasta com os textos")
	porta := flag.Int("porta", 8080, "porta do servidor")
	flag.Parse()
	if err := executar(*pasta, *porta); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
