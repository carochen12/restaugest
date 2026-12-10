# RestauGest – Diagramas de clases UML

Evaluación en Contacto con el Docente (ECD) · Carolina Lisha Chen Ou · UIDE · 2026.

Los structs e interfaces de Go se representan mediante clases UML. `+` indica identificador exportado y `-` no exportado (visibilidad de paquete). Los mapas se expresan como `map~K,V~` en Mermaid. La composición representa los registros administrados en memoria; las asociaciones entre gestores representan referencias compartidas.

## 1. Diagrama general

```mermaid
classDiagram
direction TB
class Servidor
class GestorClientes
class GestorEmpleados
class GestorCategorias
class GestorProductos
class GestorInventario
class GestorPedidos
class GestorPagos
class GestorReportes
class Cliente
class Empleado
class Categoria
class Producto
class Existencia
class Pedido
class Pago
class ReporteVentas
class MetodoPago {
    <<interface>>
}
class PagoEfectivo
class PagoTarjeta
class PagoTransferencia
Servidor --> GestorClientes
Servidor --> GestorEmpleados
Servidor --> GestorCategorias
Servidor --> GestorProductos
Servidor --> GestorInventario
Servidor --> GestorPedidos
Servidor --> GestorPagos
Servidor --> GestorReportes
GestorClientes "1" *-- "0..*" Cliente
GestorEmpleados "1" *-- "0..*" Empleado
GestorCategorias "1" *-- "0..*" Categoria
GestorProductos "1" *-- "0..*" Producto
GestorInventario "1" *-- "0..*" Existencia
GestorPedidos "1" *-- "0..*" Pedido
GestorPagos "1" *-- "0..*" Pago
GestorReportes ..> ReporteVentas : genera
GestorProductos --> GestorCategorias
GestorInventario --> GestorProductos
GestorPedidos --> GestorClientes
GestorPedidos --> GestorProductos
GestorPedidos --> GestorInventario
GestorPagos --> GestorPedidos
GestorReportes --> GestorPagos
GestorPagos ..> MetodoPago
MetodoPago <|.. PagoEfectivo
MetodoPago <|.. PagoTarjeta
MetodoPago <|.. PagoTransferencia
```

## 2. Gestión administrativa

```mermaid
classDiagram
direction TB
class Cliente {
    -id: int
    -nombre: string
    -telefono: string
    -correo: string
    +ID() int
    +Nombre() string
    +Telefono() string
    +Correo() string
    +SetNombre(nombre string) error
    +SetTelefono(telefono string) error
    +SetCorreo(correo string) error
}
class Empleado {
    -id: int
    -nombre: string
    -cargo: string
    -salario: float64
    +ID() int
    +Nombre() string
    +Cargo() string
    +Salario() float64
    +SetNombre(nombre string) error
    +SetCargo(cargo string) error
    +SetSalario(salario float64) error
}
class Categoria {
    -id: int
    -nombre: string
    -descripcion: string
    +ID() int
    +Nombre() string
    +Descripcion() string
    +SetNombre(nombre string) error
    +SetDescripcion(descripcion string) error
}
class Producto {
    -id: int
    -nombre: string
    -precio: float64
    -categoriaID: int
    +ID() int
    +Nombre() string
    +Precio() float64
    +CategoriaID() int
    +SetNombre(nombre string) error
    +SetPrecio(precio float64) error
    +SetCategoriaID(categoriaID int) error
}
class GestorClientes {
    -clientes: map~int, *Cliente~
    -siguiente: int
    +RegistrarCliente(nombre, telefono, correo string) error
    +ObtenerCliente(id int) (*Cliente, error)
    +ConsultarCliente(id int) (string, error)
}
class GestorEmpleados {
    -empleados: map~int, *Empleado~
    -siguiente: int
    +RegistrarEmpleado(nombre, cargo string, salario float64) error
    +ObtenerEmpleado(id int) (*Empleado, error)
    +ConsultarEmpleado(id int) (string, error)
}
class GestorCategorias {
    -categorias: map~int, *Categoria~
    -orden: []int
    -siguiente: int
    +CrearCategoria(nombre, descripcion string) error
    +ObtenerCategoria(id int) (*Categoria, error)
    +ActualizarCategoria(id int, nombre, descripcion string) error
    +ListarCategorias() ([]string, error)
}
class GestorProductos {
    -productos: map~int, *Producto~
    -orden: []int
    -siguiente: int
    -categorias: *categorias.GestorCategorias
    +AgregarProducto(nombre string, precio float64, categoriaID int) error
    +ObtenerProducto(id int) (*Producto, error)
    +ActualizarProducto(id int, nombre string, precio float64, categoriaID int) error
    +ListarProductos() ([]string, error)
}
GestorClientes "1" *-- "0..*" Cliente
GestorEmpleados "1" *-- "0..*" Empleado
GestorCategorias "1" *-- "0..*" Categoria
GestorProductos "1" *-- "0..*" Producto
GestorProductos --> GestorCategorias
Producto ..> Categoria : categoriaID
```

