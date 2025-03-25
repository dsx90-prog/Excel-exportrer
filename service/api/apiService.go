package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type ApiService struct {
	apiUrl    string
	authToken string
	structMap StructMap
}

type StructMap struct {
	DataField string
	Page      string
	Limit     string
	Filters   string
}

func NewRequest(apiUrl, authToken string, structMap *StructMap) *ApiService {
	f := ApiService{
		apiUrl:    apiUrl,
		authToken: authToken,
	}

	if structMap != nil {
		if structMap.DataField == "" {
			f.structMap.DataField = "results"
		}

		if structMap.Page == "" {
			f.structMap.Page = "page"
		}

		if structMap.Limit == "" {
			f.structMap.Limit = "limit"
		}

		if structMap.Filters == "" {
			f.structMap.Filters = "filters"
		}
	}

	return &f
}

// FetchDataWithPagination загружает данные с API с учетом пагинации и авторизации
func (f ApiService) FetchDataWithPagination() ([]map[string]interface{}, error) {
	var allResults []map[string]interface{}
	page := 1

	client := &http.Client{}

	for {
		url := fmt.Sprintf(
			"%s?%s=%d&%s=100",
			f.apiUrl,
			f.structMap.Page,
			page,
			f.structMap.Limit,
			//f.structMap.Filters,
		)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+f.authToken)

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}

		var apiResponse APIResponse
		if err := json.Unmarshal(body, &apiResponse); err != nil {
			return nil, err
		}

		allResults = append(allResults, apiResponse.Results...)

		if apiResponse.Page >= apiResponse.TotalPages {
			break
		}
		page++
	}

	return allResults, nil
}

// fetchDataFromAPI получает данные из API
func (f ApiService) fetchDataFromAPI() ([]map[string]interface{}, error) {
	page := 1

	url := fmt.Sprintf(
		"%s?%s=%d&%s=100",
		f.apiUrl,
		f.structMap.Page,
		page,
		f.structMap.Limit,
		//f.structMap.Filters,
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	if f.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+f.authToken)
	}

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result struct {
		Results []map[string]interface{} `json:"results"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result.Results, nil
}
