package alimentacion

// ServicioAlimentacion administra los registros
// de alimentación de las mascotas.
type ServicioAlimentacion struct {

	// registros almacena todos los registros
	// de alimentación realizados.
	registros []Feeding
}

// NewServicioAlimentacion crea un nuevo servicio
// de alimentación.
func NewServicioAlimentacion() *ServicioAlimentacion {

	return &ServicioAlimentacion{
		registros: []Feeding{},
	}
}

// RegistrarAlimentacion crea y almacena
// un nuevo registro de alimentación.
func (s *ServicioAlimentacion) RegistrarAlimentacion(
	id int,
	catID int,
	food string,
	quantity float64,
) error {

	registro, err := NewFeeding(
		id,
		catID,
		food,
		quantity,
	)

	if err != nil {
		return err
	}

	s.registros = append(
		s.registros,
		*registro,
	)

	return nil
}

// ListarAlimentaciones devuelve todos los registros.
func (s *ServicioAlimentacion) ListarAlimentaciones() []Feeding {

	return s.registros
}