## 3. Gestión operativa y financiera

```mermaid
classDiagram
direction TB
class Existencia {
    -productoID: int
    -cantidad: int
    +ProductoID() int
    +Cantidad() int
    +SetCantidad(cantidad int) error
}
class Pedido {
    -id: int
    -clienteID: int
    -productoID: int
    -cantidad: int
    -precioUnitario: float64
    -total: float64
    -fecha: time.Time
    +ID() int
    +ClienteID() int
    +ProductoID() int
    +Cantidad() int
    +PrecioUnitario() float64
    +Total() float64
    +Fecha() time.Time
}
class Pago {
    -id: int
    -pedidoID: int
    -monto: float64
    -metodo: string
    -fecha: time.Time
    +ID() int
    +PedidoID() int
    +Monto() float64
    +Metodo() string
    +Fecha() time.Time
}
class ReporteVentas {
    -fechaInicio: time.Time
    -fechaFin: time.Time
    -cantidad: int
    -total: float64
    -totalMetodo: map~string, float64~
    +FechaInicio() string
    +FechaFin() string
    +Cantidad() int
    +Total() float64
    +Promedio() float64
    +TotalPorMetodo(metodo string) float64
    -agregarPago(pago pagos.Pago)
    +Resumen() string
}
class GestorInventario {
    -existencias: map~int, *Existencia~
    -orden: []int
    -productos: *productos.GestorProductos
    +RegistrarStock(productoID, cantidad int) error
    +ConsultarStock(productoID int) (int, error)
    +ActualizarStock(productoID, cantidad int) error
    +AumentarStock(productoID, cantidad int) error
    +DisminuirStock(productoID, cantidad int) error
    +ListarInventario() ([]string, error)
}
class GestorPedidos {
    -pedidos: map~int, *Pedido~
    -orden: []int
    -siguiente: int
    -clientes: *clientes.GestorClientes
    -productos: *productos.GestorProductos
    -inventario: *inventario.GestorInventario
    +CrearPedido(clienteID, productoID, cantidad int) error
    +ObtenerPedido(id int) (*Pedido, error)
    +ConsultarPedido(id int) (string, error)
    +ListarPedidos() ([]string, error)
}
class GestorPagos {
    -pagos: map~int, *Pago~
    -pagosPorPedido: map~int, int~
    -orden: []int
    -siguiente: int
    -pedidos: *pedidos.GestorPedidos
    +RegistrarPago(pedidoID int, monto float64, metodo string) error
    +ObtenerPago(id int) (*Pago, error)
    +ConsultarPago(id int) (string, error)
    +PedidoPagado(pedidoID int) bool
    +ListarPagos() ([]string, error)
    +ObtenerPagos() []Pago
    +TotalRecaudado() float64
}
class GestorReportes {
    -pagos: *pagos.GestorPagos
    +ObtenerReporteVentas(fechaInicio, fechaFin string) (*ReporteVentas, error)
    +GenerarReporteVentas(fechaInicio, fechaFin string) (string, error)
}
GestorInventario "1" *-- "0..*" Existencia
GestorPedidos "1" *-- "0..*" Pedido
GestorPagos "1" *-- "0..*" Pago
GestorReportes ..> ReporteVentas : genera
GestorInventario --> GestorProductos
GestorPedidos --> GestorClientes
GestorPedidos --> GestorProductos
GestorPedidos --> GestorInventario
GestorPagos --> GestorPedidos
GestorReportes --> GestorPagos
Pedido ..> Cliente : clienteID
Pedido ..> Producto : productoID
Existencia ..> Producto : productoID
Pago ..> Pedido : pedidoID
ReporteVentas ..> Pago : agrega
```

