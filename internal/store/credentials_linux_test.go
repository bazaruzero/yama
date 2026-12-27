package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"golang.org/x/sys/unix"
)

func credentialFixture() config.PostgresConfig {
	return config.PostgresConfig{Host: "db", Port: 5432, User: "role", Database: "a", Password: " fixture @:?# ", InlinePassword: true}
}

func savedCredential(t *testing.T, db *Segments, name string, mode os.FileMode) []byte {
	t.Helper()
	path := filepath.Join(db.dir, name)
	info, err := os.Lstat(path)
	mustSegment(t, err)
	if info.Mode() != mode || !singleLink(path, info) {
		t.Fatalf("unsafe %s", name)
	}
	data, err := os.ReadFile(path)
	mustSegment(t, err)
	return data
}

func requirePassword(t *testing.T, db *Segments, p config.PostgresConfig, want string) {
	t.Helper()
	got, err := db.ResolvePassword(p)
	mustSegment(t, err)
	if got != want {
		t.Fatal("wrong resolved password")
	}
}

func rejectCredential(t *testing.T, db *Segments, p config.PostgresConfig) {
	t.Helper()
	got, err := db.ResolvePassword(p)
	if got != "" || err == nil || strings.Contains(err.Error(), db.dir) || p.Password != "" && strings.Contains(err.Error(), p.Password) {
		t.Fatal("invalid credential accepted or diagnostic exposed private data")
	}
}

func TestLocalCredential(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "agent")
	db := openTemporary(t, dir)
	p := credentialFixture()
	original := p.Password
	p.InlinePassword, p.Password = false, ""
	requirePassword(t, db, p, "")
	p.Password = "environment-only"
	requirePassword(t, db, p, p.Password)
	entries, err := os.ReadDir(dir)
	mustSegment(t, err)
	if len(entries) != 3 {
		t.Fatal("legacy or missing credential created files")
	}
	p = credentialFixture()
	requirePassword(t, db, p, original)
	info, err := os.Stat(dir)
	mustSegment(t, err)
	if info.Mode() != os.ModeDir|0700 {
		t.Fatal("root is not private")
	}
	key := savedCredential(t, db, ".pg.k", 0400)
	ciphertext := savedCredential(t, db, ".pg.e", 0600)
	if len(key) != 32 || bytes.Equal(key, make([]byte, 32)) || len(ciphertext) <= len(original) || bytes.Contains(ciphertext, []byte(original)) {
		t.Fatal("invalid key or unprotected password")
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, dir)
	p.InlinePassword, p.Password = false, "environment-only"
	requirePassword(t, db, p, original)
	p.Database = "b"
	requirePassword(t, db, p, original)
	if !bytes.Equal(ciphertext, savedCredential(t, db, ".pg.e", 0600)) {
		t.Fatal("read rewrote credential")
	}
	for _, field := range []string{"host", "port", "user"} {
		changed := p
		switch field {
		case "host":
			changed.Host = "DB"
		case "port":
			changed.Port++
		case "user":
			changed.User = "other"
		}
		rejectCredential(t, db, changed)
	}
	p.Password, p.InlinePassword = original, true
	requirePassword(t, db, p, original)
	if bytes.Equal(ciphertext, savedCredential(t, db, ".pg.e", 0600)) {
		t.Fatal("repeated input reused ciphertext")
	}
	p.Password = "replacement"
	requirePassword(t, db, p, p.Password)
	if !bytes.Equal(key, savedCredential(t, db, ".pg.k", 0400)) {
		t.Fatal("ordinary rotation replaced the key")
	}
	p.Password, p.InlinePassword = "", false
	requirePassword(t, db, p, "replacement")
}

