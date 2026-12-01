package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Paso 2: Definicion del Struct Medicamento con etiquetas JSON
type Medicamento struct {
	ID       int     `json:"id"`
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Cantidad int     `json:"cantidad"`
	Precio   float64 `json:"precio"`
}

// Paso 3: Slice global en memoria con al menos 3 registros precargados
var medicamentos = []Medicamento{
	{ID: 1, Codigo: "MED-001", Nombre: "Acetaminofén 500mg (Caja x 20)", Cantidad: 45, Precio: 3.50},
	{ID: 2, Codigo: "MED-002", Nombre: "Ibuprofeno 400mg (Caja x 10)", Cantidad: 30, Precio: 4.20},
	{ID: 3, Codigo: "MED-003", Nombre: "Amoxicilina 500mg (Caja x 12)", Cantidad: 18, Precio: 8.75},
}

// Paso 4: Programar el endpoint GET /recursos
func obtenerMedicamentos(w http.ResponseWriter, r *http.Request) {
	// Validar que la petición sea estrictamente GET
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Configuracion de cabecera Content-Type como application/json
	w.Header().Set("Content-Type", "application/json")

	// Serializacion del Slice global a JSON y enviarlo al cliente
	err := json.NewEncoder(w).Encode(medicamentos)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	// Registrar la ruta /recursos
	http.HandleFunc("/recursos", obtenerMedicamentos)

	// Paso 5: Iniciar el servidor en el puerto 8080
	log.Println("Servidor corriendo en http://localhost:8080...")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}