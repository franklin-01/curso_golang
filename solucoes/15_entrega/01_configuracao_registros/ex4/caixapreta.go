// Package caixapreta guarda as ultimas mensagens de todos os niveis.
package caixapreta

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"
)

// Linha guardada.
type Linha struct {
	Hora   time.Time
	Nivel  slog.Level
	Texto  string
	Campos map[string]string
}

type memoria struct {
	maximo int
	mu     sync.Mutex
	linhas []Linha // protegido por mu
}

// Caixa e um slog.Handler. Crie com Nova.
type Caixa struct {
	memoria *memoria // a mesma para todos os With
	proximo slog.Handler
	prefixo string            // dos grupos abertos, com o ponto
	campos  map[string]string // dos With
}

// Nova guarda ate maximo linhas, e repassa a proximo o que ele aceita.
func Nova(proximo slog.Handler, maximo int) *Caixa {
	return &Caixa{memoria: &memoria{maximo: maximo}, proximo: proximo, campos: make(map[string]string)}
}

// Enabled aceita todos os niveis: a escolha e feita em Handle.
func (c *Caixa) Enabled(context.Context, slog.Level) bool { return true }

func juntar(campos map[string]string, prefixo string, a slog.Attr) {
	if a.Equal(slog.Attr{}) {
		return
	}
	valor := a.Value.Resolve()
	if valor.Kind() != slog.KindGroup {
		campos[prefixo+a.Key] = valor.String()
		return
	}
	if a.Key != "" {
		prefixo += a.Key + "."
	}
	for _, dentro := range valor.Group() {
		juntar(campos, prefixo, dentro)
	}
}

// Handle guarda a mensagem e a repassa.
func (c *Caixa) Handle(ctx context.Context, r slog.Record) error {
	l := Linha{Hora: r.Time, Nivel: r.Level, Texto: r.Message, Campos: maps.Clone(c.campos)}
	r.Attrs(func(a slog.Attr) bool {
		juntar(l.Campos, c.prefixo, a)
		return true
	})
	c.memoria.guardar(l)
	if !c.proximo.Enabled(ctx, r.Level) {
		return nil
	}
	return c.proximo.Handle(ctx, r)
}

func (m *memoria) guardar(l Linha) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.linhas = append(m.linhas, l)
	if len(m.linhas) > m.maximo {
		m.linhas = slices.Delete(m.linhas, 0, len(m.linhas)-m.maximo)
	}
}

// WithAttrs cria um Handler que ja tem estes campos.
func (c *Caixa) WithAttrs(attrs []slog.Attr) slog.Handler {
	novo := *c
	novo.campos = maps.Clone(c.campos)
	for _, a := range attrs {
		juntar(novo.campos, c.prefixo, a)
	}
	novo.proximo = c.proximo.WithAttrs(attrs)
	return &novo
}

// WithGroup cria um Handler em que os proximos campos ficam no grupo.
func (c *Caixa) WithGroup(nome string) slog.Handler {
	if nome == "" {
		return c
	}
	novo := *c
	novo.prefixo += nome + "."
	novo.proximo = c.proximo.WithGroup(nome)
	return &novo
}

// Ultimas devolve uma copia, da mais antiga para a mais nova.
func (c *Caixa) Ultimas() []Linha {
	c.memoria.mu.Lock()
	defer c.memoria.mu.Unlock()
	copia := slices.Clone(c.memoria.linhas)
	for i := range copia {
		copia[i].Campos = maps.Clone(copia[i].Campos)
	}
	return copia
}
