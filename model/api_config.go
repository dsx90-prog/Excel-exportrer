package model

// APIConfig holds configuration for API clients
type APIConfig struct {
	URL              string
	Token            string
	Method           string
	RequestStructMap RequestStructMap
}

// RequestStructMap defines the structure for API request parameters
type RequestStructMap struct {
	Limit   string
	Page    string
	Filters string
}

// ResponseStructMap defines the structure for API response mapping
type ResponseStructMap struct {
	DataField  string
	Page       string
	TotalPages string
}

// GoogleDriveConfig holds configuration for Google Drive integration
type GoogleDriveConfig struct {
	Permissions *map[string]string `json:"permissions,omitempty"`
}

// Permission represents file permission settings for services like Google Drive
type Permission struct {
	Type  string `json:"type"`  // user, group, domain, anyone
	Role  string `json:"role"`  // reader, writer, owner
	Email string `json:"email"` // Optional: user's email address
}

// APIResponse represents a standard API response structure
type APIResponse struct {
	Results    []map[string]interface{}
	Page       int
	TotalPages int
	TotalCount int
}

// Values returns default values for RequestStructMap
func (r *RequestStructMap) Values() RequestStructMap {
	return RequestStructMap{
		Page:  "page",
		Limit: "limit",
	}
}

// Values returns default values for ResponseStructMap
func (r *ResponseStructMap) Values() ResponseStructMap {
	return ResponseStructMap{
		DataField:  "data",
		Page:       "current_page",
		TotalPages: "last_page",
	}
}
