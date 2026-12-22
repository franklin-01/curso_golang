// O programa financas controla receitas e despesas.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"slices"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/config"
	"exemplo.com/financas/fundo"
	"exemplo.com/financas/pedidos"
	"exemplo.com/financas/saude"
	"exemplo.com/financas/servir"
	"exemplo.com/financas/web"
)

const (
	prazoDosPedidos = 20 * time.Second
	prazoDasTarefas = 10 * time.Second
	prazoDoPronto   = 2 * time.Second
)

// versao e trocada com -ldflags "-X main.versao=1.2.0".
var versao = "desenvolvimento"

func descreverVersao() string {
	texto := "financas " + versao
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return texto
	}
	dados := make(map[string]string)
	for _, s := range info.Settings {
		dados[s.Key] = s.Value
	}
	if revisao := dados["vcs.revision"]; revisao != "" {
		texto += " (" + revisao[:min(12, len(revisao))] + ")"
	}
	return fmt.Sprintf("%s %s %s/%s", texto, info.GoVersion, dados["GOOS"], dados["GOARCH"])
}

// comecarTarefas cuida do que acontece fora dos pedidos.
func comecarTarefas(f *fundo.Fundo, b *banco.Banco, c config.Config) {
	f.Cada("sessoes", time.Hour, b.LimparSessoes)
	if c.Copias != "" {
		f.Cada("copia", c.CopiasCada, func(ctx context.Context) error {
			arquivo, err := b.Copiar(ctx, c.Copias, c.CopiasManter)
			if err == nil {
				slog.Info("copia feita", "arquivo", arquivo)
			}
			return err
		})
	}
}

func atender(ctx context.Context, l net.Listener, b *banco.Banco, c config.Config) error {
	paginas, err := web.Novo(b, web.Config{Custo: bcrypt.DefaultCost, HTTPS: c.HTTPS, Proxy: c.Proxy, Agora: time.Now})
	if err != nil {
		return err
	}
	estado := saude.Nova(prazoDoPronto)
	estado.Acrescentar("banco", b.Conferir)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /vivo", estado.Vivo)
	mux.HandleFunc("GET /pronto", estado.Pronto)
	mux.Handle("/", paginas)

	tarefas := fundo.Novo(slog.Default())
	comecarTarefas(tarefas, b, c)

	// O servidor so fica sabendo do sinal depois da espera.
	servidor, fecharPorta := context.WithCancel(context.Background())
	defer fecharPorta()
	context.AfterFunc(ctx, func() {
		slog.Info("encerrando", "espera", c.Espera.String())
		estado.Encerrar()
		time.Sleep(c.Espera)
		fecharPorta()
	})
	slog.Info("no ar", "endereco", l.Addr().String(), "versao", versao)
	err = servir.Servir(servidor, l, pedidos.Registrar(slog.Default(), mux), prazoDosPedidos)

	prazo, cancel := context.WithTimeout(context.Background(), prazoDasTarefas)
	defer cancel()
	return errors.Join(err, tarefas.Parar(prazo))
}

func servidor(b *banco.Banco, c config.Config) error {
	l, err := net.Listen("tcp", c.Endereco)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop) // o segundo sinal mata o programa
	if err := atender(ctx, l, b, c); err != nil {
		return err
	}
	slog.Info("terminou")
	return nil
}

func ajuda() error {
	texto := "use: financas [versao"
	for _, nome := range slices.Sorted(maps.Keys(comandos)) {
		texto += " | " + nome + " " + comandos[nome].argumentos
	}
	return errors.New(texto + "]")
}

// executar cumpre o comando em args; sem nenhum, e um servidor.
func executar(args []string, buscar func(string) (string, bool), entrada io.Reader, saida io.Writer) (err error) {
	var c comando
	if len(args) > 0 {
		if len(args) == 1 && args[0] == "versao" {
			fmt.Fprintln(saida, descreverVersao())
			return nil
		}
		existe := false
		if c, existe = comandos[args[0]]; !existe || len(args) != c.quantos+1 {
			return ajuda()
		}
	}
	conf, err := config.Carregar(buscar)
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: conf.Nivel})))
	b, err := banco.Abrir(conf.Banco, time.Now)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, b.Fechar()) }()
	if c.f == nil {
		return servidor(b, conf)
	}
	return c.f(context.Background(), ambiente{b, args[1:], entrada, saida})
}

func main() {
	if err := executar(os.Args[1:], os.LookupEnv, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
