package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"minehelm/internal/auth"
	"minehelm/internal/store"
)

func userCommand(dataDir string, args []string) {
	st, err := store.Open(dataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not open data:", err)
		os.Exit(1)
	}
	defer st.Close()

	if len(args) == 0 {
		userUsage()
		return
	}
	switch args[0] {
	case "list":
		users, err := st.ListUsers()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, u := range users {
			state := "active"
			if u.Disabled {
				state = "disabled"
			}
			fmt.Printf("%-24s %-12s %s\n", u.Username, state, u.DisplayName)
		}
	case "reset-password":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: minehelm user reset-password <username>")
			os.Exit(1)
		}
		u, err := st.GetUserByUsername(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "user not found")
			os.Exit(1)
		}
		password, err := promptPassword("new password: ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		confirm, err := promptPassword("confirm password: ")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if password != confirm {
			fmt.Fprintln(os.Stderr, "passwords do not match")
			os.Exit(1)
		}
		if err := auth.ValidatePassword(password); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := st.UpdatePassword(u.ID, hash); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_ = st.DeleteSessionsForUser(u.ID)
		st.AddAudit(u.ID, "account.password", u.Username, "password reset from terminal")
		fmt.Println("password reset for", u.Username)
	case "disable", "enable":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: minehelm user disable|enable <username>")
			os.Exit(1)
		}
		u, err := st.GetUserByUsername(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "user not found")
			os.Exit(1)
		}
		disabled := args[0] == "disable"
		if err := st.SetUserDisabled(u.ID, disabled); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if disabled {
			_ = st.DeleteSessionsForUser(u.ID)
		}
		st.AddAudit(u.ID, "account."+args[0], u.Username, args[0]+"d from terminal")
		fmt.Println(u.Username, args[0]+"d")
	case "delete":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: minehelm user delete <username>")
			os.Exit(1)
		}
		u, err := st.GetUserByUsername(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "user not found")
			os.Exit(1)
		}
		users, _ := st.ListUsers()
		receiver := ""
		for _, other := range users {
			if other.ID != u.ID {
				receiver = other.ID
				break
			}
		}
		if receiver == "" {
			fmt.Fprintln(os.Stderr, "cannot delete the only account")
			os.Exit(1)
		}
		fmt.Printf("this transfers %s's servers to another account. type the username to confirm: ", u.Username)
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		if strings.TrimSpace(line) != u.Username {
			fmt.Fprintln(os.Stderr, "cancelled")
			os.Exit(1)
		}
		if err := st.TransferServers(u.ID, receiver); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := st.DeleteUser(u.ID); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		st.AddAudit(receiver, "account.delete", u.Username, "deleted from terminal; servers transferred")
		fmt.Println("deleted", u.Username)
	default:
		userUsage()
	}
}

func promptPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func userUsage() {
	fmt.Println(`usage: minehelm user <command>

commands:
  list
  reset-password <username>
  disable <username>
  enable <username>
  delete <username>`)
}
