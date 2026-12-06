package limpieza

// ServicioLimpieza administra los registros
// de limpieza de areneros.
type ServicioLimpieza struct {

	// registros almacena todos los registros
	// de limpieza realizados.
	registros []Cleaning
}

// NewServicioLimpieza crea un nuevo servicio
// de limpieza.
func NewServicioLimpieza() *ServicioLimpieza {

	return &ServicioLimpieza{
		registros: []Cleaning{},
	}
}

// RegistrarLimpieza crea y almacena
// un nuevo registro de limpieza.
func (s *ServicioLimpieza) RegistrarLimpieza(
	id int,
	litter string,
	catID int,
	notes string,
) error {

	registro, err := NewCleaning(
		id,
		litter,
		catID,
		notes,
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

// ListarLimpiezas devuelve todos los registros.
func (s *ServicioLimpieza) ListarLimpiezas() []Cleaning {

	return s.registros
}

