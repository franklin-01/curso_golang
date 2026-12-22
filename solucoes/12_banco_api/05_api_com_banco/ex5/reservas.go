// Package reservas e uma API de reserva de salas.
package reservas

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"modernc.org/sqlite"
)

const maximo = 8 * time.Hour

var (
	errNaoExiste = errors.New("reserva nao existe")
	errRepetida  = errors.New("ja existe uma sala com esse nome")
	errOcupada   = errors.New("a sala esta ocupada nesse horario")
	errComecou   = errors.New("a reserva ja comecou")
	errSala      = errors.New("a sala nao existe")
)

// Sala que pode ser reservada.
type Sala struct {
	ID      int64  `json:"id"`
	Nome    string `json:"nome"`
	Lugares int    `json:"lugares"`
}

// Reserva de uma sala. Os horarios sao sempre em UTC.
type Reserva struct {
	ID     int64     `json:"id"`
	SalaID int64     `json:"sala_id"`
	Quem   string    `json:"quem"`
	Inicio time.Time `json:"inicio"`
	Fim    time.Time `json:"fim"`
}

// API atende os pedidos. Crie com Novo.
type API struct {
	db    *sql.DB
	agora func() time.Time
	mux   *http.ServeMux
}

// Novo abre o banco e prepara as rotas.
func Novo(arquivo string, agora func() time.Time) (*API, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS salas (
			id      INTEGER PRIMARY KEY,
			nome    TEXT    NOT NULL UNIQUE,
			lugares INTEGER NOT NULL CHECK (lugares > 0)
		);
		CREATE TABLE IF NOT EXISTS reservas (
			id      INTEGER PRIMARY KEY AUTOINCREMENT,
			sala_id INTEGER NOT NULL REFERENCES salas (id),
			quem    TEXT    NOT NULL,
			inicio  TEXT    NOT NULL,
			fim     TEXT    NOT NULL CHECK (fim > inicio)
		);
		CREATE INDEX IF NOT EXISTS reservas_sala ON reservas (sala_id, inicio);`)
	if err != nil {
		db.Close()
		return nil, err
	}
	a := &API{db: db, agora: agora, mux: http.NewServeMux()}
	a.mux.HandleFunc("POST /salas", a.criarSala)
	a.mux.HandleFunc("GET /salas/livres", a.livres)
	a.mux.HandleFunc("POST /reservas", a.criar)
	a.mux.HandleFunc("GET /reservas", a.listar)
	a.mux.HandleFunc("DELETE /reservas/{id}", a.apagar)
	return a, nil
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

// Fechar fecha o banco.
func (a *API) Fechar() error { return a.db.Close() }

func texto(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func trocar(err error, codigo int, novo error) error {
	var e *sqlite.Error
	if errors.As(err, &e) && e.Code() == codigo {
		return novo
	}
	return err
}

func (a *API) gravarSala(ctx context.Context, s Sala) (Sala, error) {
	r, err := a.db.ExecContext(ctx, "INSERT INTO salas (nome, lugares) VALUES (?, ?)", s.Nome, s.Lugares)
	if err != nil {
		return Sala{}, trocar(err, 2067, errRepetida)
	}
	s.ID, err = r.LastInsertId()
	return s, err
}

// gravar confere e grava em um comando so.
func (a *API) gravar(ctx context.Context, n Reserva) (Reserva, error) {
	r, err := a.db.ExecContext(ctx, `INSERT INTO reservas (sala_id, quem, inicio, fim)
		SELECT ?, ?, ?, ? WHERE NOT EXISTS (
			SELECT 1 FROM reservas r WHERE r.sala_id = ? AND r.inicio < ? AND r.fim > ?
		)`, n.SalaID, n.Quem, texto(n.Inicio), texto(n.Fim), n.SalaID, texto(n.Fim), texto(n.Inicio))
	if err != nil {
		return Reserva{}, trocar(err, 787, errSala)
	}
	if gravadas, err := r.RowsAffected(); err != nil || gravadas == 0 {
		return Reserva{}, errors.Join(err, errOcupada)
	}
	n.ID, err = r.LastInsertId()
	return n, err
}

func (a *API) salasLivres(ctx context.Context, inicio, fim time.Time, lugares int) ([]Sala, error) {
	linhas, err := a.db.QueryContext(ctx, `SELECT s.id, s.nome, s.lugares FROM salas s
		WHERE s.lugares >= ? AND NOT EXISTS (
			SELECT 1 FROM reservas r WHERE r.sala_id = s.id AND r.inicio < ? AND r.fim > ?
		) ORDER BY s.lugares, s.nome`, lugares, texto(fim), texto(inicio))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []Sala{}
	for linhas.Next() {
		var s Sala
		if err := linhas.Scan(&s.ID, &s.Nome, &s.Lugares); err != nil {
			return nil, err
		}
		lista = append(lista, s)
	}
	return lista, linhas.Err()
}

func (a *API) doDia(ctx context.Context, dia time.Time) ([]Reserva, error) {
	linhas, err := a.db.QueryContext(ctx, `SELECT id, sala_id, quem, inicio, fim FROM reservas
		WHERE inicio >= ? AND inicio < ? ORDER BY inicio, sala_id`, texto(dia), texto(dia.AddDate(0, 0, 1)))
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []Reserva{}
	for linhas.Next() {
		var n Reserva
		var inicio, fim string
		if err := linhas.Scan(&n.ID, &n.SalaID, &n.Quem, &inicio, &fim); err != nil {
			return nil, err
		}
		var err1, err2 error
		n.Inicio, err1 = time.Parse(time.RFC3339, inicio)
		n.Fim, err2 = time.Parse(time.RFC3339, fim)
		if err := errors.Join(err1, err2); err != nil {
			return nil, err
		}
		lista = append(lista, n)
	}
	return lista, linhas.Err()
}

func (a *API) remover(ctx context.Context, id int64) error {
	var s string
	err := a.db.QueryRowContext(ctx, "SELECT inicio FROM reservas WHERE id = ?", id).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return errNaoExiste
	}
	if err != nil {
		return err
	}
	inicio, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return err
	}
	if !inicio.After(a.agora()) {
		return errComecou
	}
	_, err = a.db.ExecContext(ctx, "DELETE FROM reservas WHERE id = ?", id)
	return err
}

func (a *API) criarSala(w http.ResponseWriter, r *http.Request) {
	var s Sala
	if !ler(w, r, &s) {
		return
	}
	if s.Nome == "" || s.Lugares < 1 {
		responderErro(w, http.StatusUnprocessableEntity, "informe o nome e os lugares")
		return
	}
	s, err := a.gravarSala(r.Context(), s)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, s)
}

func (a *API) livres(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	inicio, err1 := time.Parse(time.RFC3339, q.Get("inicio"))
	fim, err2 := time.Parse(time.RFC3339, q.Get("fim"))
	lugares, err3 := 1, error(nil)
	if q.Has("lugares") {
		lugares, err3 = strconv.Atoi(q.Get("lugares"))
	}
	if errors.Join(err1, err2, err3) != nil || !fim.After(inicio) {
		responderErro(w, http.StatusBadRequest, "inicio, fim ou lugares invalidos")
		return
	}
	lista, err := a.salasLivres(r.Context(), inicio, fim, lugares)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

// validar devolve a mensagem do problema, ou "".
func (a *API) validar(n Reserva) string {
	switch {
	case n.Quem == "":
		return "informe quem reserva"
	case !n.Fim.After(n.Inicio):
		return "o fim precisa ser depois do inicio"
	case n.Fim.Sub(n.Inicio) > maximo:
		return "a reserva pode ter no maximo 8 horas"
	case n.Inicio.Before(a.agora()):
		return "o inicio esta no passado"
	}
	return ""
}

func (a *API) criar(w http.ResponseWriter, r *http.Request) {
	var n Reserva
	if !ler(w, r, &n) {
		return
	}
	n.Inicio, n.Fim = n.Inicio.UTC(), n.Fim.UTC()
	if problema := a.validar(n); problema != "" {
		responderErro(w, http.StatusUnprocessableEntity, problema)
		return
	}
	n, err := a.gravar(r.Context(), n)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, n)
}

func (a *API) listar(w http.ResponseWriter, r *http.Request) {
	dia, err := time.Parse(time.DateOnly, r.URL.Query().Get("dia"))
	if err != nil {
		responderErro(w, http.StatusBadRequest, "dia invalido; use 2026-03-10")
		return
	}
	lista, err := a.doDia(r.Context(), dia)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

func (a *API) apagar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	if err := a.remover(r.Context(), id); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