Las clases externas de este diagrama se detallan en el diagrama 2. Las relaciones por identificador son lógicas, no punteros directos.

## 4. Interfaces y polimorfismo

```mermaid
classDiagram
direction TB
class GestorPagos {
    -pagos: map~int, *Pago~
    -pagosPorPedido: map~int, int~
    -orden: []int
    -siguiente: int
    -pedidos: *pedidos.GestorPedidos
    +RegistrarPago(pedidoID int, monto float64, metodo string) error
    +ObtenerPago(id int) (*Pago, error)
    +ConsultarPago(id int) (string, error)
    +PedidoPagado(pedidoID int) bool
    +ListarPagos() ([]string, error)
    +ObtenerPagos() []Pago
    +TotalRecaudado() float64
}
class MetodoPago {
    <<interface>>
    +Nombre() string
    +Procesar(monto float64) error
}
class PagoEfectivo {
    +Nombre() string
    +Procesar(monto float64) error
}
class PagoTarjeta {
    +Nombre() string
    +Procesar(monto float64) error
}
class PagoTransferencia {
    +Nombre() string
    +Procesar(monto float64) error
}
GestorPagos ..> MetodoPago
MetodoPago <|.. PagoEfectivo
MetodoPago <|.. PagoTarjeta
MetodoPago <|.. PagoTransferencia
```

## 5. API REST y concurrencia

```mermaid
classDiagram
direction TB
class Servidor {
    -mux: *http.ServeMux
    -mutex: sync.Mutex
    -clientes: *clientes.GestorClientes
    -empleados: *empleados.GestorEmpleados
    -categorias: *categorias.GestorCategorias
    -productos: *productos.GestorProductos
    -inventario: *inventario.GestorInventario
    -pedidos: *pedidos.GestorPedidos
    -pagos: *pagos.GestorPagos
    -reportes: *reportes.GestorReportes
    +ServeHTTP(w http.ResponseWriter, r *http.Request)
    -registrarRutas()
    -inicio(w http.ResponseWriter, r *http.Request)
    -salud(w http.ResponseWriter, r *http.Request)
    -registrarCliente(w http.ResponseWriter, r *http.Request)
    -consultarCliente(w http.ResponseWriter, r *http.Request)
    -registrarEmpleado(w http.ResponseWriter, r *http.Request)
    -consultarEmpleado(w http.ResponseWriter, r *http.Request)
    -crearCategoria(w http.ResponseWriter, r *http.Request)
    -listarCategorias(w http.ResponseWriter, r *http.Request)
    -agregarProducto(w http.ResponseWriter, r *http.Request)
    -listarProductos(w http.ResponseWriter, r *http.Request)
    -registrarStock(w http.ResponseWriter, r *http.Request)
    -consultarStock(w http.ResponseWriter, r *http.Request)
    -actualizarStock(w http.ResponseWriter, r *http.Request)
    -crearPedido(w http.ResponseWriter, r *http.Request)
    -consultarPedido(w http.ResponseWriter, r *http.Request)
    -registrarPago(w http.ResponseWriter, r *http.Request)
    -consultarPago(w http.ResponseWriter, r *http.Request)
    -generarReporteVentas(w http.ResponseWriter, r *http.Request)
}
class HTTPHandler {
    <<interface>>
    +ServeHTTP(w http.ResponseWriter, r *http.Request)
}
class Mutex {
    +Lock()
    +Unlock()
}
class ServeMux
class RespuestaError {
    +Error: string
}
class SolicitudCliente {
    +Nombre: string
    +Telefono: string
    +Correo: string
}
class RespuestaCliente {
    +ID: int
    +Nombre: string
    +Telefono: string
    +Correo: string
}
class SolicitudEmpleado {
    +Nombre: string
    +Cargo: string
    +Salario: float64
}
class RespuestaEmpleado {
    +ID: int
    +Nombre: string
    +Cargo: string
    +Salario: float64
}
class SolicitudCategoria {
    +Nombre: string
    +Descripcion: string
}
class RespuestaCategorias {
    +Cantidad: int
    +Categorias: []string
}
class SolicitudProducto {
    +Nombre: string
    +Precio: float64
    +CategoriaID: int
}
class RespuestaProductos {
    +Cantidad: int
    +Productos: []string
}
class SolicitudInventario {
    +ProductoID: int
    +Cantidad: *int
}
class SolicitudActualizarStock {
    +Cantidad: *int
}
class RespuestaInventario {
    +ProductoID: int
    +Cantidad: int
}
class SolicitudPedido {
    +ClienteID: int
    +ProductoID: int
    +Cantidad: int
}
class RespuestaPedido {
    +ID: int
    +ClienteID: int
    +ProductoID: int
    +Cantidad: int
    +PrecioUnitario: float64
    +Total: float64
    +Fecha: time.Time
}
class SolicitudPago {
    +PedidoID: int
    +Monto: float64
    +Metodo: string
}
class RespuestaPago {
    +ID: int
    +PedidoID: int
    +Monto: float64
    +Metodo: string
    +Fecha: time.Time
}
class RespuestaReporteVentas {
    +FechaInicio: string
    +FechaFin: string
    +CantidadPagos: int
    +TotalVentas: float64
    +PromedioVenta: float64
    +TotalPorMetodo: map~string, float64~
}
HTTPHandler <|.. Servidor
Servidor *-- Mutex : sync.Mutex
Servidor --> ServeMux : http.ServeMux
Servidor ..> RespuestaError
Servidor ..> SolicitudCliente
Servidor ..> RespuestaCliente
Servidor ..> SolicitudEmpleado
Servidor ..> RespuestaEmpleado
Servidor ..> SolicitudCategoria
Servidor ..> RespuestaCategorias
Servidor ..> SolicitudProducto
Servidor ..> RespuestaProductos
Servidor ..> SolicitudInventario
Servidor ..> SolicitudActualizarStock
Servidor ..> RespuestaInventario
Servidor ..> SolicitudPedido
Servidor ..> RespuestaPedido
Servidor ..> SolicitudPago
Servidor ..> RespuestaPago
Servidor ..> RespuestaReporteVentas
```

