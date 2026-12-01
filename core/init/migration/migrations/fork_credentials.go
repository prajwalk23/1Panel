package migrations

// fork: protects the stored panel password and the two-factor secret of existing installations.
// A failure is only logged: the password is hashed on the next login and an unencrypted secret
// keeps working, so it must not stop the panel from starting.

import (
	"errors"
	"strings"

	"github.com/1Panel-dev/1Panel/core/app/model"
	"github.com/1Panel-dev/1Panel/core/constant"
	"github.com/1Panel-dev/1Panel/core/global"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
	"github.com/1Panel-dev/1Panel/core/utils/passwd"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var HashPanelPassword = &gormigrate.Migration{
	ID: "20261201-hash-panel-password",
	Migrate: func(tx *gorm.DB) error {
		if global.CONF.Base.IsEnterprise {
			return nil
		}
		if err := hashPanelPassword(tx); err != nil {
			global.LOG.Warnf("hash the panel password failed: %v", err)
		}
		return nil
	},
}

var EncryptMFASecret = &gormigrate.Migration{
	ID: "20261201-encrypt-mfa-secret",
	Migrate: func(tx *gorm.DB) error {
		if err := encryptMFASecret(tx); err != nil {
			global.LOG.Warnf("encrypt the two-factor secret failed: %v", err)
		}
		return nil
	},
}

func hashPanelPassword(tx *gorm.DB) error {
	stored, err := forkSettingValue(tx, "Password")
	if err != nil || stored == "" || passwd.IsHash(stored) {
		return err
	}
	// Before the first login `1pctl user-info` still has to show the initial password.
	var logins int64
	if err := tx.Model(&model.LoginLog{}).Where("status = ?", constant.StatusSuccess).Count(&logins).Error; err != nil {
		return err
	}
	if logins == 0 {
		return nil
	}
	key, err := forkSettingValue(tx, "EncryptKey")
	if err != nil {
		return err
	}
	plain, err := encrypt.StringDecryptWithKey(stored, key)
	if err != nil {
		return err
	}
	if plain == "" {
		return errors.New("the stored password cannot be decrypted")
	}
	hashed, err := passwd.Hash(plain)
	if err != nil {
		return err
	}
	return tx.Model(&model.Setting{}).Where("key = ?", "Password").Update("value", hashed).Error
}

func encryptMFASecret(tx *gorm.DB) error {
	// "enc:" is the format read by core/app/auth/mfa_secret.go.
	const prefix = "enc:"
	secret, err := forkSettingValue(tx, "MFASecret")
	if err != nil || secret == "" || strings.HasPrefix(secret, prefix) {
		return err
	}
	key, err := forkSettingValue(tx, "EncryptKey")
	if err != nil {
		return err
	}
	encrypted, err := encrypt.StringEncryptWithKey(secret, key)
	if err != nil {
		return err
	}
	if encrypted == "" {
		return errors.New("the encryption key is missing")
	}
	return tx.Model(&model.Setting{}).Where("key = ?", "MFASecret").Update("value", prefix+encrypted).Error
}

// forkSettingValue returns "" for a setting that does not exist.
func forkSettingValue(tx *gorm.DB, key string) (string, error) {
	var setting model.Setting
	err := tx.Where("key = ?", key).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return setting.Value, err
}
