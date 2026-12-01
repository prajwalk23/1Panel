package auth

// fork: the secret of the two-factor authentication is stored encrypted.

import (
	"errors"
	"strings"

	"github.com/1Panel-dev/1Panel/core/app/repo"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
)

// mfaSecretPrefix marks an encrypted secret. A base32 TOTP secret never contains ":".
const mfaSecretPrefix = "enc:"

var errMFASecret = errors.New("the two-factor secret cannot be read, run `1pctl reset mfa`")

func encodeMFASecret(secret string) (string, error) {
	encrypted, err := encrypt.StringEncrypt(secret)
	if err != nil {
		return "", err
	}
	if encrypted == "" {
		return "", errMFASecret
	}
	return mfaSecretPrefix + encrypted, nil
}

// decodeMFASecret accepts plain values of older builds. It never returns an empty secret.
func decodeMFASecret(stored string) (string, error) {
	value, encrypted := strings.CutPrefix(stored, mfaSecretPrefix)
	if !encrypted {
		if stored == "" {
			return "", errMFASecret
		}
		return stored, nil
	}
	secret, err := encrypt.StringDecrypt(value)
	if err != nil {
		return "", err
	}
	if secret == "" {
		return "", errMFASecret
	}
	return secret, nil
}

func storeMFASecret(secret string) error {
	value, err := encodeMFASecret(secret)
	if err != nil {
		return err
	}
	return repo.NewISettingRepo().Update("MFASecret", value)
}

func loadMFASecret() (string, error) {
	stored, err := repo.NewISettingRepo().GetValueByKey("MFASecret")
	if err != nil {
		return "", err
	}
	return decodeMFASecret(stored)
}
