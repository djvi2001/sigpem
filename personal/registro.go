package personal

import (
	"errors"
	"fmt"
)

type DatosBase struct {
	id     int
	nombre string
}

func (d DatosBase) GetID() int        { return d.id }
func (d DatosBase) GetNombre() string { return d.nombre }

// Efectivo representa a un militar en el sistema, incrustando DatosBase.
type Efectivo struct {
	DatosBase       // Incrustación: hereda id, nombre, GetID() y GetNombre()
	jerarquia       string
	sector          string
	regimen         string
	diasDisponibles int
}

// NewEfectivo es el que valida datos y retorna error si algo falla.
func NewEfectivo(id int, nombre, jerarquia, sector string) (*Efectivo, error) {
	if id <= 0 {
		return nil, errors.New("el ID debe ser un número positivo")
	}
	if nombre == "" || jerarquia == "" || sector == "" {
		return nil, errors.New("nombre, jerarquía y sector son obligatorios")
	}

	return &Efectivo{
		DatosBase:       DatosBase{id: id, nombre: nombre},
		jerarquia:       jerarquia,
		sector:          sector,
		regimen:         "Sin asignar",
		diasDisponibles: 15,
	}, nil
}
func (e *Efectivo) GetJerarquia() string    { return e.jerarquia }
func (e *Efectivo) GetSector() string       { return e.sector }
func (e *Efectivo) GetRegimen() string      { return e.regimen }
func (e *Efectivo) GetDiasDisponibles() int { return e.diasDisponibles }

// SetSector (ActualizarEstado) modifica el sector validando que no esté vacío.
func (e *Efectivo) SetSector(nuevoSector string) error {
	if nuevoSector == "" {
		return errors.New("el nuevo sector no puede estar vacío")
	}
	e.sector = nuevoSector
	return nil
}

// SetRegimenYDias permite actualizar el régimen y los días disponibles con validación.
func (e *Efectivo) SetRegimenYDias(regimen string, dias int) error {
	if dias < 0 {
		return errors.New("los días disponibles no pueden ser negativos")
	}
	e.regimen = regimen
	e.diasDisponibles = dias
	return nil
}

// GestorPersonal administra los efectivos usando un map (búsqueda O(1) por ID).
type GestorPersonal struct {
	efectivos map[int]*Efectivo
}

func NewGestorPersonal() *GestorPersonal {
	return &GestorPersonal{
		efectivos: make(map[int]*Efectivo),
	}
}

// RegistrarEfectivo crea y guarda un efectivo, devolviendo error si el ID esta repetido.
func (g *GestorPersonal) RegistrarEfectivo(id int, nombre, jerarquia, sector string) (*Efectivo, error) {
	if _, existe := g.efectivos[id]; existe {
		return nil, fmt.Errorf("ya existe un efectivo con ID %d", id)
	}
	ef, err := NewEfectivo(id, nombre, jerarquia, sector)
	if err != nil {
		return nil, err
	}
	g.efectivos[id] = ef
	return ef, nil
}

// BuscarPorID retorna el efectivo o un error si no está registrado.
func (g *GestorPersonal) BuscarPorID(id int) (*Efectivo, error) {
	ef, existe := g.efectivos[id]
	if !existe {
		return nil, fmt.Errorf("efectivo con ID %d no encontrado", id)
	}
	return ef, nil
}

// ActualizarEstado cambia el sector operativo de un efectivo existente.
func (g *GestorPersonal) ActualizarEstado(id int, nuevoSector string) error {
	ef, err := g.BuscarPorID(id)
	if err != nil {
		return err
	}
	return ef.SetSector(nuevoSector)
}

// FiltrarPorSector devuelve un slice con los efectivos de un sector específico.
func (g *GestorPersonal) FiltrarPorSector(sectorBuscado string) []*Efectivo {
	var filtrados []*Efectivo
	for _, ef := range g.efectivos {
		if ef.GetSector() == sectorBuscado {
			filtrados = append(filtrados, ef)
		}
	}
	return filtrados
}
