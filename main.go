
package main

import (
	"fmt"

	"restaugest/clientes"
)

func main() {
	fmt.Println("=== RESTAUGEST ===")
	fmt.Println("Sistema de Gestion de Restaurantes")

	gestor := clientes.NewGestorClientes()

	fmt.Println("\n--- Registro de clientes ---")

	err := gestor.RegistrarCliente(
		"Ana Perez",
		"0991234567",
		"ana@gmail.com",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Cliente registrado correctamente.")
	}

	err = gestor.RegistrarCliente(
		"Carlos Lopez",
		"0987654321",
		"carlos@gmail.com",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Cliente registrado correctamente.")
	}

	fmt.Println("\n--- Consulta de clientes ---")

	// Se utiliza un slice para recorrer los identificadores
	// de los clientes en el orden deseado.
	for _, id := range []int{1, 2} {
		datos, err := gestor.ConsultarCliente(id)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de cliente ---")

	cliente, err := gestor.ObtenerCliente(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = cliente.SetNombre("Ana Maria Perez")

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Nombre actualizado:", cliente.Nombre())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	// Prueba 1: nombre invalido.
	err = gestor.RegistrarCliente(
		"12345",
		"0999999999",
		"cliente@gmail.com",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 2: telefono invalido.
	err = gestor.RegistrarCliente(
		"Maria Torres",
		"ABC1234567",
		"maria@gmail.com",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 3: correo invalido.
	err = gestor.RegistrarCliente(
		"Maria Torres",
		"0999999999",
		"correo-invalido",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 4: cliente inexistente.
	_, err = gestor.ConsultarCliente(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 5: modificacion invalida mediante un setter.
	cliente, err = gestor.ObtenerCliente(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = cliente.SetNombre("")

		if err != nil {
			fmt.Println("Error esperado:", err)
		}

		fmt.Println("Nombre conservado:", cliente.Nombre())
	}
}
