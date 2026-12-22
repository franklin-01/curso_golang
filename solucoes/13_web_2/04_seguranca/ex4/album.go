// Package album recebe e mostra fotos, com cuidado.
package album

import (
	"crypto/rand"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
)

var extensoes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg"}

var nomeValido = regexp.MustCompile(`^[A-Z2-7]{26}\.(png|jpg)$`)

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br"><title>Album</title>
<form method="post" enctype="multipart/form-data" action="/fotos">
<input type="file" name="arquivo" accept="image/png,image/jpeg"> <button>Enviar</button>
</form>
{{range .}}<img src="/fotos/{{.}}" alt="">
{{end}}</html>`))

// Album guarda as fotos em uma pasta. Crie com Novo.
type Album struct {
	raiz   *os.Root
	maximo int64
	mux    *http.ServeMux
}

// Novo usa uma pasta que ja existe. maximo limita o tamanho dos pedidos.
func Novo(pasta string, maximo int64) (*Album, error) {
	raiz, err := os.OpenRoot(pasta)
	if err != nil {
		return nil, err
	}
	a := &Album{raiz: raiz, maximo: maximo, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /{$}", a.inicio)
	a.mux.HandleFunc("POST /fotos", a.receber)
	a.mux.HandleFunc("GET /fotos/{nome}", a.mostrar)
	return a, nil
}

func (a *Album) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

// Fechar libera a pasta.
func (a *Album) Fechar() error { return a.raiz.Close() }

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

func (a *Album) inicio(w http.ResponseWriter, r *http.Request) {
	entradas, err := fs.ReadDir(a.raiz.FS(), ".") // ja vem em ordem
	if err != nil {
		falhar(w, r, err)
		return
	}
	var nomes []string
	for _, e := range entradas {
		if nomeValido.MatchString(e.Name()) {
			nomes = append(nomes, e.Name())
		}
	}
	if err := pagina.Execute(w, nomes); err != nil {
		log.Println(err)
	}
}

// tipoDe olha o comeco do arquivo e volta para o inicio.
func tipoDe(f io.ReadSeeker) (string, error) {
	inicio := make([]byte, 512)
	n, err := io.ReadFull(f, inicio)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	_, err = f.Seek(0, io.SeekStart)
	return http.DetectContentType(inicio[:n]), err
}

// gravar copia f para um arquivo novo; se falhar, nao deixa um pedaco.
func (a *Album) gravar(nome string, f io.Reader) error {
	destino, err := a.raiz.OpenFile(nome, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(destino, f)
	if err := errors.Join(err, destino.Close()); err != nil {
		return errors.Join(err, a.raiz.Remove(nome))
	}
	return nil
}

func (a *Album) receber(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.maximo)
	f, _, err := r.FormFile("arquivo")
	if grande := (*http.MaxBytesError)(nil); errors.As(err, &grande) {
		http.Error(w, "a foto e grande demais", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "escolha uma foto", http.StatusBadRequest)
		return
	}
	defer f.Close()
	defer r.MultipartForm.RemoveAll() // os temporarios dos envios grandes
	tipo, err := tipoDe(f)
	if err != nil {
		falhar(w, r, err)
		return
	}
	extensao, ok := extensoes[tipo]
	if !ok {
		http.Error(w, "so sao aceitas fotos PNG e JPEG", http.StatusUnsupportedMediaType)
		return
	}
	if err := a.gravar(rand.Text()+extensao, f); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *Album) mostrar(w http.ResponseWriter, r *http.Request) {
	nome := r.PathValue("nome")
	if !nomeValido.MatchString(nome) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFileFS(w, r, a.raiz.FS(), nome)
}
