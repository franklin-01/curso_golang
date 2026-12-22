package busca

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type Produto struct {
	ID        int64
	Nome      string
	Categoria string // "" quando nao tem
	Preco     int
}

type Filtro struct {
	Nome         string
	Minimo       *int
	Maximo       *int
	Categorias   []string
	SemCategoria bool
	Ordem        string
	Limite       int
}

// Exemplo cria um banco com alguns produtos.
func Exemplo(arquivo string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE produtos (id INTEGER PRIMARY KEY, nome TEXT NOT NULL, categoria TEXT, preco INTEGER NOT NULL);
		INSERT INTO produtos (nome, categoria, preco) VALUES
			('suco 100% uva', 'bebida', 900), ('cafe', 'bebida', 1500), ('pao', 'padaria', 100),
			('bolo', 'padaria', 1500), ('vela', NULL, 300), ('copo d''agua', NULL, 100), ('a_b', 'outros', 0);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
