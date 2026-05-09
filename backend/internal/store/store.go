package store

import (
	"sync"
	"github.com/Edx0n/wine-rack-app/internal/models"
)

type Store struct {
	mu    sync.RWMutex
	wines map[string]models.Wine
}

func New() *Store {
	s := &Store{wines: make(map[string]models.Wine)}
	s.wines["1"] = models.Wine{ID: "1", Name: "Chateau Margaux", Region: "Bordeaux", Year: 2015, Varietal: "Cabernet", Location: "A1", Price: 500.0}
	s.wines["2"] = models.Wine{ID: "2", Name: "Opus One", Region: "Napa", Year: 2018, Varietal: "Bordeaux Blend", Location: "B2", Price: 350.0}
	return s
}

func (s *Store) List() []models.Wine {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Wine, 0, len(s.wines))
	for _, v := range s.wines { res = append(res, v) }
	return res
}

func (s *Store) Get(id string) (models.Wine, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.wines[id]
	return v, ok
}

func (s *Store) Save(w models.Wine) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wines[w.ID] = w
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.wines, id)
}