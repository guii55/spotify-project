package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/guii55/music-library/internal/track"
)

var _ track.Repository = (*Store)(nil)

type Store struct {
	m      map[int64]track.Track
	mu     sync.RWMutex
	nextID int64
}

func NewStore() *Store {
	m := make(map[int64]track.Track)
	return &Store{
		m:      m,
		nextID: 1,
	}
}

func (s *Store) Create(ctx context.Context, t track.Track) (track.Track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := t.Validate()
	if err != nil {
		return track.Track{}, fmt.Errorf("create: %w", err)
	}
	if t.SpotifyID != "" {
		for _, existing := range s.m {
			if existing.SpotifyID == t.SpotifyID {
				return track.Track{}, fmt.Errorf("create: %w", track.ErrAlreadyExists)
			}
		}
	}
	if t.Genres == nil {
		t.Genres = []string{}
	}
	t.CreatedAt = time.Now()
	t.ID = s.nextID
	s.m[s.nextID] = t
	s.nextID++
	return t, nil
}

func (s *Store) Get(ctx context.Context, id int64) (track.Track, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, exists := s.m[id]
	if !exists {
		return track.Track{}, fmt.Errorf("get: %w: %d", track.ErrNotFound, id)
	}
	return t, nil
}

func (s *Store) List(ctx context.Context) ([]track.Track, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tracks := make([]track.Track, 0, len(s.m))
	for _, t := range s.m {
		tracks = append(tracks, t)
	}
	sort.Slice(tracks, func(i, j int) bool {
		return tracks[i].ID < tracks[j].ID
	})
	return tracks, nil
}

func (s *Store) Update(ctx context.Context, t track.Track) (track.Track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := t.Validate()
	if err != nil {
		return track.Track{}, fmt.Errorf("update: %w", err)
	}
	existing, exists := s.m[t.ID]
	if !exists {
		return track.Track{}, fmt.Errorf("update: %w: %d", track.ErrNotFound, t.ID)
	}
	t.CreatedAt = existing.CreatedAt
	s.m[t.ID] = t
	return t, nil
}

func (s *Store) Delete(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.m[id]
	if !exists {
		return fmt.Errorf("delete: %w: %d", track.ErrNotFound, id)
	}
	delete(s.m, id)
	return nil
}
