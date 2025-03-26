package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type ApiService struct {
	method           string
	apiUrl           string
	authToken        string
	requestStructMap RequestStructMap
}

type RequestStructMap struct {
	DataField string
	Page      string
	Limit     string
	Filters   string
}

// 1.29
const structResults = "results"
const structLimit = "limit"
const structPage = "page"
const structFilters = "filters"

const defaultLimit = 1000

func NewRequest(apiUrl, authToken string, method *string, requestStructMap *RequestStructMap) *ApiService {
	f := ApiService{
		apiUrl:    apiUrl,
		authToken: authToken,
	}

	f.method = "GET"
	if method != nil {
		f.method = *method
	}

	if requestStructMap != nil {
		if requestStructMap.DataField == "" {
			f.requestStructMap.DataField = structResults
		}

		if requestStructMap.Page == "" {
			f.requestStructMap.Page = structPage
		}

		if requestStructMap.Limit == "" {
			f.requestStructMap.Limit = structLimit
		}

		if requestStructMap.Filters == "" {
			f.requestStructMap.Filters = structFilters
		}
	}

	return &f
}

// Создаёт HTTP-запрос с параметрами
func (f ApiService) createRequest(page int) (*http.Request, error) {
	var (
		url  = f.apiUrl
		body []byte
		err  error
	)

	if f.method == "GET" {
		url = fmt.Sprintf(
			"%s?%s=%d&%s=%d",
			f.apiUrl,
			f.requestStructMap.Limit,
			defaultLimit,
			f.requestStructMap.Page,
			page,
			//f.structMap.Filters,
		)
		log.Println(url)
	} else if f.method == "POST" {
		// Формируем JSON-объект с параметрами
		postData := map[string]interface{}{
			f.requestStructMap.Limit: defaultLimit,
			f.requestStructMap.Page:  page,
			//"filters":                f.requestStructMap.Filters, // Если фильтры нужны
		}

		log.Println(url)
		log.Println(postData)

		// Кодируем данные в JSON
		body, err = json.Marshal(postData)
		if err != nil {
			return nil, fmt.Errorf("ошибка кодирования JSON: %v", err)
		}
	}

	// Создаём HTTP-запрос
	req, err := http.NewRequest(f.method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %v", err)
	}

	// Если POST, добавляем заголовки
	if f.method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}

	req.Header.Set("Authorization", "Bearer "+f.authToken)

	return req, nil
}

// FetchDataWithPagination загружает данные с API с учетом пагинации и авторизации
func (f ApiService) FetchDataWithPagination(
	call func(data []map[string]interface{}),
	apiResponse APIResponse,
) error {
	page := 1

	client := &http.Client{}

	for {
		req, err := f.createRequest(page)
		if err != nil {
			return err
		}

		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		if err = json.Unmarshal(body, &apiResponse); err != nil {
			return err
		}

		call(apiResponse.Results)

		if apiResponse.Page >= apiResponse.TotalPages {
			break
		}
		page++
	}

	return nil
}
