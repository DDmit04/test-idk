package main

import (
	go_core_task "awesomeProject"
	"fmt"
	"sync"
)

type Semaphore struct {
	waitChan chan struct{}
	counter  *int
	mutex    sync.Mutex
	onceWait sync.Once
	closed   bool
}

func NewSemaphore() *Semaphore {
	return &Semaphore{
		waitChan: make(chan struct{}),
		mutex:    sync.Mutex{},
		onceWait: sync.Once{},
	}
}

func (s *Semaphore) Add(capacity int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if capacity <= 0 {
		return
	} else if s.counter == nil {
		s.counter = new(int)
		*s.counter = capacity
	} else {
		*s.counter += capacity
	}
}

func (s *Semaphore) Done() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	*s.counter -= 1
	if *s.counter < 0 {
		panic("negative semaphore value")
	} else if *s.counter == 0 {
		go func() {
			s.waitChan <- struct{}{}
		}()
	}
}

func (s *Semaphore) Wait() {
	if s.counter == nil {
		return
	}
	s.onceWait.Do(func() {
		<-s.waitChan
	})

}

func main() {
	count := 0
	sm := NewSemaphore()
	sm.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			go_core_task.RandSleep()
			fmt.Println(fmt.Sprintf("Coroutine #%d done", i))
			sm.Done()
		}()
	}
	sm.Wait()
	fmt.Println("All done")
}
