---
id: sscp-l-1.5
exam: isc2-sscp
lang: es
title: "Ciclo de vida de gestión de activos para hardware, software y datos"
summary: "['Los registros de activos conectan cada elemento con una persona responsable, una ubicación, un valor y un estado de ciclo de vida.', 'El descubrimiento encuentra dispositivos desconocidos, mientras la clasificación marca qué datos deben protegerse.', 'Las etapas del ciclo de vida van desde la adquisición y la entrega, pasando por el mantenimiento, hasta la eliminación verificada.', 'Los activos de software necesitan el estado de licencia y parches, no solo un nombre en una hoja de cálculo.', 'La eliminación debe retirar datos y derechos de acceso, con un certificado o registro como evidencia.']"
---

## Escenario

Durante una revisión de seguros, una empresa de logística no puede decir cuántos portátiles existen, qué versiones de software se ejecutan en ellos ni adónde fueron a parar tres servidores retirados tras su sustitución. Finanzas tiene registros de compra, TI tiene una hoja de cálculo parcial y el almacén tiene una jaula de discos viejos sin etiquetas. La aseguradora pide un único inventario fiable antes de la renovación. Esta lección cubre la disciplina de ciclo de vida que produce ese inventario: registre lo que existe, clasifique los datos que contiene, manténgalo durante su uso y elimínelo con evidencia.

## Lo que necesita saber

### El registro de activos como sistema de referencia

Un registro de activos es la lista autorizada que conecta cada dispositivo físico, producto de software y conjunto de datos con una persona responsable, una ubicación, una persona usuaria cuando corresponda y un estado de ciclo de vida. Las filas de hardware llevan números de serie, modelo, fecha de compra, estado de garantía y custodio asignado. Las filas de software llevan producto, versión, derecho de licencia, número de instalaciones y estado de soporte. Las filas de datos llevan clasificación, responsable, ubicación y regla de retención. El registro debe conciliarse con las compras de finanzas, el descubrimiento de red y las comprobaciones físicas puntuales, porque cada fuente por sí sola deja fuera elementos. Finanzas sabe qué se compró pero no qué llegó. El descubrimiento ve lo conectado pero no lo apagado y almacenado. Un recorrido por el edificio encuentra la jaula de discos viejos que ningún sistema reportó. Las reuniones de conciliación que comparan las tres visiones son donde aparecen los activos desconocidos. Los enunciados de examen suelen describir una sola visión y preguntar qué falta. La respuesta es la otra visión más la conciliación, a cargo de un custodio nombrado.

### Clasificación y manejo por valor

No todo activo merece el mismo esfuerzo. La clasificación ordena activos y datos por sensibilidad y valor comercial para que los controles correspondan a la importancia. El contenido web público, los procedimientos internos, los registros confidenciales de clientes y los datos personales regulados atraen cada uno reglas distintas de manejo para almacenamiento, copia, transporte y eliminación. Las etiquetas viajan con el activo: un portátil con registros de clientes hereda deberes más estrictos de cifrado, copia de seguridad y eliminación que una máquina de sala de capacitación. La clasificación también orienta la prioridad durante incidentes y parcheo. Los servidores con datos regulados reciben parches primero y la monitorización más cercana. Un fallo habitual es clasificar archivos pero no el hardware ni las cuentas que los guardan, lo cual deja el registro incapaz de responder dónde viven los datos confidenciales. Otro fallo es una clasificación sin persona responsable que la revise, de modo que datos ayer sensibles quedan bloqueados para siempre mientras datos nuevos sensibles permanecen sin etiquetar. Asigne responsables, revise las etiquetas cuando los datos cambien de propósito y vincule cada etiqueta con reglas concretas de manejo.

### Etapas del ciclo de vida desde la llegada hasta la eliminación

Los activos recorren etapas previsibles: planificar y adquirir, recibir y registrar, configurar y entregar, operar y mantener, y después retirar y eliminar. Las debilidades se concentran en las entregas entre etapas. El equipo llega por una puerta lateral y se une a la red antes del registro. Las personas que se marchan conservan portátiles porque nadie los recoge. Los discos retirados esperan en jaulas porque la eliminación parece arriesgada y nadie es dueño del papeleo. Cada entrega necesita una puerta de control: sin acceso a la red antes del registro y la configuración de línea base, un paso de recogida ligado al proceso de salida del personal, y un paso de eliminación que exija sanitización de datos más cierre del registro. El mantenimiento durante el uso también importa, incluidos el parcheo, el seguimiento de garantías y las comprobaciones de reasignación cuando un dispositivo cambia de manos. Las opciones de examen suelen corregir una etapa e ignorar las entregas. Elija la respuesta que cierra el traspaso por donde los activos realmente escapan, y confirme que finanzas, descubrimiento y comprobaciones físicas alimentan el mismo registro.

### Particularidades de software y datos

