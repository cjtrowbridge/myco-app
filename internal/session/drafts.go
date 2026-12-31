package session

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type DraftStore string

type Saved struct {
	ID, Mode, Text string
	Updated        time.Time
}

func DraftID() string {
	var id [12]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func (s DraftStore) file(id, part string) string {
	return filepath.Join(string(s), "draft-"+id+"-"+part)
}

func (s DraftStore) SaveText(id, text string) error {
	if s == "" {
		return errors.New("draft storage unavailable")
	}
	if _, err := hex.DecodeString(id); err != nil || len(id) != 24 {
		return errors.New("invalid draft id")
	}
	path := s.file(id, "0.txt")
	if strings.TrimSpace(text) == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(string(s), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(string(s), ".draft-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(text)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func (s DraftStore) List() ([]Saved, error) {
	if s == "" {
		return nil, errors.New("draft storage unavailable")
	}
	entries, err := os.ReadDir(string(s))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var saved []Saved
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasPrefix(name, "draft-") || len(name) != 36 {
			continue
		}
		id := name[6:30]
		if _, err := hex.DecodeString(id); err != nil {
			continue
		}
		d := Saved{ID: id, Mode: "write"}
		path := s.file(id, "0.txt")
		switch name[30:] {
		case "-0.wav":
			d.Mode = "voice"
			path = s.file(id, "1.txt")
		case "-0.txt":
		default:
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		d.Updated = info.ModTime()
		data, err := os.ReadFile(path)
		if err != nil && !(os.IsNotExist(err) && d.Mode == "voice") {
			return nil, err
		}
		d.Text = string(data)
		saved = append(saved, d)
	}
	sort.Slice(saved, func(i, j int) bool { return saved[i].Updated.After(saved[j].Updated) })
	return saved, nil
}
