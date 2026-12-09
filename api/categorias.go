
package api

import (
	"encoding/json"
	"net/http"
)

// SolicitudCategoria representa los datos JSON necesarios
// para crear una nueva categoria.
type SolicitudCategoria struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
}

// RespuestaCategorias representa el listado de categorias
// almacenadas en el sistema.
type RespuestaCategorias struct {
	Cantidad   int      `json:"cantidad"`
	Categorias []string `json:"categorias"`
}

// crearCategoria recibe los datos JSON y reutiliza
// el gestor de categorias desarrollado en el AA2.
func (s *Servidor) crearCategoria(
	w http.ResponseWriter,
	r *http.Request,
) {
	var solicitud SolicitudCategoria

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&solicitud); err != nil {
		responderError(
			w,
			http.StatusBadRequest,
			"Los datos JSON de la categoria no son validos",
		)
		return
	}

	// El mutex protege el map, el slice y el identificador
	// autoincremental durante solicitudes simultaneas.
	s.mutex.Lock()

	err := s.categorias.CrearCategoria(
		solicitud.Nombre,
		solicitud.Descripcion,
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
			"mensaje": "Categoria creada correctamente",
		},
	)
}

// listarCategorias recupera las categorias en orden
// de registro y genera una respuesta JSON.
func (s *Servidor) listarCategorias(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Se protege la lectura de los datos compartidos
	// frente a posibles registros concurrentes.
	s.mutex.Lock()

	listado, err := s.categorias.ListarCategorias()

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	// Se crea una copia independiente del listado para
	// evitar compartir datos durante la respuesta HTTP.
	categorias := make([]string, len(listado))
	copy(categorias, listado)

	respuesta := RespuestaCategorias{
		Cantidad:   len(categorias),
		Categorias: categorias,
	}

	s.mutex.Unlock()

	responderJSON(w, http.StatusOK, respuesta)
}
