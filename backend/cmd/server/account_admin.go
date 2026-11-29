package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"group-platform/internal/adapter"
	"group-platform/internal/config"
	"group-platform/internal/service"
)

func runAccountAdmin(c config.Config) error {
	db, err := adapter.OpenMySQL(c)
	if err != nil {
		return fmt.Errorf("database unavailable")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err = adapter.MigrateN3(ctx, db); err != nil {
		return fmt.Errorf("database migration failed")
	}
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: /server account create-teacher <username> | reset-password <username> | delete <username>")
	}
	accounts := service.Accounts{Store: &adapter.AccountStore{DB: db}}
	username := ""
	if len(os.Args) > 3 {
		username = os.Args[3]
	}
	switch os.Args[2] {
	case "create-teacher":
		password, err := readConfirmedPassword()
		if err != nil {
			return fmt.Errorf("invalid password input")
		}
		if err = accounts.AdminCreateTeacher(ctx, username, password); err != nil {
			return fmt.Errorf("teacher account creation failed")
		}
		fmt.Fprintln(os.Stdout, "teacher account created")
	case "reset-password":
		password, err := readConfirmedPassword()
		if err != nil {
			return fmt.Errorf("invalid password input")
		}
		if err = accounts.AdminResetPassword(ctx, username, password); err != nil {
			return fmt.Errorf("password reset failed")
		}
		fmt.Fprintln(os.Stdout, "password reset; existing sessions revoked")
	case "delete":
		fmt.Fprintf(os.Stdout, "Type %q to delete this account and its profile/report data: ", username)
		confirmation, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil || strings.TrimSpace(confirmation) != username {
			return fmt.Errorf("account deletion not confirmed")
		}
		if err = accounts.AdminDelete(ctx, username); err != nil {
			return fmt.Errorf("account deletion failed")
		}
		fmt.Fprintln(os.Stdout, "account and associated records deleted")
	default:
		return fmt.Errorf("unknown account command")
	}
	return nil
}

func readConfirmedPassword() (string, error) {
	fmt.Fprint(os.Stdout, "New password (hidden): ")
	first, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stdout)
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stdout, "Repeat password (hidden): ")
	second, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stdout)
	if err != nil {
		return "", err
	}
	if !bytes.Equal(first, second) {
		return "", fmt.Errorf("passwords do not match")
	}
	return string(first), nil
}
