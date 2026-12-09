
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// SolicitudInventario representa los datos JSON necesarios
// para registrar las existencias iniciales de un producto.
type SolicitudInventario struct {
	ProductoID int  `json:"producto_id"`
	Cantidad   *int `json:"cantidad"`
}

// SolicitudActualizarStock representa la nueva cantidad
// de existencias de un producto.
type SolicitudActualizarStock struct {
	Cantidad *int `json:"cantidad"`
}

// RespuestaInventario representa las existencias
// de un producto en formato JSON.
type RespuestaInventario struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

// registrarStock recibe los datos JSON y reutiliza
// el gestor de inventario desarrollado en el AA2.
func (s *Servidor) registrarStock(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudInventario

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del inventario no son validos",
		)
		return
	}

	if solicitud.ProductoID <= 0 || solicitud.Cantidad == nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Debe proporcionar un producto y una cantidad valida",
		)
		return
	}

	// El mutex protege las existencias y las consultas
	// al gestor de productos durante solicitudes simultaneas.
	s.mutex.Lock()

	err := s.inventario.RegistrarStock(
		solicitud.ProductoID,
		*solicitud.Cantidad,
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
			"mensaje": "Stock registrado correctamente",
		},
	)
}

// consultarStock recupera las existencias de un producto
// mediante su identificador.
func (s *Servidor) consultarStock(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del producto no es valido",
		)
		return
	}

	// Se protege la lectura frente a modificaciones
	// concurrentes de las existencias.
	s.mutex.Lock()

	cantidad, err := s.inventario.ConsultarStock(id)

	s.mutex.Unlock()

	if err != nil {
		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	respuesta := RespuestaInventario{
		ProductoID: id,
		Cantidad:   cantidad,
	}

	responderJSON(w, http.StatusOK, respuesta)
}

// actualizarStock modifica la cantidad de existencias
// de un producto previamente registrado.
func (s *Servidor) actualizarStock(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del producto no es valido",
		)
		return
	}

	var solicitud SolicitudActualizarStock

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del inventario no son validos",
		)
		return
	}

	if solicitud.Cantidad == nil || *solicitud.Cantidad < 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"Debe proporcionar una cantidad no negativa",
		)
		return
	}

	// La consulta y la actualizacion se ejecutan dentro
	// de la misma seccion critica para evitar conflictos.
	s.mutex.Lock()

	_, err = s.inventario.ConsultarStock(id)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	err = s.inventario.ActualizarStock(
		id,
		*solicitud.Cantidad,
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

	respuesta := RespuestaInventario{
		ProductoID: id,
		Cantidad:   *solicitud.Cantidad,
	}

	responderJSON(w, http.StatusOK, respuesta)
}
