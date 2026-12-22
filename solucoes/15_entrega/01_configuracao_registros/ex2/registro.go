// Package registro cria registros que nao mostram segredos.
package registro

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

var ocultos = map[string]bool{"senha": true, "token": true, "chave": true, "cookie": true, "authorization": true}

func trocar(grupos []string, a slog.Attr) slog.Attr {
	if len(grupos) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
		a.Value = slog.TimeValue(a.Value.Time().UTC())
	}
	if ocultos[strings.ToLower(a.Key)] {
		a.Value = slog.StringValue("[oculto]")
	}
	return a
}

// Novo cria um registro no formato texto ou json.
func Novo(w io.Writer, formato, nivel string) (*slog.Logger, error) {
	var n slog.Level
	if err := n.UnmarshalText([]byte(nivel)); err != nil {
		return nil, fmt.Errorf("nivel: %w", err)
	}
	opcoes := &slog.HandlerOptions{Level: n, ReplaceAttr: trocar}
	switch formato {
	case "texto":
		return slog.New(slog.NewTextHandler(w, opcoes)), nil
	case "json":
		return slog.New(slog.NewJSONHandler(w, opcoes)), nil
	}
	return nil, fmt.Errorf("formato: use texto ou json, e nao %q", formato)
}
