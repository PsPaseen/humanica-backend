package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"humanica-back/handlers"
	"humanica-back/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load() // .env is optional; real env vars win

	db, err := pgxpool.New(context.Background(), mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("database: ", err)
	}

	h := handlers.New(
		repositories.NewEmployeeRepository(db),
		repositories.NewPhotoStorage(mustEnv("SUPABASE_URL"), mustEnv("SUPABASE_SECRET_KEY"), env("SUPABASE_BUCKET", "profile-photos")),
		mustEnv("JWT_SECRET"),
	)

	addr := ":" + env("PORT", "8080")
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, cors(env("CORS_ORIGIN", "http://localhost:5173"), h.Routes())))
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("missing env %s", key)
	}
	return v
}
