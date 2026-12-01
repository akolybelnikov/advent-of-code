package auth

import (
	"fmt"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GetSession retrieves the session data from a file named ".aoc-session" located in the user's home directory.
// Returns the session data as a string or an error if the file cannot be read or the home directory is inaccessible.
func GetSession() (string, error) {
	sessionPath, err := getSessionPath()
	if err != nil {
		return "", fmt.Errorf("unable to get home directory: %w", err)
	}
	data, err := os.ReadFile(sessionPath)
	if err != nil {
		return "", fmt.Errorf("unable to read session file: %w", err)
	}
	// Trim whitespace/newlines which commonly get included when saving the session
	return strings.TrimSpace(string(data)), nil
}

// SaveSession saves the provided session string to a file in the user's home directory, creating or overwriting it if needed.
// Returns an error if the session file path cannot be resolved or if writing to the file fails.
func SaveSession(session string) error {
	sessionPath, err := getSessionPath()
	if err != nil {
		return fmt.Errorf("unable to get home directory: %w", err)
	}
	err = os.WriteFile(sessionPath, []byte(session), 0600)
	if err != nil {
		return fmt.Errorf("unable to write session file: %w", err)
	}
	return nil
}

// ErrInvalidSession indicates that the token is empty or rejected by Advent of Code.
var ErrInvalidSession = errors.New("invalid or expired session")

// ValidateSession checks a protected puzzle input, not a public page.
func ValidateSession(session string, year int) error {
	// Outside December, the current year's puzzles may not exist yet.
	now := time.Now().UTC().Add(-5 * time.Hour)
	if year == now.Year() && now.Month() < time.December {
		year--
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return validateSession(client, fmt.Sprintf("https://adventofcode.com/%d/day/1/input", year), session)
}

func validateSession(client *http.Client, url, session string) error {
	session = strings.TrimSpace(session)
	if session == "" {
		return ErrInvalidSession
	}
	cookie := &http.Cookie{Name: "session", Value: session}
	if err := cookie.Valid(); err != nil {
		return ErrInvalidSession
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create validation request: %w", err)
	}
	req.AddCookie(cookie)
	req.Header.Set("User-Agent", "aoc-cli/1.0 (+https://github.com/akolybelnikov)")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("session validation request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// Reject HTML login pages even if they return HTTP 200.
		if !strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/plain") {
			return fmt.Errorf("unexpected response content type during session validation")
		}
		return nil
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w: HTTP %d", ErrInvalidSession, resp.StatusCode)
	case http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect, http.StatusMovedPermanently:
		return fmt.Errorf("%w: unexpected redirect (HTTP %d)", ErrInvalidSession, resp.StatusCode)
	default:
		return fmt.Errorf("unable to validate session: HTTP %d", resp.StatusCode)
	}
}

// getSessionPath constructs the path to the ".aoc-session" file in the user's home directory and returns it or an error.
func getSessionPath() (string, error) {
	const sessionFile = ".aoc-session"
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, sessionFile), nil
}
