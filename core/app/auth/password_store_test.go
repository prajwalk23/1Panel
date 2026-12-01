package auth

// fork: tests of the stored password, the two-factor secret and encrypted change requests.

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/1Panel-dev/1Panel/core/global"
	"github.com/1Panel-dev/1Panel/core/utils/encrypt"
	"github.com/1Panel-dev/1Panel/core/utils/passwd"
)

func useTestEncryptKey(t *testing.T) {
	t.Helper()
	previous := global.CONF.Base.EncryptKey
	global.CONF.Base.EncryptKey = "0123456789abcdef"
	t.Cleanup(func() { global.CONF.Base.EncryptKey = previous })
}

func TestVerifyStoredPasswordLegacy(t *testing.T) {
	useTestEncryptKey(t)
	stored, err := encrypt.StringEncrypt("secret-password")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	needsUpgrade, err := verifyStoredPassword("secret-password", stored)
	if err != nil || !needsUpgrade {
		t.Fatalf("needsUpgrade=%v err=%v", needsUpgrade, err)
	}
	for _, plain := range []string{"other-password", ""} {
		if _, err := verifyStoredPassword(plain, stored); !errors.Is(err, errPasswordMismatch) {
			t.Errorf("%q: got %v, want errPasswordMismatch", plain, err)
		}
	}
	if _, err := verifyStoredPassword("", ""); !errors.Is(err, errPasswordMismatch) {
		t.Errorf("empty stored value: got %v, want errPasswordMismatch", err)
	}
}

func TestVerifyStoredPasswordHash(t *testing.T) {
	stored, err := passwd.Hash("secret-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	needsUpgrade, err := verifyStoredPassword("secret-password", stored)
	if err != nil || needsUpgrade {
		t.Fatalf("needsUpgrade=%v err=%v", needsUpgrade, err)
	}
	// The hash itself must not work as a password.
	for _, plain := range []string{"other-password", stored} {
		if _, err := verifyStoredPassword(plain, stored); !errors.Is(err, errPasswordMismatch) {
			t.Errorf("%q: got %v, want errPasswordMismatch", plain, err)
		}
	}
}

func TestAcceptsNewPassword(t *testing.T) {
	cases := []struct {
		password   string
		complexity bool
		want       bool
	}{
		{"", false, false},
		{"with space", false, false},
		{"abc", false, true},
		{"abc", true, false},
		{"abcdefg1", true, true},
	}
	for _, item := range cases {
		if got := acceptsNewPassword(item.password, item.complexity); got != item.want {
			t.Errorf("acceptsNewPassword(%q, %v) = %v", item.password, item.complexity, got)
		}
	}
}

// encryptLikeBrowser follows encryptPassword in frontend/src/utils/auth.ts.
func encryptLikeBrowser(t *testing.T, publicKey *rsa.PublicKey, password string) string {
	t.Helper()
	aesKey := []byte("0123456789abcdef0123456789abcdef")
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		t.Fatal(err)
	}
	padding := aes.BlockSize - len(password)%aes.BlockSize
	data := append([]byte(password), bytes.Repeat([]byte{byte(padding)}, padding)...)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(data, data)
	encryptedKey, err := rsa.EncryptPKCS1v15(rand.Reader, publicKey, aesKey)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.StdEncoding.EncodeToString
	return strings.Join([]string{encode(encryptedKey), encode(iv), encode(data)}, ":")
}

func TestDecodeClientPassword(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	priKey := encrypt.ExportPrivateKeyToPEM(privateKey)
	value := encryptLikeBrowser(t, &privateKey.PublicKey, "secret-password")
	if !isEncryptedClientPassword(value) {
		t.Fatal("encrypted value not recognised")
	}
	got, err := decodeEncryptedPassword(priKey, value, decodeBase64Password)
	if err != nil || got != "secret-password" {
		t.Fatalf("got %q, err %v", got, err)
	}

	// A plain password with two colons is not mistaken for an encrypted one.
	got, err = decodeEncryptedPassword(priKey, "a:b:c", PlainPassword)
	if err != nil || got != "a:b:c" {
		t.Fatalf("plain: got %q, err %v", got, err)
	}
	got, err = DecodeClientPassword(base64.StdEncoding.EncodeToString([]byte("secret-password")), decodeBase64Password)
	if err != nil || got != "secret-password" {
		t.Fatalf("base64: got %q, err %v", got, err)
	}
}

func TestMFASecretRoundTrip(t *testing.T) {
	useTestEncryptKey(t)
	const secret = "JBSWY3DPEHPK3PXP"
	stored, err := encodeMFASecret(secret)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if !strings.HasPrefix(stored, mfaSecretPrefix) || strings.Contains(stored, secret) {
		t.Fatalf("unexpected stored value %q", stored)
	}
	for name, value := range map[string]string{"encrypted": stored, "plain from an older build": secret} {
		got, err := decodeMFASecret(value)
		if err != nil || got != secret {
			t.Errorf("%s: got %q, err %v", name, got, err)
		}
	}
}

func TestMFASecretRejectsUnreadableValues(t *testing.T) {
	useTestEncryptKey(t)
	for _, stored := range []string{"", mfaSecretPrefix, mfaSecretPrefix + "!!", mfaSecretPrefix + "AAAA"} {
		if secret, err := decodeMFASecret(stored); err == nil {
			t.Errorf("%q: got secret %q without error", stored, secret)
		}
	}
}
