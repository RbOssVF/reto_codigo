# API Go — Fiber + QR

API que recibe una **matriz** y devuelve su factorización **QR** más las **estadísticas** obtenidas desde la API Node.

## Endpoints

### `POST /api/qr`

Calcula la descomposición QR y obtiene estadísticas desde Node.

**Request:**
```json
{
  "matriz": [[12, -51, 4], [6, 167, -68], [-4, 24, -41]]
}
```

**Response:**
```json
{
  "success": true,
  "message": "Proceso completado correctamente",
  "data": {
    "q": [[-0.857143, 0.394286, 0.331429], ...],
    "r": [[-14, -21, 14], [0, -175, 70], [0, 0, -35]],
    "stats": {
      "max": 70,
      "min": -175,
      "average": -8.968889,
      "sum": -161.43,
      "hasDiagonalMatrix": false
    }
  }
}
```

## Stack

- **Fiber v2** — framework HTTP
- **Gonum** — descomposición QR (`mat.QR`)
- **godotenv** — variables de entorno

## Cómo levantar

```bash
go mod tidy
go run ./src/main.go      # http://localhost:3000
go build -o bin/api ./src/main.go && ./bin/api
```

## Variables de entorno (`.env`)

| Variable | Default | Descripción |
|----------|---------|-------------|
| `PORT` | `3000` | Puerto del servidor |
| `NODE_ENV` | `development` | Entorno |
| `NODE_API_URL` | `http://localhost:3100` | URL de la API Node |
| `API_KEY` | `reto-codigo` | Key de autenticación |

## Docker

```bash
docker build -t api-go .
docker run -p 3000:3000 api-go
```