func TestLocalCredentialRecovery(t *testing.T) {
	for _, name := range []string{".pg.k", ".pg.e"} {
		for _, damage := range []string{"loss", "truncated", "altered"} {
			t.Run(name+"/"+damage, func(t *testing.T) {
				db := openTemporary(t, filepath.Join(t.TempDir(), "agent"))
				p := credentialFixture()
				requirePassword(t, db, p, p.Password)
				path := filepath.Join(db.dir, name)
				info, err := os.Stat(path)
				mustSegment(t, err)
				data, err := os.ReadFile(path)
				mustSegment(t, err)
				mustSegment(t, os.Remove(path))
				if damage != "loss" {
					data[len(data)-1] ^= 1
					if damage == "truncated" {
						data = data[:1]
					}
					mustSegment(t, os.WriteFile(path, data, info.Mode()))
				}
				p.InlinePassword, p.Password = false, "environment-only"
				rejectCredential(t, db, p)
				got, err := os.ReadFile(path)
				if damage == "loss" && !os.IsNotExist(err) || damage != "loss" && (err != nil || !bytes.Equal(data, got)) {
					t.Fatal("read repaired damaged credential")
				}
				p.InlinePassword, p.Password = true, "replacement"
				requirePassword(t, db, p, p.Password)
				p.InlinePassword, p.Password = false, ""
				requirePassword(t, db, p, "replacement")
			})
		}
	}
}

func TestLocalCredentialSize(t *testing.T) {
	db := openTemporary(t, filepath.Join(t.TempDir(), "agent"))
	p := credentialFixture()
	p.Password = strings.Repeat("x", (16<<20)+1)
	rejectCredential(t, db, p)
	entries, err := os.ReadDir(db.dir)
	mustSegment(t, err)
	if len(entries) != 3 {
		t.Fatal("oversized password left credential files")
	}
	p.Password = p.Password[:16<<20]
	requirePassword(t, db, p, p.Password)
	mustSegment(t, os.Truncate(filepath.Join(db.dir, ".pg.e"), 32<<20))
	p.InlinePassword, p.Password = false, "environment-only"
	rejectCredential(t, db, p)
	p = credentialFixture()
	requirePassword(t, db, p, p.Password)
}

func TestLocalCredentialOwner(t *testing.T) {
	// Change only the stat snapshot, so unprivileged tests exercise the
	// same ownership check even when the kernel forbids chown.
	path := filepath.Join(t.TempDir(), ".pg.k")
	mustSegment(t, os.WriteFile(path, nil, 0400))
	info, err := os.Lstat(path)
	mustSegment(t, err)
	if !safeCredential(info, info.Name()) {
		t.Fatal("safe key rejected")
	}
	info.Sys().(*syscall.Stat_t).Uid++
	if safeCredential(info, info.Name()) {
		t.Fatal("foreign key accepted")
	}
}

func TestLocalCredentialUnsafe(t *testing.T) {
	for _, tc := range []string{"root", "permissions", "owner", "link", "symlink", "fifo", "directory", "stage"} {
		t.Run(tc, func(t *testing.T) {
			db := openTemporary(t, filepath.Join(t.TempDir(), "agent"))
			path := filepath.Join(db.dir, ".pg.e")
			switch tc {
			case "root":
				mustSegment(t, os.WriteFile(path, nil, 0600))
				mustSegment(t, os.Chmod(db.dir, 0750))
				path = db.dir
			case "permissions":
				mustSegment(t, os.WriteFile(path, nil, 0644))
				mustSegment(t, os.Chmod(path, 0644))
			case "owner":
				mustSegment(t, os.WriteFile(path, nil, 0600))
				if err := os.Chown(path, os.Geteuid()+1, -1); errors.Is(err, unix.EPERM) {
					t.Skip("cannot change fixture ownership")
				} else {
					mustSegment(t, err)
				}
			case "link":
				mustSegment(t, os.WriteFile(path, nil, 0600))
				mustSegment(t, os.Link(path, filepath.Join(t.TempDir(), "linked")))
			case "symlink", "stage":
				if tc == "stage" {
					path += ".tmp"
				}
				mustSegment(t, os.Symlink("missing", path))
			case "fifo":
				mustSegment(t, unix.Mkfifo(path, 0600))
			case "directory":
				mustSegment(t, os.Mkdir(path, 0700))
			}
			before, err := os.Lstat(path)
			mustSegment(t, err)
			mustSegment(t, db.Close())
			db = openTemporary(t, db.dir)
			p := credentialFixture()
			rejectCredential(t, db, p)
			p.InlinePassword, p.Password = false, "environment-only"
			rejectCredential(t, db, p)
			after, err := os.Lstat(path)
			mustSegment(t, err)
			if !os.SameFile(before, after) || before.Mode() != after.Mode() {
				t.Fatal("unsafe path modified")
			}
			if _, err := os.Lstat(filepath.Join(db.dir, ".pg.k")); !os.IsNotExist(err) {
				t.Fatal("published new key before validating both files")
			}
		})
	}
}

