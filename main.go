
package main

import (
	"fmt"

	"restaugest/categorias"
	"restaugest/clientes"
	"restaugest/empleados"
)

func main() {
	fmt.Println("=== RESTAUGEST ===")
	fmt.Println("Sistema de Gestion de Restaurantes")

	demostrarClientes()
	demostrarEmpleados()
	demostrarCategorias()
}

// ==================================================
// MODULO 1: CLIENTES
// ==================================================

// demostrarClientes comprueba las funcionalidades
// y validaciones del modulo de clientes.
func demostrarClientes() {
	fmt.Println("\n========== MODULO CLIENTES ==========")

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

	// El slice permite recorrer los identificadores
	// en el orden deseado.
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

// ==================================================
// MODULO 2: EMPLEADOS
// ==================================================

// demostrarEmpleados comprueba las funcionalidades
// y validaciones del modulo de empleados.
func demostrarEmpleados() {
	fmt.Println("\n========== MODULO EMPLEADOS ==========")

	gestor := empleados.NewGestorEmpleados()

	fmt.Println("\n--- Registro de empleados ---")

	err := gestor.RegistrarEmpleado(
		"Juan Martinez",
		"Chef",
		850.00,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Empleado registrado correctamente.")
	}

	err = gestor.RegistrarEmpleado(
		"Laura Gomez",
		"Mesera",
		550.00,
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Empleado registrado correctamente.")
	}

	fmt.Println("\n--- Consulta de empleados ---")

	for _, id := range []int{1, 2} {
		datos, err := gestor.ConsultarEmpleado(id)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de empleado ---")

	empleado, err := gestor.ObtenerEmpleado(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		if err := empleado.SetCargo("Chef Ejecutivo"); err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Cargo actualizado:", empleado.Cargo())
		}

		if err := empleado.SetSalario(1000.00); err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Printf("Salario actualizado: $%.2f\n", empleado.Salario())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	// Prueba 1: nombre invalido.
	err = gestor.RegistrarEmpleado(
		"12345",
		"Cocinero",
		600.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 2: cargo vacio.
	err = gestor.RegistrarEmpleado(
		"Pedro Ruiz",
		"",
		600.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 3: salario negativo.
	err = gestor.RegistrarEmpleado(
		"Pedro Ruiz",
		"Cocinero",
		-500.00,
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 4: empleado inexistente.
	_, err = gestor.ConsultarEmpleado(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 5: modificacion invalida del salario.
	empleado, err = gestor.ObtenerEmpleado(1)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		err = empleado.SetSalario(-100.00)

		if err != nil {
			fmt.Println("Error esperado:", err)
		}

		fmt.Printf("Salario conservado: $%.2f\n", empleado.Salario())
	}
}

// ==================================================
// MODULO 3: CATEGORIAS
// ==================================================

// demostrarCategorias comprueba las funcionalidades
// y validaciones del modulo de categorias.
func demostrarCategorias() {
	fmt.Println("\n========== MODULO CATEGORIAS ==========")

	gestor := categorias.NewGestorCategorias()

	fmt.Println("\n--- Creacion de categorias ---")

	err := gestor.CrearCategoria(
		"Entradas",
		"Platos ligeros para iniciar la comida",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Platos fuertes",
		"Platos principales del restaurante",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Bebidas",
		"Bebidas frias y calientes",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	err = gestor.CrearCategoria(
		"Postres",
		"Preparaciones dulces",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Categoria creada correctamente.")
	}

	fmt.Println("\n--- Listado de categorias ---")

	listado, err := gestor.ListarCategorias()

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		for _, datos := range listado {
			fmt.Println(datos)
		}
	}

	fmt.Println("\n--- Actualizacion de categoria ---")

	err = gestor.ActualizarCategoria(
		3,
		"Bebidas",
		"Bebidas naturales, frias y calientes",
	)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		categoria, err := gestor.ObtenerCategoria(3)

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Descripcion actualizada:", categoria.Descripcion())
		}
	}

	fmt.Println("\n--- Pruebas de manejo de errores ---")

	// Prueba 1: nombre vacio.
	err = gestor.CrearCategoria(
		"",
		"Categoria sin nombre",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 2: nombre numerico.
	err = gestor.CrearCategoria(
		"12345",
		"Categoria invalida",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 3: descripcion vacia.
	err = gestor.CrearCategoria(
		"Ensaladas",
		"",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 4: categoria duplicada.
	err = gestor.CrearCategoria(
		"bebidas",
		"Categoria repetida",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 5: categoria inexistente.
	_, err = gestor.ObtenerCategoria(99)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	// Prueba 6: modificacion invalida.
	err = gestor.ActualizarCategoria(
		3,
		"",
		"Nueva descripcion",
	)

	if err != nil {
		fmt.Println("Error esperado:", err)
	}

	categoria, err := gestor.ObtenerCategoria(3)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Nombre conservado:", categoria.Nombre())
		fmt.Println("Descripcion conservada:", categoria.Descripcion())
	}
}
