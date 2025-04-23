package shooter

import (
	"github.com/google/uuid"
	"iter"
)

type Entity interface {
}

type EntityRef struct {
	id   uuid.UUID
	data interface{}
}

type EntityHolder[T any] struct {
	entities []*EntityEntry[T]
}

type EntityEntry[T any] struct {
	index int
	id    uuid.UUID
	data  *T
}

func NewEntityHolder[T Entity]() *EntityHolder[T] {
	return &EntityHolder[T]{
		entities: make([]*EntityEntry[T], 0),
	}
}

func (e *EntityEntry[T]) Void() {
	e.data = nil
}

func (eh *EntityHolder[T]) AddEntity(data *T) {

	inserted := false
	for i, e := range eh.entities {
		Assert(e != nil)
		if e.data == nil {
			newEntity := &EntityEntry[T]{
				index: i,
				id:    uuid.New(),
				data:  data,
			}

			eh.entities[i] = newEntity
			inserted = true
			break
		}
	}
	if !inserted {
		eh.entities = append(eh.entities,
			&EntityEntry[T]{
				index: len(eh.entities),
				id:    uuid.New(),
				data:  data,
			})
	}
}

func (eh *EntityHolder[T]) Clean() {
	entities := make([]*EntityEntry[T], 0)
	for _, e := range eh.entities {
		if e.data != nil {
			entities = append(entities, e)
		}
	}
	eh.entities = entities
}

func (eh *EntityHolder[T]) Each() iter.Seq[*T] {
	return func(yield func(*T) bool) {
		for _, ee := range eh.entities {
			if ee.data == nil {
				continue
			}

			if !yield(ee.data) {
				return
			}
		}
	}
}
