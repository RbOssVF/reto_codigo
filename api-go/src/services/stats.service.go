package services

import (
	"api-go/src/common/utils"
	"encoding/json"
	"fmt"
)

type StatsResult struct {
	Max              float64 `json:"max"`
	Min              float64 `json:"min"`
	Average          float64 `json:"average"`
	Sum              float64 `json:"sum"`
	HasDiagonalMatrix bool   `json:"hasDiagonalMatrix"`
}

type nodeResponse struct {
	Success bool        `json:"success"`
	Data    *StatsResult `json:"data"`
}

func FetchStats(nodeAPIURL string, q, r [][]float64) (*StatsResult, error) {
	payload := map[string][][]float64{
		"q": q,
		"r": r,
	}

	url := nodeAPIURL + "/api/stats"
	raw, err := utils.Request(utils.RequestParams{
		URL:    url,
		Method: "POST",
		Data:   payload,
	})
	if err != nil {
		return nil, fmt.Errorf("error al conectar con Node: %w", err)
	}

	var resp nodeResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("error al parsear respuesta de Node: %w", err)
	}

	if !resp.Success || resp.Data == nil {
		return nil, fmt.Errorf("Node respondió con error")
	}

	resp.Data.Max = roundTo6(resp.Data.Max)
	resp.Data.Min = roundTo6(resp.Data.Min)
	resp.Data.Average = roundTo6(resp.Data.Average)
	resp.Data.Sum = roundTo6(resp.Data.Sum)

	return resp.Data, nil
}


