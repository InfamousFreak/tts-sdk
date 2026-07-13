package admin

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type Client struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Notes     string     `json:"notes"`
	Key       string     `json:"key"`
	CreatedAt time.Time  `json:"created_at"`
	LastSeen  *time.Time `json:"last_seen"`
	Active    bool       `json:"active"`
}

type ClientStore struct {
	mu   sync.RWMutex
	path string
}

func NewClientStore(path string) (*ClientStore, error) {
	s := &ClientStore{path: path}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := s.save([]Client{}); err != nil {
			return nil, fmt.Errorf("creating clients file: %w", err)
		}
	}
	return s, nil
}

func (s *ClientStore) load() ([]Client, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	var clients []Client
	if len(data) == 0 {
		return clients, nil
	}
	if err := json.Unmarshal(data, &clients); err != nil {
		return nil, err
	}
	return clients, nil
}

func (s *ClientStore) save(clients []Client) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(clients, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmpPath, s.path)
}

func (s *ClientStore) Create(name, email, notes string) (*Client, error) {
	clients, err := s.load()
	if err != nil {
		return nil, err
	}

	idRaw := make([]byte, 4)
	keyRaw := make([]byte, 16)
	if _, err := rand.Read(idRaw); err != nil {
		return nil, err
	}
	if _, err := rand.Read(keyRaw); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	c := Client{
		ID:        "cli_" + hex.EncodeToString(idRaw),
		Name:      name,
		Email:     email,
		Notes:     notes,
		Key:       "vvk_client_" + hex.EncodeToString(keyRaw),
		CreatedAt: now,
		Active:    true,
	}

	clients = append(clients, c)
	if err := s.save(clients); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *ClientStore) List() ([]Client, error) {
	return s.load()
}

func (s *ClientStore) GetByID(id string) (*Client, error) {
	clients, err := s.load()
	if err != nil {
		return nil, err
	}
	for i := range clients {
		if clients[i].ID == id {
			return &clients[i], nil
		}
	}
	return nil, fmt.Errorf("client not found")
}

func (s *ClientStore) FindByKey(key string) (*Client, error) {
	clients, err := s.load()
	if err != nil {
		return nil, err
	}
	for i := range clients {
		if clients[i].Key == key && clients[i].Active {
			return &clients[i], nil
		}
	}
	return nil, fmt.Errorf("client not found")
}

func (s *ClientStore) Revoke(id string) error {
	clients, err := s.load()
	if err != nil {
		return err
	}
	for i := range clients {
		if clients[i].ID == id {
			clients[i].Active = false
			return s.save(clients)
		}
	}
	return fmt.Errorf("client not found")
}

func (s *ClientStore) Reactivate(id string) error {
	clients, err := s.load()
	if err != nil {
		return err
	}
	for i := range clients {
		if clients[i].ID == id {
			clients[i].Active = true
			return s.save(clients)
		}
	}
	return fmt.Errorf("client not found")
}

func (s *ClientStore) UpdateLastSeen(id string) error {
	clients, err := s.load()
	if err != nil {
		return err
	}
	for i := range clients {
		if clients[i].ID == id {
			now := time.Now().UTC()
			clients[i].LastSeen = &now
			return s.save(clients)
		}
	}
	return nil
}
