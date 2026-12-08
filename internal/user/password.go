package user

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMemoryKiB  = 19 * 1024
	passwordIterations = 2
	passwordThreads    = 1
	passwordSaltBytes  = 16
	passwordKeyBytes   = 32
)

var passwordHashPrefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$",
	argon2.Version, passwordMemoryKiB, passwordIterations, passwordThreads)

func hashPassword(password string) string {
	var salt [passwordSaltBytes]byte
	rand.Read(salt[:])
	key := passwordKey(password, salt[:])
	return passwordHashPrefix + base64.RawStdEncoding.EncodeToString(salt[:]) + "$" +
		base64.RawStdEncoding.EncodeToString(key)
}

func passwordMatches(password, hash string) bool {
	encoded, validPrefix := strings.CutPrefix(hash, passwordHashPrefix)
	encodedSalt, encodedKey, hasKey := strings.Cut(encoded, "$")
	salt, saltErr := base64.RawStdEncoding.DecodeString(encodedSalt)
	key, keyErr := base64.RawStdEncoding.DecodeString(encodedKey)
	valid := validPrefix && hasKey && saltErr == nil && keyErr == nil &&
		len(salt) == passwordSaltBytes && len(key) == passwordKeyBytes
	if !valid {
		salt = make([]byte, passwordSaltBytes)
	}
	actual := passwordKey(password, salt)
	return valid && subtle.ConstantTimeCompare(actual, key) == 1
}

func passwordKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, passwordIterations, passwordMemoryKiB, passwordThreads, passwordKeyBytes)
}
