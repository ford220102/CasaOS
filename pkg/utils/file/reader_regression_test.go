package file

import "testing"

func TestReadLineFromEndRejectsDirectory(t *testing.T) {
	reader, err := NewReadLineFromEnd(t.TempDir())
	if reader != nil {
		_ = reader.Close()
	}
	if err == nil || reader != nil {
		t.Fatal("expected directory to be rejected")
	}
}
