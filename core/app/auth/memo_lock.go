package auth

// fork: password protection of the dashboard memo. While protected, the memo is stored only in
// DashboardMemoCipher, encrypted with a key derived from either the panel password or a separate
// memo password chosen by the user. The memo password is never stored.

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/1Panel-dev/1Panel/core/app/repo"
	"github.com/1Panel-dev/1Panel/core/buserr"
	"github.com/1Panel-dev/1Panel/core/global"
	initauth "github.com/1Panel-dev/1Panel/core/init/auth"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
	"golang.org/x/crypto/scrypt"
	"gorm.io/gorm"
)

const (
	memoPlainKey      = "DashboardMemo"
	memoCipherKey     = "DashboardMemoCipher"
	memoCipherVersion = "v1"
	memoSaltSize      = 16
	// memoOwnPrefix marks a stored memo that uses its own password.
	memoOwnPrefix        = "own:"
	minMemoPasswordRunes = 6
)

var (
	// memoMu keeps the plain and the encrypted setting consistent across concurrent requests.
	memoMu       sync.Mutex
	memoAttempts = initauth.NewIPTracker()

	errMemoDecrypt = errors.New("failed to decrypt the memo")
)

func memoAEAD(password string, salt []byte) (cipher.AEAD, error) {
	key, err := scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// sealMemo returns "v1:salt:nonce:ciphertext", each part base64 encoded.
func sealMemo(password, content string) (string, error) {
	salt := make([]byte, memoSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	aead, err := memoAEAD(password, salt)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nil, nonce, []byte(content), []byte(memoCipherKey))
	encode := base64.StdEncoding.EncodeToString
	return strings.Join([]string{memoCipherVersion, encode(salt), encode(nonce), encode(sealed)}, ":"), nil
}

// openMemo returns errMemoDecrypt for a wrong password as well as for damaged data.
func openMemo(password, sealed string) (string, error) {
	parts := strings.Split(sealed, ":")
	if len(parts) != 4 || parts[0] != memoCipherVersion {
		return "", errMemoDecrypt
	}
	var raw [3][]byte
	for i, part := range parts[1:] {
		value, err := base64.StdEncoding.DecodeString(part)
		if err != nil {
			return "", errMemoDecrypt
		}
		raw[i] = value
	}
	aead, err := memoAEAD(password, raw[0])
	if err != nil {
		return "", err
	}
	if len(raw[1]) != aead.NonceSize() {
		return "", errMemoDecrypt
	}
	content, err := aead.Open(nil, raw[1], raw[2], []byte(memoCipherKey))
	if err != nil {
		return "", errMemoDecrypt
	}
	return string(content), nil
}

func loadMemoSetting(key string) (string, error) {
	value, err := repo.NewISettingRepo().GetValueByKey(key)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return value, err
}

func storeMemoSetting(key, value string) error {
	return repo.NewISettingRepo().UpdateOrCreate(key, value)
}

// loadProtectedMemo returns the encrypted memo ("" when not protected) and whether it uses
// its own password.
func loadProtectedMemo() (sealed string, ownPassword bool, err error) {
	stored, err := loadMemoSetting(memoCipherKey)
	if err != nil {
		return "", false, err
	}
	sealed, ownPassword = strings.CutPrefix(stored, memoOwnPrefix)
	return sealed, ownPassword, nil
}

func storeProtectedMemo(password, content string, ownPassword bool) error {
	sealed, err := sealMemo(password, content)
	if err != nil {
		return err
	}
	if ownPassword {
		sealed = memoOwnPrefix + sealed
	}
	return storeMemoSetting(memoCipherKey, sealed)
}

// decryptMemoPassword decodes a password sent by the browser with the panel public key.
func decryptMemoPassword(password string) (string, error) {
	priKey, err := repo.NewISettingRepo().GetValueByKey("PASSWORD_PRIVATE_KEY")
	if err != nil {
		return "", err
	}
	return DecryptLoginPassword(priKey, password)
}

// verifyPanelPassword checks the password sent by the browser against the panel password and
// returns it in plain text. Failures never use ErrAuth, which would log the user out.
func verifyPanelPassword(clientIP, password string) (string, error) {
	if memoAttempts.IsLocked(clientIP) {
		return "", buserr.New("ErrMemoTooManyAttempts")
	}
	plain, err := decryptMemoPassword(password)
	if err != nil {
		return "", err
	}
	stored, err := repo.NewISettingRepo().GetValueByKey("Password")
	if err != nil {
		return "", err
	}
	current, err := encrypt.StringDecrypt(stored)
	if err != nil {
		return "", err
	}
	if !hmac.Equal([]byte(plain), []byte(current)) {
		memoAttempts.RecordFailure(clientIP)
		return "", buserr.New("ErrMemoPassword")
	}
	memoAttempts.Clear(clientIP)
	return plain, nil
}

type openedMemo struct {
	content     string
	password    string
	ownPassword bool
	// needOldPassword is set when the panel password was changed without re-encrypting the
	// memo (e.g. reset from the command line) and the previous one was not given.
	needOldPassword bool
}

// openStoredMemo decrypts the protected memo. A memo using the panel password still needs the
// current one; if it was encrypted with a previous panel password, that one is needed too and
// the memo is re-encrypted with the current one. The caller must hold memoMu.
func openStoredMemo(clientIP, password, oldPassword string) (openedMemo, error) {
	var opened openedMemo
	sealed, ownPassword, err := loadProtectedMemo()
	if err != nil {
		return opened, err
	}
	if sealed == "" {
		return opened, buserr.New("ErrMemoNotProtected")
	}
	opened.ownPassword = ownPassword

	if ownPassword {
		if memoAttempts.IsLocked(clientIP) {
			return opened, buserr.New("ErrMemoTooManyAttempts")
		}
		if opened.password, err = decryptMemoPassword(password); err != nil {
			return opened, err
		}
		opened.content, err = openMemo(opened.password, sealed)
		if errors.Is(err, errMemoDecrypt) {
			memoAttempts.RecordFailure(clientIP)
			return opened, buserr.New("ErrMemoPassword")
		}
		if err == nil {
			memoAttempts.Clear(clientIP)
		}
		return opened, err
	}

	if opened.password, err = verifyPanelPassword(clientIP, password); err != nil {
		return opened, err
	}
	opened.content, err = openMemo(opened.password, sealed)
	if err == nil || !errors.Is(err, errMemoDecrypt) {
		return opened, err
	}
	if oldPassword == "" {
		opened.needOldPassword = true
		return opened, nil
	}
	previous, err := decryptMemoPassword(oldPassword)
	if err != nil {
		return opened, err
	}
	opened.content, err = openMemo(previous, sealed)
	if err != nil {
		return opened, buserr.New("ErrMemoOldPassword")
	}
	return opened, storeProtectedMemo(opened.password, opened.content, false)
}

// MemoProtection reports whether the memo is protected and whether by its own password.
func MemoProtection() (protected bool, ownPassword bool, err error) {
	sealed, ownPassword, err := loadProtectedMemo()
	return sealed != "", ownPassword, err
}

// UpdatePlainMemo saves the memo in plain text and refuses to do so while it is protected.
func UpdatePlainMemo(content string) error {
	memoMu.Lock()
	defer memoMu.Unlock()
	protected, _, err := MemoProtection()
	if err != nil {
		return err
	}
	if protected {
		return buserr.New("ErrMemoProtected")
	}
	return storeMemoSetting(memoPlainKey, content)
}

// EnableMemoLock encrypts the memo with the panel password, or with the given password of its
// own when ownPassword is set.
func EnableMemoLock(clientIP, password string, ownPassword bool) error {
	memoMu.Lock()
	defer memoMu.Unlock()
	var plain string
	var err error
	if ownPassword {
		plain, err = decryptMemoPassword(password)
		if err == nil && utf8.RuneCountInString(plain) < minMemoPasswordRunes {
			err = buserr.New("ErrMemoPasswordShort")
		}
	} else {
		plain, err = verifyPanelPassword(clientIP, password)
	}
	if err != nil {
		return err
	}
	protected, _, err := MemoProtection()
	if err != nil {
		return err
	}
	if protected {
		return buserr.New("ErrMemoProtected")
	}
	content, err := loadMemoSetting(memoPlainKey)
	if err != nil {
		return err
	}
	if err := storeProtectedMemo(plain, content, ownPassword); err != nil {
		return err
	}
	if err := storeMemoSetting(memoPlainKey, ""); err != nil {
		_ = storeMemoSetting(memoCipherKey, "")
		return err
	}
	return nil
}

func UnlockMemo(clientIP, password, oldPassword string) (string, bool, error) {
	memoMu.Lock()
	defer memoMu.Unlock()
	opened, err := openStoredMemo(clientIP, password, oldPassword)
	if err != nil {
		return "", false, err
	}
	return opened.content, opened.needOldPassword, nil
}

func SaveProtectedMemo(clientIP, password, content string) error {
	memoMu.Lock()
	defer memoMu.Unlock()
	opened, err := openStoredMemo(clientIP, password, "")
	if err != nil {
		return err
	}
	if opened.needOldPassword {
		return buserr.New("ErrMemoOldPassword")
	}
	return storeProtectedMemo(opened.password, content, opened.ownPassword)
}

// DisableMemoLock turns the protection off and keeps the memo, in plain text again.
func DisableMemoLock(clientIP, password, oldPassword string) (bool, error) {
	memoMu.Lock()
	defer memoMu.Unlock()
	opened, err := openStoredMemo(clientIP, password, oldPassword)
	if err != nil || opened.needOldPassword {
		return opened.needOldPassword, err
	}
	if err := storeMemoSetting(memoPlainKey, opened.content); err != nil {
		return false, err
	}
	if err := storeMemoSetting(memoCipherKey, ""); err != nil {
		_ = storeMemoSetting(memoPlainKey, "")
		return false, err
	}
	return false, nil
}

// ResetMemoLock erases a protected memo, for when its password is forgotten. It always needs
// the panel password.
func ResetMemoLock(clientIP, password string) error {
	memoMu.Lock()
	defer memoMu.Unlock()
	if _, err := verifyPanelPassword(clientIP, password); err != nil {
		return err
	}
	protected, _, err := MemoProtection()
	if err != nil {
		return err
	}
	if !protected {
		return buserr.New("ErrMemoNotProtected")
	}
	if err := storeMemoSetting(memoPlainKey, ""); err != nil {
		return err
	}
	return storeMemoSetting(memoCipherKey, "")
}

// rekeyMemo re-encrypts a memo using the panel password after that password changed. A failure
// must not undo the password change: the memo then still opens with the previous password.
func rekeyMemo(oldPassword, newPassword string) {
	memoMu.Lock()
	defer memoMu.Unlock()
	sealed, ownPassword, err := loadProtectedMemo()
	if err == nil && (sealed == "" || ownPassword) {
		return
	}
	var content string
	if err == nil {
		content, err = openMemo(oldPassword, sealed)
	}
	if err == nil {
		err = storeProtectedMemo(newPassword, content, false)
	}
	if err != nil && global.LOG != nil {
		global.LOG.Warnf("re-encrypt dashboard memo after password change failed: %v", err)
	}
}
