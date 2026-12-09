
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// SolicitudCliente representa los datos JSON necesarios
// para registrar un nuevo cliente.
type SolicitudCliente struct {
	Nombre   string `json:"nombre"`
	Telefono string `json:"telefono"`
	Correo   string `json:"correo"`
}

// RespuestaCliente representa los datos de un cliente
// que pueden enviarse mediante una respuesta JSON.
type RespuestaCliente struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Telefono string `json:"telefono"`
	Correo   string `json:"correo"`
}

// registrarCliente recibe una solicitud JSON y utiliza
// el gestor de clientes desarrollado en el AA2.
func (s *Servidor) registrarCliente(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudCliente

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del cliente no son validos",
		)
		return
	}

	// El mutex evita modificaciones simultaneas del map
	// de clientes y del identificador autoincremental.
	s.mutex.Lock()

	err := s.clientes.RegistrarCliente(
		solicitud.Nombre,
		solicitud.Telefono,
		solicitud.Correo,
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
			"mensaje": "Cliente registrado correctamente",
		},
	)
}

// consultarCliente recupera un cliente mediante su ID
// y convierte sus datos encapsulados en una respuesta JSON.
func (s *Servidor) consultarCliente(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del cliente no es valido",
		)
		return
	}

	// La consulta y la copia de los datos se protegen
	// para evitar lecturas durante una modificacion concurrente.
	s.mutex.Lock()

	cliente, err := s.clientes.ObtenerCliente(id)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	respuesta := RespuestaCliente{
		ID:       cliente.ID(),
		Nombre:   cliente.Nombre(),
		Telefono: cliente.Telefono(),
		Correo:   cliente.Correo(),
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
