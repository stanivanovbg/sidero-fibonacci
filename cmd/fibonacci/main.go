package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/stanivanovbg/sidero-fibonacci/internal/api"
)

func main() {
	addr := flag.String("addr", ":8080", "address the API listens on")
	maxN := flag.Int("max-n", 1000, "largest accepted value of n")

	flag.Parse()

	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           api.NewHandler(api.Options{MaxN: *maxN}, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("listening", zap.String("addr", *addr))

	err = server.ListenAndServe()

	logger.Error("server stopped", zap.Error(err))
	os.Exit(1)
}
