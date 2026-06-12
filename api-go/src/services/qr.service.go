package services

import (
	"math"

	"gonum.org/v1/gonum/mat"
)

type QRResult struct {
	Q [][]float64 `json:"q"`
	R [][]float64 `json:"r"`
}

func QRDecompose(matrix [][]float64) (*QRResult, error) {
	rows, cols := len(matrix), len(matrix[0])

	flat := make([]float64, 0, rows*cols)
	for _, row := range matrix {
		flat = append(flat, row...)
	}

	a := mat.NewDense(rows, cols, flat)

	var qr mat.QR
	qr.Factorize(a)

	var q, r mat.Dense
	qr.QTo(&q)
	qr.RTo(&r)

	return &QRResult{
		Q: denseToSlice(&q),
		R: denseToSlice(&r),
	}, nil
}

func denseToSlice(m *mat.Dense) [][]float64 {
	rows, cols := m.Dims()
	result := make([][]float64, rows)
	for i := 0; i < rows; i++ {
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			result[i][j] = roundTo6(m.At(i, j))
		}
	}
	return result
}

func roundTo6(val float64) float64 {
	return math.Round(val*1_000_000) / 1_000_000
}
