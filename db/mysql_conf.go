package db

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

func New() (*sql.DB, error) {
	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "3306")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	tlsMode := getenv("DB_TLS", "required") // required | skip-verify | custom-ca | false

	// TLS profiles
	switch tlsMode {
	case "required":
		// usa CA do sistema
		if err := mysql.RegisterTLSConfig("required", &tls.Config{
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return nil, fmt.Errorf("register tls(required): %w", err)
		}
	case "skip-verify":
		if err := mysql.RegisterTLSConfig("skip-verify", &tls.Config{
			InsecureSkipVerify: true,
			MinVersion:         tls.VersionTLS12,
		}); err != nil {
			return nil, fmt.Errorf("register tls(skip-verify): %w", err)
		}
	case "custom-ca":
		caPath := os.Getenv("DB_CA_PATH")
		if caPath == "" {
			return nil, fmt.Errorf("DB_CA_PATH não definido para custom-ca")
		}
		pem, err := os.ReadFile(caPath)
		if err != nil {
			return nil, fmt.Errorf("lendo CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("falha ao anexar CA")
		}
		if err := mysql.RegisterTLSConfig("custom", &tls.Config{
			RootCAs:    pool,
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return nil, fmt.Errorf("register tls(custom): %w", err)
		}
	case "false":
		// sem TLS
	default:
		// fallback para required
		if err := mysql.RegisterTLSConfig("required", &tls.Config{
			MinVersion: tls.VersionTLS12,
		}); err != nil {
			return nil, fmt.Errorf("register tls(required): %w", err)
		}
		tlsMode = "required"
	}

	// monta DSN
	params := "parseTime=true&loc=Local"
	switch tlsMode {
	case "required":
		params += "&tls=required"
	case "skip-verify":
		params += "&tls=skip-verify"
	case "custom-ca":
		params += "&tls=custom"
	case "false":
		// nada
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", user, pass, host, port, name, params)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(60 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
