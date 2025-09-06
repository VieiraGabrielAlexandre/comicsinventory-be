package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/VieiraGabrielAlexandre/comicsinventory-be/controllers"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/db"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/repo"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/response"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/router"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/security"
	"github.com/VieiraGabrielAlexandre/comicsinventory-be/service"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

func main() {
	// Carrega .env em dev local (ignora erro em produção)
	_ = os.Setenv("PORT", "8080") // não usada no Lambda, mas seu código espera; deixamos default

	apiKey := mustGetenv("API_KEY")
	jwtSecret := mustGetenv("JWT_SECRET")
	jwtIssuer := mustGetenv("JWT_ISSUER")
	jwtTTL := atoiDefault(os.Getenv("JWT_TTL"), 1800) // 30 min

	// DB (externo). Lambda fora de VPC tem internet por padrão.
	sqlDB, err := db.New()
	if err != nil {
		log.Fatalf("db connect error: %v", err)
	}

	// JWT
	jwtSvc := security.NewAuthJWT(jwtSecret, jwtIssuer, int64(jwtTTL))

	// Guard: valida Bearer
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
		if iss, ok := claims["iss"].(string); !ok || iss != jwtIssuer {
			return errors.New("invalid issuer")
		}
		return nil
	}

	// Wiring
	itemsRepo := repo.NewItemsRepo(sqlDB)
	itemsSvc := service.NewItemService(itemsRepo)
	itemsCtrl := controllers.NewItemsController(itemsSvc)
	authCtrl := controllers.NewAuthController(jwtSvc, apiKey)

	// Router
	r := router.New(authGuard)
	r.Add(http.MethodGet, "/health", func(w http.ResponseWriter, _ *http.Request, _ router.Params) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}, false)

	r.Add(http.MethodPost, "/auth/token", authCtrl.Token, false)

	r.Add(http.MethodGet, "/items", itemsCtrl.Index, true)
	r.Add(http.MethodGet, "/items/{id}", itemsCtrl.Show, true)
	r.Add(http.MethodPost, "/items", itemsCtrl.Store, true)
	r.Add(http.MethodPut, "/items/{id}", itemsCtrl.Update, true)
	r.Add(http.MethodDelete, "/items/{id}", itemsCtrl.Destroy, true)

	// Adapter para Lambda Function URL
	adapter := httpadapter.NewV2(r)
	lambda.Start(adapter.ProxyWithContext)
}

func mustGetenv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing required env: %s", k)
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