HTTPHandler representa http.Handler; Mutex y ServeMux son tipos de la biblioteca estándar. Las dependencias con los ocho gestores se muestran en el diagrama 1. Los DTO se usan temporalmente para el intercambio JSON. El mutex protege las operaciones sobre los gestores compartidos.

## 6. Constructores y funciones de paquete

En Go los constructores son funciones de paquete, no métodos de instancia. Se documentan por separado para respetar el código fuente.

```go
func NewCliente(id int, nombre, telefono, correo string) (*Cliente, error)
func NewGestorClientes() *GestorClientes
func NewEmpleado(id int, nombre, cargo string, salario float64) (*Empleado, error)
func NewGestorEmpleados() *GestorEmpleados
func NewCategoria(id int, nombre, descripcion string) (*Categoria, error)
func NewGestorCategorias() *GestorCategorias
func NewProducto(id int, nombre string, precio float64, categoriaID int) (*Producto, error)
func NewGestorProductos(gestorCategorias *categorias.GestorCategorias) *GestorProductos
func NewExistencia(productoID, cantidad int) (*Existencia, error)
func NewGestorInventario(gestorProductos *productos.GestorProductos) *GestorInventario
func NewPedido(id, clienteID, productoID, cantidad int, precioUnitario float64) (*Pedido, error)
func NewPago(id, pedidoID int, monto float64, metodo string) (*Pago, error)
func NewGestorPagos(gestorPedidos *pedidos.GestorPedidos) *GestorPagos
func NewReporteVentas(fechaInicio, fechaFin string) (*ReporteVentas, error)
func NewGestorReportes(gestorPagos *pagos.GestorPagos) *GestorReportes
func NewServidor() *Servidor
func NewGestorPedidos(gestorClientes *clientes.GestorClientes, gestorProductos *productos.GestorProductos, gestorInventario *inventario.GestorInventario) *GestorPedidos
func validarMonto(monto float64) error
func seleccionarMetodo(metodo string) (MetodoPago, error)
func responderJSON(w http.ResponseWriter, estado int, datos any)
func responderError(w http.ResponseWriter, estado int, mensaje string)
```

## 7. Interpretación

La arquitectura separa la lógica de negocio de la capa HTTP. Los gestores conservan los registros en memoria y comparten dependencias inicializadas por NewServidor. El servidor implementa http.Handler y registra 16 servicios funcionales y dos rutas informativas. Los pagos implementan polimorfismo mediante MetodoPago. El mutex global serializa las secciones críticas; los gestores no tienen sincronización independiente.
