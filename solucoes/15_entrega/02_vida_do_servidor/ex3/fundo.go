// Package fundo cuida de tarefas que continuam fora dos pedidos.
package fundo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

// Tarefa deve terminar logo que ctx for cancelado.
type Tarefa func(ctx context.Context) error

// Fundo guarda as tarefas em execucao. Crie com Novo.
type Fundo struct {
	l        *slog.Logger
	ctx      context.Context // cancelado por Parar
	cancelar context.CancelFunc
	wg       sync.WaitGroup

	mu     sync.Mutex
	parado bool           // protegido por mu
	ativas map[string]int // protegido por mu
}

// Novo escreve os erros das tarefas em l.
func Novo(l *slog.Logger) *Fundo {
	ctx, cancelar := context.WithCancel(context.Background())
	return &Fundo{l: l, ctx: ctx, cancelar: cancelar, ativas: make(map[string]int)}
}

// comecar executa f em outra goroutine, se ainda for permitido.
func (f *Fundo) comecar(nome string, corpo func()) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.parado {
		return false
	}
	f.ativas[nome]++
	f.wg.Go(func() {
		defer f.terminou(nome)
		corpo()
	})
	return true
}

func (f *Fundo) terminou(nome string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ativas[nome]--; f.ativas[nome] == 0 {
		delete(f.ativas, nome)
	}
}

// executar chama t, e registra o erro ou o panic.
func (f *Fundo) executar(nome string, t Tarefa) {
	defer func() {
		if v := recover(); v != nil {
			f.l.Error("panic em uma tarefa", "tarefa", nome, "erro", fmt.Sprint(v))
		}
	}()
	if err := t(f.ctx); err != nil && !(f.ctx.Err() != nil && errors.Is(err, context.Canceled)) {
		f.l.Error("a tarefa falhou", "tarefa", nome, "erro", err)
	}
}

// Uma executa t uma vez. Devolve false depois de Parar.
func (f *Fundo) Uma(nome string, t Tarefa) bool {
	return f.comecar(nome, func() { f.executar(nome, t) })
}

// Cada executa t de intervalo em intervalo, ate Parar.
func (f *Fundo) Cada(nome string, intervalo time.Duration, t Tarefa) bool {
	return f.comecar(nome, func() {
		relogio := time.NewTicker(intervalo)
		defer relogio.Stop()
		for {
			select {
			case <-f.ctx.Done():
				return
			case <-relogio.C:
				if f.ctx.Err() == nil {
					f.executar(nome, t)
				}
			}
		}
	})
}

// Parar cancela as tarefas e espera por elas, enquanto ctx deixar.
func (f *Fundo) Parar(ctx context.Context) error {
	f.mu.Lock()
	f.parado = true
	f.mu.Unlock()
	f.cancelar()
	fim := make(chan struct{})
	go func() {
		f.wg.Wait()
		close(fim)
	}()
	select {
	case <-fim:
		return nil
	case <-ctx.Done():
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return fmt.Errorf("ainda em execucao: %s: %w", strings.Join(slices.Sorted(maps.Keys(f.ativas)), ", "), ctx.Err())
}
