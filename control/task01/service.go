package task01

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(id string, kind string) (Device, error) {
	device := Device{ID: id, Kind: kind}
	if err := validate(device); err != nil {
		return Device{}, err
	}
	if err := s.repo.Add(device); err != nil {
		return Device{}, err
	}
	return device, nil
}

func (s *Service) Get(id string) (Device, error) {
	return s.repo.Get(id)
}

func validate(d Device) error {
	if d.ID == "" || d.Kind == "" {
		return ErrInvalidDevice
	}
	return nil
}
