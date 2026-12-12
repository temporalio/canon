package homemade

import (
	"crypto/aes"
	"crypto/cipher"
	"filippo.io/age"
	"github.com/golang-jwt/jwt" // want `github.com/golang-jwt/jwt is unapproved third-party cryptography; use crypto/\*, golang.org/x/crypto or an approved library`
	aesgcm "github.com/x/aes-gcm" // want `github.com/x/aes-gcm is unapproved third-party cryptography; use crypto/\*, golang.org/x/crypto or an approved library`
	"github.com/x/plain"
	"golang.org/x/crypto/chacha20poly1305"
)

var (
	_ = jwt.Parse
	_ = aesgcm.Seal
	_ = chacha20poly1305.New
)

func Encrypt(data []byte) []byte { // want `Encrypt looks like home-made cryptography: it calls nothing from crypto/\* or golang.org/x/crypto`
	for i := range data {
		data[i] ^= 0x42
	}
	return data
}

func decryptWithAES(key []byte) error {
	_, err := aes.NewCipher(key)
	return err
}

func EncryptAge() { age.Encrypt() }

func helper() {}

func encryptX() { // want `encryptX looks like home-made cryptography: it calls nothing from crypto/\* or golang.org/x/crypto`
	helper()
	func() {}()
	plain.Do()
}

func noCrypto() {}

func EncryptWithInterface(b cipher.Block, dst, src []byte) {
	b.Encrypt(dst, src)
}

func EncryptLen(b []byte) int { return len(b) } // want `EncryptLen looks like home-made cryptography: it calls nothing from crypto/\* or golang.org/x/crypto`

func EncryptAfter(b cipher.Block, dst, src []byte) {
	b.Encrypt(dst, src)
	helper()
}
