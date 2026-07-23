package jwt

import (
	"encoding/json"
	"time"
)

// MapClaims is a claims type that uses the standard map[string]interface{} for JSON decoding.
// This is the default claims type if you don't supply one to the parser.
type MapClaims map[string]interface{}

// GetExpirationTime implements the Claims interface.
func (m MapClaims) GetExpirationTime() (*NumericDate, error) {
	return m.parseNumericDate("exp")
}

// GetNotBefore implements the Claims interface.
func (m MapClaims) GetNotBefore() (*NumericDate, error) {
	return m.parseNumericDate("nbf")
}

// GetIssuedAt implements the Claims interface.
func (m MapClaims) GetIssuedAt() (*NumericDate, error) {
	return m.parseNumericDate("iat")
}

// GetAudience implements the Claims interface.
func (m MapClaims) GetAudience() (ClaimStrings, error) {
	return m.parseClaimStrings("aud")
}

// GetIssuer implements the Claims interface.
func (m MapClaims) GetIssuer() (string, error) {
	return m.parseString("iss")
}

// GetSubject implements the Claims interface.
func (m MapClaims) GetSubject() (string, error) {
	return m.parseString("sub")
}

// Validates time based claims "exp, nbf, iat". The default is to validate these claims.
// If any of the claims are invalid, an error is returned.
func (m MapClaims) Validate(v *Validator) error {
	var err error
	var exp, nbf, iat *NumericDate

	if exp, err = m.GetExpirationTime(); err != nil {
		return err
	}

	if nbf, err = m.GetNotBefore(); err != nil {
		return err
	}

	if iat, err = m.GetIssuedAt(); err != nil {
		return err
	}

	return v.Validate(claims{exp: exp, nbf: nbf, iat: iat})
}

func (m MapClaims) parseNumericDate(key string) (*NumericDate, error) {
	v, ok := m[key]
	if !ok {
		return nil, nil
	}

	switch val := v.(type) {
	case float64:
		if val == 0 {
			return nil, nil
		}
		if val < -62135596800 || val > 253402300799 {
			return nil, ErrInvalidEpoch
		}
		return NewNumericDate(time.Unix(int64(val), 0)), nil
	case json.Number:
		f, err := val.Float64()
		if err != nil {
			return nil, err
		}
		if f == 0 {
			return nil, nil
		}
		if f < -62135596800 || f > 253402300799 {
			return nil, ErrInvalidEpoch
		}
		return NewNumericDate(time.Unix(int64(f), 0)), nil
	}

	return nil, ErrInvalidType
}

func (m MapClaims) parseClaimStrings(key string) (ClaimStrings, error) {
	var cs ClaimStrings
	v, ok := m[key]
	if !ok {
		return nil, nil
	}

	switch val := v.(type) {
	case string:
		cs = append(cs, val)
	case []interface{}:
		for _, a := range val {
			if str, ok := a.(string); ok {
				cs = append(cs, str)
			} else {
				return nil, ErrInvalidType
			}
		}
	}

	return cs, nil
}

func (m MapClaims) parseString(key string) (string, error) {
	v, ok := m[key]
	if !ok {
		return "", nil
	}

	if str, ok := v.(string); ok {
		return str, nil
	}

	return "", ErrInvalidType
}
