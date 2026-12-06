package gatos

import "errors"

// Mascota representa un gato registrado en el sistema.
type Mascota struct {
	nombre string
	edad   int
	activo bool
}

// NewMascota crea una nueva mascota validando que el
// nombre no este vacio y que la edad sea valida.
func NewMascota(
	nombre string,
	edad int,
) (*Mascota, error) {

	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacío")
	}

	if edad < 0 {
		return nil, errors.New("la edad no puede ser negativa")
	}

	return &Mascota{
		nombre: nombre,
		edad:   edad,
		activo: true,
	}, nil
}

// getters
// Nombre devuelve el nombre de la mascota
func (m Mascota) Nombre() string {
	return m.nombre
}

// Edad devuelve la edad de la mascota
func (m Mascota) Edad() int {
	return m.edad
}

// Activo indica si la mascota se encuentra activa
func (m Mascota) Activo() bool {
	return m.activo
}

// setters
// SetNombre utiliza un receptor puntero porque modifica
// el nombre almacenado en la estructura Mascota.
func (m *Mascota) SetNombre(nombre string) error {

	if nombre == "" {
		return errors.New("nombre inválido")
	}

	m.nombre = nombre
	return nil
}

// SetEdad utiliza un receptor puntero porque actualiza
// la edad de la mascota y modifica su estado interno.
func (m *Mascota) SetEdad(edad int) error {

	if edad < 0 {
		return errors.New("edad inválida")
	}

	m.edad = edad
	return nil
}

// Desactivar marca la mascota como inactiva.
func (m *Mascota) Desactivar() {
	m.activo = false
}
