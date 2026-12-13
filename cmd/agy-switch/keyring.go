//go:build linux || windows

package main

import (
	"errors"

	"github.com/zalando/go-keyring"
)

// getKeyringToken returns agy's login from the keyring, trying each of
// keyringUsers in turn. It returns keyring.ErrNotFound when none exists.
func getKeyringToken() (string, error) {
	for _, user := range keyringUsers {
		secret, err := keyring.Get(keyringService, user)
		if err == nil {
			return secret, nil
		}
		if !errors.Is(err, keyring.ErrNotFound) {
			return "", err
		}
	}
	return "", keyring.ErrNotFound
}

// keyringWriteUser picks the name to write a login under: the one agy uses now,
// if there is one, otherwise the newest.
func keyringWriteUser() string {
	for _, user := range keyringUsers {
		if _, err := keyring.Get(keyringService, user); err == nil {
			return user
		}
	}
	return keyringUsers[0]
}

// setKeyringToken writes the login under the name agy uses and removes it
// from the other names, so a stale login there cannot be picked up instead.
func setKeyringToken(secret string) error {
	target := keyringWriteUser()
	if err := keyring.Set(keyringService, target, secret); err != nil {
		return err
	}
	for _, user := range keyringUsers {
		if user != target {
			if err := deleteKeyringUser(user); err != nil {
				return err
			}
		}
	}
	return nil
}

// deleteKeyringToken removes the login under every name.
func deleteKeyringToken() error {
	for _, user := range keyringUsers {
		if err := deleteKeyringUser(user); err != nil {
			return err
		}
	}
	return nil
}

// deleteKeyringUser removes every entry for user (the Secret Service may hold
// duplicates); a missing entry is not an error.
func deleteKeyringUser(user string) error {
	for range 100 {
		err := keyring.Delete(keyringService, user)
		if errors.Is(err, keyring.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}
