package task01

type MemoryRepository struct {
	devices map[string]Device
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{devices: make(map[string]Device)}
}

func (r *MemoryRepository) Add(d Device) error {
	if _, exists := r.devices[d.ID]; exists {
		return ErrAlreadyExists
	}
	r.devices[d.ID] = d
	return nil
}

func (r *MemoryRepository) Get(id string) (Device, error) {
	device, exists := r.devices[id]
	if !exists {
		return Device{}, ErrNotFound
	}
	return device, nil
}
