// api/response/response.go
package response

// Response is the standard API response structure
type Response struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Data    interface{}  `json:"data,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
	Meta    *Meta        `json:"meta,omitempty"`
}

// ErrorDetail contains structured error information
type ErrorDetail struct {
	Code    string            `json:"code"`
	Details map[string]string `json:"details,omitempty"` // field level validation errors
}

// Meta contains pagination or any extra metadata
type Meta struct {
	Cursor *CursorMeta `json:"cursor,omitempty"`
}

// CursorMeta contains cursor pagination info
type CursorMeta struct {
	NextCursor *string `json:"next_cursor"`
	PrevCursor *string `json:"prev_cursor"`
	HasNext    bool    `json:"has_next"`
	HasPrev    bool    `json:"has_prev"`
	Limit      int     `json:"limit"`
}
