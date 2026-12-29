// Package privatefiles checks uploaded photos and PDF files and keeps them in
// a directory that no public route serves.
package privatefiles

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"pasat/apps/api/internal/imagemeta"
)

const maxNameLength = 120

// ErrUnsupported means that the content is not a complete JPEG, PNG or PDF.
var ErrUnsupported = errors.New("the file must be a valid JPEG, PNG or PDF")

var keyPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// File is a checked upload that is ready to be stored.
type File struct {
	Name        string
	ContentType string
	Data        []byte
}

// Prepare trusts only the content, never the name or the declared type, and
// removes metadata from images.
func Prepare(name string, data []byte) (File, error) {
	contentType, format := "", ""
	switch http.DetectContentType(data) {
	case "image/jpeg":
		if _, err := jpeg.DecodeConfig(bytes.NewReader(data)); err == nil {
			contentType, format = "image/jpeg", "jpg"
		}
	case "image/png":
		if _, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
			contentType, format = "image/png", "png"
		}
	case "application/pdf":
		if bytes.Contains(data[max(0, len(data)-2048):], []byte("%%EOF")) {
			return File{Name: safeName(name, ".pdf"), ContentType: "application/pdf", Data: data}, nil
		}
	}
	if contentType == "" {
		return File{}, ErrUnsupported
	}
	clean, err := imagemeta.Strip(format, data)
	if err != nil {
		return File{}, ErrUnsupported
	}
	return File{Name: safeName(name, "."+format), ContentType: contentType, Data: clean}, nil
}

// safeName is used only for display and download.
func safeName(raw, extension string) string {
	name := filepath.Base(strings.ReplaceAll(strings.ToValidUTF8(raw, ""), `\`, "/"))
	name = strings.TrimSuffix(name, filepath.Ext(name))
	name = strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || strings.ContainsRune(" -_.()", char) {
			return char
		}
		return -1
	}, name)
	name = strings.Trim(name, " .")
	if runes := []rune(name); len(runes) > maxNameLength {
		name = string(runes[:maxNameLength])
	}
	if name == "" {
		name = "file"
	}
	return name + extension
}

// Store keeps files under random keys in Dir.
type Store struct {
	Dir string
}

func (s Store) path(key string) (string, error) {
	if !keyPattern.MatchString(key) {
		return "", errors.New("invalid private file key")
	}
	return filepath.Join(s.Dir, key), nil
}

// Save writes the content and returns its key.
func (s Store) Save(data []byte) (string, error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", fmt.Errorf("create private directory: %w", err)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate private file key: %w", err)
	}
	key := hex.EncodeToString(raw)
	path := filepath.Join(s.Dir, key)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create private file: %w", err)
	}
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("write private file: %w", err)
	}
	return key, nil
}

func (s Store) Read(key string) ([]byte, error) {
	path, err := s.path(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// Remove deletes files; the ones that are already gone are not an error.
func (s Store) Remove(keys ...string) error {
	var failures []error
	for _, key := range keys {
		path, err := s.path(key)
		if err == nil {
			err = os.Remove(path)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// KeysBefore lists the files written before the given time.
func (s Store) KeysBefore(before time.Time) ([]string, error) {
	items, err := os.ReadDir(s.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list private files: %w", err)
	}
	var keys []string
	for _, item := range items {
		if !keyPattern.MatchString(item.Name()) {
			continue
		}
		info, err := item.Info()
		if err == nil && info.ModTime().Before(before) {
			keys = append(keys, item.Name())
		}
	}
	return keys, nil
}
