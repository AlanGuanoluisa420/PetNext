package gatos

// ServicioGatos administra las mascotas registradas.
type ServicioGatos struct {
	// mascotas almacena todas las mascotas registradas.
	mascotas []Mascota
}
// NewServicioGatos crea un nuevo servicio de mascotas.
func NewServicioGatos() *ServicioGatos {

	return &ServicioGatos{
		mascotas: []Mascota{},
	}
}
// RegistrarMascota crea y almacena una nueva mascota.
func (s *ServicioGatos) RegistrarMascota(
	nombre string,
	edad int,
) error {

	mascota, err := NewMascota(
		nombre,
		edad,
	)

	if err != nil {
		return err
	}

	s.mascotas = append(
		s.mascotas,
		*mascota,
	)

	return nil
}
// ListarMascotas devuelve todas las mascotas registradas.
func (s *ServicioGatos) ListarMascotas() []Mascota {

	return s.mascotas
}
