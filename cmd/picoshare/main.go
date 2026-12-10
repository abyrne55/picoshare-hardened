package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	gorilla "github.com/mtlynch/gorilla-handlers"

	"codefloe.com/mtlynch/picoshare/garbagecollect"
	"codefloe.com/mtlynch/picoshare/handlers"
	"codefloe.com/mtlynch/picoshare/handlers/auth/shared_secret"
	"codefloe.com/mtlynch/picoshare/picoshare"
	"codefloe.com/mtlynch/picoshare/space"
	"codefloe.com/mtlynch/picoshare/store/sqlite"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Llongfile)
	log.Print("starting picoshare server")

	dbPath := flag.String("db", "data/store.db", "path to database")
	flag.Parse()

	dbDir := filepath.Dir(*dbPath)

	if err := ensureDirExists(dbDir); err != nil {
		log.Fatalf("failed to create database directory: %v", err)
	}

	authenticator, err := sharedSecretFromEnv()
	if err != nil {
		log.Fatalf("failed to read shared secret: %v", err)
	}

	store := sqlite.New(sqlite.Params{
		Path: *dbPath,
		Now:  time.Now,
	})

	spaceChecker := space.NewChecker(*dbPath, &store)

	collector := garbagecollect.NewCollector(store)
	gc := garbagecollect.NewScheduler(&collector, 7*time.Hour)
	gc.StartAsync()

	server := handlers.New(authenticator, &store, spaceChecker.Check, &collector, time.Now)

	// CrossOriginProtection rejects non-safe cross-origin requests to prevent CSRF.
	protectedRouter := http.NewCrossOriginProtection().Handler(server.Router())
	h := gorilla.LoggingHandler(os.Stdout, protectedRouter)
	behindProxy, err := picoshare.ParseBehindProxy(os.Getenv("PS_BEHIND_PROXY"))
	if err != nil {
		log.Fatalf("invalid PS_BEHIND_PROXY: %v", err)
	}
	if behindProxy {
		h = gorilla.ProxyIPHeadersHandler(h)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "4001"
	}
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "localhost"
	}

	stop := setupSignalHandler()
	// Don't set ReadTimeout or WriteTimeout, because they cap the total time of
	// a request, and uploads and downloads can take arbitrarily long.
	httpSrv := http.Server{
		Addr:              fmt.Sprintf(":%s", port),
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		log.Printf("listening on http://%s:%s", hostname, port)
		log.Printf("http server exit: %s", httpSrv.ListenAndServe())
	}()
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err = httpSrv.Shutdown(ctx)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
}

func sharedSecretFromEnv() (shared_secret.SharedSecretAuthenticator, error) {
	if path := os.Getenv("PS_SHARED_SECRET_FILE"); path != "" {
		return sharedSecretFromFile(path)
	}
	secret := os.Getenv("PS_SHARED_SECRET")
	if secret == "" {
		return shared_secret.SharedSecretAuthenticator{},
			fmt.Errorf("PS_SHARED_SECRET or PS_SHARED_SECRET_FILE must be set")
	}
	passphrase, err := picoshare.NewPassphrase(secret)
	if err != nil {
		return shared_secret.SharedSecretAuthenticator{}, fmt.Errorf("invalid PS_SHARED_SECRET: %w", err)
	}
	return shared_secret.New(passphrase), nil
}

func sharedSecretFromFile(path string) (shared_secret.SharedSecretAuthenticator, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return shared_secret.SharedSecretAuthenticator{}, fmt.Errorf("failed to read PS_SHARED_SECRET_FILE: %w", err)
	}

	stripped := strings.TrimRight(string(data), "\r\n")
	passphrase, err := picoshare.NewPassphrase(stripped)
	if err != nil {
		return shared_secret.SharedSecretAuthenticator{}, fmt.Errorf("invalid PS_SHARED_SECRET_FILE: %w", err)
	}
	return shared_secret.New(passphrase), nil
}

func ensureDirExists(dir string) error {
	_, err := os.Stat(dir)
	if err == nil {
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("failed to check %s: %w", dir, err)
	}
	// Restrict the directory to its owner because it holds uploaded files.
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create %s: %w", dir, err)
	}
	return nil
}

func setupSignalHandler() <-chan struct{} {
	stop := make(chan struct{})
	c := make(chan os.Signal, 2)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		close(stop)
		<-c
		os.Exit(1) // second signal. Exit directly.
	}()
	return stop
}
