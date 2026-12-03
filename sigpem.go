package main

import (
	"fmt"
	"sigpem/novedades"
	"sigpem/permisos"
	"sigpem/personal"
	"sigpem/servicios"
)

func main() {
	fmt.Println("°========================================================°")
	fmt.Println("   SISTEMA DE GESTIÓN DE PERSONAL MILITAR (SIGPEM)        ")
	fmt.Println("°========================================================°")

	// Inicializamos los gestores (objetos administradores de cada módulo)
	gestorPers := personal.NewGestorPersonal()
	regNov := novedades.NewRegistroNovedades()
	ctrlPerm := permisos.NewControlPermisos()
	gestorServ := servicios.NewGestorServicios()

	// 1. MÓDULO PERSONAL: Registro de efectivos
	fmt.Println("\n--- 1. REGISTRO DE PERSONAL ---")
	ef1, err := gestorPers.RegistrarEfectivo(101, "Cabo Pérez", "CBOP", "CRS 4 - Etapa CDP")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Registrado: %s %s (ID: %d, Sector: %s)\n", ef1.GetJerarquia(), ef1.GetNombre(), ef1.GetID(), ef1.GetSector())
	}

	ef2, _ := gestorPers.RegistrarEfectivo(102, "Soldado Gómez", "SLDO", "CRS 4 - Pabellón B")
	fmt.Printf("Registrado: %s %s (ID: %d, Sector: %s)\n", ef2.GetJerarquia(), ef2.GetNombre(), ef2.GetID(), ef2.GetSector())

	// Demostración de manejo de errores: intentar registrar un ID duplicado
	_, errDuplicado := gestorPers.RegistrarEfectivo(101, "Duplicado", "SLDO", "Norte")
	if errDuplicado != nil {
		fmt.Println("[Control de Error OK]:", errDuplicado)
	}

	// Actualizar estado
	if err := gestorPers.ActualizarEstado(101, "CRS 4 - Guardia Principal"); err == nil {
		fmt.Println("Sector actualizado de Cabo Pérez ->", ef1.GetSector())
	}

	// 2. MÓDULO NOVEDADES: Partes diarios y filtrado por sector
	fmt.Println("\n--- 2. CONTROL DE NOVEDADES ---")
	nov, err := regNov.RegistrarNovedad(101, "S/N en relevo de guardia", "2026-12-02")
	if err == nil {
		fmt.Println("Novedad registrada:", nov)
	}

	enGuardia := gestorPers.FiltrarPorSector("CRS 4 - Guardia Principal")
	fmt.Printf("Efectivos filtrados en 'CRS 4 - Guardia Principal': %d\n", len(enGuardia))

	// 3. MÓDULO PERMISOS Y VACACIONES: Regímenes, permisos y licencias
	fmt.Println("\n--- 3. PERMISOS Y LICENCIAS ---")
	msgReg, err := ctrlPerm.AsignarRegimenTrabajo(ef1, "21/7", "")
	if err == nil {
		fmt.Println(msgReg)
	}

	// Solicitar permiso válido (tiene 7 días, pide 3)
	msgPerm, err := ctrlPerm.SolicitarPermiso(ef1, 3)
	if err == nil {
		fmt.Println(msgPerm)
	}

	// Demostración de manejo de errores: pedir más días de los disponibles
	_, errPermiso := ctrlPerm.SolicitarPermiso(ef1, 10)
	if errPermiso != nil {
		fmt.Println("[Control de Error OK]:", errPermiso)
	}

	lic, err := ctrlPerm.AsignarLicencia(101, "Diciembre", 15)
	if err == nil {
		fmt.Println("Licencia asignada:", lic)
	}

	// 4. MÓDULO SERVICIOS Y POLIMORFISMO CON INTERFACES
	fmt.Println("\n--- 4. SERVICIOS Y POLIMORFISMO (INTERFAZ REPORTABLE) ---")
	srv1, _ := gestorServ.AsignarServicio(101, "Etapa CDP", "Operador de Comunicaciones")
	srv2, _ := gestorServ.AsignarServicio(101, "Prevención", "Comandante de Guardia")
	fmt.Println("Servicio 1:", srv1)
	fmt.Println("Servicio 2:", srv2)
	fmt.Printf("Total efectivos en puesto 'Etapa CDP': %d\n", gestorServ.FiltrarPorServicio("Etapa CDP"))

	// Uso de la INTERFAZ Reportable con DOS IMPLEMENTACIONES distintas:
	totalServEf1 := len(gestorServ.ConsultarServicios(101))
	fmt.Println("\n-> Implementación 1 (ReporteConsola):")
	repConsola := servicios.ReporteConsola{Unidad: "U.O. CENTURIÓN"}
	servicios.ImprimirConPolimorfismo(repConsola, ef1, totalServEf1)

	fmt.Println("\n-> Implementación 2 (ReporteOficialMilitar):")
	repOficial := servicios.ReporteOficialMilitar{Comandante: "CRNL. Comandante de Unidad"}
	servicios.ImprimirConPolimorfismo(repOficial, ef1, totalServEf1)
}
