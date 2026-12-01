// Package cmd
/*
Copyright © 2025 Andrei Kolybelnikov <a.kolybelnikov@gmail.com>
*/
package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/akolybelnikov/aoc-cli/internal/auth"
	"github.com/spf13/cobra"
)

// authCmd represents the auth command
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage your Advent of Code session.",
	Long: `
Advent of Code puzzles and inputs are protected behind a login.
AoC uses a session cookie (session token) to authenticate users.
The CLI checks for a .aoc-session file in the user's home directory.
If the file doesn't exist, the CLI prompts the user to paste their session token (copied from their browser).
This token is saved in .aoc-session for future use.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		year := time.Now().Year()
		fmt.Fprintf(cmd.OutOrStdout(), "Managing session for year %d...\n", year)

		session, err := auth.GetSession()
		if err == nil {
			err = auth.ValidateSession(session, year)
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), "Saved session validated successfully.")
				return nil
			}
			if !errors.Is(err, auth.ErrInvalidSession) {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Invalid or expired session. Please paste a fresh AoC session cookie:")
		} else if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(cmd.OutOrStdout(), "No session found. Please paste your AoC session cookie:")
		} else {
			return err
		}

		reader := bufio.NewReader(cmd.InOrStdin())
		session, err = reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("read session: %w", err)
		}
		session = strings.TrimSpace(session)
		if err := auth.ValidateSession(session, year); err != nil {
			return err
		}
		if err := auth.SaveSession(session); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Session validated and saved successfully.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
}
