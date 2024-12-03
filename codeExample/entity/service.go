package entity

type Service struct {
	repo *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repo: repository,
	}
}

func (s *Service) CreateEntity(entity *Entity) error {
	// Business logic
	print("Doing Business Logic")

	err := s.repo.Add(entity)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetAllEntities() ([]*Entity, error) {
	entities, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	// Business logic

	return entities, nil
}

func (s *Service) GetEntityByID(id int) (*Entity, error) {
	entity, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Business logic

	return entity, nil
}

func (s *Service) UpdateEntity(entity *Entity) error {
	err := s.repo.Update(entity)
	if err != nil {
		return err
	}

	// Business logic

	return nil
}

func (s *Service) DeleteEntity(id int) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	// Business logic

	return nil
}
