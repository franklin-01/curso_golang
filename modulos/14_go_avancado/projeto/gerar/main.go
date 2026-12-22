// O programa gerar inventa vendas. As mesmas opcoes dao sempre o mesmo
// arquivo.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"
)

func main() {
	n := flag.Int("n", 1000, "quantas linhas")
	erros := flag.Int("erros", 1, "quantas erradas, em cada mil")
	flag.Parse()

	lojas := []string{"centro", "norte", "sul", "aeroporto", "são josé", "praia", "shopping", "rodoviária"}
	ruins := []string{"", "sem campos", "2026-02-30;sul;cafe;1;100", "2026-03-10;;cafe;1;100", "2026-03-10;sul;cafe;0;100", "2026-03-10;sul;cafe;-1;100", "2026-03-10;sul;cafe;1;1.5", "2026-3-1;sul;cafe;1;100", "2026-03-10;sul;cafe;1;100;x", " 2026-03-10;sul;cafe;1;100"}
	sorte := rand.New(rand.NewPCG(7, 14))
	inicio := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for range *n {
		if sorte.IntN(1000) < *erros {
			fmt.Fprintln(w, ruins[sorte.IntN(len(ruins))])
			continue
		}
		dia := inicio.AddDate(0, 0, sorte.IntN(365)).Format(time.DateOnly)
		fmt.Fprintf(w, "%s;%s;produto %d;%d;%d\n", dia, lojas[sorte.IntN(len(lojas))], sorte.IntN(60), sorte.IntN(9)+1, sorte.IntN(20000))
	}
}
