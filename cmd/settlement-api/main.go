package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/asharansari/finsettle-chain/internal/settlementapi"
)

func main() {
	addr := env("FINSETTLE_API_ADDR", ":8080")
	client := settlementapi.NewCLIChainClient(settlementapi.CLIConfig{
		Binary:  env("FINSETTLE_CHAIN_BIN", "finsettle-chaind"),
		ChainID: env("FINSETTLE_CHAIN_ID", "finsettlechain"),
		From:    env("FINSETTLE_FROM", "alice"),
		Fees:    env("FINSETTLE_FEES", "1stake"),
		Timeout: 20 * time.Second,
	})
	server := settlementapi.NewServer(client)

	log.Printf("settlement api listening on %s", addr)
	if err := http.ListenAndServe(addr, server.Routes()); err != nil {
		log.Fatal(err)
	}
}

func env(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
