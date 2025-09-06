package main

import (
	"errors"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	// seu módulo
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/controllers"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/db"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/repo"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/response"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/router"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/security"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/service"
)

func main() {

	_ = godotenv.Load() // carrega variáveis de um arquivo .env na raiz

	// ==== Config ====
	port := getenv("PORT", "8081")

	apiKey := mustGetenv("API_KEY")
	jwtSecret := mustGetenv("JWT_SECRET")
	jwtIssuer := mustGetenv("JWT_ISSUER")
	jwtTTL := atoiDefault(os.Getenv("JWT_TTL"), 900) // seg; padrão 15 min

	// ==== DB ====
	sqlDB, err := db.New()
	if err != nil {
		log.Fatalf("erro ao conectar no banco: %v", err)
	}

	// ==== JWT / Auth ====
	jwtSvc := security.NewAuthJWT(jwtSecret, jwtIssuer, int64(jwtTTL))

	// Guard: valida Authorization: Bearer <token>
	authGuard := func(r *http.Request) error {
		bearer := r.Header.Get("Authorization")
		if !strings.HasPrefix(bearer, "Bearer ") {
			return errors.New("missing bearer")
		}
		token := strings.TrimSpace(strings.TrimPrefix(bearer, "Bearer "))
		claims, err := jwtSvc.Verify(token)
		if err != nil {
			return err
		}
		// opcional: reforçar issuer
		if iss, ok := claims["iss"].(string); !ok || iss != jwtIssuer {
			return errors.New("invalid issuer")
		}
		// você pode anexar claims no contexto se quiser
		return nil
	}

	// ==== Wiring repo -> service -> controllers ====
	itemsRepo := repo.NewItemsRepo(sqlDB)
	itemsSvc := service.NewItemService(itemsRepo)
	itemsCtrl := controllers.NewItemsController(itemsSvc)

	authCtrl := controllers.NewAuthController(jwtSvc, apiKey)

	// ==== Router ====
	r := router.New(authGuard)

	// Pública
	r.Add(http.MethodGet, "/health", func(w http.ResponseWriter, _ *http.Request, _ router.Params) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}, false)

	// Auth pública
	r.Add(http.MethodPost, "/auth/token", authCtrl.Token, false)

	// Items (protegidas)
	r.Add(http.MethodGet, "/items", itemsCtrl.Index, true)
	r.Add(http.MethodGet, "/items/{id}", itemsCtrl.Show, true)
	r.Add(http.MethodPost, "/items", itemsCtrl.Store, true)
	r.Add(http.MethodPut, "/items/{id}", itemsCtrl.Update, true)
	r.Add(http.MethodDelete, "/items/{id}", itemsCtrl.Destroy, true)

	log.Printf("🚀 API ouvindo em :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(r)))
}

// ===== helpers =====

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func mustGetenv(k string) string {
	v := os.Getenv(k)

	if v == "" {
		log.Fatalf("variável de ambiente obrigatória ausente: %s", k)
	}
	return v
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

// CORS simples (ajuste Allow-Origin p/ produção)
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
