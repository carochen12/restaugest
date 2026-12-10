
package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// RespuestaError representa un mensaje de error en formato JSON.
type RespuestaError struct {
	Error string `json:"error"`
}

// responderJSON serializa los datos y genera una respuesta HTTP en JSON.
func responderJSON(w http.ResponseWriter, estado int, datos any) {
	contenido, err := json.Marshal(datos)

	if err != nil {
		log.Printf("Error al serializar la respuesta JSON: %v", err)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)

		if _, err := w.Write([]byte(`{"error":"Error al generar la respuesta JSON"}`)); err != nil {
			log.Printf("Error al escribir la respuesta de emergencia: %v", err)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)

	if _, err := w.Write(contenido); err != nil {
		log.Printf("Error al escribir la respuesta HTTP: %v", err)
	}
}

// responderError genera una respuesta JSON con un mensaje de error.
func responderError(w http.ResponseWriter, estado int, mensaje string) {
	responderJSON(w, estado, RespuestaError{
		Error: mensaje,
	})
}
