package registro

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestJSON(t *testing.T) {
	var b strings.Builder
	l, err := Novo(&b, "json", "info")
	if err != nil {
		t.Fatal(err)
	}
	l.Debug("escondida")
	l.With("Senha", "abc123").WithGroup("pedido").Error("falhou", "erro", errors.New("disco cheio"), "TOKEN", "abc123", "itens", 3, slog.Group("cab", "Authorization", "abc123", "cookie", 5))
	if strings.Contains(b.String(), "escondida") || strings.Contains(b.String(), "abc123") || strings.Count(b.String(), "\n") != 1 {
		t.Fatalf("a saida foi\n%s", b.String())
	}
	var m struct {
		Time, Level, Msg, Senha string
		Pedido                  struct {
			Erro, TOKEN string
			Itens       int
			Cab         struct{ Authorization, Cookie string }
		}
	}
	if err := json.Unmarshal([]byte(b.String()), &m); err != nil {
		t.Fatalf("a linha nao e JSON: %v\n%s", err, b.String())
	}
	o := "[oculto]"
	if m.Level != "ERROR" || m.Msg != "falhou" || m.Senha != o || m.Pedido.TOKEN != o || m.Pedido.Cab.Authorization != o || m.Pedido.Cab.Cookie != o || m.Pedido.Itens != 3 || m.Pedido.Erro != "disco cheio" {
		t.Errorf("a linha foi\n%s", b.String())
	}
}

func TestTextoEHora(t *testing.T) {
	var b strings.Builder
	l, err := Novo(&b, "texto", "warn")
	if err != nil {
		t.Fatal(err)
	}
	if l.Enabled(context.Background(), slog.LevelInfo) || !l.Enabled(context.Background(), slog.LevelWarn) {
		t.Errorf("o nivel warn nao vale")
	}
	hora := time.Date(2026, 3, 10, 9, 0, 0, 0, time.FixedZone("BRT", -3*3600))
	r := slog.NewRecord(hora, slog.LevelError, "oi", 0)
	r.AddAttrs(slog.String("time", "meio-dia"), slog.String("chave", "x"), slog.Group("g", "time", "tarde"))
	l.Handler().Handle(context.Background(), r)
	if s := b.String(); s != "time=2026-03-10T12:00:00.000Z level=ERROR msg=oi time=meio-dia chave=[oculto] g.time=tarde\n" {
		t.Errorf("a linha foi %q", s)
	}
}

func TestErros(t *testing.T) {
	for _, c := range [][2]string{{"xml", "info"}, {"", "info"}, {"json", "alto"}, {"texto", ""}} {
		if _, err := Novo(&strings.Builder{}, c[0], c[1]); err == nil {
			t.Errorf("Novo aceitou o formato %q com o nivel %q", c[0], c[1])
		}
	}
}
