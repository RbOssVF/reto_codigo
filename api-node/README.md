# API Node — Express + Stats

API que recibe las matrices **Q** y **R** de la factorización QR y calcula estadísticas.

## Endpoints

### `POST /api/stats`

Calcula estadísticas de los valores de las matrices.

**Request:**
```json
{
  "q": [[number]],
  "r": [[number]]
}
```

**Response:**
```json
{
  "success": true,
  "message": "Estadísticas calculadas correctamente",
  "data": {
    "max": 70,
    "min": -175,
    "average": -8.968889,
    "sum": -161.43,
    "hasDiagonalMatrix": false
  }
}
```

## Stack

- **Express 5** — framework HTTP
- **Zod** — validación de schemas
- **dotenv** — variables de entorno

## Cómo levantar

```bash
npm install
npm start        # http://localhost:3100
npm run dev      # con --watch
```

## Variables de entorno (`.env`)

| Variable | Default | Descripción |
|----------|---------|-------------|
| `PORT` | `3100` | Puerto del servidor |
| `NODE_ENV` | `development` | Entorno |
| `URL_API_GO` | `http://localhost:3000` | URL de la API Go |
| `API_KEY` | `reto-codigo` | Key de autenticación |

## Docker

```bash
docker build -t api-node .
docker run -p 3100:3100 api-node
```
