
package api

import (
	"net/http"
)

// RespuestaReporteVentas representa los resultados
// del reporte de ventas en formato JSON.
type RespuestaReporteVentas struct {
	FechaInicio   string             `json:"fecha_inicio"`
	FechaFin      string             `json:"fecha_fin"`
	CantidadPagos int                `json:"cantidad_pagos"`
	TotalVentas   float64            `json:"total_ventas"`
	PromedioVenta float64            `json:"promedio_venta"`
	TotalPorMetodo map[string]float64 `json:"total_por_metodo"`
}

// generarReporteVentas obtiene los ingresos del restaurante
// dentro de un intervalo de fechas y responde en formato JSON.
func (s *Servidor) generarReporteVentas(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Las fechas se reciben mediante parametros de consulta.
	fechaInicio := r.URL.Query().Get("fecha_inicio")
	fechaFin := r.URL.Query().Get("fecha_fin")

	if fechaInicio == "" || fechaFin == "" {
		responderError(
			w,
			http.StatusBadRequest,
			"Debe proporcionar fecha_inicio y fecha_fin",
		)
		return
	}

	// El mutex protege la lectura de los pagos mientras
	// otras solicitudes pueden registrar nuevas transacciones.
	s.mutex.Lock()

	reporte, err := s.reportes.ObtenerReporteVentas(
		fechaInicio,
		fechaFin,
	)

	if err != nil {
		s.mutex.Unlock()

		responderError(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	// Se utilizan los getters para respetar la encapsulacion
	// de los atributos del reporte original.
	respuesta := RespuestaReporteVentas{
		FechaInicio:   reporte.FechaInicio(),
		FechaFin:      reporte.FechaFin(),
		CantidadPagos: reporte.Cantidad(),
		TotalVentas:   reporte.Total(),
		PromedioVenta: reporte.Promedio(),
		TotalPorMetodo: map[string]float64{
			"efectivo":      reporte.TotalPorMetodo("Efectivo"),
			"tarjeta":       reporte.TotalPorMetodo("Tarjeta"),
			"transferencia": reporte.TotalPorMetodo("Transferencia"),
		},
	}

	s.mutex.Unlock()

	responderJSON(
		w,
		http.StatusOK,
		respuesta,
	)
}
