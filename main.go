
package main

import (
	"log"
	"net/http"
	"time"

	"restaugest/api"
)

// main inicializa y ejecuta el servidor HTTP de RestauGest.
func main() {
	servidor := api.NewServidor()

	// Se establecen tiempos limite para evitar conexiones
	// que permanezcan abiertas indefinidamente.
	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           servidor,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("========================================")
	log.Println("RestauGest - Sistema de Gestion")
	log.Println("API REST - Evaluacion Final")
	log.Println("========================================")
	log.Println("Servidor disponible en el puerto 8080")
	log.Println("URL: http://localhost:8080")
	log.Println("Estado: http://localhost:8080/salud")
	log.Println("Presione Ctrl+C para detener el servidor")

	// ListenAndServe recibe solicitudes HTTP concurrentes.
	// El mutex del paquete api protege el estado compartido.
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal("Error del servidor: ", err)
	}
}
