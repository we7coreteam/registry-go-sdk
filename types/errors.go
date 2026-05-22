package types

import "errors"

const (
	// NotFoundCode is code for the error of no object found
	NotFoundCode = "NOT_FOUND"
	// UnAuthorizedCode ...
	UnAuthorizedCode = "UNAUTHORIZED"
	// ForbiddenCode ...
	ForbiddenCode = "FORBIDDEN"
	// RateLimitCode
	RateLimitCode = "TOO_MANY_REQUEST"
	// ChallengeCode is returned when a registry response looks like a browser
	// challenge, captcha, or similar automated-access block.
	ChallengeCode = "CHALLENGE_REQUIRED"
	// GeneralCode ...
	GeneralCode = "UNKNOWN"
)

var (
	NotFoundCodeErr  = errors.New(NotFoundCode)
	ChallengeCodeErr = errors.New(ChallengeCode)
)
