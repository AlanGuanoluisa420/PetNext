package alimentacion
import (
	"errors"
	"fmt"
	"time"
)

// Feeding representa un registro de alimentación.
type Feeding struct {
	id       int
	catID    int
	food     string
	quantity float64
	date     time.Time
}

// NewFeeding crea un nuevo registro de alimentación.
func NewFeeding(
	id int,
	catID int,
	food string,
	quantity float64,
) (*Feeding, error) {

	if catID <= 0 {
		return nil, errors.New("id de mascota inválido")
	}

	if food == "" {
		return nil, errors.New("el alimento no puede estar vacío")
	}

	if quantity <= 0 {
		return nil, errors.New("la cantidad debe ser mayor que cero")
	}

	return &Feeding{
		id:       id,
		catID:    catID,
		food:     food,
		quantity: quantity,
		date:     time.Now(),
	}, nil
}
// getters
// ID devuelve el identificador del registro.
func (f Feeding) ID() int {
	return f.id
}

// CatID devuelve el identificador de la mascota.
func (f Feeding) CatID() int {
	return f.catID
}

// Food devuelve el alimento registrado.
func (f Feeding) Food() string {
	return f.food
}

// Quantity devuelve la cantidad de alimento en gramos.
func (f Feeding) Quantity() float64 {
	return f.quantity
}

// Date devuelve la fecha del registro.
func (f Feeding) Date() time.Time {
	return f.date
}
// setters
// SetFood utiliza un receptor puntero porque modifica
// el alimento almacenado en el registro.
func (f *Feeding) SetFood(food string) error {
if food == "" {
return errors.New("el alimento no puede estar vacío")
}
f.food = food
return nil
}
// SetQuantity utiliza un receptor puntero porque modifica
// la cantidad registrada de alimento.
func (f *Feeding) SetQuantity(quantity float64) error {

	if quantity <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}

	f.quantity = quantity
	return nil
}

// ActualizarFecha actualiza la fecha del registro
// con la fecha y hora actuales.
func (f *Feeding) ActualizarFecha() {
	f.date = time.Now()
}
// interfaz 
// MostrarRecordatorio genera un mensaje relacionado
// con el registro de alimentación.
func (f Feeding) MostrarRecordatorio() string {

	return fmt.Sprintf(
		"Recordatorio: alimentar a la mascota %d con %s (%.2f g)",
		f.catID,
		f.food,
		f.quantity,
	)
}