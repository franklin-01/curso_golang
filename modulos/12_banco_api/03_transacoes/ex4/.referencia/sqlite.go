package armazem

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// AUTOINCREMENT garante que o id de um apagado nunca volte.
var passos = []string{`
	CREATE TABLE livros (
		id     INTEGER PRIMARY KEY AUTOINCREMENT,
		titulo TEXT NOT NULL
	);
	CREATE TABLE marcadores (
		livro_id INTEGER NOT NULL REFERENCES livros (id) ON DELETE CASCADE,
		nome     TEXT    NOT NULL,
		PRIMARY KEY (livro_id, nome)
	);
	CREATE INDEX marcadores_nome ON marcadores (nome);`,
}

// SQLite e um Armazem em um banco. Crie com AbrirSQLite.
type SQLite struct {
	db *sql.DB
}

// AbrirSQLite abre o banco, que e criado se nao existir.
func AbrirSQLite(arquivo string) (*SQLite, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if err := migrar(db, passos); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLite{db: db}, nil
}

// Fechar fecha o banco.
func (s *SQLite) Fechar() error { return s.db.Close() }

func gravarMarcadores(tx *sql.Tx, l Livro) error {
	for _, nome := range arrumar(l.Marcadores) {
		if _, err := tx.Exec("INSERT INTO marcadores (livro_id, nome) VALUES (?, ?)", l.ID, nome); err != nil {
			return err
		}
	}
	return nil
}

func alcancou(r sql.Result) error {
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNaoExiste
	}
	return nil
}

func (s *SQLite) Incluir(l Livro) (Livro, error) {
	err := comTx(s.db, func(tx *sql.Tx) error {
		r, err := tx.Exec("INSERT INTO livros (titulo) VALUES (?)", l.Titulo)
		if err != nil {
			return err
		}
		id, err := r.LastInsertId()
		if err != nil {
			return err
		}
		l.ID = int(id)
		return gravarMarcadores(tx, l)
	})
	if err != nil {
		return Livro{}, err
	}
	l.Marcadores = arrumar(l.Marcadores)
	return l, nil
}

func (s *SQLite) Mudar(l Livro) error {
	return comTx(s.db, func(tx *sql.Tx) error {
		r, err := tx.Exec("UPDATE livros SET titulo = ? WHERE id = ?", l.Titulo, l.ID)
		if err != nil {
			return err
		}
		if err := alcancou(r); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM marcadores WHERE livro_id = ?", l.ID); err != nil {
			return err
		}
		return gravarMarcadores(tx, l)
	})
}

func (s *SQLite) Apagar(id int) error {
	r, err := s.db.Exec("DELETE FROM livros WHERE id = ?", id)
	if err != nil {
		return err
	}
	return alcancou(r)
}

func (s *SQLite) Buscar(marcador string) ([]Livro, error) {
	linhas, err := s.db.Query(`
		SELECT l.id, l.titulo, m.nome
		FROM livros l LEFT JOIN marcadores m ON m.livro_id = l.id
		WHERE ? = '' OR l.id IN (SELECT livro_id FROM marcadores WHERE nome = ?)
		ORDER BY l.id, m.nome`, marcador, marcador)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []Livro
	for linhas.Next() {
		var l Livro
		var nome *string // NULL: o livro nao tem marcadores
		if err := linhas.Scan(&l.ID, &l.Titulo, &nome); err != nil {
			return nil, err
		}
		if len(lista) == 0 || lista[len(lista)-1].ID != l.ID {
			lista = append(lista, l)
		}
		if nome != nil {
			ultimo := &lista[len(lista)-1]
			ultimo.Marcadores = append(ultimo.Marcadores, *nome)
		}
	}
	return lista, linhas.Err()
}
