# API RESTful CRUD en Go - Inventario de Farmacia y Medicamentos

**Estudiante:** Rafael Pérez  
**Asignatura:** Paradigma de Programación I (Go) - Corte IV  
**Institución:** IUTEPAL - Sede Principal Valencia  
**Docente:** Ing. Suyín Isturiz  

---

## Descripción del Proyecto
Esta API RESTful desarrollada en Go utilizando la librería estándar (`net/http` y `encoding/json`) permite gestionar un inventario de medicamentos en memoria RAM mediante un Slice global de estructuras. Implementa las 4 operaciones básicas de un CRUD (`GET`, `POST`, `PUT`, `DELETE`) con manejo de cabeceras `Content-Type: application/json` y validación defensiva de errores.

---

## Modelo de Datos (`Medicamento`)
El servidor serializa y deserializa los datos utilizando la siguiente estructura JSON:

```json
{
  "id": 1,
  "codigo": "MED-001",
  "nombre": "Acetaminofén 500mg",
  "cantidad": 45,
  "precio": 3.50
}
