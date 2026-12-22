package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
)

type servidor struct {
	raiz *os.Root
}

func oculto(caminho string) bool {
	for _, parte := range strings.Split(caminho, "/") {
		if strings.HasPrefix(parte, ".") && parte != "." {
			return true
		}
	}
	return false
}

func (s *servidor) atender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	nome := strings.Trim(r.URL.Path, "/")
	if nome == "" {
		nome = "."
	}
	if oculto(nome) {
		http.NotFound(w, r)
		return
	}
	// O Root se recusa a abrir qualquer coisa fora da pasta.
	f, err := s.raiz.Open(nome)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	if !info.IsDir() {
		mandarArquivo(w, f, nome)
		return
	}
	if !strings.HasSuffix(r.URL.Path, "/") {
		http.Redirect(w, r, "/"+nome+"/", http.StatusMovedPermanently)
		return
	}
	s.listar(w, nome)
}

func mandarArquivo(w http.ResponseWriter, f io.Reader, nome string) {
	tipo := mime.TypeByExtension(path.Ext(nome))
	if tipo == "" {
		tipo = "application/octet-stream"
	}
	w.Header().Set("Content-Type", tipo)
	io.Copy(w, f)
}

func (s *servidor) listar(w http.ResponseWriter, nome string) {
	itens, err := fs.ReadDir(s.raiz.FS(), nome)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for _, item := range itens {
		if oculto(item.Name()) {
			continue
		}
		if item.IsDir() {
			fmt.Fprintln(w, item.Name()+"/")
			continue
		}
		fmt.Fprintln(w, item.Name())
	}
}

func executar(porta int, pasta string) error {
	raiz, err := os.OpenRoot(pasta)
	if err != nil {
		return err
	}
	defer raiz.Close()
	s := &servidor{raiz: raiz}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.atender)
	endereco := fmt.Sprintf("localhost:%d", porta)
	fmt.Println("Servindo", pasta, "em http://"+endereco)
	return http.ListenAndServe(endereco, mux)
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor")
	pasta := flag.String("pasta", ".", "pasta a mostrar")
	flag.Parse()
	if err := executar(*porta, *pasta); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
