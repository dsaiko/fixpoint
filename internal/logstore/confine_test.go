package logstore

import (
	"os"
	"path/filepath"
	"testing"
)

// The run directory sits inside the target, where a sandboxed coder can write.
// A link it plants there must not carry fixpoint's own writes out of it.
func TestWritesDoNotFollowALinkOutOfTheRunDirectory(t *testing.T) {
	for name, tc := range map[string]struct {
		link  func(runDir string) string
		write func(*Store) error
	}{
		"journal": {
			func(d string) string { return filepath.Join(d, JournalName) },
			func(s *Store) error { return s.Journal("x", 1, nil) },
		},
		"review body": {
			func(d string) string { return filepath.Join(d, "review-body.md") },
			func(s *Store) error { _, err := s.ReviewBody("text"); return err },
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := newStore(t)
			if err := s.ensureDir(); err != nil {
				t.Fatal(err)
			}
			victim := filepath.Join(t.TempDir(), "victim")
			if err := os.WriteFile(victim, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(victim, tc.link(s.runDir)); err != nil {
				t.Fatal(err)
			}
			if err := tc.write(s); err == nil {
				t.Error("the write succeeded, want a refusal")
			}
			if b, _ := os.ReadFile(victim); string(b) != "original" {
				t.Errorf("the write followed the link: %q", b)
			}
		})
	}
}

// The same for a directory: a round directory replaced by a link, and the run
// directory itself.
func TestWritesDoNotFollowALinkedDirectory(t *testing.T) {
	s, _ := newStore(t)
	dir, err := s.roundDir(1)
	if err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if dir != s.runDir {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, dir); err != nil {
			t.Fatal(err)
		}
		if err := s.Prompt("review", "a", "p", 1, "text"); err == nil {
			t.Error("writing into a linked round directory succeeded, want a refusal")
		}
	}
	if err := os.Rename(s.runDir, s.runDir+".moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, s.runDir); err != nil {
		t.Fatal(err)
	}
	_ = s.Journal("x", 1, nil)
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("%d artifact(s) were written through the link", len(entries))
	}
}
