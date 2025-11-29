package api_test

import (
	"encoding/json"
	"excelExporter/service/api"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPIClient_FetchData(t *testing.T) {
	// Create a test server to mock the API
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and URL
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		// Create a sample response
		response := map[string]interface{}{
			"data": []interface{}{
				map[string]interface{}{"id": 1, "name": "Test 1"},
				map[string]interface{}{"id": 2, "name": "Test 2"},
			},
			"pagination": map[string]int{
				"current_page": 1,
				"total_pages":  1,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	// Create API client with test server URL
	client := api.NewAPIClient(api.APIClientConfig{
		URL:    ts.URL,
		Method: "GET",
	})

	// Test data collection
	var collectedData [][]map[string]interface{}
	err := client.FetchData(func(data []map[string]interface{}) {
		collectedData = append(collectedData, data)
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify collected data - the callback is called for each item in the data array
	if len(collectedData) != 2 || len(collectedData[0]) != 1 {
		t.Errorf("Expected 2 batches with 1 item each, got %d batches with %d items in first batch",
			len(collectedData), len(collectedData[0]))
	}
}

func TestAPIClient_ErrorHandling(t *testing.T) {
	// Test server that returns an error
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}))
	defer ts.Close()

	client := api.NewAPIClient(api.APIClientConfig{
		URL:    ts.URL,
		Method: "GET",
	})

	err := client.FetchData(func(data []map[string]interface{}) {})

	if err == nil {
		t.Error("Expected error for non-200 status code, got nil")
	}
}
