
package api

import (
	"net/http"
	"sync"
)

// Servidor administra las rutas HTTP y protege el estado
// compartido durante el procesamiento de solicitudes concurrentes.
type Servidor struct {
	mux   *http.ServeMux
	mutex sync.Mutex
}

// NewServidor crea e inicializa el servidor web de RestauGest.
func NewServidor() *Servidor {
	s := &Servidor{
		mux: http.NewServeMux(),
	}

	s.registrarRutas()

	return s
}

// ServeHTTP permite que Servidor implemente la interfaz http.Handler.
func (s *Servidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// registrarRutas configura los servicios disponibles en la API.
func (s *Servidor) registrarRutas() {
	s.mux.HandleFunc("GET /", s.inicio)
	s.mux.HandleFunc("GET /salud", s.salud)
}

// inicio proporciona informacion general sobre la API.
func (s *Servidor) inicio(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{
		"sistema": "RestauGest",
		"tipo":    "API REST",
		"version": "1.0",
		"estado":  "activo",
	})
}

// salud permite verificar la disponibilidad del servidor.
func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]string{
		"estado":  "ok",
		"mensaje": "Servidor RestauGest funcionando correctamente",
	})
}
