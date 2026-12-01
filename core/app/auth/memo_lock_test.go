package auth

// fork: tests of the dashboard memo encryption.

import (
	"errors"
	"strings"
	"testing"
)

func TestMemoLockRoundTrip(t *testing.T) {
	for _, content := range []string{"", "server notes\n- 备忘 🔒"} {
		sealed, err := sealMemo("secret-password", content)
		if err != nil {
			t.Fatalf("seal: %v", err)
		}
		if content != "" && strings.Contains(sealed, content) {
			t.Fatal("sealed memo contains the plain text")
		}
		got, err := openMemo("secret-password", sealed)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		if got != content {
			t.Fatalf("got %q, want %q", got, content)
		}
	}
}

func TestMemoLockUsesFreshSaltAndNonce(t *testing.T) {
	first, err := sealMemo("secret-password", "same")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	second, err := sealMemo("secret-password", "same")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	a, b := strings.Split(first, ":"), strings.Split(second, ":")
	if a[1] == b[1] || a[2] == b[2] {
		t.Fatal("salt or nonce reused")
	}
}

func TestMemoLockRejectsWrongPasswordAndDamagedData(t *testing.T) {
	sealed, err := sealMemo("secret-password", "notes")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	parts := strings.Split(sealed, ":")
	otherSalt := "AAAAAAAAAAAAAAAAAAAAAA=="
	cases := map[string][2]string{
		"wrong password": {"other-password", sealed},
		"empty":          {"secret-password", ""},
		"unknown format": {"secret-password", "v2:" + strings.Join(parts[1:], ":")},
		"bad base64":     {"secret-password", "v1:!!:" + parts[2] + ":" + parts[3]},
		"short nonce":    {"secret-password", "v1:" + parts[1] + ":AAAA:" + parts[3]},
		"changed salt":   {"secret-password", "v1:" + otherSalt + ":" + parts[2] + ":" + parts[3]},
		"truncated data": {"secret-password", "v1:" + parts[1] + ":" + parts[2] + ":AAAA"},
	}
	for name, item := range cases {
		if _, err := openMemo(item[0], item[1]); !errors.Is(err, errMemoDecrypt) {
			t.Errorf("%s: got %v, want errMemoDecrypt", name, err)
		}
	}
}
