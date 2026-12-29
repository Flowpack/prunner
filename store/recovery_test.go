package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQuarantineInvalidJSON(t *testing.T) {
	for _, data := range []string{"", "{", "{\"Jobs\":[]}"} {
		dir := t.TempDir()
		file := filepath.Join(dir, "data.json")
		s, err := NewJSONDataStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Load(); (err == nil) != (data == "{\"Jobs\":[]}") {
			t.Fatalf("default Load: %v", err)
		}
		backup, err := s.QuarantineInvalidJSON()
		if err != nil {
			t.Fatal(err)
		}
		if data == "{\"Jobs\":[]}" {
			if backup != "" {
				t.Fatalf("valid data quarantined: %s", backup)
			}
			backup = file
		} else if backup == "" {
			t.Fatal("missing backup")
		}
		got, err := os.ReadFile(backup)
		if err != nil || string(got) != data {
			t.Fatalf("backup: %q, %v", got, err)
		}
		if _, err := s.Load(); err != nil {
			t.Fatal(err)
		}
	}
}
