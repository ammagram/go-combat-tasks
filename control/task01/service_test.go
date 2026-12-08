package task01

import (
	"errors"
	"testing"
)

func TestService_Register(t *testing.T) {
	tests := []struct {
		name       string
		setup      []Device
		id         string
		kind       string
		wantErr    error
		wantDevice Device
	}{
		{
			name:       "success registration",
			id:         "dev-1",
			kind:       "kind",
			wantErr:    nil,
			wantDevice: Device{ID: "dev-1", Kind: "kind"},
		},
		{
			name:       "empty id",
			id:         "",
			kind:       "kind",
			wantErr:    ErrInvalidDevice,
			wantDevice: Device{},
		},
		{
			name:       "empty kind",
			id:         "dev-1",
			kind:       "",
			wantErr:    ErrInvalidDevice,
			wantDevice: Device{},
		},
		{
			name:       "already exist",
			setup:      []Device{{ID: "dev-1", Kind: "sensor"}},
			id:         "dev-1",
			kind:       "camera",
			wantErr:    ErrAlreadyExists,
			wantDevice: Device{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			service := NewService(NewMemoryRepository())
			for _, d := range tt.setup {
				if _, err := service.Register(d.ID, d.Kind); err != nil {
					t.Fatalf("setup: Register(%q, %q): %v", d.ID, d.Kind, err)
				}
			}

			// Act
			device, err := service.Register(tt.id, tt.kind)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register(): want error %v, got %v", tt.wantErr, err)
			}
			if device != tt.wantDevice {
				t.Errorf("Register(): want device %v, got %v", tt.wantDevice, device)
			}
		})
	}
}

func TestService_Get(t *testing.T) {
	tests := []struct {
		name       string
		setup      []Device
		id         string
		wantErr    error
		wantDevice Device
	}{
		{
			name: "device exist",
			setup: []Device{
				{ID: "dev-1", Kind: "sensor"},
				{ID: "dev-2", Kind: "camera"},
			},
			id:         "dev-1",
			wantDevice: Device{ID: "dev-1", Kind: "sensor"},
		},
		{
			name:    "device not found",
			setup:   []Device{},
			id:      "dev-2",
			wantErr: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			service := NewService(NewMemoryRepository())
			for _, d := range tt.setup {
				if _, err := service.Register(d.ID, d.Kind); err != nil {
					t.Fatalf("setup: Register(%q, %q): %v", d.ID, d.Kind, err)
				}
			}

			// Act
			device, err := service.Get(tt.id)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Get(): want error %v, got %v", tt.wantErr, err)
			}
			if device != tt.wantDevice {
				t.Errorf("Get(): want device %v, got %v", tt.wantDevice, device)
			}
		})
	}
}
