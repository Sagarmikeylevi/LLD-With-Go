package vehicle

import (
	"testing"
)

func TestNewVehicle(t *testing.T) {
	tests := []struct {
		name          string
		vehicleType   VehicleType
		expectedDrive string
		expectedFuel  FuelType
		expectError   bool
	}{
		{
			name:          "creates a car",
			vehicleType:   VehicleCar,
			expectedDrive: "Driving a car",
			expectedFuel:  FuelPetrol,
			expectError:   false,
		},
		{
			name:          "creates a truck",
			vehicleType:   VehicleTruck,
			expectedDrive: "Driving a truck",
			expectedFuel:  FuelDiesel,
			expectError:   false,
		},
		{
			name:          "creates a bicycle",
			vehicleType:   VehicleBicycle,
			expectedDrive: "Riding a bicycle",
			expectedFuel:  FuelNone,
			expectError:   false,
		},
		{
			name:        "unknown type returns error",
			vehicleType: VehicleType("plane"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := NewVehicle(tt.vehicleType)

			if tt.expectError {
				if err == nil {
					t.Fatal("expected an error but got nil")
				}
				if v != nil {
					t.Fatalf("expected nil vehicle but got %v", v)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if v.Drive() != tt.expectedDrive {
				t.Errorf("Drive() = %q, want %q", v.Drive(), tt.expectedDrive)
			}
			if v.FuelType() != tt.expectedFuel {
				t.Errorf("FuelType() = %q, want %q", v.FuelType(), tt.expectedFuel)
			}
		})
	}
}
