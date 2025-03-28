package api

import (
	"bytes"
	"encoding/json"
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"net/http"
	"net/url"
)

type ApiService struct {
	method            string
	url               string
	token             string
	requestStructMap  model.RequestStructMap
	responseStructMap model.ResponseStructMap
	ctx               *gin.Context
}

// 1.29

const defaultLimit = 1000

func NewRequest(ctx *gin.Context, params model.ApiConfig) *ApiService {
	f := ApiService{
		ctx:               ctx,
		url:               params.Url,
		method:            params.Method,
		requestStructMap:  params.RequestStructMap.Values(),
		responseStructMap: params.ResponseStructMap,
	}

	if params.Token != "" {
		f.token = params.Token
	}

	f.method = "GET"
	if params.Method != "" {
		f.method = params.Method
	}

	return &f
}

// Создаёт HTTP-запрос с параметрами
func (f ApiService) createRequest(page int) (*http.Request, error) {
	var (
		url  = f.url
		body []byte
		err  error
	)

	// Формируем JSON-объект с параметрами
	requestData := map[string]interface{}{
		f.requestStructMap.Limit: defaultLimit,
		f.requestStructMap.Page:  page,
		//"filters":                f.requestStructMap.Filters, // Если фильтры нужны
	}

	log.Println(f.method, url, requestData)

	if f.method == "GET" {
		url = createURL(url, requestData)
	} else if f.method == "POST" {
		// Кодируем данные в JSON
		body, err = json.Marshal(requestData)
		if err != nil {
			return nil, fmt.Errorf("JSON coding error: %v", err)
		}
	}

	// Создаём HTTP-запрос
	req, err := http.NewRequest(f.method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("error of creating a request: %v", err)
	}

	// Если POST, добавляем заголовки
	if f.method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}

	req.Header.Set("Authorization", "Bearer "+f.token)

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

		// Парсим сначала в map
		var rawData map[string]interface{}
		if err = json.Unmarshal(body, &rawData); err != nil {
			return err
		}

		responseStructMap := f.responseStructMap.Values()

		if results, ok := rawData[responseStructMap.DataField].([]interface{}); ok {
			apiResponse.Results = make([]map[string]interface{}, len(results))
			for i, item := range results {
				if m, ok := item.(map[string]interface{}); ok {
					apiResponse.Results[i] = m
				} else {
					return fmt.Errorf("invalid type in results array")
				}
			}
		} else {
			return fmt.Errorf("invalid type for %s field", responseStructMap.DataField)
		}

		if page, ok := rawData[responseStructMap.Page].(float64); ok {
			apiResponse.Page = int(page)
		} else {
			return fmt.Errorf("invalid type for %s field", responseStructMap.Page)
		}

		if totalPages, ok := rawData[responseStructMap.TotalPages].(float64); ok {
			apiResponse.TotalPages = int(totalPages)
		} else {
			return fmt.Errorf("invalid type for %s field", responseStructMap.TotalPages)
		}

		call(apiResponse.Results)

		if apiResponse.Page >= apiResponse.TotalPages {
			break
		}
		page++
	}

	return nil
}

func createURL(baseURL string, params map[string]interface{}) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}

	// Создаём параметры запроса
	query := u.Query()
	for key, value := range params {
		query.Set(key, fmt.Sprintf("%v", value)) // Приводим любое значение к строке
	}
	u.RawQuery = query.Encode()

	return u.String()
}
