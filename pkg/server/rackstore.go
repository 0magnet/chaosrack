//go:build !js

package server

import (
	"log"
	"os"
	"path/filepath"
)

// rackStore keeps what a person saves in the native rack as files of dir,
// one to a key.
type rackStore struct{ dir string }

// rackStoreOpen is the store in the user's configuration directory, beside
// what pairing keeps there.
func rackStoreOpen() (rackStore, error) {
	cd, err := os.UserConfigDir()
	return rackStore{filepath.Join(cd, "chaosrack")}, err
}

func (s rackStore) Load(key string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(s.dir, key)) //nolint:gosec // the rack's own keys
	return string(b), err == nil
}

// Save writes the whole file beside the old one and then takes its place,
// so a crash leaves one or the other.
func (s rackStore) Save(key, value string) {
	path := filepath.Join(s.dir, key)
	err := os.MkdirAll(s.dir, 0o700)
	if err == nil {
		err = os.WriteFile(path+".new", []byte(value), 0o600)
	}
	if err == nil {
		err = os.Rename(path+".new", path)
	}
	if err != nil {
		log.Printf("chaosrack: could not keep %s: %v", key, err) //nolint:gosec // one of the rack's own keys
	}
}
