package jwt

import "errors"

// Error constants
var (
	ErrTokenMalformed        = errors.New("token is malformed")
	ErrTokenUnverifiable     = errors.New("token is unverifiable")
	ErrTokenSignatureInvalid = errors.New("token signature is invalid")

	// The following errors are returned when a token is invalid because of a claim.
	// These errors are wrapped by a ValidationError if the MapClaims or RegisteredClaims
	// Valid methods are called.
	ErrTokenExpired           = errors.New("token is expired")
	ErrTokenNotValidYet       = errors.New("token is not valid yet")
	ErrTokenUsedBeforeIssued  = errors.New("token was issued in the future")
	ErrTokenInvalidAudience   = errors.New("token has invalid audience")
	ErrTokenInvalidIssuer     = errors.New("token has invalid issuer")
	ErrTokenInvalidSubject    = errors.New("token has invalid subject")
	ErrTokenInvalidId         = errors.New("token has invalid id")
	ErrTokenInvalidClaims     = errors.New("token has invalid claims")
	ErrInvalidType            = errors.New("invalid type")
	ErrInvalidEpoch           = errors.New("invalid epoch")
)
