package main

import (
	"bufio"
	"fmt"
	"os"
	"sigpem/novedades"
	"sigpem/permisos"
	"sigpem/personal"
	"sigpem/servicios"
	"strconv"
	"strings"
)

func main() {
	// Inicializamos los gestores de cada paquete
	gestorPers := personal.NewGestorPersonal()
	regNov := novedades.NewRegistroNovedades()
	ctrlPerm := permisos.NewControlPermisos()
	gestorServ := servicios.NewGestorServicios()

	// Precargamos datos base para que puedas hacer consultas inmediatas
	cargarDatosIniciales(gestorPers, regNov, ctrlPerm, gestorServ)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n==========================================================")
		fmt.Println("   SIGPEM - SISTEMA DE GESTIÓN DE PERSONAL MILITAR        ")
		fmt.Println("==========================================================")
		fmt.Println("  1. Consultar ficha completa de un efectivo (por ID)")
		fmt.Println("  2. Registrar nuevo efectivo")
		fmt.Println("  3. Actualizar sector de un efectivo")
		fmt.Println("  4. Filtrar efectivos por sector")
		fmt.Println("  5. Registrar novedad diaria a un efectivo")
		fmt.Println("  6. Asignar régimen de trabajo (21/7, 30/6, 15/5 o manual)")
		fmt.Println("  7. Solicitar permiso (descuenta días disponibles)")
		fmt.Println("  8. Asignar licencia anual (30 días)")
		fmt.Println("  9. Asignar servicio / guardia operativa")
		fmt.Println(" 10. Generar reporte polimórfico (Consola vs. Oficial)")
		fmt.Println("  0. Salir del sistema")
		fmt.Println("----------------------------------------------------------")
		opcion := leerTexto(scanner, "Seleccione una opción: ")

		switch opcion {
		case "1":
			id := leerEntero(scanner, "Ingrese el ID del efectivo (ej. 101, 102, 103): ")
			ef, err := gestorPers.BuscarPorID(id)
			if err != nil {
				fmt.Println("[Error]:", err)
				continue
			}

			fmt.Println("\n--- FICHA INTEGRAL DEL EFECTIVO ---")
			fmt.Printf("ID: %d | Grado y Nombre: %s %s\n", ef.GetID(), ef.GetJerarquia(), ef.GetNombre())
			fmt.Printf("Sector actual: %s | Régimen: %s | Días libres: %d\n",
				ef.GetSector(), ef.GetRegimen(), ef.GetDiasDisponibles())

			// Consultar sus novedades
			listaNov := regNov.ConsultarPorEfectivo(id)
			fmt.Printf("\nHistorial de Novedades (%d):\n", len(listaNov))
			if len(listaNov) == 0 {
				fmt.Println("  - Sin novedades registradas.")
			} else {
				for _, n := range listaNov {
					fmt.Println("  -", n)
				}
			}

			// Consultar sus servicios
			listaServ := gestorServ.ConsultarServicios(id)
			fmt.Printf("\nServicios / Guardias Asignadas (%d):\n", len(listaServ))
			if len(listaServ) == 0 {
				fmt.Println("  - Sin servicios asignados.")
			} else {
				for _, s := range listaServ {
					fmt.Println("  -", s)
				}
			}

		case "2":
			id := leerEntero(scanner, "Nuevo ID numérico: ")
			nombre := leerTexto(scanner, "Apellido y Nombre (ej. Cabo Vargas): ")
			jerarquia := leerTexto(scanner, "Grado/Jerarquía (ej. CBOP, SLDO, SGOS): ")
			sector := leerTexto(scanner, "Sector asignado (ej. CRS 4 - Etapa CDP): ")

			ef, err := gestorPers.RegistrarEfectivo(id, nombre, jerarquia, sector)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Printf("[OK] Registrado: %s %s (ID: %d) en %s\n",
					ef.GetJerarquia(), ef.GetNombre(), ef.GetID(), ef.GetSector())
			}

		case "3":
			id := leerEntero(scanner, "ID del efectivo a reubicar: ")
			nuevoSector := leerTexto(scanner, "Nuevo sector operativo: ")
			if err := gestorPers.ActualizarEstado(id, nuevoSector); err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK] Sector actualizado correctamente.")
			}

		case "4":
			sector := leerTexto(scanner, "Nombre exacto del sector a filtrar: ")
			encontrados := gestorPers.FiltrarPorSector(sector)
			fmt.Printf("\nEfectivos en '%s' (%d):\n", sector, len(encontrados))
			for _, ef := range encontrados {
				fmt.Printf("  - [ID %d] %s %s\n", ef.GetID(), ef.GetJerarquia(), ef.GetNombre())
			}

		case "5":
			id := leerEntero(scanner, "ID del efectivo: ")
			if _, err := gestorPers.BuscarPorID(id); err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			desc := leerTexto(scanner, "Descripción de la novedad (ej. S/N): ")
			fecha := leerTexto(scanner, "Fecha (YYYY-MM-DD): ")

			nov, err := regNov.RegistrarNovedad(id, desc, fecha)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK] Novedad guardada:", nov)
			}

		case "6":
			id := leerEntero(scanner, "ID del efectivo: ")
			ef, err := gestorPers.BuscarPorID(id)
			if err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			preset := leerTexto(scanner, "Régimen preset (21/7, 30/6, 15/5) o deje vacío para manual: ")
			manual := ""
			if preset == "" {
				manual = leerTexto(scanner, "Ingrese régimen manual (ej. 10/4): ")
			}
			msg, err := ctrlPerm.AsignarRegimenTrabajo(ef, preset, manual)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK]", msg)
			}

		case "7":
			id := leerEntero(scanner, "ID del efectivo: ")
			ef, err := gestorPers.BuscarPorID(id)
			if err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			fmt.Printf("Días libres actuales de %s: %d\n", ef.GetNombre(), ef.GetDiasDisponibles())
			dias := leerEntero(scanner, "Cantidad de días a solicitar: ")
			msg, err := ctrlPerm.SolicitarPermiso(ef, dias)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK]", msg)
			}

		case "8":
			id := leerEntero(scanner, "ID del efectivo: ")
			if _, err := gestorPers.BuscarPorID(id); err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			mes := leerTexto(scanner, "Mes de licencia (ej. Diciembre): ")
			dia := leerEntero(scanner, "Día de inicio (1-31): ")
			lic, err := ctrlPerm.AsignarLicencia(id, mes, dia)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK]", lic)
			}

		case "9":
			id := leerEntero(scanner, "ID del efectivo: ")
			if _, err := gestorPers.BuscarPorID(id); err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			puesto := leerTexto(scanner, "Puesto (ej. Etapa CDP, Prevención): ")
			funcion := leerTexto(scanner, "Función asignada (ej. Operador Comunicaciones): ")
			srv, err := gestorServ.AsignarServicio(id, puesto, funcion)
			if err != nil {
				fmt.Println("[Error controlado]:", err)
			} else {
				fmt.Println("[OK] Servicio asignado:", srv)
			}

		case "10":
			id := leerEntero(scanner, "ID del efectivo para generar reportes: ")
			ef, err := gestorPers.BuscarPorID(id)
			if err != nil {
				fmt.Println("[Error]:", err)
				continue
			}
			totalServ := len(gestorServ.ConsultarServicios(id))

			fmt.Println("\n--- POLIMORFISMO CON INTERFAZ REPORTABLE ---")
			rep1 := servicios.ReporteConsola{Unidad: "U.O. CENTURIÓN"}
			servicios.ImprimirConPolimorfismo(rep1, ef, totalServ)

			fmt.Println()
			rep2 := servicios.ReporteOficialMilitar{Comandante: "CRNL. Comandante de Unidad"}
			servicios.ImprimirConPolimorfismo(rep2, ef, totalServ)

		case "0":
			fmt.Println("Cerrando SIGPEM. ¡Buen servicio!")
			return

		default:
			fmt.Println("Opción no válida. Intente nuevamente.")
		}
	}
}

