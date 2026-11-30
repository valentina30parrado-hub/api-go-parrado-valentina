package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Repuesto struct {
	ID          int     `json:"id"`
	SKU         string  `json:"sku"`
	Descripcion string  `json:"descripcion"`
	Stock       int     `json:"stock"`
	Precio      float64 `json:"precio"`
}

var almacen = []Repuesto{
	{ID: 1, SKU: "FIL-TOY-01", Descripcion: "Filtro de aceite Toyota", Stock: 50, Precio: 12.50},
	{ID: 2, SKU: "BUJ-NGK-99", Descripcion: "Bujía NGK", Stock: 100, Precio: 8.00},
	{ID: 3, SKU: "ACE-5W30", Descripcion: "Aceite 5W30", Stock: 30, Precio: 25.00},
}

func obtenerRecursos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(almacen)
	if err != nil {
		http.Error(w, "Error al generar el JSON", http.StatusInternalServerError)
		return
	}
}

func main() {
	http.HandleFunc("/recursos", obtenerRecursos)

	fmt.Println("Servidor corriendo en http://localhost:8080/recursos")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
