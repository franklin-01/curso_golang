// Servidor de testes para o verificador de sites.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

func responder(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/ok":
		fmt.Fprintln(w, "tudo certo")
	case "/lento":
		select {
		case <-time.After(5 * time.Second):
			fmt.Fprintln(w, "demorei, mas cheguei")
		case <-r.Context().Done(): // o cliente desistiu
		}
	case "/erro":
		http.Error(w, "quebrei", http.StatusInternalServerError)
	default:
		http.NotFound(w, r)
	}
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor; 0 escolhe uma livre")
	flag.Parse()
	l, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", *porta))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Servindo em http://localhost:%d\n", l.Addr().(*net.TCPAddr).Port)
	log.Fatal(http.Serve(l, http.HandlerFunc(responder)))
}
