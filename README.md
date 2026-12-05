# API Go - Valentina Parrado

- **Nombre:** Valentina Parrado
- **Cédula:** 30.311.753
- **Modelo de Negocio:** Control de Almacén de Repuestos Automotrices

## Cómo ejecutar el proyecto
Ejecutar en la terminal:
```bash
go run main.go

## Rutas de la API (CRUD)
- **GET** `/recursos` -> Lista todos los repuestos.
- **GET** `/recursos/{id}` -> Busca un repuesto por su ID (ej. `/recursos/1`).
- **POST** `/recursos` -> Crea un repuesto nuevo (enviar JSON en el body).
- **PUT** `/recursos/{id}` -> Actualiza un repuesto existente.
- **DELETE** `/recursos/{id}` -> Elimina un repuesto por ID.

### Ejemplo de JSON para POST/PUT:
```json
{
  "sku": "FIL-TOY-01",
  "descripcion": "Filtro de aceite Toyota",
  "stock": 50,
  "precio": 12.50
}
```