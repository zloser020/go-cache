package sync

import "sync"

type SafeMap[k comparable, V any] struct {
	data  map[k]V
	mutex sync.RWMutex
}

func (s *SafeMap[k, v]) Put(key k, val v) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.data[key] = val
}

func (s *SafeMap[k, v]) Get(key k) (val v, ok bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	val, ok = s.data[key]
	return val, ok
}

func (s *SafeMap[k, v]) LoadOrStore(key k, newVal v) (val v, loaded bool) {
	s.mutex.RLock()
	val, ok := s.data[key]
	s.mutex.RUnlock()
	if ok {
		return val, true
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	res, ok := s.data[key]
	if ok {
		return res, true
	}
	s.data[key] = newVal
	return newVal, false

}
