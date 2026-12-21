package di

import (
	"context"
	"sync"
)

type Service interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Reset()
}

type managedService[T any] struct {
	mu      sync.Mutex
	once    *sync.Once
	service *T
	builder func() T
}

func (m *managedService[T]) Get() T {
	m.once.Do(func() {
		svc := m.builder()
		m.mu.Lock()
		m.service = &svc
		m.mu.Unlock()
	})
	return *m.service
}

func (m *managedService[T]) Start(ctx context.Context) error {
	svc := m.Get()
	if starter, ok := any(svc).(interface {
		Start(ctx context.Context) error
	}); ok {
		return starter.Start(ctx)
	}

	if starter, ok := any(svc).(interface{ Start(ctx context.Context) }); ok {
		starter.Start(ctx)
		return nil
	}
	return nil
}

func (m *managedService[T]) Stop(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.service == nil {
		return nil
	}

	var err error
	if stopper, ok := any(*m.service).(interface {
		Stop(ctx context.Context) error
	}); ok {
		err = stopper.Stop(ctx)
	}

	m.service = nil
	m.once = &sync.Once{}
	return err
}

func (m *managedService[T]) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.service = nil
	m.once = &sync.Once{}
}

func newManagedService[T any](builder func() T) *managedService[T] {
	return &managedService[T]{
		once:    &sync.Once{},
		builder: builder,
	}
}
