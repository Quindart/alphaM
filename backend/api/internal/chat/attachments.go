// Package chat holds chat-specific logic shared by the HTTP handlers (attachments, history, parts, stream registry).
package chat

import (
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	MaxImageBytes                  = 5 << 20
	MaxPDFBytes                    = 15 << 20
	MaxPDFPages                    = 100
	MaxConversationAttachmentBytes = 20 << 20
	MaxAttachmentsPerMessage       = 5
)

var (
	ErrUnsupportedType = errors.New("unsupported attachment type")
	ErrTooLarge        = errors.New("attachment too large")
	ErrTooManyPages    = errors.New("pdf has too many pages")
)

var allowed = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true, "application/pdf": true}

// SniffAttachment detects the type from content (never from the client's filename or header).
func SniffAttachment(head []byte) (string, bool) {
	mime := http.DetectContentType(head)
	if i := strings.Index(mime, ";"); i >= 0 {
		mime = mime[:i]
	}
	return mime, allowed[mime]
}

var pageRe = regexp.MustCompile(`/Type\s*/Page[^s]`)

// CountPDFPages is a cheap heuristic (counts page objects); good enough to enforce the 100-page cap.
func CountPDFPages(data []byte) int { return len(pageRe.FindAllIndex(data, -1)) }

func Validate(mime string, data []byte) error {
	switch mime {
	case "image/png", "image/jpeg", "image/webp":
		if len(data) > MaxImageBytes {
			return ErrTooLarge
		}
	case "application/pdf":
		if len(data) > MaxPDFBytes {
			return ErrTooLarge
		}
		if CountPDFPages(data) > MaxPDFPages {
			return ErrTooManyPages
		}
	default:
		return ErrUnsupportedType
	}
	return nil
}

func SafeName(name string) string {
	name = strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, "\\", "/")))
	if name == "" || name == "." || name == "/" {
		return "tệp"
	}
	if r := []rune(name); len(r) > 120 {
		name = string(r[:120])
	}
	return name
}

type LoadedFile struct {
	Mime, Name string
	Data       []byte
}

// Loader returns the bytes of an attachment owned by the requesting user.
type Loader func(fileID string) (LoadedFile, error)
