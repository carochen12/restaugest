
package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// SolicitudPedido representa los datos JSON necesarios
// para crear un nuevo pedido.
type SolicitudPedido struct {
	ClienteID  int `json:"cliente_id"`
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

// RespuestaPedido representa la informacion de un pedido
// utilizando campos exportados para su conversion a JSON.
type RespuestaPedido struct {
	ID             int       `json:"id"`
	ClienteID      int       `json:"cliente_id"`
	ProductoID     int       `json:"producto_id"`
	Cantidad       int       `json:"cantidad"`
	PrecioUnitario float64   `json:"precio_unitario"`
	Total          float64   `json:"total"`
	Fecha          time.Time `json:"fecha"`
}

// crearPedido recibe una solicitud JSON y reutiliza
// la logica de negocio desarrollada en el AA2.
func (s *Servidor) crearPedido(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudPedido

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del pedido no son validos",
		)
		return
	}

	if solicitud.ClienteID <= 0 ||
		solicitud.ProductoID <= 0 ||
		solicitud.Cantidad <= 0 {

		responderError(
			w,
			http.StatusBadRequest,
			"El cliente, producto y cantidad deben ser validos",
		)
		return
	}

	// El mutex protege toda la operacion de creacion.
	// Evita que dos solicitudes descuenten simultaneamente
	// las mismas existencias del inventario.
	s.mutex.Lock()

	err := s.pedidos.CrearPedido(
		solicitud.ClienteID,
		solicitud.ProductoID,
		solicitud.Cantidad,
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
			"mensaje": "Pedido creado correctamente",
		},
	)
}

// consultarPedido recupera un pedido mediante su ID
// y devuelve sus datos estructurados en formato JSON.
func (s *Servidor) consultarPedido(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id <= 0 {
		responderError(
			w,
			http.StatusBadRequest,
			"El identificador del pedido no es valido",
		)
		return
	}

	// La lectura y la construccion de la respuesta
	// se realizan dentro de la seccion critica.
	s.mutex.Lock()

	pedido, err := s.pedidos.ObtenerPedido(id)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusNotFound,
			err.Error(),
		)
		return
	}

	respuesta := RespuestaPedido{
		ID:             pedido.ID(),
		ClienteID:      pedido.ClienteID(),
		ProductoID:     pedido.ProductoID(),
		Cantidad:       pedido.Cantidad(),
		PrecioUnitario: pedido.PrecioUnitario(),
		Total:          pedido.Total(),
		Fecha:          pedido.Fecha(),
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
