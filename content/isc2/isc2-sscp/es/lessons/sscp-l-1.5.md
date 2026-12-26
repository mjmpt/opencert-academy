---
id: sscp-l-1.5
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-1.5
lang: es
title: Ciclo de vida de gestión de activos para hardware, software y datos
summary: Los registros de activos conectan cada elemento con una persona responsable, una ubicación, un valor y un estado de ciclo de vida. El
  descubrimiento encuentra dispositivos desconocidos, mientras la clasificación marca qué datos deben protegerse. Las etapas del ciclo de vida
  van desde la adquisición y la entrega, pasando por el mantenimiento, hasta la eliminación verificada. Los activos de software necesitan el estado
  de licencia y parches, no solo un nombre en una hoja de cálculo. La eliminación debe retirar datos y derechos de acceso, con un certificado
  o registro como evidencia.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: NIST SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines for Media Sanitization
- url: https://www.cisecurity.org/controls/v8
  title: CIS Critical Security Controls Version 8 (CIS)
  checked: 2026-12-10
  expect:
  - CIS Critical Security Controls Version 8
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Durante una revisión de seguros, una empresa de logística no puede decir cuántos portátiles existen, qué versiones de software se ejecutan en ellos ni adónde fueron a parar tres servidores retirados tras su sustitución. Finanzas tiene registros de compra, TI tiene una hoja de cálculo parcial y el almacén tiene una jaula de discos viejos sin etiquetas. La aseguradora pide un único inventario fiable antes de la renovación. Esta lección cubre la disciplina de ciclo de vida que produce ese inventario: registre lo que existe, clasifique los datos que contiene, manténgalo durante su uso y elimínelo con evidencia.
:::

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
Extracto de conciliación: empresa de logística
Fuentes comparadas: compras financieras de 2024 a 2026, análisis de descubrimiento de red y recuento de jaulas
Detectados solo por descubrimiento: 6 portátiles sin fila en el registro; se añadieron con responsables asignados
Detectados solo por finanzas: 3 servidores dados de baja en 2025, sin evidencia de eliminación archivada
Detectados en el recuento de jaulas: 11 unidades de almacenamiento pendientes de saneamiento, 4 etiquetadas con datos de clientes

Registro de eliminación de los 3 servidores, creado esta semana:
  Se retiraron las unidades y se registraron los números de serie en las filas del registro correspondientes.
  El método de saneamiento coincidió con la clasificación y se archivaron los certificados.
  Se deshabilitaron las cuentas y entradas de supervisión y se recuperaron las licencias.
  Se notificó a finanzas y se cambió el estado del registro a eliminado con la fecha correspondiente.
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

:::predict Una computadora portátil devuelta tiene un certificado de eliminación, pero su número de serie difiere en un dígito del registro de activos. ¿Puede el custodio cerrar la baja?
Mantenga abierto el registro y concilie la etiqueta física, el comprobante de transferencia y el certificado con el proveedor de eliminación. El certificado podría corresponder a otro dispositivo. Conserve el historial de correcciones una vez resuelta la discrepancia.
:::

```oca-lab
{
  "id": "sscp-1.5-review",
  "type": "branch",
  "title": "Siga un activo hasta su eliminación",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El recibo del reciclador enumera 24 dispositivos. El manifiesto enumera 25. ¿Qué debe comprobar primero el custodio?",
      "choices": [
        {
          "label": "Compare los números de serie individuales con el registro firmado de recogida.",
          "verdict": "best",
          "outcome": "Se puede identificar el dispositivo faltante.",
          "explain": "Un total por sí solo no permite identificar dónde cambió la custodia.",
          "next": "second"
        },
        {
          "label": "Reduzca el recuento del inventario para que coincida con el recibo.",
          "verdict": "avoid",
          "outcome": "La discrepancia desaparece del recuento.",
          "explain": "Editar el recuento elimina la señal sin localizar el activo."
        }
      ]
    },
    "second": {
      "prompt": "El último dispositivo aparece en un armario cerrado, a la espera de recogida. ¿Cómo debe cambiar el registro?",
      "choices": [
        {
          "label": "Aplique el certificado de los otros 24 dispositivos.",
          "verdict": "avoid",
          "outcome": "El registro exagera la cobertura de eliminación.",
          "explain": "Un certificado de otro número de serie no puede establecer el destino de este dispositivo."
        },
        {
          "label": "Registre su ubicación real y mantenga el estado de eliminación pendiente.",
          "verdict": "best",
          "outcome": "La custodia sigue en manos de la organización.",
          "explain": "El dispositivo todavía no ha llegado al reciclador."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Confiar en una sola fuente como las compras de finanzas como si fuera un inventario completo.
- Clasificar datos y dejar sin etiquetar los dispositivos y cuentas que los guardan.
- Permitir que personas que se marchan y préstamos conserven dispositivos porque la recogida no es de nadie.
- Eliminar hardware por venta o rutina de vertedero sin evidencia de sanitización.
- Seguir nombres de software e ignorar versiones, licencias y componentes sin soporte.
:::

:::exam-lens Enfoque del examen
- Concilie finanzas, descubrimiento y conteos físicos en un registro de activos con responsable.
- Aplique la clasificación a datos, hardware y software con reglas de manejo coincidentes.
- Cierre los traspasos del ciclo de vida en recepción, entrega, reasignación, recogida y eliminación.
- Verifique la eliminación con evidencia de sanitización, licencias y cierre de cuentas.
- Use los inventarios para priorizar parcheo, monitorización y alcance del incidente.
:::

## Resumen

- Los registros de activos conectan cada elemento con una persona responsable, una ubicación, un valor y un estado de ciclo de vida.
- El descubrimiento encuentra dispositivos desconocidos, mientras la clasificación marca qué datos deben protegerse.
- Las etapas del ciclo de vida van desde la adquisición y la entrega, pasando por el mantenimiento, hasta la eliminación verificada.
- Los activos de software necesitan el estado de licencia y parches, no solo un nombre en una hoja de cálculo.
- La eliminación debe retirar datos y derechos de acceso, con un certificado o registro como evidencia.
