package album

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func enviar(t *testing.T, h http.Handler, campo, nome string, conteudo []byte, status int) {
	t.Helper()
	var corpo bytes.Buffer
	m := multipart.NewWriter(&corpo)
	p, err := m.CreateFormFile(campo, nome)
	if err != nil {
		t.Fatal(err)
	}
	p.Write(conteudo)
	m.Close()
	r := httptest.NewRequest("POST", "/fotos", &corpo)
	r.Header.Set("Content-Type", m.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Errorf("o envio de %q, com %d bytes, no campo %s: status %d; o certo e %d", nome, len(conteudo), campo, w.Code, status)
	}
}

func pedir(h http.Handler, url string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
	return w
}

func TestAlbum(t *testing.T) {
	pasta := t.TempDir()
	a, err := Novo(pasta, 5000)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fechar()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var p, j bytes.Buffer
	png.Encode(&p, img)
	jpeg.Encode(&j, img, nil)

	enviar(t, a, "arquivo", "../../fora.png", p.Bytes(), 303)
	enviar(t, a, "arquivo", "foto.exe", j.Bytes(), 303)
	enviar(t, a, "arquivo", "mentira.png", []byte("<html><script>x</script></html>"), 415)
	enviar(t, a, "arquivo", "vazio.png", nil, 415)
	enviar(t, a, "arquivo", "grande.png", append(p.Bytes(), make([]byte, 6000)...), 413)
	enviar(t, a, "outro", "foto.png", p.Bytes(), 400)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest("POST", "/fotos", strings.NewReader("x")))
	if w.Code != 400 {
		t.Errorf("um POST sem multipart respondeu %d; o certo e 400", w.Code)
	}

	entradas, _ := os.ReadDir(pasta)
	if len(entradas) != 2 {
		t.Fatalf("a pasta ficou com %d arquivos; o certo e 2", len(entradas))
	}
	os.WriteFile(filepath.Join(pasta, "segredo.txt"), []byte("segredo"), 0o600)
	w = pedir(a, "/")
	fotos := regexp.MustCompile(`<img src="(/fotos/[^"]+)"`).FindAllStringSubmatch(w.Body.String(), -1)
	if w.Code != 200 || len(fotos) != 2 || strings.Contains(w.Body.String(), "segredo") || !strings.Contains(w.Body.String(), `enctype="multipart/form-data"`) {
		t.Fatalf("GET / respondeu %d:\n%s", w.Code, w.Body)
	}
	if fotos[0][1] > fotos[1][1] {
		t.Errorf("as fotos nao estao em ordem de nome")
	}
	tipos := map[string][]byte{"image/png": p.Bytes(), "image/jpeg": j.Bytes()}
	for _, f := range fotos {
		if !regexp.MustCompile(`^/fotos/[A-Z2-7]{26}\.(png|jpg)$`).MatchString(f[1]) {
			t.Errorf("o nome da foto e %s; o certo e um codigo de rand.Text, com .png ou .jpg", f[1])
		}
		w := pedir(a, f[1])
		tipo := w.Header().Get("Content-Type")
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), tipos[tipo]) || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s respondeu %d, com %d bytes e os cabecalhos %v", f[1], w.Code, w.Body.Len(), w.Header())
		}
		delete(tipos, tipo)
	}
	for _, u := range []string{"/fotos/segredo.txt", "/fotos/x.png", "/fotos/..%2Fsegredo.txt", "/fotos/", "/fotos/AAAAAAAAAAAAAAAAAAAAAAAAAA.png"} {
		if w := pedir(a, u); w.Code != 404 {
			t.Errorf("GET %s respondeu %d; o certo e 404", u, w.Code)
		}
	}
}
