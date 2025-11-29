package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockServer creates a test server that returns mock API responses
func mockServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate a successful API response with pagination
		page := r.URL.Query().Get("page")
		if page == "1" {
			// First page response
			response := `{
				"data": [
					{"id": 1, "name": "Test 1"},
					{"id": 2, "name": "Test 2"}
				],
				"pagination": {
					"current_page": 1,
					"total_pages": 2,
					"total_items": 4
				}
			}`
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(response))
		} else {
			// Second page response
			response := `{
				"data": [
					{"id": 3, "name": "Test 3"},
					{"id": 4, "name": "Test 4"}
				],
				"pagination": {
					"current_page": 2,
					"total_pages": 2,
					"total_items": 4
				}
			}`
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(response))
		}
	}))
}

func BenchmarkAPIClientFetchData(b *testing.B) {
	server := mockServer()
	defer server.Close()

	config := APIClientConfig{
		URL:    server.URL,
		Method: "GET",
	}

	client := NewAPIClient(config)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := client.FetchData(func(data []map[string]interface{}) {
			// Process the data (simulate some work)
			_ = len(data)
		})
		if err != nil {
			b.Fatalf("Error fetching data: %v", err)
		}
	}
}

func BenchmarkAPIClientParallel(b *testing.B) {
	server := mockServer()
	defer server.Close()

	config := APIClientConfig{
		URL:    server.URL,
		Method: "GET",
	}

	b.RunParallel(func(pb *testing.PB) {
		client := NewAPIClient(config)
		for pb.Next() {
			err := client.FetchData(func(data []map[string]interface{}) {
				// Process the data (simulate some work)
				_ = len(data)
			})
			if err != nil {
				b.Fatalf("Error fetching data: %v", err)
			}
		}
	})
}
