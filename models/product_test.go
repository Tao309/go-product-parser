package models

import "testing"

func TestProductGetMinPrice(t *testing.T) {
	t.Parallel()

	price := int64(150)

	tests := []struct {
		name     string
		minPrice *int64
		want     int64
	}{
		{name: "nil min price", minPrice: nil, want: 0},
		{name: "set min price", minPrice: &price, want: 150},
		{name: "zero min price", minPrice: ptr(int64(0)), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			product := Product{MinPrice: tt.minPrice}
			if got := product.GetMinPrice(); got != tt.want {
				t.Fatalf("GetMinPrice() = %d, want %d", got, tt.want)
			}
		})
	}
}

func ptr[T any](value T) *T {
	return &value
}
