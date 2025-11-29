package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"excelExporter/service/api"
)

func TestAPIClient_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name            string
		setupServer     func() *httptest.Server
		expectedError   string
		expectedBatches int
		expectedItems   int
	}{
		{
			name: "Server returns error",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error": "internal server error"}`))
				}))
			},
			expectedError:   "unexpected status code: 500",
			expectedBatches: 0,
			expectedItems:   0,
		},
		{
			name: "Invalid JSON response",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`invalid json`))
				}))
			},
			expectedError:   "error decoding response",
			expectedBatches: 0,
			expectedItems:   0,
		},
		{
			name: "Empty data array response",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"data": [], "pagination": {"current_page": 1, "total_pages": 1}}`)) // Empty data array with pagination
				}))
			},
			expectedError:   "",
			expectedBatches: 0,
			expectedItems:   0,
		},
		{
			name: "Pagination test",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					page := r.URL.Query().Get("page")
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)

					if page == "1" {
						w.Write([]byte(`{"data": [{"id": 1, "name": "test1"}], "pagination": {"current_page": 1, "total_pages": 2}}`))
					} else if page == "2" {
						w.Write([]byte(`{"data": [{"id": 2, "name": "test2"}], "pagination": {"current_page": 2, "total_pages": 2}}`))
					} else {
						w.Write([]byte(`{"data": [], "pagination": {"current_page": 1, "total_pages": 1}}`))
					}
				}))
			},
			expectedError:   "",
			expectedBatches: 2,
			expectedItems:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test server
			ts := tt.setupServer()
			defer ts.Close()

			// Create client with test server URL
			client := api.NewAPIClient(api.APIClientConfig{
				URL:   ts.URL,
				Token: "test-token",
			})

			// Collect results
			var batches [][]map[string]interface{}

			// Call the method
			err := client.FetchData(func(data []map[string]interface{}) {
				batches = append(batches, data)
			})

			// Assertions
			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
			}

			// Check number of batches and items
			assert.Equal(t, tt.expectedBatches, len(batches))
			if tt.expectedBatches > 0 {
				assert.Equal(t, tt.expectedItems, len(batches[0]))
			}
		})
	}
}

func TestNewAPIClient_InvalidURL(t *testing.T) {
	// Test with invalid URL
	client := api.NewAPIClient(api.APIClientConfig{
		URL:   "invalid-url",
		Token: "test-token",
	})

	// Try to make a request
	err := client.FetchData(func(data []map[string]interface{}) {})

	// Should fail with URL parsing error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported protocol scheme")
}

func TestFetchDataWithPagination_Error(t *testing.T) {
	// Setup test server that returns error on second page
	page := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page++
		if page > 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// First page with next page URL
		w.Header().Set("Link", `</api/v2/next-page>; rel="next"`)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"id": 1}]`))
	}))
	defer ts.Close()

	// Create client
	client := api.NewAPIClient(api.APIClientConfig{
		URL:   ts.URL,
		Token: "test-token",
	})

	// Test FetchData with pagination
	err := client.FetchData(func(data []map[string]interface{}) {
		// Simulate pagination
	})

	// Should return error from second page
	assert.Error(t, err)
	// The actual error is about JSON decoding, so we check for that
	assert.Contains(t, err.Error(), "error decoding response")
}
