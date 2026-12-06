package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Medicamento struct {
	ID       int     `json:"id"`
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Cantidad int     `json:"cantidad"`
	Precio   float64 `json:"precio"`
}

var medicamentos = []Medicamento{
	{ID: 1, Codigo: "MED-001", Nombre: "Acetaminofén 500mg", Cantidad: 45, Precio: 3.50},
	{ID: 2, Codigo: "MED-002", Nombre: "Ibuprofeno 400mg", Cantidad: 30, Precio: 4.20},
}
var nextID = 3

func main() {
	http.HandleFunc("/recursos", handleRecursos)
	http.HandleFunc("/recursos/", handleRecursosID)

	log.Println("Servidor corriendo en http://localhost:8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleRecursos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(medicamentos)

	case http.MethodPost:
		var m Medicamento
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
		m.ID = nextID
		nextID++
		medicamentos = append(medicamentos, m)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(m)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func handleRecursosID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/recursos/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	idx := -1
	for i, m := range medicamentos {
		if m.ID == id {
			idx = i
			break
		}
	}

	switch r.Method {
	case http.MethodGet:
		if idx == -1 {
			http.Error(w, "No encontrado", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(medicamentos[idx])

	case http.MethodPut:
		if idx == -1 {
			http.Error(w, "No encontrado", http.StatusNotFound)
			return
		}
		var m Medicamento
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			http.Error(w, "JSON inválido", http.StatusBadRequest)
			return
		}
		m.ID = id
		medicamentos[idx] = m
		json.NewEncoder(w).Encode(m)

	case http.MethodDelete:
		if idx == -1 {
			http.Error(w, "No encontrado", http.StatusNotFound)
			return
		}
		medicamentos = append(medicamentos[:idx], medicamentos[idx+1:]...)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"mensaje": "Eliminado exitosamente"})

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
