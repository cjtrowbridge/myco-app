package session

import "testing"

func TestPostRequiresExplicitSubmission(t *testing.T) {
	c := Composer{Mode: "write", Text: "one\ntwo"}
	c.Close()
	if _, ok := c.Publish(); ok || c.Text != "one\ntwo" {
		t.Fatal("closed draft submitted or lost")
	}
	c.Mode = "write"
	if p, ok := c.Publish(); !ok || p.Line1 != "one\ntwo" || c.Text != "" {
		t.Fatal("multiline text lost")
	}
	if _, ok := c.Publish(); ok {
		t.Fatal("duplicate post")
	}
	c = Composer{Mode: "write", Text: " \n "}
	if _, ok := c.Publish(); ok {
		t.Fatal("empty post")
	}
}
func TestMemoRequiresPreview(t *testing.T) {
	c := Composer{Mode: "voice", Text: "draft"}
	if _, ok := c.Publish(); ok {
		t.Fatal("missing recording")
	}
	c.Memo = "first"
	c.Close()
	if c.Memo != "" || c.Text != "draft" {
		t.Fatal("dismissal")
	}
	c.Mode = "voice"
	c.Text = "transcript"
	c.Memo = "second"
	if p, ok := c.Publish(); !ok || p.Memo != "second" || p.Line1 != "transcript" {
		t.Fatal("memo and text mixed")
	}
}
