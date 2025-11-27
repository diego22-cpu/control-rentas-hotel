
# 🏨 Sistema de Control de Rentas (Backend Go)

### Módulo de Gestión de Huéspedes – Proyecto Integrador “Grand Hotel”

## 👤 Autor

**Juan Diego Felipe García**
Desarrollador Backend & Arquitectura de Software

---

## 📖 Descripción del Proyecto

Este repositorio contiene el módulo central para el procesamiento de rentas dentro del sistema de gestión hotelera **Grand Hotel**.
El proyecto resuelve la problemática de cálculos manuales de tarifas y control de ocupación mediante una solución **automatizada, eficiente y segura**.

El backend implementa una **API RESTful en Go (Golang)** diseñada para manejar el ciclo completo de una estancia:
**Check-in → Control de estancia → Cálculo automático → Check-out**

---

## 🚀 Características Principales

### ✔ Gestión de Estados

Control estricto de habitaciones:

* **ACTIVA**
* **FINALIZADA**
  Evita duplicidades y errores humanos.

### ✔ Cálculo Automático

Algoritmo que determina el total a pagar con base en:

* Tiempo real entre check-in y check-out
* Aplicación de tarifas mínimas
* Reglas internas del hotel

### ✔ Concurrencia Segura

Uso de **sync.Mutex** para evitar condiciones de carrera cuando varios recepcionistas operan al mismo tiempo.

### ✔ Interfaz de Prueba

Dashboard en **HTML5 + TailwindCSS** para consumir y validar la API.

---

## 🛠️ Tecnologías Utilizadas

| Componente             | Tecnología                         |
| ---------------------- | ---------------------------------- |
| Lenguaje principal     | **Go (Golang)**                    |
| Arquitectura           | API REST (JSON)                    |
| Frontend demo          | HTML5, JS (Fetch API), TailwindCSS |
| Herramientas de prueba | Thunder Client / Postman           |

---

## ⚙️ Instalación y Ejecución

### **1. Prerrequisitos**

* Go 1.20 o superior
* Git (opcional)

---

### **2. Clonar el repositorio**

```bash
git clone https://github.com/tu-usuario/control-rentas-hotel.git
cd control-rentas-hotel
```

---

### **3. Ejecutar el servidor (Backend)**

```bash
go run main.go
```

Deberías ver:
**🏨 Servidor de Control de Rentas (Go API) corriendo en puerto :8080**

---

### **4. Usar la aplicación**

Abre el archivo **index.html** directamente en tu navegador.
La demo se conectará automáticamente al backend local.

---

## 🔌 Documentación de la API

### **POST /rentas**

Registrar Check-in
Crea una nueva renta e inicia el tiempo de estancia.

### **GET /rentas**

Listar todas las rentas (activas + historial).

### **PUT /rentas/checkout?id={id}**

Realizar Check-out y calcular el costo total.

---

## 🧾 Ejemplo de JSON para Check-in

```json
{
  "habitacion_id": 101,
  "huesped_nombre": "Profesor Evaluador",
  "costo_por_noche": 1500.00
}
```

---

© 2025 **Juan Diego Felipe Garcia** — Proyecto Académico.

