package local

import (
    "io"
    "os"
    "path/filepath"

    "github.com/google/uuid"
)

type LocalStorage struct {
    rootDir string
}

func NewLocalStorage(rootDir string) (*LocalStorage, error) {
    if err := os.MkdirAll(rootDir, 0o755); err != nil {
        return nil, err
    }
    return &LocalStorage{rootDir: rootDir}, nil
}

// Save persists the content and returns (id, absolutePath)
func (s *LocalStorage) Save(reader io.Reader, _ string) (string, string, error) {
    id := uuid.New().String()
    filename := id
    absPath := filepath.Join(s.rootDir, filename)

    file, err := os.Create(absPath)
    if err != nil {
        return "", "", err
    }
    defer file.Close()

    if _, err := io.Copy(file, reader); err != nil {
        return "", "", err
    }

    return id, absPath, nil
}

func (s *LocalStorage) Path(id string) string {
    return filepath.Join(s.rootDir, id)
}


