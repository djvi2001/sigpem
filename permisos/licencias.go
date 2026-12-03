package permisos

import (
	"errors"
	"fmt"
	"sigpem/personal"
)

// Licencia representa un período de 30 días asignado a un efectivo.
type Licencia struct {
	idEfectivo int
	mes        string
	diaInicio  int
	duracion   int
}

func (l Licencia) String() string {
	return fmt.Sprintf("Licencia de %d días para Efectivo #%d | Inicio: %d de %s",
		l.duracion, l.idEfectivo, l.diaInicio, l.mes)
}

// ControlPermisos gestiona regímenes, permisos y licencias.
type ControlPermisos struct {
	licencias []Licencia
}

func NewControlPermisos() *ControlPermisos {
	return &ControlPermisos{
		licencias: []Licencia{},
	}
}

// AsignarRegimenTrabajo asigna un régimen preset ("21/7", "30/6", "15/5") o uno manual,(dias de trabajo/dias de descanso)
// Aplica manejo de errores si ambos están vacíos o el preset no es válido.
func (c *ControlPermisos) AsignarRegimenTrabajo(ef *personal.Efectivo, regimenPreset, regimenManual string) (string, error) {
	if ef == nil {
		return "", errors.New("efectivo inválido o nulo")
	}

	regimenFinal := regimenPreset
	diasPorRegimen := 0

	if regimenPreset != "" {
		switch regimenPreset {
		case "21/7":
			diasPorRegimen = 7
		case "30/6":
			diasPorRegimen = 6
		case "15/5":
			diasPorRegimen = 5
		default:
			return "", fmt.Errorf("régimen preset '%s' no reconocido (use 21/7, 30/6 o 15/5)", regimenPreset)
		}
	} else if regimenManual != "" {
		regimenFinal = regimenManual
		diasPorRegimen = 5 // Días base para régimen personalizado
	} else {
		return "", errors.New("debe especificar un régimen preset o uno manual")
	}

	if err := ef.SetRegimenYDias(regimenFinal, diasPorRegimen); err != nil {
		return "", err
	}

	return fmt.Sprintf("Régimen '%s' (%d días libres) asignado a %s %s",
		regimenFinal, diasPorRegimen, ef.GetJerarquia(), ef.GetNombre()), nil
}

// SolicitarPermiso evalúa si el efectivo tiene días disponibles y descuenta los solicitados.
func (c *ControlPermisos) SolicitarPermiso(ef *personal.Efectivo, diasSolicitados int) (string, error) {
	if ef == nil {
		return "", errors.New("efectivo inválido")
	}
	if diasSolicitados <= 0 {
		return "", errors.New("los días solicitados deben ser mayores a 0")
	}
	if diasSolicitados > ef.GetDiasDisponibles() {
		return "", fmt.Errorf("permiso denegado: %s solicita %d días pero solo tiene %d disponibles",
			ef.GetNombre(), diasSolicitados, ef.GetDiasDisponibles())
	}

	restantes := ef.GetDiasDisponibles() - diasSolicitados
	if err := ef.SetRegimenYDias(ef.GetRegimen(), restantes); err != nil {
		return "", err
	}

	return fmt.Sprintf("Permiso aprobado por %d días para %s. Días restantes: %d",
		diasSolicitados, ef.GetNombre(), restantes), nil
}

// AsignarLicencia registra una licencia anual de 30 días validando el mes y día de inicio.
func (c *ControlPermisos) AsignarLicencia(idEfectivo int, mes string, diaInicio int) (Licencia, error) {
	if idEfectivo <= 0 {
		return Licencia{}, errors.New("ID de efectivo inválido")
	}
	if mes == "" {
		return Licencia{}, errors.New("el mes de inicio es obligatorio")
	}
	if diaInicio < 1 || diaInicio > 31 {
		return Licencia{}, errors.New("el día de inicio debe estar entre 1 y 31")
	}

	lic := Licencia{
		idEfectivo: idEfectivo,
		mes:        mes,
		diaInicio:  diaInicio,
		duracion:   30,
	}
	c.licencias = append(c.licencias, lic)
	return lic, nil
}