func TestLocalCredentialInterrupted(t *testing.T) {
	for _, name := range []string{".pg.k", ".pg.e"} {
		t.Run(name, func(t *testing.T) {
			db := openTemporary(t, filepath.Join(t.TempDir(), "agent"))
			p := credentialFixture()
			mode := os.FileMode(0400)
			if name == ".pg.e" {
				requirePassword(t, db, p, p.Password)
				mode = 0600
			}
			path := filepath.Join(db.dir, name+".tmp")
			mustSegment(t, os.WriteFile(path, []byte("partial"), mode))
			mustSegment(t, db.Close())
			db = openTemporary(t, db.dir)
			legacy := p
			legacy.InlinePassword, legacy.Password = false, "environment-only"
			if name == ".pg.k" {
				rejectCredential(t, db, legacy)
			} else {
				requirePassword(t, db, legacy, p.Password)
			}
			p.Password = "replacement"
			requirePassword(t, db, p, p.Password)
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("stale stage survived retry")
			}
			p.InlinePassword, p.Password = false, ""
			requirePassword(t, db, p, "replacement")
		})
	}
}

func TestLocalCredentialMachine(t *testing.T) {
	for _, bad := range []string{"", "uninitialized", strings.Repeat("0", 32), strings.Repeat("z", 32), strings.Repeat("a", 31), strings.Repeat("a", 33)} {
		if _, err := parseMachineID([]byte(bad)); err == nil {
			t.Fatal("invalid machine ID accepted")
		}
	}
	p := credentialFixture()
	id, err := parseMachineID([]byte(strings.Repeat("a", 32) + "\n"))
	mustSegment(t, err)
	key := bytes.Repeat([]byte{1}, 32)
	aead, err := credentialAEAD(key, id)
	mustSegment(t, err)
	msg := aead.Seal(nil, nil, []byte(p.Password), nil)
	id[0] ^= 1
	other, err := credentialAEAD(key, id)
	mustSegment(t, err)
	if _, err := other.Open(nil, nil, msg, nil); err == nil {
		t.Fatal("machine binding missing")
	}
}

func TestLocalCredentialHousekeeping(t *testing.T) {
	db, a, w := hkFixture(t, config.HousekeepingConfig{Enabled: true}, 1, 50)
	mustSegment(t, os.Chmod(db.dir, 0700))
	ctx := t.Context()
	before, err := w.measure(ctx, db.dir)
	mustSegment(t, err)
	db.policy.RetentionMaxSize = before + 1
	p := credentialFixture()
	requirePassword(t, db, p, p.Password)
	mustSegment(t, w.check(ctx, db.now()))
	if len(db.cat.Closed) != 2 {
		t.Fatal("credential files triggered size retirement")
	}
	db.policy.Retention = 80 * time.Second
	mustSegment(t, w.check(ctx, db.now()))
	if len(db.cat.Closed) != 1 {
		t.Fatal("age retirement stopped")
	}
	mustSegment(t, db.Close())
	db = openTemporary(t, db.dir)
	p.InlinePassword, p.Password = false, ""
	requirePassword(t, db, p, credentialFixture().Password)
	a, err = db.ForSource(a.Source())
	mustSegment(t, err)
	points, err := a.Query("n", minPointTime, maxPointTime)
	mustSegment(t, err)
	if len(points) != 1 || points[0].Value != 50 {
		t.Fatal("lost retained history")
	}
	enc := filepath.Join(db.dir, ".pg.e")
	mustSegment(t, os.Chmod(enc, 0644))
	if !errors.Is(db.verifyAllocationScope(ctx), errOwnership) {
		t.Fatal("unsafe credential allowed in size decision")
	}
	mustSegment(t, os.Chmod(enc, 0600))
	mustSegment(t, os.WriteFile(filepath.Join(db.dir, ".pg.e.tmp.other"), nil, 0600))
	if !errors.Is(db.verifyAllocationScope(ctx), errOwnership) {
		t.Fatal("foreign root entry allowed in size decision")
	}
	mustSegment(t, db.Close())
	if bad, err := OpenSegments(db.dir, config.HousekeepingConfig{}); err == nil {
		bad.Close()
		t.Fatal("foreign root entry accepted on restart")
	}
}
