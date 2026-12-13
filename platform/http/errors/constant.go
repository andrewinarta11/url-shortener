package errors

// API error codes.
const (
	CodeInvalidRequest = "INVALID_REQUEST"
	CodeNotFound       = "NOT_FOUND"
	CodeInternal       = "INTERNAL_ERROR"
)

// API error messages.
const (
	MessageInvalidJSON   = "Invalid JSON request"
	MessageNotFound      = "Link not found or expired"
	MessageInternal      = "An internal error occurred"
	MessageInvalidObject = "request must contain only one JSON object"
)
