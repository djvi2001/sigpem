package novedades

import (
	"errors"
	"fmt"
)

// Novedad representa un parte diario encapsulado.
type Novedad struct {
	idEfectivo  int
	descripcion string
	fecha       string
}

// Getters de Novedad
func (n Novedad) GetIDEfectivo() int     { return n.idEfectivo }
func (n Novedad) GetDescripcion() string { return n.descripcion }
func (n Novedad) GetFecha() string       { return n.fecha }

// RegistroNovedades gestiona el historial mediante un slice encapsulado.
type RegistroNovedades struct {
	historial []Novedad
}

func NewRegistroNovedades() *RegistroNovedades {
	return &RegistroNovedades{
		historial: []Novedad{},
	}
}

// RegistrarNovedad valida los datos y agrega la novedad al slice.
func (r *RegistroNovedades) RegistrarNovedad(idEfectivo int, descripcion, fecha string) (Novedad, error) {
	if idEfectivo <= 0 {
		return Novedad{}, errors.New("ID de efectivo inválido para novedad")
	}
	if descripcion == "" || fecha == "" {
		return Novedad{}, errors.New("la descripción y la fecha son obligatorias")
	}

	nov := Novedad{
		idEfectivo:  idEfectivo,
		descripcion: descripcion,
		fecha:       fecha,
	}
	r.historial = append(r.historial, nov)
	return nov, nil
}

// ConsultarPorEfectivo devuelve todas las novedades de un militar.
func (r *RegistroNovedades) ConsultarPorEfectivo(idEfectivo int) []Novedad {
	var resultado []Novedad
	for _, n := range r.historial {
		if n.idEfectivo == idEfectivo {
			resultado = append(resultado, n)
		}
	}
	return resultado
}

// FormatearNovedad devuelve una cadena legible de la novedad.
func (n Novedad) String() string {
	return fmt.Sprintf("[%s] Efectivo #%d -> %s", n.fecha, n.idEfectivo, n.descripcion)
}
