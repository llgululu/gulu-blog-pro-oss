package response

// Business error codes (5-digit format)
const (
	ErrCodeSuccess      = 0
	ErrCodeBadRequest   = 40000
	ErrCodeUnauthorized = 40100
	ErrCodeForbidden    = 40300
	ErrCodeNotFound     = 40400
	ErrCodeConflict     = 40900
	ErrCodeInternal     = 50000

	// Auth errors (401xx)
	ErrCodeInvalidCredentials = 40101
	ErrCodeTokenExpired       = 40102
	ErrCodeTokenInvalid       = 40103
	ErrCodeTokenBlacklisted   = 40104

	// Article errors (409xx)
	ErrCodeSlugDuplicate = 40901

	// Comment errors (422xx)
	ErrCodeCommentRejected = 42201
)
