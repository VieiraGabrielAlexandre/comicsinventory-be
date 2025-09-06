package service

import (
	"context"
	"errors"

	"github.com/VieiraGabrielAlexandre/comicsinventory-be/repo"
)

type ItemInput struct {
	Tipo    string   `json:"tipo"` // "hq"|"livro"
	Nome    string   `json:"nome"` // required
	Volume  *string  `json:"volume,omitempty"`
	Editora *string  `json:"editora,omitempty"`
	Valor   *float64 `json:"valor,omitempty"`
	Autor   *string  `json:"author,omitempty"`
	ISBN    *string  `json:"isbn,omitempty"`
	Idioma  *string  `json:"idioma,omitempty"`
	Status  *string  `json:"status,omitempty"` // "na_estante"|"vendido"|"desejado"
}

type ItemService struct {
	r *repo.ItemsRepo
}

func NewItemService(r *repo.ItemsRepo) *ItemService { return &ItemService{r: r} }

func (s *ItemService) Count(ctx context.Context) (int64, error) {
	return s.r.CountAll(ctx)
}

func (s *ItemService) ListPaginated(ctx context.Context, page, perPage int) ([]repo.Item, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	if perPage > 100 {
		perPage = 100
	}
	return s.r.FindPage(ctx, page, perPage)
}

func (s *ItemService) Get(ctx context.Context, id int64) (*repo.Item, error) {
	return s.r.Find(ctx, id)
}

func (s *ItemService) Create(ctx context.Context, in ItemInput) (int64, error) {
	if in.Nome == "" {
		return 0, errors.New("nome é obrigatório")
	}
	it := &repo.Item{
		Tipo:    pickStr(in.Tipo, "hq"),
		Nome:    in.Nome,
		Volume:  in.Volume,
		Editora: in.Editora,
		Valor:   in.Valor,
		Autor:   in.Autor,
		ISBN:    in.ISBN,
		Idioma:  in.Idioma,
		Status:  in.Status,
	}
	return s.r.Create(ctx, it)
}

func (s *ItemService) Update(ctx context.Context, id int64, in ItemInput) (bool, error) {
	it := &repo.Item{
		ID:      id,
		Tipo:    in.Tipo, // string vazia = manter no repo.Update se você preferir update parcial
		Nome:    in.Nome,
		Volume:  in.Volume,
		Editora: in.Editora,
		Valor:   in.Valor,
		Autor:   in.Autor,
		ISBN:    in.ISBN,
		Idioma:  in.Idioma,
		Status:  in.Status,
	}
	return s.r.Update(ctx, id, it)
}

func (s *ItemService) Delete(ctx context.Context, id int64) (bool, error) {
	return s.r.Delete(ctx, id)
}

func pickStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
