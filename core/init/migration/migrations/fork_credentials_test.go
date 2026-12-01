package migrations

// fork: tests of the credential migrations against a real database.

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/1Panel-dev/1Panel/core/app/model"
	"github.com/1Panel-dev/1Panel/core/constant"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
	"github.com/1Panel-dev/1Panel/core/utils/passwd"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const testEncryptKey = "0123456789abcdef"

func credentialsDB(t *testing.T, password, mfaSecret string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "core.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&model.Setting{}, &model.LoginLog{}); err != nil {
		t.Fatalf("tables: %v", err)
	}
	encrypted, err := encrypt.StringEncryptWithKey(password, testEncryptKey)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	for key, value := range map[string]string{
		"Password": encrypted, "EncryptKey": testEncryptKey, "MFASecret": mfaSecret, "UserName": "admin",
	} {
		if err := db.Create(&model.Setting{Key: key, Value: value}).Error; err != nil {
			t.Fatalf("create %s: %v", key, err)
		}
	}
	return db
}

func testSetting(t *testing.T, db *gorm.DB, key string) string {
	t.Helper()
	value, err := forkSettingValue(db, key)
	if err != nil {
		t.Fatalf("load %s: %v", key, err)
	}
	return value
}

func TestHashPanelPasswordAfterLogin(t *testing.T) {
	db := credentialsDB(t, "secret-password", "")
	if err := db.Create(&model.LoginLog{Status: constant.StatusSuccess}).Error; err != nil {
		t.Fatalf("log: %v", err)
	}
	if err := hashPanelPassword(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	hashed := testSetting(t, db, "Password")
	if ok, _, err := passwd.Verify("secret-password", hashed); err != nil || !ok {
		t.Fatalf("stored %q: ok=%v err=%v", hashed, ok, err)
	}
	if testSetting(t, db, "UserName") != "admin" || testSetting(t, db, "EncryptKey") != testEncryptKey {
		t.Fatal("other settings changed")
	}
	if err := hashPanelPassword(db); err != nil || testSetting(t, db, "Password") != hashed {
		t.Fatalf("not idempotent: %v", err)
	}
}

func TestHashPanelPasswordKeepsInitialPassword(t *testing.T) {
	db := credentialsDB(t, "secret-password", "")
	if err := db.Create(&model.LoginLog{Status: constant.StatusFailed}).Error; err != nil {
		t.Fatalf("log: %v", err)
	}
	before := testSetting(t, db, "Password")
	if err := hashPanelPassword(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if testSetting(t, db, "Password") != before {
		t.Fatal("the initial password was changed before the first login")
	}
}

func TestEncryptMFASecret(t *testing.T) {
	const secret = "JBSWY3DPEHPK3PXP"
	db := credentialsDB(t, "secret-password", secret)
	if err := encryptMFASecret(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	stored := testSetting(t, db, "MFASecret")
	value, ok := strings.CutPrefix(stored, "enc:")
	if !ok || strings.Contains(stored, secret) {
		t.Fatalf("stored %q", stored)
	}
	got, err := encrypt.StringDecryptWithKey(value, testEncryptKey)
	if err != nil || got != secret {
		t.Fatalf("got %q, err %v", got, err)
	}
	if err := encryptMFASecret(db); err != nil || testSetting(t, db, "MFASecret") != stored {
		t.Fatalf("not idempotent: %v", err)
	}
}

func TestEncryptMFASecretLeavesEmptyValue(t *testing.T) {
	db := credentialsDB(t, "secret-password", "")
	if err := encryptMFASecret(db); err != nil || testSetting(t, db, "MFASecret") != "" {
		t.Fatalf("err %v", err)
	}
}
