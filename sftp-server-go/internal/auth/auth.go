package auth

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/ken/sftp-server-go/internal/config"
	"golang.org/x/crypto/ssh"
)

type Authenticator struct {
	users map[string]userRecord
}

type userRecord struct {
	config.User
	publicKeys []ssh.PublicKey
}

func New(cfg *config.Config) (*Authenticator, error) {
	users := make(map[string]userRecord, len(cfg.Users))
	for _, u := range cfg.Users {
		keys, err := loadAuthorizedKeys(u.AuthorizedKeys)
		if err != nil {
			return nil, fmt.Errorf("user %q: %w", u.Username, err)
		}
		users[u.Username] = userRecord{User: u, publicKeys: keys}
	}
	return &Authenticator{users: users}, nil
}

func loadAuthorizedKeys(sources []string) ([]ssh.PublicKey, error) {
	var keys []ssh.PublicKey
	for _, source := range sources {
		var data []byte
		if strings.Contains(source, " ") {
			data = []byte(strings.TrimSpace(source))
		} else {
			var err error
			data, err = os.ReadFile(source)
			if err != nil {
				return nil, fmt.Errorf("read authorized key %q: %w", source, err)
			}
		}
		pub, _, _, _, err := ssh.ParseAuthorizedKey(data)
		if err != nil {
			return nil, fmt.Errorf("parse authorized key: %w", err)
		}
		keys = append(keys, pub)
	}
	return keys, nil
}

func (a *Authenticator) Password(username string, password []byte) bool {
	user, ok := a.users[username]
	if !ok || user.Password == "" {
		return false
	}
	return user.Password == string(password)
}

func (a *Authenticator) PublicKey(username string, key ssh.PublicKey) bool {
	user, ok := a.users[username]
	if !ok {
		return false
	}
	for _, authorized := range user.publicKeys {
		if bytes.Equal(authorized.Marshal(), key.Marshal()) {
			return true
		}
	}
	return false
}

func (a *Authenticator) Lookup(username string) (config.User, error) {
	user, ok := a.users[username]
	if !ok {
		return config.User{}, fmt.Errorf("unknown user %q", username)
	}
	return user.User, nil
}

func (a *Authenticator) HasUser(username string) bool {
	_, ok := a.users[username]
	return ok
}
