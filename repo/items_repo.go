package repo

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Item espelha sua tabela `items`.
type Item struct {
	ID        int64     `json:"id"`
	Tipo      string    `json:"tipo"` // "hq" | "livro"
	Nome      string    `json:"nome"`
	Volume    *string   `json:"volume,omitempty"`
	Editora   *string   `json:"editora,omitempty"`
	Valor     *float64  `json:"valor,omitempty"`
	Autor     *string   `json:"autor,omitempty"`
	ISBN      *string   `json:"isbn,omitempty"`
	Idioma    *string   `json:"idioma,omitempty"`
	Status    *string   `json:"status,omitempty"` // "na_estante"|"vendido"|"desejado"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ItemsRepo struct{ db *sql.DB }

func NewItemsRepo(db *sql.DB) *ItemsRepo { return &ItemsRepo{db: db} }

// ---------- equivalentes aos seus métodos PHP ----------

// SELECT * FROM items ORDER BY nome
func (r *ItemsRepo) FindAll(ctx context.Context) ([]Item, error) {
	const q = `SELECT id,tipo,nome,volume,editora,valor,autor,isbn,idioma,status,created_at,updated_at
	           FROM items ORDER BY nome`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
	}
	return out, rows.Err()
}

// SELECT * FROM items WHERE id=?
func (r *ItemsRepo) Find(ctx context.Context, id int64) (*Item, error) {
	const q = `SELECT id,tipo,nome,volume,editora,valor,autor,isbn,idioma,status,created_at,updated_at
	           FROM items WHERE id=?`
	row := r.db.QueryRowContext(ctx, q, id)
	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return it, err
}

// INSERT ... RETURN last insert id
func (r *ItemsRepo) Create(ctx context.Context, it *Item) (int64, error) {
	const q = `
INSERT INTO items (tipo,nome,volume,editora,valor,autor,isbn,idioma,status)
VALUES (?,?,?,?,?,?,?,?,?)`
	res, err := r.db.ExecContext(ctx, q,
		it.Tipo, it.Nome, it.Volume, it.Editora, it.Valor,
		it.Autor, it.ISBN, it.Idioma, it.Status,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UPDATE total (todas as colunas). Se quiser parcial, me avise que troco.
func (r *ItemsRepo) Update(ctx context.Context, id int64, it *Item) (bool, error) {
	const q = `
UPDATE items
   SET tipo=?,
       nome=?,
       volume=?,
       editora=?,
       valor=?,
       autor=?,
       isbn=?,
       idioma=?,
       status=?
 WHERE id=?`
	res, err := r.db.ExecContext(ctx, q,
		it.Tipo, it.Nome, it.Volume, it.Editora, it.Valor,
		it.Autor, it.ISBN, it.Idioma, it.Status,
		id,
	)
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

func (r *ItemsRepo) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM items WHERE id=?`, id)
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

func (r *ItemsRepo) CountAll(ctx context.Context) (int64, error) {
	var n int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM items`).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

// ORDER BY id DESC LIMIT ? OFFSET ?
func (r *ItemsRepo) FindPage(ctx context.Context, page, perPage int) ([]Item, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	offset := (page - 1) * perPage

	const q = `SELECT id,tipo,nome,volume,editora,valor,autor,isbn,idioma,status,created_at,updated_at
	           FROM items
	           ORDER BY id DESC
	           LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, q, perPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *it)
	}
	return out, rows.Err()
}

// ---------- helpers ----------

type rowScanner interface {
	Scan(dest ...any) error
}

// converte SQL -> Item, lidando com NULLs corretamente
func scanItem(s rowScanner) (*Item, error) {
	var (
		id        int64
		tipo      string
		nome      string
		volumeNS  sql.NullString
		editoraNS sql.NullString
		valorNF   sql.NullFloat64
		autorNS   sql.NullString
		isbnNS    sql.NullString
		idiomaNS  sql.NullString
		statusNS  sql.NullString
		createdAt time.Time
		updatedAt time.Time
	)

	if err := s.Scan(
		&id, &tipo, &nome,
		&volumeNS, &editoraNS, &valorNF,
		&autorNS, &isbnNS, &idiomaNS, &statusNS,
		&createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}

	it := &Item{
		ID:        id,
		Tipo:      tipo,
		Nome:      nome,
		Volume:    nullStringPtr(volumeNS),
		Editora:   nullStringPtr(editoraNS),
		Valor:     nullFloat64Ptr(valorNF),
		Autor:     nullStringPtr(autorNS),
		ISBN:      nullStringPtr(isbnNS),
		Idioma:    nullStringPtr(idiomaNS),
		Status:    nullStringPtr(statusNS),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	return it, nil
}

func nullStringPtr(ns sql.NullString) *string {
	if ns.Valid {
		v := ns.String
		return &v
	}
	return nil
}

func nullFloat64Ptr(nf sql.NullFloat64) *float64 {
	if nf.Valid {
		v := nf.Float64
		return &v
	}
	return nil
}
