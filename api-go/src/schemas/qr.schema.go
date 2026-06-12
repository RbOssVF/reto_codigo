package schemas

import "errors"

type QRRequest struct {
	Matriz [][]float64 `json:"matriz"`
}

func (r *QRRequest) Validate() error {
	if len(	r.Matriz) == 0 {
		return errors.New("La matriz no puede estar vacía")
	}

	cols := len(	r.Matriz[0])
	if cols == 0 {
		return errors.New("La matriz debe tener al menos una columna")
	}

	for _, row := range 	r.Matriz {
		if len(row) != cols {
			return errors.New("Todas las filas deben tener el mismo tamaño")
		}
	}

	return nil
}
