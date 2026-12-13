// studio-admin manages local accounts using operator-controlled database access.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"software-studio/internal/auth"
	"software-studio/internal/store"
)

func readPassword(file string, stdin io.Reader, env string) (string, error) {
	if file == "" && env != "" {
		return env, auth.ValidatePassword(env)
	}
	reader := stdin
	if file != "" {
		f, err := os.Open(file)
		if err != nil {
			return "", errors.New("could not open password file")
		}
		defer f.Close()
		reader = f
	}
	b, err := io.ReadAll(io.LimitReader(reader, 1025))
	if err != nil {
		return "", errors.New("could not read password")
	}
	if len(b) > 1024 {
		return "", errors.New("password input is too large")
	}
	// Accommodate line-oriented secret files and pipelines without trimming spaces.
	password := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	return password, auth.ValidatePassword(password)
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: studio-admin bootstrap|create|recover|list [options]; passwords: -password-file, STUDIO_ADMIN_PASSWORD, or piped stdin")
	}
	action := args[0]
	if action != "bootstrap" && action != "create" && action != "recover" && action != "list" {
		return errors.New("action must be bootstrap, create, recover or list")
	}
	fs := flag.NewFlagSet("studio-admin "+action, flag.ContinueOnError)
	fs.SetOutput(stdout)
	username := fs.String("username", "", "account username")
	display := fs.String("display-name", "", "display name (defaults to username)")
	role := fs.String("role", auth.RoleViewer, "role for create: admin, engineer or viewer")
	file := fs.String("password-file", "", "read password from this file; otherwise STUDIO_ADMIN_PASSWORD or piped stdin")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	var password string
	if action != "list" {
		if *username == "" {
			return errors.New("-username is required")
		}
		if *file == "" && os.Getenv("STUDIO_ADMIN_PASSWORD") == "" {
			if input, ok := stdin.(*os.File); ok {
				if info, err := input.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
					return errors.New("pipe the password on stdin or supply -password-file or STUDIO_ADMIN_PASSWORD; terminal password entry is disabled")
				}
			}
		}
		var err error
		password, err = readPassword(*file, stdin, os.Getenv("STUDIO_ADMIN_PASSWORD"))
		if err != nil {
			return err
		}
	}
	db, err := store.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open account storage: %w", err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var result any
	switch action {
	case "bootstrap":
		result, err = db.BootstrapAdmin(ctx, store.AuthUserCreate{Username: *username, DisplayName: *display, Password: password})
	case "create":
		result, err = db.CreateAuthUser(ctx, store.AuthUserCreate{Username: *username, DisplayName: *display, Password: password, Role: *role})
	case "recover":
		result, err = db.RecoverAuthAdmin(ctx, *username, password)
	case "list":
		result, err = db.AuthUsers(ctx)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(result)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "studio-admin:", err)
		os.Exit(1)
	}
}