// Funciones auxiliares para lectura limpia desde teclado
func leerTexto(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func leerEntero(scanner *bufio.Scanner, prompt string) int {
	for {
		texto := leerTexto(scanner, prompt)
		num, err := strconv.Atoi(texto)
		if err == nil {
			return num
		}
		fmt.Println("Por favor, ingrese un número entero válido.")
	}
}

// cargarDatosIniciales puebla el sistema con 3 efectivos base para pruebas inmediatas
func cargarDatosIniciales(
	gp *personal.GestorPersonal,
	rn *novedades.RegistroNovedades,
	cp *permisos.ControlPermisos,
	gs *servicios.GestorServicios,
) {
	ef1, _ := gp.RegistrarEfectivo(101, "Cabo Pérez", "CBOP", "CRS 4 - Etapa CDP")
	cp.AsignarRegimenTrabajo(ef1, "21/7", "")
	rn.RegistrarNovedad(101, "S/N en relevo de guardia", "2026-12-02")
	gs.AsignarServicio(101, "Etapa CDP", "Operador de Comunicaciones")

	ef2, _ := gp.RegistrarEfectivo(102, "Soldado Gómez", "SLDO", "CRS 4 - Pabellón B")
	cp.AsignarRegimenTrabajo(ef2, "30/6", "")
	gs.AsignarServicio(102, "Pabellón B", "Seguridad Perimetral")

	ef3, _ := gp.RegistrarEfectivo(103, "Sargento Morales", "SGOS", "CRS 4 - Guardia Principal")
	cp.AsignarRegimenTrabajo(ef3, "15/5", "")
	rn.RegistrarNovedad(103, "Control de acceso vehicular sin novedad", "2026-12-02")
	gs.AsignarServicio(103, "Guardia Principal", "Comandante de Guardia")
}
