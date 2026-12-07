package storage

import (
	"io"
	"strings"
	"testing"
)

func TestLocalPutOpen(t *testing.T) {
	s, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sum, size, err := s.Put("documents/a/b.pdf", strings.NewReader("hallo"))
	if err != nil || size != 5 || len(sum) != 64 {
		t.Fatalf("put: %v %d %s", err, size, sum)
	}
	f, err := s.Open("documents/a/b.pdf")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	_ = f.Close()
	if string(b) != "hallo" {
		t.Error("content mismatch")
	}
	for _, bad := range []string{"../etc/passwd", "/etc/passwd", "a/../../x", ""} {
		if _, _, err := s.Put(bad, strings.NewReader("x")); err == nil {
			t.Errorf("key %q accepted", bad)
		}
	}
	if err := s.Delete("documents/a/b.pdf"); err != nil {
		t.Error(err)
	}
	if err := s.Delete("documents/a/b.pdf"); err != nil {
		t.Error("deleting a missing file must not fail")
	}
}
