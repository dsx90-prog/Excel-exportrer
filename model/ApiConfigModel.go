package model

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
)

type ApiConfig struct {
	Url               string            `json:"url,omitempty"`
	Method            string            `json:"method,omitempty"` // Default value GET
	Token             string            `json:"token,omitempty"`
	ResponseStructMap ResponseStructMap `json:"responseStructMap,omitempty"`
	RequestStructMap  RequestStructMap  `json:"requestStructMap,omitempty"`
}

func (c ApiConfig) Values() ApiConfig {
	if c.Method == "" {
		c.Method = "GET"
	}

	return c
}

func (c ApiConfig) Fields() interface{} {
	return c
}

func (t ApiConfig) Validation() (err error) {
	if isValidURL(t.Url) == false {
		return errors.New("invalid url")
	}

	if t.Method != "" && t.Method != "GET" && t.Method != "POST" {
		return errors.New("method permissible 'GET' or 'POST'")
	}

	return nil
}

func (t ApiConfig) Load(data interface{}) (BaseFields, error) {
	find, err := Load(t, data)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("cell: %s", err.Error()))
	}
	return find.(ApiConfig), nil
}

// isValidURL проверяет, является ли строка корректным URL
func isValidURL(input string) bool {
	parsedURL, err := url.ParseRequestURI(input)
	if err != nil {
		return false
	}

	// Дополнительная проверка на корректную схему (http или https)
	re := regexp.MustCompile(`^(http|https)$`)
	return re.MatchString(parsedURL.Scheme)
}
