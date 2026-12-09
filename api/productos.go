
package api

import (
	"encoding/json"
	"net/http"
)

// SolicitudProducto representa los datos JSON necesarios
// para agregar un nuevo producto.
type SolicitudProducto struct {
	Nombre      string  `json:"nombre"`
	Precio      float64 `json:"precio"`
	CategoriaID int     `json:"categoria_id"`
}

// RespuestaProductos representa el listado de productos
// almacenados en el sistema.
type RespuestaProductos struct {
	Cantidad  int      `json:"cantidad"`
	Productos []string `json:"productos"`
}

// agregarProducto recibe los datos JSON y reutiliza
// el gestor de productos desarrollado en el AA2.
func (s *Servidor) agregarProducto(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudProducto

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON del producto no son validos",
		)
		return
	}

	// El mutex protege los datos compartidos de productos
	// y categorias durante solicitudes concurrentes.
	s.mutex.Lock()

	err := s.productos.AgregarProducto(
		solicitud.Nombre,
		solicitud.Precio,
		solicitud.CategoriaID,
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
			"mensaje": "Producto agregado correctamente",
		},
	)
}

// listarProductos recupera los productos almacenados
// y genera una respuesta en formato JSON.
func (s *Servidor) listarProductos(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Se protege la lectura del map y del slice
	// frente a posibles modificaciones concurrentes.
	s.mutex.Lock()

	listado, err := s.productos.ListarProductos()

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	// Se crea una copia independiente del listado
	// antes de liberar el mutex.
	productos := make([]string, len(listado))
	copy(productos, listado)

	respuesta := RespuestaProductos{
		Cantidad:  len(productos),
		Productos: productos,
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
