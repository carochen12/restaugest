
package reportes

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"restaugest/pagos"
)

// ReporteVentas representa el resumen de los ingresos
// del restaurante durante un periodo determinado.
type ReporteVentas struct {
	fechaInicio  time.Time
	fechaFin     time.Time
	cantidad     int
	total        float64
	totalMetodo  map[string]float64
}

// NewReporteVentas inicializa el reporte y valida
// que el rango de fechas sea correcto.
func NewReporteVentas(fechaInicio, fechaFin string) (*ReporteVentas, error) {
	inicio, err := time.ParseInLocation(
		"2006-01-02",
		fechaInicio,
		time.Local,
	)

	if err != nil {
		return nil, errors.New("la fecha de inicio no es valida; use AAAA-MM-DD")
	}

	fin, err := time.ParseInLocation(
		"2006-01-02",
		fechaFin,
		time.Local,
	)

	if err != nil {
		return nil, errors.New("la fecha de fin no es valida; use AAAA-MM-DD")
	}

	if inicio.After(fin) {
		return nil, errors.New("la fecha de inicio no puede ser posterior a la fecha de fin")
	}

	return &ReporteVentas{
		fechaInicio: inicio,
		fechaFin:    fin,
		totalMetodo: make(map[string]float64),
	}, nil
}

// FechaInicio devuelve la fecha inicial del reporte.
func (r ReporteVentas) FechaInicio() string {
	return r.fechaInicio.Format("2006-01-02")
}

// FechaFin devuelve la fecha final del reporte.
func (r ReporteVentas) FechaFin() string {
	return r.fechaFin.Format("2006-01-02")
}

// Cantidad devuelve el numero de pagos incluidos.
func (r ReporteVentas) Cantidad() int {
	return r.cantidad
}

// Total devuelve los ingresos del periodo.
func (r ReporteVentas) Total() float64 {
	return math.Round(r.total*100) / 100
}

// Promedio calcula el ingreso promedio por transaccion.
func (r ReporteVentas) Promedio() float64 {
	if r.cantidad == 0 {
		return 0
	}

	return math.Round(
		(r.total/float64(r.cantidad))*100,
	) / 100
}

// TotalPorMetodo devuelve los ingresos de un metodo de pago.
func (r ReporteVentas) TotalPorMetodo(metodo string) float64 {
	for nombre, total := range r.totalMetodo {
		if strings.EqualFold(nombre, strings.TrimSpace(metodo)) {
			return math.Round(total*100) / 100
		}
	}

	return 0
}

// agregarPago actualiza los acumuladores del reporte.
// Es un metodo privado para evitar modificaciones externas.
func (r *ReporteVentas) agregarPago(pago pagos.Pago) {
	r.cantidad++
	r.total += pago.Monto()
	r.totalMetodo[pago.Metodo()] += pago.Monto()
}

// Resumen genera una representacion textual del reporte.
func (r ReporteVentas) Resumen() string {
	var resultado strings.Builder

	fmt.Fprintln(&resultado, "========== REPORTE DE VENTAS ==========")

	fmt.Fprintf(
		&resultado,
		"Periodo: %s hasta %s\n",
		r.FechaInicio(),
		r.FechaFin(),
	)

	fmt.Fprintf(
		&resultado,
		"Cantidad de pagos: %d\n",
		r.Cantidad(),
	)

	fmt.Fprintf(
		&resultado,
		"Total de ingresos: $%.2f\n",
		r.Total(),
	)

	fmt.Fprintf(
		&resultado,
		"Promedio por transaccion: $%.2f\n",
		r.Promedio(),
	)

	fmt.Fprintln(
		&resultado,
		"\n--- Ingresos por metodo de pago ---",
	)

	// El slice establece un orden fijo para presentar
	// los metodos de pago, ya que un map no tiene orden.
	metodos := []string{
		"Efectivo",
		"Tarjeta",
		"Transferencia",
	}

	for _, metodo := range metodos {
		total := r.TotalPorMetodo(metodo)

		porcentaje := 0.0

		// Se evita una division entre cero cuando
		// el periodo no contiene transacciones.
		if r.Total() > 0 {
			porcentaje = total / r.Total() * 100
		}

		fmt.Fprintf(
			&resultado,
			"%s: $%.2f (%.2f%%)\n",
			metodo,
			total,
			porcentaje,
		)
	}

	if r.Cantidad() == 0 {
		fmt.Fprintln(
			&resultado,
			"\nNo existen ventas registradas en este periodo.",
		)
	}

	return resultado.String()
}

// GestorReportes administra la generacion de reportes
// utilizando los pagos registrados en el sistema.
type GestorReportes struct {
	pagos *pagos.GestorPagos
}

// NewGestorReportes inicializa el gestor de reportes.
func NewGestorReportes(gestorPagos *pagos.GestorPagos) *GestorReportes {
	return &GestorReportes{
		pagos: gestorPagos,
	}
}

// ObtenerReporteVentas construye un reporte con los
// pagos registrados dentro del rango de fechas.
func (g *GestorReportes) ObtenerReporteVentas(
	fechaInicio string,
	fechaFin string,
) (*ReporteVentas, error) {
	if g.pagos == nil {
		return nil, errors.New("el gestor de pagos no esta disponible")
	}

	reporte, err := NewReporteVentas(
		fechaInicio,
		fechaFin,
	)

	if err != nil {
		return nil, err
	}

	// Se utiliza el inicio del dia siguiente como limite
	// exclusivo para incluir todas las ventas del ultimo dia.
	limite := reporte.fechaFin.AddDate(0, 0, 1)

	// Se consultan los pagos existentes sin modificar
	// los registros originales del gestor de pagos.
	for _, pago := range g.pagos.ObtenerPagos() {
		fecha := pago.Fecha()

		if !fecha.Before(reporte.fechaInicio) &&
			fecha.Before(limite) {
			reporte.agregarPago(pago)
		}
	}

	return reporte, nil
}

// GenerarReporteVentas devuelve el reporte en formato
// de texto para presentarlo en la terminal.
func (g *GestorReportes) GenerarReporteVentas(
	fechaInicio string,
	fechaFin string,
) (string, error) {
	reporte, err := g.ObtenerReporteVentas(
		fechaInicio,
		fechaFin,
	)

	if err != nil {
		return "", err
	}

	return reporte.Resumen(), nil
}
