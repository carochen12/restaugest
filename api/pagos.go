
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SolicitudPago representa los datos JSON necesarios
// para registrar el pago de un pedido.
type SolicitudPago struct {
	PedidoID int     `json:"pedido_id"`
	Monto    float64 `json:"monto"`
	Metodo   string  `json:"metodo"`
}

// RespuestaPago representa los datos de una transaccion
// mediante campos exportados para su conversion a JSON.
type RespuestaPago struct {
	ID       int       `json:"id"`
	PedidoID int       `json:"pedido_id"`
	Monto    float64   `json:"monto"`
	Metodo   string    `json:"metodo"`
	Fecha    time.Time `json:"fecha"`
}

// registrarPago recibe una solicitud JSON y reutiliza
// la logica de pagos desarrollada en el AA2.
func (s *Servidor) registrarPago(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudPago

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del pago no son validos",
		)
		return
	}

	if solicitud.PedidoID <= 0 ||
		solicitud.Monto <= 0 ||
		strings.TrimSpace(solicitud.Metodo) == "" {

		responderError(
			w,
			http.StatusBadRequest,
			"El pedido, monto y metodo de pago deben ser validos",
		)
		return
	}

	// El mutex protege la validacion y el registro del pago.
	// Evita que dos solicitudes simultaneas puedan registrar
	// dos pagos correspondientes al mismo pedido.
	s.mutex.Lock()

	err := s.pagos.RegistrarPago(
		solicitud.PedidoID,
		solicitud.Monto,
		solicitud.Metodo,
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
			"mensaje": "Pago registrado correctamente",
		},
	)
}

// consultarPago recupera una transaccion mediante su ID
// y devuelve sus datos en formato JSON.
func (s *Servidor) consultarPago(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del pago no es valido",
		)
		return
	}

	// La consulta y la construccion de la respuesta
	// se protegen frente a modificaciones concurrentes.
	s.mutex.Lock()

	pago, err := s.pagos.ObtenerPago(id)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	respuesta := RespuestaPago{
		ID:       pago.ID(),
		PedidoID: pago.PedidoID(),
		Monto:    pago.Monto(),
		Metodo:   pago.Metodo(),
		Fecha:    pago.Fecha(),
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
