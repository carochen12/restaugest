
package main

import (
	"fmt"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/empleados"
	"restaugest/inventario"
	"restaugest/pagos"
	"restaugest/pedidos"
	"restaugest/productos"
	"restaugest/reportes"
)

func main() {
	fmt.Println("=== RESTAUGEST ===")
	fmt.Println("Sistema de Gestion de Restaurantes")

	// Crear el gestor de clientes.
	gestor := clientes.NewGestorClientes()

	// Registrar dos clientes.
	err := gestor.RegistrarCliente(
		"Ana Perez", "0991234567", "ana@gmail.com",
	)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = gestor.RegistrarCliente(
		"Carlos Lopez", "0987654321", "carlos@gmail.com",
	)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// Consultar los clientes registrados.
	for _, id := range []int{1, 2} {
		datos, err := gestor.ConsultarCliente(id)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println(datos)
	}

	// Modificar el nombre del primer cliente.
	cliente, err := gestor.ObtenerCliente(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = cliente.SetNombre("Ana Maria Perez")
		if err != nil {
			fmt.Println("Error:", err)
		} else {
			datos, err := gestor.ConsultarCliente(1)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Cliente actualizado:", datos)
			}
		}
	}

	// Demostrar el manejo de errores.
	err = gestor.RegistrarCliente(
		"", "0999999999", "invalido@gmail.com",
	)
	if err != nil {
		fmt.Println("Validacion:", err)
	}

	// Paquetes pendientes de implementar en el AA2.
	empleados.ConsultarEmpleado(1)
	productos.ListarProductos()
	categorias.ListarCategorias()
	inventario.ConsultarStock(1)
	pedidos.ConsultarPedido(1)
	pagos.RegistrarPago(1, 25.50, "efectivo")
	reportes.GenerarReporteVentas("2026-01-01", "2026-12-31")
}

