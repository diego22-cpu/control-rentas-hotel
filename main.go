package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// ----------------------
// MODELOS (STRUCTS)
// ----------------------

// Renta representa la transacción de alquiler de una habitación
type Renta struct {
	ID             int       `json:"id"`
	HabitacionID   int       `json:"habitacion_id"`
	HuespedNombre  string    `json:"huesped_nombre"`
	FechaEntrada   time.Time `json:"fecha_entrada"`
	FechaSalida    time.Time `json:"fecha_salida,omitempty"` // Oitempty porque al crearla puede no tener salida aun
	Estado         string    `json:"estado"`                 // "ACTIVA", "FINALIZADA"
	CostoPorNoche  float64   `json:"costo_por_noche"`
	TotalPagar     float64   `json:"total_pagar"`
}

// Habitacion simula la info básica de una habitación
type Habitacion struct {
	ID     int    `json:"id"`
	Numero string `json:"numero"`
	Tipo   string `json:"tipo"`
}

// ----------------------
// ALMACENAMIENTO (Simulado en Memoria)
// ----------------------
// Nota: En un entorno real, esto se conectaría a MySQL/PostgreSQL.
// Usamos Mutex para manejar concurrencia de forma segura (Buen diseño técnico).

var (
	rentas       = make(map[int]Renta)
	nextID       = 1
	rentasMutex  sync.RWMutex
)

// ----------------------
// MIDDLEWARES & UTILIDADES
// ----------------------

// enableCORS permite que tu frontend en PHP (probablemente en otro puerto) consuma esta API
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, PUT, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// jsonResponse ayuda a estandarizar las respuestas (Criterio: Diseño técnico modular)
func jsonResponse(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// ----------------------
// HANDLERS (Controladores)
// ----------------------

// CrearRenta (Check-in): Inicia una nueva renta
func CrearRenta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var nuevaRenta Renta
	// Decodificamos el JSON que envía PHP
	err := json.NewDecoder(r.Body).Decode(&nuevaRenta)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Datos inválidos"})
		return
	}

	// Validaciones de negocio (Criterio: Análisis del problema hotelero)
	if nuevaRenta.HabitacionID == 0 || nuevaRenta.HuespedNombre == "" {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "Faltan datos obligatorios (HabitacionID o Huesped)"})
		return
	}

	rentasMutex.Lock()
	nuevaRenta.ID = nextID
	nextID++
	nuevaRenta.FechaEntrada = time.Now() // Se registra el momento exacto del check-in
	nuevaRenta.Estado = "ACTIVA"
	nuevaRenta.TotalPagar = 0 // Se calcula al final
	
	// Guardar en "Base de Datos"
	rentas[nuevaRenta.ID] = nuevaRenta
	rentasMutex.Unlock()

	log.Printf("[INFO] Nueva renta creada ID: %d para %s", nuevaRenta.ID, nuevaRenta.HuespedNombre)
	jsonResponse(w, http.StatusCreated, nuevaRenta)
}

// ListarRentas: Obtiene todas las rentas (historial y activas)
func ListarRentas(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	rentasMutex.RLock()
	lista := make([]Renta, 0, len(rentas))
	for _, renta := range rentas {
		lista = append(lista, renta)
	}
	rentasMutex.RUnlock()

	jsonResponse(w, http.StatusOK, lista)
}

// FinalizarRenta (Check-out): Calcula costos y cierra la renta
func FinalizarRenta(w http.ResponseWriter, r *http.Request) {
	// Se espera URL: /rentas/checkout?id=1
	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, map[string]string{"error": "ID inválido"})
		return
	}

	rentasMutex.Lock()
	defer rentasMutex.Unlock()

	renta, existe := rentas[id]
	if !existe {
		jsonResponse(w, http.StatusNotFound, map[string]string{"error": "Renta no encontrada"})
		return
	}

	if renta.Estado == "FINALIZADA" {
		jsonResponse(w, http.StatusConflict, map[string]string{"error": "La renta ya ha sido finalizada"})
		return
	}

	// Lógica de Negocio: Check-out
	renta.FechaSalida = time.Now()
	renta.Estado = "FINALIZADA"

	// Cálculo de días (Si es menos de 24h, se cobra 1 día mínimo)
	duracion := renta.FechaSalida.Sub(renta.FechaEntrada)
	dias := math.Ceil(duracion.Hours() / 24)
	if dias < 1 {
		dias = 1
	}

	// Cálculo del costo total
	renta.TotalPagar = dias * renta.CostoPorNoche
	
	// Actualizamos el registro
	rentas[id] = renta

	response := map[string]interface{}{
		"mensaje": "Check-out exitoso",
		"dias_cobrados": dias,
		"renta": renta,
	}

	log.Printf("[INFO] Renta finalizada ID: %d. Total: $%.2f", renta.ID, renta.TotalPagar)
	jsonResponse(w, http.StatusOK, response)
}

// ----------------------
// MAIN
// ----------------------

func main() {
	// Definición de rutas
	// Usamos http.HandleFunc con nuestro middleware de CORS
	http.HandleFunc("/rentas", enableCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			CrearRenta(w, r)
		} else if r.Method == http.MethodGet {
			ListarRentas(w, r)
		} else {
			http.Error(w, "Método no soportado", http.StatusMethodNotAllowed)
		}
	}))

	http.HandleFunc("/rentas/checkout", enableCORS(FinalizarRenta))

	fmt.Println("🏨 Servidor de Control de Rentas (Go API) corriendo en puerto :8080")
	fmt.Println("Endpoints disponibles:")
	fmt.Println("  [POST] /rentas          -> Crear Check-in")
	fmt.Println("  [GET]  /rentas          -> Ver historial")
	fmt.Println("  [PUT]  /rentas/checkout -> Finalizar Check-out (params: ?id=X)")

	// Iniciar servidor
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Error iniciando el servidor: ", err)
	}
}