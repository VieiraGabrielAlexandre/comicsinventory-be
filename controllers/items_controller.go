package controllers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/VieiraGabrielAlexandre/comicsinventory-be/response"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/router"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/service"
)

type ItemsController struct {
	svc *service.ItemService
}

func NewItemsController(s *service.ItemService) *ItemsController {
	return &ItemsController{svc: s}
}

// GET /items?page=&per_page=
func (c *ItemsController) Index(w http.ResponseWriter, r *http.Request, _ router.Params) {
	// sanitiza query params
	page := queryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	perPage := queryInt(r, "per_page", 15)
	if perPage < 1 {
		perPage = 1
	}
	if perPage > 100 {
		perPage = 100
	}

	total, err := c.svc.Count(r.Context())
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	pages := int(math.Max(1, math.Ceil(float64(total)/float64(perPage))))

	items, err := c.svc.ListPaginated(r.Context(), page, perPage)
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}

	// headers de paginação
	w.Header().Set("X-Total-Count", fmt.Sprintf("%d", total))
	w.Header().Set("X-Total-Pages", fmt.Sprintf("%d", pages))
	w.Header().Set("X-Per-Page", fmt.Sprintf("%d", perPage))
	w.Header().Set("X-Current-Page", fmt.Sprintf("%d", page))

	// Link header (RFC 5988)
	base := r.URL.Path
	qs := func(p, pp int) string { return fmt.Sprintf("?page=%d&per_page=%d", p, pp) }
	var links []string
	if page > 1 {
		links = append(links,
			fmt.Sprintf("<%s%s>; rel=\"first\"", base, qs(1, perPage)),
			fmt.Sprintf("<%s%s>; rel=\"prev\"", base, qs(page-1, perPage)))
	}
	if page < pages {
		links = append(links, fmt.Sprintf("<%s%s>; rel=\"next\"", base, qs(page+1, perPage)))
	}
	if page != pages && pages >= 1 {
		links = append(links, fmt.Sprintf("<%s%s>; rel=\"last\"", base, qs(pages, perPage)))
	}
	if len(links) > 0 {
		w.Header().Set("Link", joinLinks(links))
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"data": items,
		"meta": map[string]any{
			"total":       total,
			"page":        page,
			"per_page":    perPage,
			"total_pages": pages,
		},
	})
}

// GET /items/{id}
func (c *ItemsController) Show(w http.ResponseWriter, r *http.Request, p router.Params) {
	id, err := strconv.ParseInt(p["id"], 10, 64)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	it, err := c.svc.Get(r.Context(), id)
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if it == nil {
		response.JSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
		return
	}
	response.JSON(w, http.StatusOK, it)
}

// POST /items
func (c *ItemsController) Store(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var in service.ItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	id, err := c.svc.Create(r.Context(), in)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id})
}

// PUT /items/{id}
func (c *ItemsController) Update(w http.ResponseWriter, r *http.Request, p router.Params) {
	id, err := strconv.ParseInt(p["id"], 10, 64)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var in service.ItemInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	ok, err := c.svc.Update(r.Context(), id, in)
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if !ok {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "Not found or not updated"})
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"success": true})
}

// DELETE /items/{id}
func (c *ItemsController) Destroy(w http.ResponseWriter, r *http.Request, p router.Params) {
	id, err := strconv.ParseInt(p["id"], 10, 64)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	ok, err := c.svc.Delete(r.Context(), id)
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	if !ok {
		response.JSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func joinLinks(links []string) string {
	out := links[0]
	for i := 1; i < len(links); i++ {
		out += ", " + links[i]
	}
	return out
}
