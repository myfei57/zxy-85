package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct {
	dir string
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create store dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

func (s *Store) Write(key string, value any) error {
	path := s.pathFor(key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create store parent: %w", err)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal store value: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write store tmp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("commit store value: %w", err)
	}
	return nil
}

func (s *Store) Read(key string, out any) error {
	path := s.pathFor(key)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode store value: %w", err)
	}
	return nil
}

func (s *Store) Delete(key string) error {
	path := s.pathFor(key)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove store value: %w", err)
	}
	return nil
}

func (s *Store) List(prefix string) ([]string, error) {
	dir := filepath.Join(s.dir, filepath.FromSlash(prefix))
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".tmp") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func (s *Store) Compact(prefix string, keep int) (int, error) {
	names, err := s.List(prefix)
	if err != nil {
		return 0, err
	}
	remove := len(names) - keep
	if remove <= 0 {
		return 0, nil
	}
	for _, name := range names[:remove] {
		if err := s.Delete(prefix + "/" + name); err != nil {
			return 0, err
		}
	}
	return remove, nil
}

func (s *Store) pathFor(key string) string {
	return filepath.Join(s.dir, filepath.FromSlash(filepath.Clean(key)))
}
