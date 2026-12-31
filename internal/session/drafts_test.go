package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDraftRecovery(t *testing.T) {
	s := DraftStore(filepath.Join(t.TempDir(), "drafts"))
	a, b := DraftID(), DraftID()
	if err := s.SaveText(a, "first\nsecond"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveText(b, "next"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveText(a, "edited\ntext"); err != nil {
		t.Fatal(err)
	}
	memo := DraftID()
	for _, part := range []string{"0.wav", "1.txt", "2.wav", "0.txt.part"} {
		if err := os.WriteFile(s.file(memo, part), []byte("memo"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	records, err := s.List()
	if err != nil || len(records) != 3 {
		t.Fatal(records, err)
	}
	found := map[string]Saved{}
	for _, r := range records {
		found[r.ID] = r
	}
	if found[a].Text != "edited\ntext" || found[memo].Text != "memo" || found[memo].Mode != "voice" {
		t.Fatal(records)
	}
	if err := s.SaveText(a, ""); err != nil {
		t.Fatal(err)
	}
	if got, err := s.List(); err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
}

func TestDraftNamesAndCancel(t *testing.T) {
	s := DraftStore(t.TempDir())
	id := DraftID()
	if err := s.SaveText("../invalid", "bad"); err == nil {
		t.Fatal("unsafe name")
	}
	if err := s.SaveText(id, "preview"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(string(s), "draft-"+id+"-0.txt"))
	if err != nil || info.Mode().Perm()&0077 != 0 {
		t.Fatal("expected private text file", err)
	}
	if err := s.SaveText(id, ""); err != nil {
		t.Fatal(err)
	}
	if items, err := s.List(); err != nil || len(items) != 0 {
		t.Fatal("cancel retained a draft", err)
	}
}
