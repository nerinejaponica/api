package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/config"
	"github.com/nerinejaponica/api/internal/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gagal:", err)
		os.Exit(1)
	}
}

func run() error {
	// READ EMAIL FROM FLAG
	email := flag.String("email", "", "email admin")
	flag.Parse()

	// LOAD ".env" FILE AND REQUIRE DATABASE URL
	if err := config.LoadDotEnv(".env"); err != nil {
		return fmt.Errorf("baca .env: %w", err)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL belum diisi")
	}

	// READ PASSWORD WITHOUT ECHO, NEVER FROM A FLAG BECAUSE IT WOULD LAND IN SHELL HISTORY
	password, err := readPassword()
	if err != nil {
		return err
	}

	// CONNECT TO THE DATABASE WITH A TIMEOUT
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return fmt.Errorf("DATABASE_URL tidak valid")
	}
	// USE EXEC MODE BECAUSE NEON POOLED (PGBOUNCER TRANSACTION MODE) DOES NOT SUPPORT NAMED PREPARED STATEMENTS
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("buka database: %w", err)
	}
	defer pool.Close()

	// CREATE THE ADMIN
	admin, err := auth.CreateAdmin(ctx, db.New(pool), *email, password)
	if err != nil {
		return err
	}
	fmt.Printf("admin dibuat: id=%d email=%s\n", admin.ID, admin.Email)
	return nil
}

func readPassword() (string, error) {
	fd := int(syscall.Stdin)
	// WHEN STDIN IS NOT A TERMINAL, READ ONE LINE SO THE COMMAND CAN BE PIPED
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", fmt.Errorf("baca password: %w", err)
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	// ASK TWICE SO A TYPO DOES NOT LOCK THE ADMIN OUT
	fmt.Fprint(os.Stderr, "Password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("baca password: %w", err)
	}
	fmt.Fprint(os.Stderr, "Ulangi password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("baca password: %w", err)
	}
	if string(first) != string(second) {
		return "", fmt.Errorf("password tidak sama")
	}
	return string(first), nil
}
