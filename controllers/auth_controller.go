package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/VieiraGabrielAlexandre/comicsinventory-be/response"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/router"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/security"
)

type AuthController struct {
	jwt    *security.AuthJWT
	apiKey string
}

func NewAuthController(jwt *security.AuthJWT, apiKey string) *AuthController {
	return &AuthController{jwt: jwt, apiKey: apiKey}
}

type tokenReq struct {
	APIKey string `json:"api_key"`
}

// POST /auth/token
func (c *AuthController) Token(w http.ResponseWriter, r *http.Request, _ router.Params) {
	if r.Method != http.MethodPost {
		response.JSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var body tokenReq
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if body.APIKey == "" || body.APIKey != c.apiKey {
		response.JSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
		return
	}

	token, err := c.jwt.Issue(map[string]any{"sub": "api-client"})
	if err != nil {
		response.JSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot issue token"})
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   c.jwt.GetTTL(),
	})
}
