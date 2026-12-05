package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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

func extraerID(ruta string) (int, error) {
	idStr := strings.TrimPrefix(ruta, "/recursos/")
	return strconv.Atoi(idStr)
}

func manejarGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.URL.Path == "/recursos" || r.URL.Path == "/recursos/" {
		json.NewEncoder(w).Encode(almacen)
		return
	}

	id, err := extraerID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "ID inválido"}`, http.StatusBadRequest)
		return
	}

	for _, rep := range almacen {
		if rep.ID == id {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(rep)
			return
		}
	}

	http.Error(w, `{"error": "Repuesto no encontrado"}`, http.StatusNotFound)
}

func manejarPost(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var nuevoRepuesto Repuesto
	err := json.NewDecoder(r.Body).Decode(&nuevoRepuesto)
	if err != nil {
		http.Error(w, `{"error": "JSON mal formado"}`, http.StatusBadRequest)
		return
	}

	nuevoID := 1
	if len(almacen) > 0 {
		nuevoID = almacen[len(almacen)-1].ID + 1
	}
	nuevoRepuesto.ID = nuevoID

	almacen = append(almacen, nuevoRepuesto)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(nuevoRepuesto)
}

func manejarPut(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := extraerID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "ID inválido"}`, http.StatusBadRequest)
		return
	}

	var repuestoActualizado Repuesto
	err = json.NewDecoder(r.Body).Decode(&repuestoActualizado)
	if err != nil {
		http.Error(w, `{"error": "JSON mal formado"}`, http.StatusBadRequest)
		return
	}

	for i, rep := range almacen {
		if rep.ID == id {
			repuestoActualizado.ID = id
			almacen[i] = repuestoActualizado
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(repuestoActualizado)
			return
		}
	}

	http.Error(w, `{"error": "Repuesto no encontrado"}`, http.StatusNotFound)
}

func manejarDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := extraerID(r.URL.Path)
	if err != nil {
		http.Error(w, `{"error": "ID inválido"}`, http.StatusBadRequest)
		return
	}

	for i, rep := range almacen {
		if rep.ID == id {
			almacen = append(almacen[:i], almacen[i+1:]...)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"mensaje": "Repuesto con ID %d eliminado"}`, id)
			return
		}
	}

	http.Error(w, `{"error": "Repuesto no encontrado"}`, http.StatusNotFound)
}

func main() {
	http.HandleFunc("/recursos/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			manejarGet(w, r)
		case http.MethodPost:
			manejarPost(w, r)
		case http.MethodPut:
			manejarPut(w, r)
		case http.MethodDelete:
			manejarDelete(w, r)
		default:
			http.Error(w, `{"error": "Método no permitido"}`, http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Servidor CRUD corriendo en http://localhost:8080/recursos")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
