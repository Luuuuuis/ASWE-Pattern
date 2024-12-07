package entity

import "github.com/gofiber/fiber/v2"

type Repository struct {
	entities []*Entity
}

func NewRepository() *Repository {
	return &Repository{
		entities: make([]*Entity, 0),
	}
}

func (r *Repository) Add(entity *Entity) error {
	r.entities = append(r.entities, entity)

	return nil
}

func (r *Repository) GetAll() ([]*Entity, error) {
	return r.entities, nil
}

func (r *Repository) GetByID(id int) (*Entity, error) {
	for _, entity := range r.entities {
		if entity.ID == id {
			return entity, nil
		}
	}

	return nil, fiber.NewError(fiber.StatusNotFound, "entity not found")
}

func (r *Repository) Update(entity *Entity) error {
	for i, existingEntity := range r.entities {
		if existingEntity.ID == entity.ID {
			r.entities[i] = entity
			return nil
		}
	}
	return fiber.NewError(fiber.StatusNotFound, "entity not found")
}

func (r *Repository) Delete(id int) error {
	for i, entity := range r.entities {
		if entity.ID == id {
			r.entities = append(r.entities[:i],
				r.entities[i+1:]...)
			return nil
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "entity not found")
}
