# SIGPEM — Sistema de Gestión de Personal Militar

**Autor:** Emerson Villegas  
**Asignatura:** Programación Orientada a Objetos (UIDE)  
**Repositorio:** https://github.com/djvi2001/sigpem  

---

## 1. Descripción General y Arquitectura
**SIGPEM** es un sistema desarrollado en **Go (Golang)** diseñado para optimizar el control administrativo y operativo del talento humano en una unidad militar.

El desarrollo materializa la arquitectura modular planificada en cuatro paquetes independientes:
* `personal/`: Registro de efectivos, búsqueda por ID, actualización de sector y filtrado operativo.
* `novedades/`: Control de partes diarios e historial por efectivo.
* `permisos/`: Evaluación de disponibilidad, asignación de regímenes (`21/7`, `30/6`, `15/5` o manual) y licencias de 30 días.
* `servicios/`: Asignación de guardias/funciones, conteo por puesto y generación de reportes polimórficos.
* `sigpem.go` (`package main`): Orquestador principal que integra los módulos y valida el manejo de errores.
---

## 2. Decisiones de Diseño y Sustento Técnico

### A. Composición (Incrustación) frente a Herencia
* **Decisión:** Se creó la estructura `DatosBase` (`id`, `nombre`) y se incrustó dentro de `Efectivo` en el paquete `personal`.
* **Justificación y posición:** Dado que Go no soporta herencia clásica, la composición mediante incrustación permite reutilizar atributos y métodos (`GetID()`, `GetNombre()`) sin crear jerarquías rígidas, manteniendo un diseño modular y fácil de extender.

### B. Selección de Estructuras de Datos (`maps` vs. `slices`)
* **Decisión:** Se utilizó `map[int]*Efectivo` en `GestorPersonal` y `slices` (`[]Novedad`, `[]Licencia`, `[]Servicio`) en los módulos de historial.
* **Justificación y límites:** El `map` garantiza búsquedas por ID en tiempo constante $O(1)$ y evita registros duplicados, mientras que los `slices` preservan el orden cronológico de los partes diarios y servicios. **Límite reconocido:** Al operar en memoria RAM, los datos no persisten al finalizar la ejecución; como mejora futura se prevé acoplar persistencia en archivos JSON o base de datos relacional.

### C. Encapsulación (Getters y Setters)
* **Decisión:** Todos los atributos internos de las entidades (`id`, `nombre`, `sector`, `diasDisponibles`, `regimen`, `puesto`) se declararon con inicial minúscula para restringir su visibilidad al paquete donde nacen.
* **Justificación:** La exposición controlada mediante **Getters** (`GetSector()`, `GetDiasDisponibles()`) y **Setters** con validación (`SetSector()`, `SetRegimenYDias()`) impide estados inconsistentes (como sectores vacíos o saldos negativos de días libres) desde el paquete `main` u otros módulos.

### D. Manejo de Errores
* **Decisión:** Se adoptó el patrón explícito `(resultado, error)` de Go en constructores (`NewEfectivo`) y operaciones críticas (`RegistrarEfectivo`, `SolicitarPermiso`, `AsignarLicencia`).
* **Justificación:** En lugar de interrumpir la ejecución con `panic`, el sistema captura anomalías operativas (IDs duplicados, fechas fuera de rango o solicitudes de permiso que exceden los días disponibles) y devuelve mensajes descriptivos para su control en consola.

### E. Interfaces y Polimorfismo
* **Decisión:** En `servicios/operaciones.go` se definió la interfaz `Reportable` con el método `GenerarReporte(ef *personal.Efectivo, totalServicios int) string`, implementada por dos estructuras: `ReporteConsola` y `ReporteOficialMilitar`.
* **Justificación:** Permite que la función `ImprimirConPolimorfismo` procese distintos formatos de salida (parte rápido en pantalla frente a parte formal de comando) sin acoplarse a un tipo concreto, demostrando polimorfismo implícito en Go.

---

## 3. Conclusiones y Logros del Avance
* **Logro principal:** Se transformó el diseño teórico de la primera fase en un sistema funcional, compilable y modularizado que cubre los cuatro procesos centrales de administración de personal militar.
* La separación por paquetes y el uso de interfaces facilitan escalar el sistema (por ejemplo, añadiendo exportación a PDF/CSV o persistencia en base de datos) sin reescribir la lógica  existente.

---

## 4. Instrucciones de Ejecución
Desde la raíz del proyecto en la terminal:
```bash
go run .