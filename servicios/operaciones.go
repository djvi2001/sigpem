package servicios

import (
	"errors"
	"fmt"
	"sigpem/personal"
)

// Servicio representa una guardia o función operativa asignada a un efectivo.
type Servicio struct {
	idEfectivo      int
	puesto          string
	funcionAsignada string
}

// Getters de Servicio
func (s Servicio) GetIDEfectivo() int         { return s.idEfectivo }
func (s Servicio) GetPuesto() string          { return s.puesto }
func (s Servicio) GetFuncionAsignada() string { return s.funcionAsignada }

func (s Servicio) String() string {
	return fmt.Sprintf("Efectivo #%d | Puesto: %s | Función: %s", s.idEfectivo, s.puesto, s.funcionAsignada)
}

// GestorServicios administra las asignaciones operativas en un slice encapsulado.
type GestorServicios struct {
	asignaciones []Servicio
}

func NewGestorServicios() *GestorServicios {
	return &GestorServicios{
		asignaciones: []Servicio{},
	}
}

// AsignarServicio valida y registra un puesto y función para un efectivo.
func (g *GestorServicios) AsignarServicio(idEfectivo int, puesto, funcionAsignada string) (Servicio, error) {
	if idEfectivo <= 0 {
		return Servicio{}, errors.New("ID de efectivo inválido")
	}
	if puesto == "" || funcionAsignada == "" {
		return Servicio{}, errors.New("puesto y función asignada son obligatorios")
	}

	srv := Servicio{
		idEfectivo:      idEfectivo,
		puesto:          puesto,
		funcionAsignada: funcionAsignada,
	}
	g.asignaciones = append(g.asignaciones, srv)
	return srv, nil
}

// ConsultarServicios devuelve el historial de servicios de un efectivo específico.
func (g *GestorServicios) ConsultarServicios(idEfectivo int) []Servicio {
	var historial []Servicio
	for _, s := range g.asignaciones {
		if s.idEfectivo == idEfectivo {
			historial = append(historial, s)
		}
	}
	return historial
}

// FiltrarPorServicio cuenta cuántos efectivos están asignados a un puesto específico.
func (g *GestorServicios) FiltrarPorServicio(puestoBuscado string) int {
	contador := 0
	for _, s := range g.asignaciones {
		if s.puesto == puestoBuscado {
			contador++
		}
	}
	return contador
}

// Reportable es nuestra interfaz para generar distintos formatos de parte militar.
type Reportable interface {
	GenerarReporte(ef *personal.Efectivo, totalServicios int) string
}

// Implementación 1: ReporteConsola (formato rápido para pantalla operativa)
type ReporteConsola struct {
	Unidad string
}

func (r ReporteConsola) GenerarReporte(ef *personal.Efectivo, totalServicios int) string {
	return fmt.Sprintf("[PANTALLA - %s] %s %s | Sector: %s | Servicios asignados: %d",
		r.Unidad, ef.GetJerarquia(), ef.GetNombre(), ef.GetSector(), totalServicios)
}

// Implementación 2: ReporteOficialMilitar (formato formal de documento de comando)
type ReporteOficialMilitar struct {
	Comandante string
}

// Al mostrar los reportes de acuerdo a las dos implementaciones solucionamos a la vez una necesidad adminitrativa al momento de
// obtener reportes con distintos fines.
func (r ReporteOficialMilitar) GenerarReporte(ef *personal.Efectivo, totalServicios int) string {
	return fmt.Sprintf("=== PARTE OFICIAL DE COMANDO ===\nAutoriza: %s\nEfectivo: %s %s (ID: %d)\nSector actual: %s | Régimen: %s | Días libres: %d | Guardias: %d\n================================",
		r.Comandante, ef.GetJerarquia(), ef.GetNombre(), ef.GetID(),
		ef.GetSector(), ef.GetRegimen(), ef.GetDiasDisponibles(), totalServicios)
}
func ImprimirConPolimorfismo(rep Reportable, ef *personal.Efectivo, totalServicios int) {
	fmt.Println(rep.GenerarReporte(ef, totalServicios))
}
