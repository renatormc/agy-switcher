package main

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// On Windows, agy keeps its login in the Credential Manager as a generic
// credential named "gemini:antigravity-unified" (older versions: "gemini:antigravity").
const credentialStoreName = "Windows Credential Manager"

func readLiveToken() ([]byte, error) {
	secret, err := getKeyringToken()
	if err == nil {
		return []byte(secret), nil
	}
	if !errors.Is(err, keyring.ErrNotFound) {
		return nil, fmt.Errorf("could not read the Windows credential: %w", err)
	}
	return readTokenFile()
}

func writeLiveToken(data []byte) error {
	if err := setKeyringToken(string(data)); err != nil {
		return fmt.Errorf("could not write the Windows credential: %w", err)
	}
	return nil
}

func clearLiveToken() error {
	if err := deleteKeyringToken(); err != nil {
		return fmt.Errorf("could not delete the Windows credential: %w", err)
	}
	return removeIfExists(liveTokenFile())
}