El inventario de software responde a preguntas distintas que el de hardware. Qué productos y versiones están instalados. Qué instalaciones tienen licencia. Qué componentes llevan vulnerabilidades conocidas. Qué productos carecen de soporte y deben sustituirse o aislarse. La conciliación de licencias evita tanto las multas por exceso de uso como el desperdicio por software de estantería que nadie ejecuta. El inventario de datos pregunta dónde viven las copias, incluidas copias de seguridad, exportaciones, adjuntos de correo electrónico y unidades personales que extienden en silencio la huella. La minimización de datos reduce esa huella: elimine lo que la retención ya no exige y deje de crear copias sin control. En la eliminación, el hardware necesita sanitización verificada o destrucción proporcionada a la clasificación de los datos, el software necesita retirada de licencias y cierre de cuentas, y los datos necesitan eliminación o archivo conscientes de la retención. La evidencia cierra cada ruta: un registro de sanitización para discos, una regularización de licencias para software y un registro de eliminación para conjuntos de datos. Quienes tratan la eliminación como tirar el equipo fallan tanto en la auditoría como en el incidente que sigue.

## Cómo funciona en la práctica

La empresa concilia tres fuentes en un solo registro. El extracto siguiente muestra la unión que encontró los servidores perdidos y la evidencia de eliminación que los cerró.

```text
Reconciliation extract, logistics firm
Sources compared: finance purchases 2024 to 2026, network discovery scan, cage count
Found by discovery only: 6 laptops with no register row, added with owners assigned
Found by finance only: 3 servers written off in 2025, no disposal evidence on file
Found by cage count: 11 drives awaiting sanitisation, 4 labelled client data

Disposal record for the 3 servers, created this week:
  Drives removed, serial numbers logged against register rows
  Sanitisation method matched to classification, certificates filed
  Accounts and monitoring entries disabled, licences reclaimed
  Finance notified, register state changed to disposed with date
```

La conciliación encontró activos en ambas direcciones: dispositivos en la red sin responsable y dispositivos comprados sin final. El registro de eliminación cerró después el ciclo que la telemetría sola no puede cerrar, porque un servidor apagado no deja rastro de red. Observe cómo la clasificación orienta el deber de sanitización de los discos etiquetados en la jaula. Los discos sin etiquetar habrían necesitado investigación previa, y por eso etiquetar al recibir ahorra decisiones dolorosas al retirar. En los enunciados de examen, haga a toda historia de activos tres preguntas: qué fuente encontró el elemento, quién es responsable ahora y qué evidencia cierra su ciclo de vida. Las respuestas que omiten la responsabilidad o la evidencia de eliminación son incompletas aunque el conteo de inventario parezca ordenado.

### Comparación

| Etapa del ciclo de vida | Escape típico | Puerta de control que lo cierra |
| --- | --- | --- |
| Adquisición y recepción | El dispositivo se une a la red antes del registro | Registro y línea base antes del acceso a la red |
| Entrega y uso | Una persona que se marcha conserva el portátil; los préstamos no se registran | Asignación de custodio ligada al proceso de salida |
| Mantenimiento | Software sin soporte permanece en servicio | Estado de parches y soporte revisado en el registro |
| Reasignación | El dispositivo cambia de manos con datos viejos intactos | Comprobación de borrado y reemisión frente a la clasificación |
| Retirada | Los discos esperan sin etiquetar en una jaula | Registro de sanitización proporcionado a la etiqueta de datos |

Los activos escapan en los traspasos entre etapas. Las puertas en recepción, recogida de salidas, reasignación y eliminación cierran las rutas que los inventarios suelen pasar por alto.

## Errores comunes

- Confiar en una sola fuente como las compras de finanzas como si fuera un inventario completo.
- Clasificar datos y dejar sin etiquetar los dispositivos y cuentas que los guardan.
- Permitir que personas que se marchan y préstamos conserven dispositivos porque la recogida no es de nadie.
- Eliminar hardware por venta o rutina de vertedero sin evidencia de sanitización.
- Seguir nombres de software e ignorar versiones, licencias y componentes sin soporte.

## Enfoque del examen

- Concilie finanzas, descubrimiento y conteos físicos en un registro de activos con responsable.
- Aplique la clasificación a datos, hardware y software con reglas de manejo coincidentes.
- Cierre los traspasos del ciclo de vida en recepción, entrega, reasignación, recogida y eliminación.
- Verifique la eliminación con evidencia de sanitización, licencias y cierre de cuentas.
- Use los inventarios para priorizar parcheo, monitorización y alcance del incidente.

## Resumen

- Los registros de activos conectan cada elemento con una persona responsable, una ubicación, un valor y un estado de ciclo de vida.
- El descubrimiento encuentra dispositivos desconocidos, mientras la clasificación marca qué datos deben protegerse.
- Las etapas del ciclo de vida van desde la adquisición y la entrega, pasando por el mantenimiento, hasta la eliminación verificada.
- Los activos de software necesitan el estado de licencia y parches, no solo un nombre en una hoja de cálculo.
- La eliminación debe retirar datos y derechos de acceso, con un certificado o registro como evidencia.
