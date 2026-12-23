package store

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"os"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/selfmon"
)

const (
	passwordKey      = ".pg.k"
	passwordData     = ".pg.e"
	envelopeV1       = "yama-pg\x01"
	keySize          = 32
	maxPasswordBytes = 16 << 20
)

var (
	errMachineID      = errors.New("a valid Linux machine ID is required for local passwords")
	errCredential     = errors.New("local password missing, damaged or incompatible with this machine, host, port or user")
	errSaveCredential = errors.New("cannot save and verify local password")
)

func credentialFile(name string) bool { return selfmon.IsCredentialFile(name) }

func parseMachineID(data []byte) ([]byte, error) {
	data = bytes.TrimSuffix(data, []byte{'\n'})
	if len(data) != 32 {
		return nil, errMachineID
	}
	id := make([]byte, 16)
	if _, err := hex.Decode(id, data); err != nil || bytes.Equal(id, make([]byte, 16)) {
		return nil, errMachineID
	}
	return id, nil
}

func credentialAEAD(key, id []byte) (cipher.AEAD, error) {
	derived, err := hkdf.Key(sha256.New, key, id, "yama/postgres/password/v1", keySize)
	if err != nil {
		return nil, errCredential
	}
	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, errCredential
	}
	// Go prepends a fresh random nonce to each ciphertext and consumes it on Open.
	return cipher.NewGCMWithRandomNonce(block)
}

func credentialIdentity(p config.PostgresConfig) []byte {
	buf := binary.AppendUvarint([]byte(envelopeV1), uint64(len(p.Host)))
	buf = append(buf, p.Host...)
	buf = binary.AppendUvarint(buf, uint64(p.Port))
	return append(buf, p.User...)
}

// ResolvePassword runs during exclusive startup, before registering a source.
// Only a nonempty inline value authorizes changes, including interrupted retries.
func (db *Segments) ResolvePassword(p config.PostgresConfig) (string, error) {
	if db.verifyRoot() != nil {
		return "", errCredentialPath
	}
	root, err := os.OpenRoot(db.dir)
	if err != nil {
		return "", errCredentialPath
	}
	defer root.Close()
	files := credentialFiles{root}
	inline := p.InlinePassword && p.Password != ""
	if inline && len(p.Password) > maxPasswordBytes {
		return "", errors.New("local password exceeds 16 MiB")
	}
	present, err := files.inspect()
	if err != nil {
		return "", err
	}
	if !present && !inline {
		return p.Password, nil
	}
	if !files.privateRoot() {
		return "", errCredentialPath
	}
	raw, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", errMachineID
	}
	id, err := parseMachineID(raw)
	if err != nil {
		return "", err
	}
	identity := credentialIdentity(p)
	key, password, err := files.load(id, identity)
	if !inline {
		return password, err
	}
	// Retain the key on ordinary rotation. A failed authentication cannot
	// distinguish a damaged key from a damaged envelope, so replace both.
	if err != nil {
		key = nil
	}
	if err := files.save(key, id, identity, p.Password); err != nil {
		return "", err
	}
	_, saved, err := files.load(id, identity)
	if err != nil || saved != p.Password || !files.privateRoot() || db.verifyRoot() != nil {
		return "", errSaveCredential
	}
	return saved, nil
}

func (files credentialFiles) load(id, identity []byte) ([]byte, string, error) {
	key, err := files.read(passwordKey, keySize)
	if err != nil || len(key) != keySize {
		return nil, "", errCredential
	}
	aead, err := credentialAEAD(key, id)
	if err != nil {
		return nil, "", errCredential
	}
	data, err := files.read(passwordData, maxPasswordBytes+len(envelopeV1)+aead.Overhead())
	if err != nil || !bytes.HasPrefix(data, []byte(envelopeV1)) {
		return nil, "", errCredential
	}
	password, err := aead.Open(nil, nil, data[len(envelopeV1):], identity)
	if err != nil || len(password) == 0 {
		return nil, "", errCredential
	}
	return key, string(password), nil
}

func (files credentialFiles) save(key, id, identity []byte, password string) error {
	newKey := key == nil
	if newKey {
		key = make([]byte, keySize)
		rand.Read(key)
	}
	aead, err := credentialAEAD(key, id)
	if err != nil {
		return errSaveCredential
	}
	data := aead.Seal([]byte(envelopeV1), nil, []byte(password), identity)
	if err := files.clearStages(); err != nil {
		return err
	}
	if newKey {
		if err := files.publish(passwordKey, key); err != nil {
			return err
		}
	}
	return files.publish(passwordData, data)
}
