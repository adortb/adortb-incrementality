package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/adortb/adortb-incrementality/internal/analysis"
	"github.com/adortb/adortb-incrementality/internal/api"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	pgDSN := getEnv("PG_DSN", "postgres://localhost:5432/adortb?sslmode=disable")
	chDSN := getEnv("CH_DSN", "clickhouse://localhost:9000?database=adortb")
	port := getEnv("PORT", "8103")

	db, err := sql.Open("postgres", pgDSN)
	if err != nil {
		log.Fatalf("open pg: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("ping pg: %v", err)
	}

	ch, err := clickhouse.Open(&clickhouse.Options{Addr: []string{chDSN}})
	if err != nil {
		log.Fatalf("open ch: %v", err)
	}

	aggregator := analysis.NewAggregator(ch)
	reporter := analysis.NewReporter(db, aggregator)
	handler := api.NewHandler(db, reporter)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	mux.Handle("/metrics", promhttp.Handler())

	addr := fmt.Sprintf(":%s", port)
	log.Printf("incrementality service listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
