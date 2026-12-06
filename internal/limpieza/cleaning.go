package limpieza
import (
	"errors"
	"fmt"
	"time"
)

// Cleaning representa un registro de limpieza de arenero.
type Cleaning struct {
	id      int
	litter  string
	catID   int
	date    time.Time
	notes   string
}

// NewCleaning crea un nuevo registro de limpieza
// validando los datos de etrada. 
func NewCleaning(
	id int,
	litter string,
	catID int,
	notes string,
) (*Cleaning, error) {

	if catID <= 0 {
		return nil, errors.New("id de mascota inválido")
	}

	if litter == "" {
		return nil, errors.New("el identificador del arenero no puede estar vacío")
	}

	return &Cleaning{
		id:     id,
		litter: litter,
		catID:  catID,
		date:   time.Now(),
		notes:  notes,
	}, nil
}
// getters 
// ID devuelve el identificador del registro.
func (c Cleaning) ID() int {
	return c.id
}

// Litter devuelve el identificador del arenero.
func (c Cleaning) Litter() string {
	return c.litter
}

// CatID devuelve el identificador de la mascota.
func (c Cleaning) CatID() int {
	return c.catID
}

// Date devuelve la fecha del registro.
func (c Cleaning) Date() time.Time {
	return c.date
}

// Notes devuelve las observaciones registradas.
func (c Cleaning) Notes() string {
	return c.notes
}
// setters
// SetLitter utiliza un receptor puntero porque modifica
// el identificador del arenero.
func (c *Cleaning) SetLitter(litter string) error {

	if litter == "" {
		return errors.New("el identificador del arenero no puede estar vacío")
	}

	c.litter = litter
	return nil
}
// SetNotes utiliza un receptor puntero porque modifica
// las observaciones registradas.
func (c *Cleaning) SetNotes(notes string) {
	c.notes = notes
}
// ActualizarFecha actualiza la fecha del registro
// con la fecha y hora actuales.
func (c *Cleaning) ActualizarFecha() {
	c.date = time.Now()
}
//interfaces 
// MostrarRecordatorio genera un mensaje relacionado
// con la limpieza del arenero.
func (c Cleaning) MostrarRecordatorio() string {

	return fmt.Sprintf(
		"Recordatorio: limpiar el arenero %s de la mascota %d",
		c.litter,
		c.catID,
	)
}