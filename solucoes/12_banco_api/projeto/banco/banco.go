// Package banco guarda tarefas em um arquivo SQLite.
package banco

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"exemplo.com/tarefas/tarefa"
)

// Cada passo e executado uma vez so. Nunca mude um passo antigo.
var passos = []string{`
	CREATE TABLE tarefas (
		id     INTEGER PRIMARY KEY AUTOINCREMENT,
		titulo TEXT    NOT NULL,
		feita  INTEGER NOT NULL DEFAULT 0,
		prazo  TEXT    NOT NULL DEFAULT ''
	);
	CREATE TABLE etiquetas (
		tarefa_id INTEGER NOT NULL REFERENCES tarefas (id) ON DELETE CASCADE,
		nome      TEXT    NOT NULL,
		PRIMARY KEY (tarefa_id, nome)
	);`,
	`CREATE INDEX etiquetas_nome ON etiquetas (nome)`,
}

// Banco e um tarefa.Armazem. Crie com Abrir.
type Banco struct {
	db *sql.DB
}

// Abrir abre o banco e o atualiza.
func Abrir(arquivo string) (*Banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(wal)")
	if err != nil {
		return nil, err
	}
	b := &Banco{db: db}
	if err := b.migrar(); err != nil {
		db.Close()
		return nil, fmt.Errorf("abrir %s: %w", arquivo, err)
	}
	return b, nil
}

// Fechar fecha o banco.
func (b *Banco) Fechar() error { return b.db.Close() }

func (b *Banco) comTx(ctx context.Context, f func(tx *sql.Tx) error) error {
	tx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (b *Banco) migrar() error {
	var versao int
	if err := b.db.QueryRow("PRAGMA user_version").Scan(&versao); err != nil {
		return err
	}
	if versao > len(passos) {
		return errors.New("o banco e de uma versao mais nova")
	}
	for ; versao < len(passos); versao++ {
		err := b.comTx(context.Background(), func(tx *sql.Tx) error {
			if _, err := tx.Exec(passos[versao]); err != nil {
				return err
			}
			_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", versao+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migracao %d: %w", versao+1, err)
		}
	}
	return nil
}

func gravarEtiquetas(ctx context.Context, tx *sql.Tx, t tarefa.Tarefa) error {
	for _, nome := range t.Etiquetas {
		if _, err := tx.ExecContext(ctx, "INSERT INTO etiquetas (tarefa_id, nome) VALUES (?, ?)", t.ID, nome); err != nil {
			return err
		}
	}
	return nil
}

func alcancou(r sql.Result) error {
	n, err := r.RowsAffected()
	if err == nil && n == 0 {
		return tarefa.ErrNaoExiste
	}
	return err
}

// Criar grava uma tarefa e devolve-a com o ID.
func (b *Banco) Criar(ctx context.Context, t tarefa.Tarefa) (tarefa.Tarefa, error) {
	err := b.comTx(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, "INSERT INTO tarefas (titulo, feita, prazo) VALUES (?, ?, ?)", t.Titulo, t.Feita, t.Prazo)
		if err != nil {
			return err
		}
		if t.ID, err = r.LastInsertId(); err != nil {
			return err
		}
		return gravarEtiquetas(ctx, tx, t)
	})
	return t, err
}

// ler junta as linhas da consulta, que tem uma linha por etiqueta.
func (b *Banco) ler(ctx context.Context, condicoes []string, limite int, valores ...any) ([]tarefa.Tarefa, error) {
	onde := ""
	if len(condicoes) > 0 {
		onde = "WHERE " + strings.Join(condicoes, " AND ")
	}
	linhas, err := b.db.QueryContext(ctx, `
		SELECT t.id, t.titulo, t.feita, t.prazo, e.nome
		FROM (SELECT * FROM tarefas `+onde+` ORDER BY id LIMIT ?) t
		LEFT JOIN etiquetas e ON e.tarefa_id = t.id
		ORDER BY t.id, e.nome`, append(valores, limite)...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []tarefa.Tarefa{}
	for linhas.Next() {
		t := tarefa.Tarefa{Etiquetas: []string{}}
		var etiqueta *string
		if err := linhas.Scan(&t.ID, &t.Titulo, &t.Feita, &t.Prazo, &etiqueta); err != nil {
			return nil, err
		}
		if len(lista) == 0 || lista[len(lista)-1].ID != t.ID {
			lista = append(lista, t)
		}
		if etiqueta != nil {
			ultima := &lista[len(lista)-1]
			ultima.Etiquetas = append(ultima.Etiquetas, *etiqueta)
		}
	}
	return lista, linhas.Err()
}

// Ver busca uma tarefa.
func (b *Banco) Ver(ctx context.Context, id int64) (tarefa.Tarefa, error) {
	lista, err := b.ler(ctx, []string{"id = ?"}, 1, id)
	if err != nil {
		return tarefa.Tarefa{}, err
	}
	if len(lista) == 0 {
		return tarefa.Tarefa{}, tarefa.ErrNaoExiste
	}
	return lista[0], nil
}

// Listar devolve as tarefas do filtro, em ordem de id.
func (b *Banco) Listar(ctx context.Context, f tarefa.Filtro) ([]tarefa.Tarefa, error) {
	condicoes, valores := []string{"id > ?"}, []any{f.Depois}
	if f.Feita != nil {
		condicoes, valores = append(condicoes, "feita = ?"), append(valores, *f.Feita)
	}
	if f.Etiqueta != "" {
		condicoes = append(condicoes, "id IN (SELECT tarefa_id FROM etiquetas WHERE nome = ?)")
		valores = append(valores, strings.ToLower(f.Etiqueta))
	}
	if f.Busca != "" {
		condicoes = append(condicoes, "instr(lower(titulo), lower(?)) > 0")
		valores = append(valores, f.Busca)
	}
	return b.ler(ctx, condicoes, f.Limite, valores...)
}

// Mudar troca todos os campos da tarefa com o mesmo id.
func (b *Banco) Mudar(ctx context.Context, t tarefa.Tarefa) error {
	return b.comTx(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, "UPDATE tarefas SET titulo = ?, feita = ?, prazo = ? WHERE id = ?", t.Titulo, t.Feita, t.Prazo, t.ID)
		if err != nil {
			return err
		}
		if err := alcancou(r); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM etiquetas WHERE tarefa_id = ?", t.ID); err != nil {
			return err
		}
		return gravarEtiquetas(ctx, tx, t)
	})
}

// Apagar remove a tarefa e as etiquetas dela.
func (b *Banco) Apagar(ctx context.Context, id int64) error {
	r, err := b.db.ExecContext(ctx, "DELETE FROM tarefas WHERE id = ?", id)
	if err != nil {
		return err
	}
	return alcancou(r)
}
