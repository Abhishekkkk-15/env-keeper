package keyring

import (
	"errors"
	gokeyring "github.com/zalando/go-keyring"
)

const (
	serviceName = "env-keeper"
	keyName     = "master-password"
)

// GetPassword retrieves the master password from the OS keyring.
func GetPassword() (string, error) {
	password, err := gokeyring.Get(serviceName, keyName)
	if err != nil {
		if errors.Is(err, gokeyring.ErrNotFound) {
			return "", nil // password not found is not an execution error, just returns empty
		}
		return "", err
	}
	return password, nil
}

// SavePassword stores the master password in the OS keyring.
func SavePassword(password string) error {
	return gokeyring.Set(serviceName, keyName, password)
}

// DeletePassword deletes the master password from the OS keyring.
func DeletePassword() error {
	err := gokeyring.Delete(serviceName, keyName)
	if err != nil && errors.Is(err, gokeyring.ErrNotFound) {
		return nil // if it was already deleted or not found, it is success
	}
	return err
}
