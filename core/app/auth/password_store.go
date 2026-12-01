package auth

// fork: the panel password is stored as an argon2id hash. Values written by the installer, by a
// startup reset or by an older build are reversibly encrypted and get hashed on first use.

import (
	"crypto/hmac"
	"errors"
	"strings"

	"github.com/1Panel-dev/1Panel/core/app/model"
	"github.com/1Panel-dev/1Panel/core/app/repo"
	"github.com/1Panel-dev/1Panel/core/buserr"
	"github.com/1Panel-dev/1Panel/core/constant"
	"github.com/1Panel-dev/1Panel/core/global"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
	"github.com/1Panel-dev/1Panel/core/utils/passwd"
)

var errPasswordMismatch = errors.New("password mismatch")

// verifyStoredPassword checks a password against the stored value and returns
// errPasswordMismatch when it is wrong. needsUpgrade asks the caller to store a new hash.
func verifyStoredPassword(plain, stored string) (needsUpgrade bool, err error) {
	if passwd.IsHash(stored) {
		ok, needsRehash, err := passwd.Verify(plain, stored)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, errPasswordMismatch
		}
		return needsRehash, nil
	}
	current, err := encrypt.StringDecrypt(stored)
	if err != nil {
		return false, err
	}
	// A failed decryption can return an empty string without an error.
	if current == "" || !hmac.Equal([]byte(plain), []byte(current)) {
		return false, errPasswordMismatch
	}
	return true, nil
}

// upgradePasswordHash replaces the stored value, which was just verified, with a current hash.
// It does nothing if the password was changed in the meantime. A failure only delays the upgrade.
func upgradePasswordHash(plain, stored string) {
	hashed, err := passwd.Hash(plain)
	if err == nil {
		err = global.DB.Model(&model.Setting{}).
			Where("key = ? AND value = ?", "Password", stored).
			Update("value", hashed).Error
	}
	if err != nil && global.LOG != nil {
		global.LOG.Warnf("store the panel password as a hash failed: %v", err)
	}
}

// checkNewPassword applies the password rules of the panel to a new password.
func checkNewPassword(password string) error {
	complexity, err := repo.NewISettingRepo().GetValueByKey("ComplexityVerification")
	if err != nil {
		return err
	}
	if !acceptsNewPassword(password, complexity == constant.StatusEnable) {
		return buserr.New("ErrPasswordComplexity")
	}
	return nil
}

func acceptsNewPassword(password string, complexity bool) bool {
	if password == "" || strings.Contains(password, " ") {
		return false
	}
	return !complexity || passwd.MeetsComplexity(password)
}

// DecodeClientPassword reads a password of a change request. The web interface encrypts it with
// the panel public key; other values go to legacy, for older API clients.
func DecodeClientPassword(value string, legacy func(string) (string, error)) (string, error) {
	if !isEncryptedClientPassword(value) {
		return legacy(value)
	}
	priKey, err := repo.NewISettingRepo().GetValueByKey("PASSWORD_PRIVATE_KEY")
	if err != nil {
		return "", err
	}
	return decodeEncryptedPassword(priKey, value, legacy)
}

// isEncryptedClientPassword reports whether a value looks like "key:iv:ciphertext".
func isEncryptedClientPassword(value string) bool {
	return strings.Count(value, ":") == 2
}

func decodeEncryptedPassword(priKey, value string, legacy func(string) (string, error)) (string, error) {
	if plain, err := DecryptLoginPassword(priKey, value); err == nil {
		return plain, nil
	}
	return legacy(value)
}

// PlainPassword is the legacy format of requests that send the password as it is.
func PlainPassword(value string) (string, error) {
	return value, nil
}
