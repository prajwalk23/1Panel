// Package passwd hashes and checks the panel login password.
// fork: replaces reversible encryption of the password with argon2id.
package passwd

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"

	"golang.org/x/crypto/argon2"
)

const (
	prefix = "$argon2id$"

	// OWASP minimum parameters, so that small servers can afford a login.
	memoryKiB   uint32 = 19 * 1024
	iterations  uint32 = 2
	parallelism uint8  = 1
	saltSize           = 16
	keySize     uint32 = 32

	// Limits for stored parameters, so that damaged data cannot exhaust the server.
	maxMemoryKiB  uint32 = 256 * 1024
	maxIterations uint32 = 10
	maxKeySize           = 64
)

// slots bounds the memory used by concurrent hashing, for example during a login flood.
var slots = make(chan struct{}, 4)

var errInvalidHash = errors.New("invalid password hash")

type params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func derive(plain string, salt []byte, p params, size uint32) []byte {
	slots <- struct{}{}
	defer func() { <-slots }()
	return argon2.IDKey([]byte(plain), salt, p.iterations, p.memory, p.parallelism, size)
}

// Hash returns the argon2id hash of a password in PHC string format.
func Hash(plain string) (string, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := derive(plain, salt, params{memoryKiB, iterations, parallelism}, keySize)
	encode := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("%sv=%d$m=%d,t=%d,p=%d$%s$%s",
		prefix, argon2.Version, memoryKiB, iterations, parallelism, encode(salt), encode(key)), nil
}

// IsHash reports whether a stored password is a hash and not a legacy encrypted value.
func IsHash(stored string) bool {
	return strings.HasPrefix(stored, prefix)
}

// Verify checks a password against a hash. needsRehash is set when the password matches but
// the hash was made with other parameters than the current ones.
func Verify(plain, encoded string) (ok bool, needsRehash bool, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || !IsHash(encoded) {
		return false, false, errInvalidHash
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, false, errInvalidHash
	}
	var p params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.memory, &p.iterations, &p.parallelism); err != nil {
		return false, false, errInvalidHash
	}
	if p.memory == 0 || p.memory > maxMemoryKiB || p.iterations == 0 || p.iterations > maxIterations || p.parallelism == 0 {
		return false, false, errInvalidHash
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false, false, errInvalidHash
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > maxKeySize {
		return false, false, errInvalidHash
	}
	if subtle.ConstantTimeCompare(derive(plain, salt, p, uint32(len(key))), key) != 1 {
		return false, false, nil
	}
	current := params{memoryKiB, iterations, parallelism}
	return true, p != current || len(salt) != saltSize || len(key) != int(keySize), nil
}

// MeetsComplexity applies the same rule as the web interface: 8 to 30 characters with at
// least two of letters, digits and other characters.
func MeetsComplexity(password string) bool {
	length := len(utf16.Encode([]rune(password)))
	if length < 8 || length > 30 {
		return false
	}
	var letter, digit, other int
	for _, r := range password {
		switch {
		case r >= '0' && r <= '9':
			digit = 1
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			letter = 1
		default:
			other = 1
		}
	}
	return letter+digit+other >= 2
}
