package chat

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

var pngHead = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0x0d, 'I', 'H', 'D', 'R'}

func TestSniffAttachment(t *testing.T) {
	cases := map[string][]byte{
		"image/png":       pngHead,
		"image/jpeg":      {0xff, 0xd8, 0xff, 0xe0, 0, 0x10, 'J', 'F', 'I', 'F'},
		"application/pdf": []byte("%PDF-1.7\n"),
	}
	for want, head := range cases {
		if got, ok := SniffAttachment(head); !ok || got != want {
			t.Fatalf("%s: got %q %v", want, got, ok)
		}
	}
	if _, ok := SniffAttachment([]byte("<html>")); ok {
		t.Fatal("html accepted")
	}
}

func TestValidateLimits(t *testing.T) {
	if err := Validate("image/png", make([]byte, MaxImageBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("big image: %v", err)
	}
	pdf := []byte("%PDF-1.7\n" + strings.Repeat("<< /Type /Page >>\n", MaxPDFPages+1) + "<< /Type /Pages >>")
	if CountPDFPages(pdf) != MaxPDFPages+1 {
		t.Fatalf("pages: %d", CountPDFPages(pdf))
	}
	if err := Validate("application/pdf", pdf); !errors.Is(err, ErrTooManyPages) {
		t.Fatalf("pages limit: %v", err)
	}
	if err := Validate("text/plain", []byte("x")); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("type: %v", err)
	}
	if err := Validate("image/png", bytes.Repeat([]byte{1}, 10)); err != nil {
		t.Fatal(err)
	}
}

func TestSafeName(t *testing.T) {
	if got := SafeName("../../etc/passwd"); got != "passwd" {
		t.Fatalf("got %q", got)
	}
	if got := SafeName(strings.Repeat("a", 300) + ".pdf"); len([]rune(got)) > 120 {
		t.Fatalf("too long: %d", len(got))
	}
	if got := SafeName(""); got != "tệp" {
		t.Fatalf("empty: %q", got)
	}
}
