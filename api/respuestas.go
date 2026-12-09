
package api

import (
	"encoding/json"
	"net/http"
)

// RespuestaError representa los errores enviados al cliente
// mediante el formato JSON.
type RespuestaError struct {
	Error string `json:"error"`
}

// responderJSON serializa los datos y establece el codigo HTTP
// correspondiente a la respuesta.
func responderJSON(w http.ResponseWriter, estado int, datos any) {
	contenido, err := json.Marshal(datos)

	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"Error al generar la respuesta JSON"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	_, _ = w.Write(contenido)
}

// responderError genera una respuesta JSON con un mensaje de error.
func responderError(w http.ResponseWriter, estado int, mensaje string) {
	responderJSON(w, estado, RespuestaError{
		Error: mensaje,
	})
}
