package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type RequestParams struct {
	URL    string
	Method string
	Data   interface{}
	Token  string
}

func Request(params RequestParams) ([]byte, error) {
	var body io.Reader

	if params.Data != nil {
		jsonData, err := json.Marshal(params.Data)
		if err != nil {
			return nil, fmt.Errorf("error al serializar data: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	method := strings.ToUpper(params.Method)
	if method == "" {
		method = "GET"
	}

	req, err := http.NewRequest(method, params.URL, body)
	if err != nil {
		return nil, fmt.Errorf("error al crear petición: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	if params.Token != "" {
		req.Header.Set("Authorization", "Bearer "+params.Token)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error en la petición: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error al leer respuesta: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("error HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
