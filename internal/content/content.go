// Package content loads the site's profile data from its JSON file.
package content

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

type Link struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Role struct {
	Title   string `json:"title"`
	Company Link   `json:"company"`
}

type Profile struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	Socials       []Link `json:"socials"`
	Email         string `json:"email"`
	CurrentRole   Role   `json:"currentRole"`
	PreviousRoles []Role `json:"previousRoles"`
	Projects      []Link `json:"projects"`
}

func Load(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, fmt.Errorf("read content file: %w", err)
	}

	var profile Profile
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Typos in field names fail loudly instead of silently rendering blanks.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&profile); err != nil {
		return Profile{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return profile, nil
}
