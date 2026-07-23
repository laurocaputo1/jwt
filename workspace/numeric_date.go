package jwt

import (
	"encoding/json"
	"math"
	"time"
)

// NumericDate represents a JSON numeric value representing the number of seconds from
// 1970-01-01T00:00:00Z UTC until the specified UTC date/time, ignoring leap seconds. This
// is equivalent to the Epoch time in Go.
type NumericDate struct {
	time.Time
}

// NewNumericDate creates a new NumericDate from a time.Time.
func NewNumericDate(t time.Time) *NumericDate {
	return &NumericDate{t}
}

// MarshalJSON implements the json.Marshaler interface.
func (nd *NumericDate) MarshalJSON() ([]byte, error) {
	return json.Marshal(nd.Unix())
}

// UnmarshalJSON implements the json.Unmarshaler interface.
func (nd *NumericDate) UnmarshalJSON(b []byte) error {
	var number json.Number
	if err := json.Unmarshal(b, &number); err != nil {
		return err
	}

	float, err := number.Float64()
	if err != nil {
		return err
	}

	if float < -62135596800 || float > 253402300799 {
		return ErrInvalidEpoch
	}

	// NewNumericDate expects a float64 representing seconds.
	// We need to convert it to a time.Time.
	// Since time.Unix expects seconds and nanoseconds, we can split the float64.
	sec, dec := math.Modf(float)
	*nd = NumericDate{time.Unix(int64(sec), int64(dec*(1e9)))}

	return nil
}
