package jwt

import (
	"encoding/json"
	"testing"
)

func TestNumericDate_UnmarshalJSON_OutOfBounds(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{
			name:    "maximum integer overflow",
			data:    []byte("9223372036854775807"),
			wantErr: true,
		},
		{
			name:    "large floating point",
			data:    []byte("1e21"),
			wantErr: true,
		},
		{
			name:    "negative out of bounds",
			data:    []byte("-62135596801"),
			wantErr: true,
		},
		{
			name:    "valid large expiration",
			data:    []byte("2524608000"), // Year 2050
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nd NumericDate
			err := json.Unmarshal(tt.data, &nd)
			if (err != nil) != tt.wantErr {
				t.Errorf("NumericDate.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMapClaims_ParseNumericDate_OutOfBounds(t *testing.T) {
	claims := MapClaims{
		"exp": 1e21,
	}
	_, err := claims.GetExpirationTime()
	if err != ErrInvalidEpoch {
		t.Errorf("expected ErrInvalidEpoch, got %v", err)
	}

	claims = MapClaims{
		"exp": 9223372036854775807.0,
	}
	_, err = claims.GetExpirationTime()
	if err != ErrInvalidEpoch {
		t.Errorf("expected ErrInvalidEpoch, got %v", err)
	}

	claims = MapClaims{
		"exp": -62135596801.0,
	}
	_, err = claims.GetExpirationTime()
	if err != ErrInvalidEpoch {
		t.Errorf("expected ErrInvalidEpoch, got %v", err)
	}
}
