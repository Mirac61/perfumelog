package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"perfumelog/internal/store"
	"perfumelog/internal/web"
	"strings"

	"golang.org/x/term"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("fehlgeschlagen", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("aufruf: perfumelog serve | set-password | backup | seed")
	}

	switch args[0] {
	case "serve":
		cfg, err := web.LoadConfig()
		if err != nil {
			return err
		}
		server, err := web.New(cfg)
		if err != nil {
			return err
		}
		defer func() { _ = server.Close() }()
		return server.Run()

	case "set-password":
		return setPassword()

	case "backup":
		return backup(args[1:])

	case "seed":
		return seed()

	default:
		return errors.New("aufruf: perfumelog serve | set-password | backup | seed")
	}
}

func seed() error {
	dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dataDir == "" {
		dataDir = "./data"
	}

	service, database, err := web.OpenAuth(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	ctx := context.Background()
	userID, err := service.DevUserID(ctx)
	if err != nil {
		return fmt.Errorf("dev user: %w", err)
	}

	createdPerfumes, createdCombos, err := store.Seed(ctx, database.DB(), userID)
	if err != nil {
		return fmt.Errorf("seed test data: %w", err)
	}

	fmt.Printf("%d Parfüms und %d Kombis angelegt.\n", createdPerfumes, createdCombos)
	return nil
}

func backup(args []string) error {
	if len(args) < 1 {
		return errors.New("aufruf: perfumelog backup <ziel>")
	}
	target := args[0]

	dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dataDir == "" {
		return errors.New("DATA_DIR fehlt: Ordner für Datenbank und Fotos")
	}

	database, err := store.Open(filepath.Join(dataDir, "perfumelog.db"))
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	if err := database.Backup(context.Background(), target); err != nil {
		return err
	}
	fmt.Printf("Sicherung nach %s geschrieben.\n", target)
	return nil
}

func setPassword() error {
	dataDir := strings.TrimSpace(os.Getenv("DATA_DIR"))
	if dataDir == "" {
		return errors.New("DATA_DIR fehlt: Ordner für Datenbank und Fotos")
	}

	service, store, err := web.OpenAuth(dataDir)
	if err != nil {
		return err
	}
	defer func() { _ = store.Close() }()

	ctx := context.Background()
	hasUsers, err := service.HasUsers(ctx)
	if err != nil {
		return err
	}
	if !hasUsers {
		return errors.New("noch kein Konto: richte zuerst über /register eines ein")
	}

	password, err := readPassword()
	if err != nil {
		return err
	}
	if err := service.ResetPassword(ctx, password); err != nil {
		return err
	}
	fmt.Println("Passwort gesetzt, alle Sitzungen beendet.")
	return nil
}

func readPassword() (string, error) {
	fmt.Print("Neues Passwort: ")
	first, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}

	fmt.Print("Wiederholen: ")
	second, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}

	if string(first) != string(second) {
		return "", errors.New("die beiden Eingaben stimmen nicht überein")
	}
	return string(first), nil
}
