package task01

type Repository interface {
	Add(d Device) error
	Get(id string) (Device, error)
}
