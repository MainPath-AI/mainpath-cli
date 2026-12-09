package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// ErrIncompleteLogin means one credential store might contain the new key.
// Keep both credentials valid in this case so the login can be recovered.
var ErrIncompleteLogin = errors.New("could not restore previous computer login")

// StoreSetupLogin writes the verified computer login to the active profile and
// legacy store. Stage the rollback before switching either file, even if a
// subsequent write fails because the disk is full.
func StoreSetupLogin(ctx *Context, creds *StoredCredentials) error {
	name, err := resolveProfileName(ctx)
	if err != nil {
		return err
	}
	store, err := LoadProfiles()
	if err != nil {
		return err
	}
	setStoredProfile(store, name, creds)
	accounts, err := profilesPath()
	if err != nil {
		return err
	}
	legacy, err := credentialsPath()
	if err != nil {
		return err
	}
	accountData, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	legacyData, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	nextAccounts, err := stageCredentialsFile(accounts, accountData)
	if err != nil {
		return err
	}
	defer os.Remove(nextAccounts)
	nextLegacy, err := stageCredentialsFile(legacy, legacyData)
	if err != nil {
		return err
	}
	defer os.Remove(nextLegacy)
	old, err := os.ReadFile(legacy)
	var backup string
	if err == nil {
		backup, err = stageCredentialsFile(legacy, old)
		if err != nil {
			return err
		}
		defer os.Remove(backup)
	} else if !os.IsNotExist(err) {
		return err
	}
	return switchLoginFiles(legacy, nextLegacy, backup, accounts, nextAccounts)
}

func switchLoginFiles(legacy, nextLegacy, backup, accounts, nextAccounts string) error {
	if err := os.Rename(nextLegacy, legacy); err != nil {
		return err
	}
	if err := os.Rename(nextAccounts, accounts); err != nil {
		var restoreErr error
		if backup == "" {
			restoreErr = os.Remove(legacy)
		} else {
			restoreErr = os.Rename(backup, legacy)
		}
		if restoreErr != nil {
			return fmt.Errorf("%w: %v (profile switch: %v)", ErrIncompleteLogin, restoreErr, err)
		}
		return err
	}
	return nil
}
