// Package persistance stores data on disk: the vehicle list and Telegram message ids.
package persistance

import (
	"encoding/json"
	"fmt"
	"os"
)

// Vehicle maps one vehicle to its own Telegram group.
// Token is the secret the phone/GPS device sends to identify itself.
type Vehicle struct {
	Token  string `json:"token"`
	Name   string `json:"name"`
	ChatID string `json:"chat_id"`
}

type VehicleRepo struct {
	byToken map[string]Vehicle
}

func LoadVehicles(path string) (*VehicleRepo, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read vehicles file: %w", err)
	}
	var list []Vehicle
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("parse vehicles file %s: %w", path, err)
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("vehicles file %s is empty", path)
	}

	repo := &VehicleRepo{byToken: make(map[string]Vehicle, len(list))}
	names := map[string]bool{}
	for i, v := range list {
		if v.Token == "" || v.Name == "" || v.ChatID == "" {
			return nil, fmt.Errorf("vehicle #%d: token, name and chat_id are all required", i+1)
		}
		if _, dup := repo.byToken[v.Token]; dup {
			return nil, fmt.Errorf("vehicle %q: duplicate token", v.Name)
		}
		if names[v.Name] {
			return nil, fmt.Errorf("duplicate vehicle name %q", v.Name)
		}
		names[v.Name] = true
		repo.byToken[v.Token] = v
	}
	return repo, nil
}

func (r *VehicleRepo) FindByToken(token string) (Vehicle, bool) {
	v, ok := r.byToken[token]
	return v, ok
}

func (r *VehicleRepo) Len() int { return len(r.byToken) }