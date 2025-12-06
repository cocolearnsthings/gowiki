package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
)

func ParsePostRequest(r *http.Request, requestStruct interface{}) error {
	// Validate input is a pointer to a struct
	v := reflect.ValueOf(requestStruct)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("input must be a pointer to a struct")
	}

	if r.Method != http.MethodPost {
		return fmt.Errorf("unsupported HTTP method: %s", r.Method)
	}

	parseJSONBody(r, requestStruct)
	return nil
}

func ParseGetRequest(r *http.Request, requestParser func(url.URL)) error {
	// Validate input is a pointer to a struct

	if r.Method != http.MethodGet {
		return fmt.Errorf("unsupported HTTP method: %s", r.Method)
	}

	requestParser(*r.URL)
	return nil
}

func parseJSONBody(r *http.Request, input interface{}) error {
	if r.Body == nil {
		return fmt.Errorf("request body is empty")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(input); err != nil {
		return fmt.Errorf("failed to decode JSON body: %w", err)
	}

	return nil
}
