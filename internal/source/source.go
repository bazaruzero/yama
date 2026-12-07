// Package source identifies the configured PostgreSQL target for metric history.
package source

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Descriptor identifies one effective PostgreSQL connection target.
type Descriptor struct {
	ID       string `json:"source_id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
}

// New derives the source ID from the exact target fields after defaults apply.
func New(host string, port int, database string) (Descriptor, error) {
	if !validField(host) {
		return Descriptor{}, fmt.Errorf("invalid postgres.host")
	}
	if port < 1 || port > math.MaxUint16 {
		return Descriptor{}, fmt.Errorf("postgres.port must be between 1 and 65535, got %d", port)
	}
	if !validField(database) {
		return Descriptor{}, fmt.Errorf("invalid postgres.database")
	}

	data := []byte("yama-source-v1\x00")
	data = binary.BigEndian.AppendUint32(data, uint32(len(host)))
	data = append(data, host...)
	data = binary.BigEndian.AppendUint32(data, uint32(port))
	data = binary.BigEndian.AppendUint32(data, uint32(len(database)))
	data = append(data, database...)
	digest := sha256.Sum256(data)
	return Descriptor{ID: hex.EncodeToString(digest[:]), Host: host, Port: port, Database: database}, nil
}

func validField(value string) bool {
	return value != "" && uint64(len(value)) <= math.MaxUint32 && utf8.ValidString(value) && strings.IndexByte(value, 0) == -1
}

// Validate verifies the tuple and that its derived ID equals the descriptor ID.
func (d Descriptor) Validate() error {
	expected, err := New(d.Host, d.Port, d.Database)
	if err != nil {
		return err
	}
	if d.ID != expected.ID {
		return fmt.Errorf("source ID does not match the target fields")
	}
	return nil
}

// ValidID reports whether id is a lowercase hexadecimal SHA-256 digest.
func ValidID(id string) bool {
	if len(id) != sha256.Size*2 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
