package api_test

import (
	"encoding/json"
	"excelExporter/service/api"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestAPIClient_Pagination(t *testing.T) {
	// Create a channel to signal test completion
	done := make(chan bool)

	// Start a test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get page number from query parameter
		pageStr := r.URL.Query().Get("page")
		page := 1
		if pageStr != "" {
			var err error
			page, err = strconv.Atoi(pageStr)
			if err != nil {
				http.Error(w, "Invalid page number", http.StatusBadRequest)
				return
			}
		}

		hasMore := page < 3 // Only 3 pages of data

		response := map[string]interface{}{
			"items": []interface{}{
				map[string]interface{}{"id": page, "name": "Test"},
			},
			"currentPage": page,
			"totalPages":  3,
			"hasMore":     hasMore,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)

		// Signal that we've received a request
		if page == 3 {
			done <- true
		}
	}))
	defer ts.Close()

	// Create a client with a short timeout
	client := api.NewAPIClient(api.APIClientConfig{
		URL:    ts.URL,
		Method: "GET",
		ResponseStructMap: map[string]string{
			"data":       "items",
			"page":       "currentPage",
			"totalPages": "totalPages",
			"hasMore":    "hasMore",
		},
	})

	// Set up a timeout
	timeout := time.After(10 * time.Second)

	// Run the test in a goroutine
	var results []map[string]interface{}
	var fetchErr error

	go func() {
		fetchErr = client.FetchData(func(data []map[string]interface{}) {
			results = append(results, data...)
		})
		done <- true
	}()

	// Wait for either the test to complete or the timeout
	select {
	case <-done:
		// Test completed
	case <-timeout:
		t.Fatal("Test timed out after 10 seconds")
	}

	if fetchErr != nil {
		t.Fatalf("Expected no error, got %v", fetchErr)
	}

	// We should have 3 items (one from each page)
	if len(results) != 3 {
		t.Errorf("Expected 3 items, got %d", len(results))
	}
}

func TestAPIClient_Authentication(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		response := map[string]interface{}{
			"data": []interface{}{
				map[string]interface{}{"id": 1, "name": "Test"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	client := api.NewAPIClient(api.APIClientConfig{
		URL:    ts.URL,
		Method: "GET",
		Headers: map[string]string{
			"Authorization": "Bearer test-token",
		},
	})

	err := client.FetchData(func(data []map[string]interface{}) {
		if len(data) != 1 || data[0]["id"] != 1.0 {
			t.Error("Unexpected data received")
		}
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestAPIClient_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name            string
		setupServer     func() *httptest.Server
		expectedErrText string
	}{
		{
			name: "invalid json response",
			setupServer: func() *httptest.Server {
				return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					w.Write([]byte("{invalid json"))
				}))
			},
			expectedErrText: "invalid character",
		},
		{
			name: "request timeout",
			setupServer: func() *httptest.Server {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					// Simulate slow response
					// The test will timeout before this completes
					select {}
				}))
				return server
			},
			expectedErrText: "context deadline exceeded",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := tc.setupServer()
			defer server.Close()

			client := api.NewAPIClient(api.APIClientConfig{
				URL:    server.URL,
				Method: "GET",
			})

			err := client.FetchData(func(data []map[string]interface{}) {})

			if err == nil {
				t.Fatal("Expected error, got nil")
			}

			if tc.expectedErrText != "" && err.Error() != tc.expectedErrText {
				t.Errorf("Expected error to contain '%s', got '%s'", tc.expectedErrText, err.Error())
			}
		})
	}
}
