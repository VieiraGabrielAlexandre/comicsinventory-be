package router

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

type Params map[string]string

// Handler recebe o writer, a request e os params extraídos do path.
type Handler func(w http.ResponseWriter, r *http.Request, params Params)

// AuthGuard deve validar a request (ex: Authorization: Bearer ...).
// Retorne nil se ok; qualquer erro será convertido em 401.
type AuthGuard func(r *http.Request) error

type route struct {
	method     string
	regex      *regexp.Regexp
	paramNames []string
	handler    Handler
	protected  bool
}

type Router struct {
	routes    []route
	authGuard AuthGuard
}

// New cria um roteador; passe um auth guard. Se não precisar, use nil.
func New(auth AuthGuard) *Router {
	return &Router{authGuard: auth}
}

// Add registra uma rota.
// path aceita segmentos com {nome}: ex: "/users/{id}/posts/{slug}"
func (rt *Router) Add(method, path string, handler Handler, protected bool) {
	rx, names := pathToRegex(path)
	rt.routes = append(rt.routes, route{
		method:     strings.ToUpper(method),
		regex:      rx,
		paramNames: names,
		handler:    handler,
		protected:  protected,
	})
}

// ServeHTTP implementa http.Handler
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	method := r.Method

	for _, ro := range rt.routes {
		if method != ro.method {
			continue
		}
		matches := ro.regex.FindStringSubmatch(path)
		if matches == nil {
			continue
		}

		// Autorização, se necessário
		if ro.protected && rt.authGuard != nil {
			if err := rt.authGuard(r); err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
				return
			}
		}

		// Monta params a partir dos grupos nomeados
		params := make(Params, len(ro.paramNames))
		for i, name := range ro.paramNames {
			// SubexpNames()[0] é o match completo; os nomes começam do índice 1
			params[name] = matches[i+1]
		}

		ro.handler(w, r, params)
		return
	}

	writeJSON(w, http.StatusNotFound, map[string]string{
		"error": "Route not found",
	})
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// Converte "/users/{id}/posts/{slug}" em regex ^/users/([^/]+)/posts/([^/]+)$
// e devolve também a lista de nomes ["id","slug"].
func pathToRegex(path string) (*regexp.Regexp, []string) {
	var names []string

	// substitui {nome} por um grupo capturante e guarda o nome
	pattern := regexp.MustCompile(`\{([a-z_][a-z0-9_]*)\}`).ReplaceAllStringFunc(path, func(m string) string {
		name := m[1 : len(m)-1] // remove {}
		names = append(names, name)
		return `([^/]+)`
	})

	// ancora e garante correspondência exata do path
	pattern = "^" + pattern + "$"
	return regexp.MustCompile(pattern), names
}
