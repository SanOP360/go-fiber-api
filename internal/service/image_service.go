package service

import "sync"

type Status string

const (
    StatusUploaded   Status = "uploaded"
    StatusProcessing Status = "processing"
    StatusCompleted  Status = "completed"
    StatusFailed     Status = "failed"
)

type ImageService struct {
    mu         sync.RWMutex
    idToStatus map[string]Status
}

func NewImageService() *ImageService {
    return &ImageService{
        idToStatus: make(map[string]Status),
    }
}

func (s *ImageService) SetStatus(id string, status Status) {
    s.mu.Lock()
    s.idToStatus[id] = status
    s.mu.Unlock()
}

func (s *ImageService) GetStatus(id string) (Status, bool) {
    s.mu.RLock()
    st, ok := s.idToStatus[id]
    s.mu.RUnlock()
    return st, ok
}


