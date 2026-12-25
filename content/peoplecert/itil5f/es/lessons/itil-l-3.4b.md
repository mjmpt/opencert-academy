---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: es
title: "Actividades de operar, entregar y soportar"
summary: "Explique la operación, entrega y soporte de servicios después de la transición."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión del servicio eléctrico e hídrico durante semana de tormenta
Una empresa regional de aguas opera alertas de fugas, avisos SMS a residentes y despacho de cuadrillas de campo sobre una misma plataforma digital. Durante una semana de tormenta severa se triplica el tráfico de alertas: los servidores se mantienen en un 99,98 % de disponibilidad, pero dos colas descoordinadas envían partes duplicados a las cuadrillas y plantillas SMS ambiguas disparan una avalancha de llamadas repetidas. Explicar por qué un «panel de servidores 100 % en verde» coincidió con clientes indignados exige separar las actividades de **Operar**, **Entregar** y **Soportar**.
:::

## Trazar límites claros: Operar frente a Entregar frente a Soportar

Cuando un servicio supera Transición hacia uso en vivo, tres actividades operativas diferenciadas protegen el valor cada día. Cada actividad es dueña de un objeto distinto y de un conjunto distinto de medidas de desempeño:

| Actividad en vivo | Objeto del que responde | Pregunta central | Evidencia en semana de tormenta |
|---|---|---|---|
| **Operar** | Capacidades técnicas e infraestructura en ejecución | ¿Están los componentes disponibles, seguros, parcheados y dentro de capacidad? | Disponibilidad de plataforma 99,98 %, margen de capacidad en nube mantenido |
| **Entregar** | Traspaso continuo del resultado acordado a los consumidores | ¿Llegan resultados exactos a residentes y cuadrillas con limpieza y a tiempo? | **Falló**: dos colas solapadas despacharon trabajos duplicados; subieron visitas fallidas |
| **Soportar** | Restablecer y guiar a las personas cuando ocurren fallos o dudas | ¿Reciben información, asistencia y recuperación rápida residentes y personal afectados? | **Falló**: plantillas SMS vagas provocaron llamadas repetidas y largas esperas |

Observe por qué mezclar estas tres actividades oculta daños reales: celebrar paneles verdes de **Operar** (disponibilidad) enmascara flujos rotos de **Entregar** (partes duplicados) y comunicaciones débiles de **Soportar** (avisos confusos a residentes). Cada actividad exige también métricas propias para que la dirección vea las tres con nitidez en semanas normales y picos de tormenta:
- **Métricas de Operar**: Disponibilidad de infraestructura, margen de autoescalado en nube, cumplimiento de parches de seguridad y latencia de entrega en pasarela SMS externa.
- **Métricas de Entregar**: Tasa de reparación completa en primera visita, porcentaje de despachos sin partes duplicados y cumplimiento puntual de ventanas de aislamiento de fugas.
- **Métricas de Soportar**: Tiempo hasta la primera actualización clara al residente, tasa de abandono telefónico, volumen de llamadas repetidas por estado y tiempo medio para restablecer orientación al usuario.

Cuando los tres grupos de métricas figuran juntos en un mismo panel operativo, un gráfico verde de servidor nunca puede disfrazar despachos duplicados en campo ni una centralita desbordada.

## Convertir Soportar en sensor del ciclo de vida en lugar de sumidero de defectos

Los equipos de soporte escuchan la primera verdad honesta sobre cada producto y servicio. Si tendencias de incidentes, llamadas repetidas y soluciones alternativas de cuadrillas quedan atrapadas dentro de los KPI de atención, **Diseño** y **Construcción** vuelven a publicar exactamente los mismos defectos en la siguiente versión. Tratar Soportar como una cola pasiva de tickets obliga a los agentes a pedir disculpas más deprisa por el mismo SMS confuso en cada temporada de lluvias.

Las organizaciones maduras conectan una **ruta estructurada de retorno** desde Soportar hacia **Gestión de Problemas** y los backlogs de producto:
- Cuantifique temas recurrentes de soporte (por ejemplo, 420 llamadas repetidas ligadas a redacción ambigua de SMS y 68 despachos duplicados ligados a colas de entrada sin fusionar).
- Enrute causas raíz verificadas (las dos colas de despacho y las plantillas poco claras) directamente hacia ingeniería y diseño del servicio con evidencia real de tickets y códigos postales afectados.
- Empareje soluciones temporales (como deduplicación manual de despachos) con un propietario designado de corrección y un sprint objetivo para que parches temporales no se conviertan en esfuerzo operativo permanente.
- Mida cuántos defectos recurrentes de soporte se convierten realmente en soluciones definitivas para que los clientes sufran menos fallos en lugar de recibir disculpas más rápidas.

## Coordinar disparadores de modo pico en las tres actividades

Temporales severos, plazos fiscales y picos estacionales de comercio tensionan simultáneamente **Operar**, **Entregar** y **Soportar**. En lugar de improvisar en plena crisis, defina **disparadores de modo pico** preacordados que activen cambios coordinados en los tres frentes:

```text
Activador del modo tormenta de la empresa de agua (tasa de alertas > 2x la línea base):
- Operar: verificar la capacidad de autoescalado y el rendimiento de la pasarela SMS del proveedor
- Entregar: imponer una única cola consolidada de despacho de cuadrillas con una regla de deduplicación
- Soporte: activar plantillas SMS de tormenta en lenguaje sencillo (próximo paso + ETA) y rotación reforzada de llamadas
- Prueba: se mantiene la precisión de reparación en la primera visita; las llamadas repetidas de consulta de estado se reducen a la mitad
```

