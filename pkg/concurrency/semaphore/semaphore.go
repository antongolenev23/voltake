package semaphore

import "context"

type Semaphore struct {
	ch chan struct{}
}

func New(size int) *Semaphore {

	return &Semaphore{
		ch: make(chan struct{}, size),
	}
}

func (s *Semaphore) Acquire(ctx context.Context) error {

	select {

	case s.ch <- struct{}{}:
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Semaphore) Release() {
	<-s.ch
}
