PetNext

Sistema de gestión de mascotas desarrollado en Go (Golang) para controlar la alimentación y limpieza de gatos mediante una aplicación de consola con persistencia de datos en archivos JSON.

Descripción

PetNext permite registrar mascotas, controlar su alimentación, registrar la limpieza de areneros y consultar el historial de actividades realizadas.

El sistema fue desarrollado aplicando conceptos de Programación Orientada a Objetos en Go mediante structs, métodos, constructores, encapsulación, manejo de errores e interfaces.

Funcionalidades
Registrar mascotas.
Consultar mascotas registradas.
Registrar alimentación.
Registrar limpieza de areneros.
Consultar historial de actividades.
Persistencia de datos mediante archivos JSON.
Generación de recordatorios utilizando interfaces.
Tecnologías Utilizadas
Go (Golang)
JSON
Git
GitHub
Visual Studio Code
Arquitectura del Proyecto

PetNext
│
├── cmd
│ └── main.go
│
├── data
│ ├── cats.json
│ ├── feeding.json
│ └── cleaning.json
│
├── docs
│ └── informe_PetNext.pdf
│
├── internal
│ │
│ ├── gatos
│ │ ├── mascota.go
│ │ └── service.go
│ │
│ ├── alimentacion
│ │ ├── feeding.go
│ │ └── service.go
│ │
│ ├── limpieza
│ │ ├── cleaning.go
│ │ └── service.go
│ │
│ ├── interfaces
│ │ └── recordatorio.go
│ │
│ └── storage
│ └── json_storage.go
│
├── screenshots
│
├── README.md
│
└── go.mod
Decisiones de Diseño
Entidades

Se modelaron tres entidades principales:

Mascota
Feeding
Cleaning

Estas entidades representan los procesos fundamentales de PetNext: gestión de gatos, control de alimentación y registro de limpieza.

Cada entidad fue implementada mediante structs siguiendo el paradigma orientado a objetos utilizado por Go.

Encapsulación

Los atributos de las estructuras fueron declarados como privados para proteger el estado interno de los objetos.

Ejemplo:

type Mascota struct {
nombre string
edad int
activo bool
}

El acceso y modificación de los datos se realiza mediante getters y setters validados.

Constructores

Se implementaron constructores utilizando la convención New...() de Go.

Ejemplo:

func NewMascota(nombre string, edad int) (*Mascota, error)

Los constructores validan los datos antes de crear un objeto.

Receptores por Valor y por Puntero

Se utilizaron receptores por valor para operaciones de consulta:


func (m Mascota) Nombre() string

Se utilizaron receptores por puntero cuando el método modifica el estado interno:


func (m *Mascota) SetEdad(edad int) error

Esto evita copias innecesarias y permite modificar la estructura original.

Manejo de Errores

Se implementó manejo de errores utilizando el tipo error propio de Go.

Ejemplo:

if edad < 0 {
return errors.New("edad inválida")
}

Esto permite validar información antes de almacenarla.

Interfaces y Polimorfismo

Se implementó la interfaz:

type Recordatorio interface {
MostrarRecordatorio() string
}

La interfaz es implementada por:

Feeding
Cleaning

Esto permite aplicar polimorfismo y tratar diferentes tipos de registros mediante un comportamiento común.

Estructuras de Datos

Se utilizaron slices para almacenar colecciones dinámicas de mascotas y registros.

Ejemplo:

[]Mascota
[]Feeding
[]Cleaning

Se eligió esta estructura porque el sistema requiere agregar elementos dinámicamente y recorrerlos posteriormente para consultas e historial.

Evidencias

Las capturas del funcionamiento del sistema se encuentran en:

screenshots/
Documentación

La documentación del proyecto se encuentra en:

docs/informe_PetNext.pdf
Autor

Alan Guanoluisa
