// O programa verificar visita sites e diz quais estao funcionando.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"exemplo.com/verificar/verifica"
)

// rede visita enderecos de verdade.
type rede struct{}

func (rede) Buscar(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func lerURLs(r io.Reader) ([]string, error) {
	var urls []string
	leitor := bufio.NewScanner(r)
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())
		if linha != "" && !strings.HasPrefix(linha, "#") {
			urls = append(urls, linha)
		}
	}
	return urls, leitor.Err()
}

func mostrarTexto(w io.Writer, resultados []verifica.Resultado) {
	ok := 0
	for _, r := range resultados {
		switch {
		case r.OK():
			ok++
			fmt.Fprintf(w, "ok     %d  %s\n", r.Status, r.URL)
		case r.Erro != "":
			fmt.Fprintf(w, "falha  -    %s: %s\n", r.URL, r.Erro)
		default:
			fmt.Fprintf(w, "falha  %d  %s\n", r.Status, r.URL)
		}
	}
	fmt.Fprintf(w, "%d verificado(s): %d ok, %d com falha\n", len(resultados), ok, len(resultados)-ok)
}

func mostrarJSON(w io.Writer, resultados []verifica.Resultado) error {
	c := json.NewEncoder(w)
	c.SetIndent("", "  ")
	c.SetEscapeHTML(false)
	return c.Encode(resultados)
}

func sair(codigo int, mensagem any) {
	fmt.Fprintln(os.Stderr, "Erro:", mensagem)
	os.Exit(codigo)
}

func main() {
	n := flag.Int("n", 5, "quantos sites visitar ao mesmo tempo")
	prazo := flag.Duration("prazo", 2*time.Second, "quanto esperar por cada site")
	emJSON := flag.Bool("json", false, "mostra os resultados em JSON")
	flag.Parse()
	if *n < 1 || *prazo <= 0 {
		sair(2, "-n e -prazo devem ser maiores que zero")
	}

	urls := flag.Args()
	if len(urls) == 0 {
		var err error
		if urls, err = lerURLs(os.Stdin); err != nil {
			sair(1, err)
		}
	}
	if len(urls) == 0 {
		sair(2, "nenhuma URL")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // um segundo Ctrl+C mata o programa
	resultados := verifica.Todos(ctx, rede{}, urls, *n, *prazo)

	if *emJSON {
		if err := mostrarJSON(os.Stdout, resultados); err != nil {
			sair(1, err)
		}
	} else {
		mostrarTexto(os.Stdout, resultados)
	}
	for _, r := range resultados {
		if !r.OK() {
			os.Exit(1)
		}
	}
}