### Revisar la recuperación tras la tormenta en las tres actividades en vivo

Tras pasar la semana de tormenta, el propietario del servicio hídrico dirige una revisión de operaciones vivas de 45 minutos inspeccionando los tres pilares juntos antes de la siguiente alerta meteorológica:
1. **Comprobación de Operar**: Confirme que el autoescalado absorbió un volumen triple de alertas sin limitación de pasarela ni bloqueos de base de datos.
2. **Comprobación de Entregar**: Audite registros de despacho de campo para demostrar que la regla de deduplicación eliminó envíos duplicados y preservó la reparación en primera visita.
3. **Comprobación de Soportar y retorno**: Confirme que las llamadas repetidas de consulta bajaron tras cambiar a plantillas claras con hora estimada, y verifique que ambos tickets de causa raíz entraron en el backlog de ingeniería con fechas objetivo.

### Evitar que soluciones temporales operativas se conviertan en carga permanente

Durante una semana de tormenta, los supervisores de despacho suelen sobrevivir ejecutando deduplicación manual en hojas de cálculo cada dos horas para impedir que dos cuadrillas acudan a la misma tubería rota. Esa solución temporal protege a los vecinos el martes, pero se convierte en deuda organizativa peligrosa si queda intacta tras escampar.

En una operación en vivo saludable, cada solución temporal activa tres acciones de seguimiento dentro de Soportar y Gestión de Problemas:
1. **Documentar claramente el error conocido**: Publique los pasos temporales de deduplicación y la firma de síntomas en la base de conocimiento de soporte para que cada turno actúe de forma coherente mientras se construye la solución.
2. **Cuantificar el coste laboral oculto**: Registre cuántas horas de supervisor y retrasos de despacho consumió la solución alternativa durante la semana para que los propietarios de producto prioricen con rigor la fusión de colas frente a nuevas funciones.
3. **Verificar el cierre definitivo en uso vivo**: Cuando ingeniería fusione ambas colas de despacho, audite la siguiente alerta de lluvias intensas para confirmar que los duplicados caen a cero, compruebe con las cuadrillas un enrutamiento único exacto y retire formalmente la hoja manual de las listas de turno.

### Diferenciar opciones similares del examen en itil-3.4b

Las preguntas sobre Operar, Entregar y Soportar evalúan si usted separa la salud técnica del traspaso de resultados y de la recuperación humana:
- Asigne salud de infraestructura, capacidad, parcheo y supervisión de seguridad a **Operar**, traspaso exacto y puntual de resultados al consumidor a **Entregar**, y restablecimiento/guía de personas afectadas a **Soportar**.
- Rechace opciones que den por exitoso un servicio únicamente porque la disponibilidad de **Operar** es del 99,98 % mientras fallan los resultados de **Entregar** o se desbordan las colas de **Soportar**.
- Prefiera opciones que conecten incidentes recurrentes y soluciones alternativas de **Soportar** hacia **Gestión de Problemas** y backlogs de **Diseño/Construcción** bajo un único Propietario del servicio responsable.

:::predict Anticipe antes de comprobar: durante un corte por tormenta invernal, los ingenieros restauran la base de datos de respaldo en 20 minutos, pero la satisfacción del cliente cae en picado porque los residentes no recibieron actualizaciones durante dos horas y colapsaron la línea telefónica. ¿Qué dos actividades en vivo divergieron?
**Operar** tuvo éxito rápido (restauración técnica en 20 minutos), mientras que **Soportar** (y la comunicación al consumidor) falló al no orientar a las personas afectadas durante la recuperación. En ITIL, restablecer componentes técnicos y apoyar a las personas afectadas son deberes diferenciados que deben ejecutarse juntos.
:::

:::warning Antipatrones en operación en vivo
- **Informar disponibilidad de servidores como éxito total del servicio**: los clientes experimentan visitas completadas y avisos claros, no gráficos verdes de CPU.
- **Medir actividad intensa como entrega**: despachar partes duplicados infla el volumen de actividad mientras degrada los resultados reales.
- **Corregir causas técnicas sin actualizar la comunicación de soporte**: plantillas claras para residentes preservan la confianza mientras las cuadrillas siguen en ruta.
- **Tratar Soportar como un callejón sin salida de tickets**: incidentes recurrentes y soluciones alternativas deben alimentar Gestión de Problemas y backlogs de Diseño.
:::

:::exam-lens Puntos de control de servicio en vivo del objetivo itil-3.4 de ITIL Foundation (Version 5)
- Separe **Operar** (salud y capacidad de ejecución técnica), **Entregar** (traspaso exacto y puntual del resultado al consumidor) y **Soportar** (restaurar y guiar a personas ante incidentes y solicitudes).
- Juzgue **Entregar** por exactitud y puntualidad del resultado para el consumidor, nunca por volumen interno de actividad ni disponibilidad aislada de servidor.
- Enrute tendencias recurrentes de **Soportar** y soluciones temporales hacia **Gestión de Problemas** y backlogs de **Diseño/Construcción** como entrada continua del ciclo de vida.
:::
