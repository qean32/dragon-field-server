package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	file "dfserver/gen/api/file"
)

type Storage interface {
	Save(ctx context.Context, f *file.FileUpload) (string, error)
	Delete(ctx context.Context, url string) error
}

var _ Storage = (*LocalStorage)(nil)

const (
	defaultFilePerm = 0o644
	defaultDirPerm  = 0o755

	maxFileSize = 20 << 20
)

var extRe = regexp.MustCompile(`^\.[a-z0-9]{1,10}$`)

var mimeToExt = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"image/gif":       ".gif",
	"application/pdf": ".pdf",
}

type LocalStorage struct {
	dir     string
	baseURL string
}

func NewLocalStorage(dir, baseURL string) (*LocalStorage, error) {
	if dir == "" {
		return nil, errors.New("storage: dir is empty")
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL != "" &&
		!strings.HasPrefix(baseURL, "http://") &&
		!strings.HasPrefix(baseURL, "https://") &&
		!strings.HasPrefix(baseURL, "/") {
		return nil, fmt.Errorf("storage: invalid baseURL %q", baseURL)
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("storage: abs %q: %w", dir, err)
	}
	if err := os.MkdirAll(abs, defaultDirPerm); err != nil {
		return nil, fmt.Errorf("storage: mkdir %q: %w", abs, err)
	}
	return &LocalStorage{dir: abs, baseURL: baseURL}, nil
}

func (s *LocalStorage) Save(ctx context.Context, f *file.FileUpload) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if f == nil || len(f.GetContent()) == 0 {
		return "", errors.New("storage: empty file")
	}
	if len(f.GetContent()) > maxFileSize {
		return "", fmt.Errorf("storage: file too large (%d > %d)", len(f.GetContent()), maxFileSize)
	}

	ext := sanitizeExt(f.GetFilename())
	if ext == "" {
		ext = extByMime(f.GetMimeType())
	}

	name, err := randomName()
	if err != nil {
		return "", fmt.Errorf("storage: generate name: %w", err)
	}
	name += ext

	fullPath := filepath.Join(s.dir, name)
	if !isWithinDir(s.dir, fullPath) {
		return "", fmt.Errorf("storage: path escape: %q", fullPath)
	}

	if err := atomicWrite(fullPath, f.GetContent()); err != nil {
		return "", fmt.Errorf("storage: write %q: %w", fullPath, err)
	}

	if s.baseURL == "" {
		return "/" + name, nil
	}
	return s.baseURL + "/" + name, nil
}

func (s *LocalStorage) Delete(ctx context.Context, url string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if url == "" {
		return nil
	}

	cleanURL := url
	if i := strings.IndexAny(cleanURL, "?#"); i >= 0 {
		cleanURL = cleanURL[:i]
	}
	name := path.Base(cleanURL)
	if name == "" || name == "." || name == "/" {
		return fmt.Errorf("storage: invalid name %q", name)
	}
	if name == ".." || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("storage: invalid name %q", name)
	}

	fullPath := filepath.Join(s.dir, name)
	if !isWithinDir(s.dir, fullPath) {
		return fmt.Errorf("storage: path escape: %q", fullPath)
	}

	if err := os.Remove(fullPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage: remove %q: %w", fullPath, err)
	}
	return nil
}

func sanitizeExt(filename string) string {
	if filename == "" {
		return ""
	}
	base := filepath.Base(filepath.ToSlash(filename))
	ext := strings.ToLower(filepath.Ext(base))
	if !extRe.MatchString(ext) {
		return ""
	}
	return ext
}

func extByMime(mime string) string {
	return mimeToExt[strings.ToLower(strings.TrimSpace(mime))]
}

func randomName() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isWithinDir(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func atomicWrite(dst string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Chmod(defaultFilePerm); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
