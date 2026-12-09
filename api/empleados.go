
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// SolicitudEmpleado representa los datos JSON necesarios
// para registrar un nuevo empleado.
type SolicitudEmpleado struct {
	Nombre  string  `json:"nombre"`
	Cargo   string  `json:"cargo"`
	Salario float64 `json:"salario"`
}

// RespuestaEmpleado representa los datos de un empleado
// que pueden enviarse mediante una respuesta JSON.
type RespuestaEmpleado struct {
	ID      int     `json:"id"`
	Nombre  string  `json:"nombre"`
	Cargo   string  `json:"cargo"`
	Salario float64 `json:"salario"`
}

// registrarEmpleado recibe los datos JSON y reutiliza
// el gestor de empleados desarrollado en el AA2.
func (s *Servidor) registrarEmpleado(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudEmpleado

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del empleado no son validos",
		)
		return
	}

	// El mutex protege el map de empleados y evita
	// conflictos durante registros simultaneos.
	s.mutex.Lock()

	err := s.empleados.RegistrarEmpleado(
		solicitud.Nombre,
		solicitud.Cargo,
		solicitud.Salario,
	)

	s.mutex.Unlock()

	if err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	responderJSON(
		w,
		http.StatusCreated,
		map[string]string{
			"mensaje": "Empleado registrado correctamente",
		},
	)
}

// consultarEmpleado recupera un empleado mediante su ID
// y convierte sus datos encapsulados en formato JSON.
func (s *Servidor) consultarEmpleado(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del empleado no es valido",
		)
		return
	}

	// Se protege la consulta y la copia de los datos
	// frente a posibles modificaciones concurrentes.
	s.mutex.Lock()

	empleado, err := s.empleados.ObtenerEmpleado(id)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	respuesta := RespuestaEmpleado{
		ID:      empleado.ID(),
		Nombre:  empleado.Nombre(),
		Cargo:   empleado.Cargo(),
		Salario: empleado.Salario(),
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
