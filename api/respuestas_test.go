
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// escritorHTTPConError simula un fallo de escritura
// durante el envio de una respuesta HTTP.
type escritorHTTPConError struct {
	cabeceras   http.Header
	estado      int
	intentos    int
	contenido   []byte
}

// Header devuelve las cabeceras HTTP.
func (e *escritorHTTPConError) Header() http.Header {
	return e.cabeceras
}

// WriteHeader registra el codigo de estado HTTP.
func (e *escritorHTTPConError) WriteHeader(estado int) {
	e.estado = estado
}

// Write simula un error al escribir la respuesta.
func (e *escritorHTTPConError) Write(datos []byte) (int, error) {
	e.intentos++
	e.contenido = append([]byte(nil), datos...)

	return 0, errors.New("error de escritura HTTP simulado")
}

// nuevoEscritorHTTPConError inicializa el escritor simulado.
func nuevoEscritorHTTPConError() *escritorHTTPConError {
	return &escritorHTTPConError{
		cabeceras: make(http.Header),
	}
}

// TestRespuestaJSONErrorEscritura comprueba que un fallo
// de escritura no provoque un panic ni una segunda respuesta.
func TestRespuestaJSONErrorEscritura(t *testing.T) {
	escritor := nuevoEscritorHTTPConError()

	datos := map[string]string{
		"estado": "ok",
	}

	responderJSON(escritor, http.StatusOK, datos)

	if escritor.estado != http.StatusOK {
		t.Errorf(
			"Estado esperado: %d; obtenido: %d",
			http.StatusOK,
			escritor.estado,
		)
	}

	if escritor.intentos != 1 {
		t.Errorf(
			"Se esperaba un intento de escritura; obtenido: %d",
			escritor.intentos,
		)
	}

	if escritor.Header().Get("Content-Type") !=
		"application/json; charset=utf-8" {
		t.Error("El tipo de contenido debe ser JSON")
	}

	if !json.Valid(escritor.contenido) {
		t.Error("El contenido generado debe ser JSON valido")
	}

	t.Log("Error de escritura HTTP gestionado correctamente")
}

// TestRespuestaJSONErrorSerializacionYEscritura comprueba
// el fallo de escritura de la respuesta de emergencia.
func TestRespuestaJSONErrorSerializacionYEscritura(t *testing.T) {
	escritor := nuevoEscritorHTTPConError()

	// Los canales no pueden serializarse mediante json.Marshal.
	datosInvalidos := make(chan int)

	responderJSON(
		escritor,
		http.StatusOK,
		datosInvalidos,
	)

	if escritor.estado != http.StatusInternalServerError {
		t.Errorf(
			"Estado esperado: %d; obtenido: %d",
			http.StatusInternalServerError,
			escritor.estado,
		)
	}

	if escritor.intentos != 1 {
		t.Errorf(
			"Se esperaba un intento de escritura; obtenido: %d",
			escritor.intentos,
		)
	}

	if escritor.Header().Get("Content-Type") !=
		"application/json; charset=utf-8" {
		t.Error("El tipo de contenido debe ser JSON")
	}

	var respuesta RespuestaError

	if err := json.Unmarshal(
		escritor.contenido,
		&respuesta,
	); err != nil {
		t.Fatalf("Respuesta JSON invalida: %v", err)
	}

	if respuesta.Error != "Error al generar la respuesta JSON" {
		t.Errorf(
			"Mensaje de error inesperado: %s",
			respuesta.Error,
		)
	}

	t.Log("Error de escritura de emergencia gestionado correctamente")
}

// TestRespuestaJSONSerializacionInvalida comprueba
// la respuesta HTTP 500 cuando los datos no son serializables.
func TestRespuestaJSONSerializacionInvalida(t *testing.T) {
	respuesta := httptest.NewRecorder()

	responderJSON(
		respuesta,
		http.StatusOK,
		make(chan int),
	)

	if respuesta.Code != http.StatusInternalServerError {
		t.Errorf(
			"Estado esperado: %d; obtenido: %d",
			http.StatusInternalServerError,
			respuesta.Code,
		)
	}

	var datos RespuestaError

	if err := json.Unmarshal(
		respuesta.Body.Bytes(),
		&datos,
	); err != nil {
		t.Fatalf("Respuesta JSON invalida: %v", err)
	}

	if datos.Error != "Error al generar la respuesta JSON" {
		t.Errorf("Mensaje inesperado: %s", datos.Error)
	}

	t.Log("Error de serializacion gestionado correctamente")
}

// TestRespuestaErrorFalloEscritura comprueba el manejo
// de errores al enviar una respuesta HTTP de error.
func TestRespuestaErrorFalloEscritura(t *testing.T) {
	escritor := nuevoEscritorHTTPConError()

	responderError(
		escritor,
		http.StatusBadRequest,
		"Solicitud invalida",
	)

	if escritor.estado != http.StatusBadRequest {
		t.Errorf(
			"Estado esperado: %d; obtenido: %d",
			http.StatusBadRequest,
			escritor.estado,
		)
	}

	if escritor.intentos != 1 {
		t.Errorf(
			"Se esperaba un intento de escritura; obtenido: %d",
			escritor.intentos,
		)
	}

	var respuesta RespuestaError

	if err := json.Unmarshal(
		escritor.contenido,
		&respuesta,
	); err != nil {
		t.Fatalf("Respuesta JSON invalida: %v", err)
	}

	if respuesta.Error != "Solicitud invalida" {
		t.Errorf("Mensaje inesperado: %s", respuesta.Error)
	}

	t.Log("Fallo de escritura de respuesta de error gestionado correctamente")
}
