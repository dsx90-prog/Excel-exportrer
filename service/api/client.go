package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// APIClientConfig holds configuration for the API client
type APIClientConfig struct {
	URL               string
	Token             string
	Method            string
	Headers           map[string]string
	Body              interface{}
	ResponseStructMap map[string]string
}

// APIClient handles communication with the API
type APIClient struct {
	config APIClientConfig
}

// NewAPIClient creates a new API client with the given configuration
func NewAPIClient(config APIClientConfig) *APIClient {
	// Set default method if not provided
	if config.Method == "" {
		config.Method = "GET"
	}

	return &APIClient{
		config: config,
	}
}

// FetchData retrieves data from the API and calls the provided callback for each page
func (c *APIClient) FetchData(callback func(data []map[string]interface{})) error {
	page := 1
	client := &http.Client{}

	for {
		req, err := c.createRequest(page)
		if err != nil {
			return fmt.Errorf("error creating request: %w", err)
		}

		// Execute the request
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("error making request: %w", err)
		}
		defer resp.Body.Close()

		// Check for non-200 status codes
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		}

		// Read and parse the response
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("error reading response: %w", err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("error decoding response: %w", err)
		}

		// Process the result and call the callback
		if data, ok := result["data"].([]interface{}); ok {
			for _, item := range data {
				if m, ok := item.(map[string]interface{}); ok {
					callback([]map[string]interface{}{m})
				}
			}
		}

		// Check if there are more pages
		if pagination, ok := result["pagination"].(map[string]interface{}); ok {
			if currentPage, ok := pagination["current_page"].(float64); ok {
				if totalPages, ok := pagination["total_pages"].(float64); ok && currentPage >= totalPages {
					break
				}
			}
		}

		page++
	}

	return nil
}

// createRequest creates a new HTTP request with the given page number
func (c *APIClient) createRequest(page int) (*http.Request, error) {
	req, err := http.NewRequest(c.config.Method, c.config.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add authorization header if token is provided
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add common headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Add query parameters
	q := req.URL.Query()
	q.Add("page", fmt.Sprint(page))
	req.URL.RawQuery = q.Encode()

	return req, nil
}
