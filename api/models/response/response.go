package response

import (
	"encoding/json"
	"fmt"
	"os"
)

var ErrorCodeList map[string]struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ResponseModelList[T any] struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  T       `json:"results"`
}

func init() {
	errorPath := os.Getenv("ERROR_PATH") // Get the errorcode path from the environment variable

	if errorPath == "" {
		errorPath = "helper/errorcode.json"
	}

	errorCodesJSON, err := os.ReadFile(errorPath)
	if err != nil {
		fmt.Println("Error reading errorcode.json:", err)
		return
	}

	if err := json.Unmarshal(errorCodesJSON, &ErrorCodeList); err != nil {
		fmt.Println("Error decoding errorcode.json:", err)
		return
	}
}

func GetResponseModel[T any](data T, count int, nextUrl *string, prevUrl *string) *ResponseModelList[T] {
	return &ResponseModelList[T]{
		Count:    count,
		Next:     nextUrl,
		Previous: prevUrl,
		Results:  data,
	}
}
