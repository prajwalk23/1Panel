package passwd

// fork: tests of the panel password hashing.

import (
	"encoding/base64"
	"strings"
	"testing"
)

func rawBase64(value []byte) string {
	return base64.RawStdEncoding.EncodeToString(value)
}

func TestHashAndVerify(t *testing.T) {
	first, err := Hash("secret-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !IsHash(first) || strings.Contains(first, "secret-password") {
		t.Fatalf("unexpected hash %q", first)
	}
	ok, needsRehash, err := Verify("secret-password", first)
	if err != nil || !ok || needsRehash {
		t.Fatalf("verify: ok=%v needsRehash=%v err=%v", ok, needsRehash, err)
	}
	if ok, _, err := Verify("other-password", first); err != nil || ok {
		t.Fatalf("wrong password: ok=%v err=%v", ok, err)
	}
	second, err := Hash("secret-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if first == second {
		t.Fatal("salt reused")
	}
}

func TestLongPasswordIsNotTruncated(t *testing.T) {
	long := strings.Repeat("a", 100)
	hashed, err := Hash(long)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if ok, _, _ := Verify(long[:99], hashed); ok {
		t.Fatal("a shorter password matched")
	}
}

func TestVerifyRejectsDamagedHashes(t *testing.T) {
	hashed, err := Hash("secret-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	parts := strings.Split(hashed, "$")
	replace := func(index int, value string) string {
		changed := append([]string(nil), parts...)
		changed[index] = value
		return strings.Join(changed, "$")
	}
	cases := map[string]string{
		"empty":           "",
		"legacy value":    "c29tZSBlbmNyeXB0ZWQgdmFsdWU=",
		"missing part":    strings.Join(parts[:5], "$"),
		"unknown version": replace(2, "v=1"),
		"no iterations":   replace(3, "m=19456,t=0,p=1"),
		"no parallelism":  replace(3, "m=19456,t=2,p=0"),
		"huge memory":     replace(3, "m=4000000,t=2,p=1"),
		"bad salt":        replace(4, "!!"),
		"empty key":       replace(5, ""),
	}
	for name, value := range cases {
		if ok, _, err := Verify("secret-password", value); ok || err == nil {
			t.Errorf("%s: ok=%v err=%v", name, ok, err)
		}
	}
}

func TestVerifyAsksForRehashOfOtherParameters(t *testing.T) {
	salt := []byte("0123456789abcdef")
	old := params{memory: 8 * 1024, iterations: 1, parallelism: 1}
	key := derive("secret-password", salt, old, keySize)
	encoded := "$argon2id$v=19$m=8192,t=1,p=1$MDEyMzQ1Njc4OWFiY2RlZg$" + rawBase64(key)
	ok, needsRehash, err := Verify("secret-password", encoded)
	if err != nil || !ok || !needsRehash {
		t.Fatalf("ok=%v needsRehash=%v err=%v", ok, needsRehash, err)
	}
}

func TestMeetsComplexity(t *testing.T) {
	cases := map[string]bool{
		"":                            false,
		"abc123":                      false,
		"abcdefgh":                    false,
		"12345678":                    false,
		"!@#$%^&*":                    false,
		"密码密码密码密码":                    false,
		"abcdefg1":                    true,
		"abcdefg!":                    true,
		"1234567-":                    true,
		"abcdefg密":                    true,
		strings.Repeat("a", 29) + "1": true,
		strings.Repeat("a", 30) + "1": false,
	}
	for password, want := range cases {
		if got := MeetsComplexity(password); got != want {
			t.Errorf("MeetsComplexity(%q) = %v, want %v", password, got, want)
		}
	}
}
