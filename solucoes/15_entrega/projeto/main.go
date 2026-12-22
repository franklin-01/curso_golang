// O programa mural serve um mural de recados com contas.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/config"
	"exemplo.com/mural/fundo"
	"exemplo.com/mural/pedidos"
	"exemplo.com/mural/saude"
	"exemplo.com/mural/servir"
	"exemplo.com/mural/web"
)

const (
	prazoDosPedidos = 20 * time.Second
	prazoDasTarefas = 10 * time.Second
	prazoDoPronto   = 2 * time.Second
)

// versao e trocada com -ldflags "-X main.versao=1.2.0".
var versao = "desenvolvimento"

func descreverVersao() string {
	texto := "mural " + versao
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

// executar cumpre o comando em args.
func executar(args []string, buscar func(string) (string, bool), saida io.Writer) (err error) {
	comando := "servidor"
	if len(args) > 0 {
		comando = args[0]
	}
	argumentos, existe := map[string]int{"servidor": 0, "versao": 0, "admin": 1, "copiar": 1}[comando]
	if !existe || len(args) > argumentos+1 || argumentos > 0 && len(args) != argumentos+1 {
		return errors.New("use: mural [versao | admin NOME | copiar PASTA]")
	}
	if comando == "versao" {
		fmt.Fprintln(saida, descreverVersao())
		return nil
	}
	c, err := config.Carregar(buscar)
	if err != nil {
		return err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: c.Nivel})))
	b, err := banco.Abrir(c.Banco, time.Now)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, b.Fechar()) }()
	switch comando {
	case "admin":
		if err := b.TornarAdmin(context.Background(), args[1]); err != nil {
			return err
		}
		fmt.Fprintln(saida, args[1], "agora administra o mural")
		return nil
	case "copiar":
		arquivo, err := b.Copiar(context.Background(), args[1], 0)
		if err != nil {
			return err
		}
		fmt.Fprintln(saida, arquivo)
		return nil
	}
	return servidor(b, c)
}

func main() {
	if err := executar(os.Args[1:], os.LookupEnv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
