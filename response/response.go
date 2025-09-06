package response

import (
	"encoding/json"
	"net/http"
)

// JSON escreve um objeto como resposta JSON.
// status é opcional (padrão 200).
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	// Encode com suporte a UTF-8 (já padrão do Go, não precisa de flag especial)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // evita escapar caracteres tipo "<" em Unicode
	_ = enc.Encode(data)
}
