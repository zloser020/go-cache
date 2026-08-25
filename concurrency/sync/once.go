package sync

import "sync"

type singleton struct {
}

// 单例模式
var s *singleton
var singletonOnce sync.Once

func GetSingleton() *singleton {
	singletonOnce.Do(func() {
		s = &singleton{}
	})
	return s
}
