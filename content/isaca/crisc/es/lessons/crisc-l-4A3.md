---
id: crisc-l-4A3
exam: crisc
lang: es
title: "Gestión de operaciones: donde las decisiones de riesgo se encuentran con la ventana de cambios"
summary: "Muestra cómo los registros de cambios, las líneas base de configuración, los incidentes, los problemas, el parcheo y las prácticas DevOps aportan evidencia de riesgo, y cómo convertir esa evidencia en responsables y decisiones de tratamiento."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief Riverbend Payments repite una interrupción

Riverbend Payments procesa liquidaciones de tarjetas para pequeños comercios. Un ingeniero aplica un cambio de emergencia en el firewall para restablecer una pasarela de pago que falla, y el cambio nunca se registra en el calendario de cambios. Dos semanas después, la misma regla bloquea un trabajo de liquidación por lotes, y el equipo de incidentes pasa seis horas encontrando la causa. El registro de problema de la primera interrupción sigue abierto, y el informe mensual de parches muestra que el 38 por ciento de los servidores expuestos a internet está atrasado en actualizaciones críticas. El comité de riesgos pregunta por qué tres fallas operativas comparten un mismo tema, así que el profesional reúne los tickets de cambio, la línea base y la cronología de incidentes en una sola página.

:::

## Las operaciones son donde el riesgo se vuelve observable

Un registro de riesgos describe lo que podría ocurrir. Los registros de operaciones muestran lo que está ocurriendo. La brecha entre ambos es donde vive la mayor parte del riesgo de los sistemas de información: un cambio que omitió las pruebas, un servidor que perdió cuatro ciclos de parches, un incidente que regresa cada mes porque nadie es dueño de la causa, un elemento de configuración que existe en producción pero no en el inventario de activos.

Este objetivo le pide leer los registros operativos como evidencia de riesgo. No necesita operar la mesa de servicio. Necesita saber qué señales merecen una entrada de riesgo y cuáles muestran un control que falla.

NIST SP 800-61 Revisión 3 ubica la respuesta a incidentes dentro de la gestión de riesgos de ciberseguridad. Un incidente es evidencia sobre una amenaza, un proceso vulnerable o un control que no funcionó. NIST SP 800-128 trata la gestión de configuración enfocada en seguridad de los sistemas de información como parte de una gestión de configuración más amplia, con el objetivo de lograr seguridad adecuada y reducir el riesgo mientras la funcionalidad del negocio sigue operando. Un servidor bloqueado que rompe el trabajo de liquidación no es un éxito.

## Gestión de cambios: la aprobación no es lo mismo que el control

Cada registro de cambio responde dos preguntas: qué cambiará y quién lo aprobó. Un proceso maduro responde cuatro más: qué podría salir mal, cómo se probó el cambio, cómo se revertirá y quién verificó el resultado.

La falla común es una política que se detiene en la aprobación. Un comité aprueba una regla de firewall, el ingeniero aplica una regla ligeramente distinta porque el ticket era vago, y nadie actualiza la línea base. Dos semanas después falla un trabajo por lotes y el equipo de incidentes pasa seis horas encontrando un problema que el registro de cambio ya describe.

Los cambios de emergencia se saltan la ruta normal por diseño. El riesgo es que un cambio de emergencia nunca regrese a la ruta normal: sin revisión retrospectiva, sin evidencia de pruebas, sin actualización de la línea base y sin límite de tiempo para la corrección temporal. Cada cambio de emergencia debe crear una tarea de seguimiento con un responsable y una fecha. La tarea se cierra solo cuando la configuración permanente queda registrada y verificada.

La gestión de cambios gobierna la transición de un estado a otro. La gestión de configuración identifica qué existe, registra su estado aprobado y detecta diferencias. Necesita ambas. Un registro de cambio sin línea base no puede probar qué ejecuta realmente producción.

## Las líneas base de configuración exponen la deriva

Una línea base es la configuración aprobada de un activo o servicio: versión del sistema operativo, nivel de parches, reglas de red, agentes instalados, ajustes de cuentas, certificados y recursos de nube de apoyo. La deriva es la diferencia entre esa línea base y la realidad. NIST SP 800-128 describe conceptos y principios de gestión de configuración que sustentan los controles de seguridad de SP 800-53. Busque cuatro cosas:

1. Alcance: qué activos y servicios están cubiertos y cuáles faltan en el inventario.
2. Línea base: cuál es el estado aprobado, quién es su dueño y cuándo se revisó.
3. Detección: cómo se encuentra la deriva, con qué rapidez y si la alerta llega a alguien que pueda actuar.
4. Respuesta: cómo se aprueban las excepciones, cuánto duran y cómo se restaura la línea base.

Un activo fuera del inventario no puede tener línea base, parches ni evaluación de riesgo. La tabla siguiente muestra cómo las señales operativas se traducen en preguntas de riesgo.

| Señal operativa | Qué puede indicar | Pregunta de riesgo que debe formular |
|---|---|---|
| Aumento de cambios de emergencia | El proceso normal es demasiado lento o se está saltando | ¿Qué cambios omitieron pruebas y quién aceptó el riesgo? |
| Incidentes repetidos en un servicio | El registro de problema no impulsa una corrección de causa | ¿La causa subyacente tiene financiamiento y responsable? |
| Cobertura de parches bajo el objetivo | Falla de priorización o de la ventana de mantenimiento | ¿Qué parches faltantes son explotables y cuál es la exposición? |
| Deriva por encima del umbral | Línea base no aplicada o detección tardía | ¿Qué cambió, cuándo y fue autorizado? |

## Incidentes, problemas y la decisión de financiamiento

Un incidente es un evento que interrumpe o reduce la calidad de un servicio. El trabajo inmediato es restablecer el servicio. Un problema es la investigación de por qué ocurrió el incidente. El trabajo inmediato es eliminar la causa.

Un incidente puede cerrarse en dos horas cuando regresa el servicio. El problema puede permanecer abierto durante meses porque la corrección necesita dinero, un cambio de proveedor o un rediseño. Ese problema abierto es un registro de riesgo esperando ser escrito. Cuando el mismo servicio falla cinco veces en un trimestre, la organización está pagando por una causa sin financiamiento. Formule tres preguntas a cada incidente recurrente: cuál es la causa común, qué control lo evitaría y qué decisión se necesita para financiar ese control. Si la respuesta es "el equipo está al tanto", el riesgo se está aceptando por defecto. La aceptación por defecto sigue siendo aceptación, pero nadie la firmó.

:::predict Un servicio de pagos tiene 11 incidentes en seis meses. Cada uno se cierra en dos horas y el informe mensual de disponibilidad muestra 99.5 por ciento. El registro de problema no tiene responsable. ¿El riesgo operativo está bajo control?

No. La restauración rápida mide una capacidad, no el riesgo. Los incidentes repetidos muestran una causa que sigue presente y ningún responsable tiene financiamiento para eliminarla. El siguiente incidente puede llegar en un periodo pico cuando dos horas son demasiado tiempo. Registre la causa, asigne un responsable y pida una decisión de tratamiento.

:::

## Parcheo y DevOps: mantenimiento preventivo a la velocidad de entrega

NIST SP 800-40 Revisión 4 describe la gestión empresarial de parches como identificar, priorizar, adquirir, instalar y verificar actualizaciones en toda la organización. Trata el parcheo como una pieza central de la atención preventiva rutinaria para la tecnología de cómputo, no como un proyecto de seguridad independiente.

La pregunta de riesgo no es si cada parche se instaló antes de una fecha. Es qué vulnerabilidades quedan en qué activos, qué podría hacer un atacante con ellas y qué control compensatorio existe mientras tanto. Un parche crítico en un servidor de pruebas aislado es menos urgente que un parche medio en una pasarela de pago expuesta a internet. Un parche que falló porque el servidor no se reinició sigue faltando, aunque la herramienta de parches informe éxito. Una excepción sin vencimiento se convierte en una brecha permanente con una explicación cortés.

En una canalización DevOps, el registro de cambio es el registro de la canalización. Las pruebas automatizadas, el escaneo de dependencias, la revisión de código y la aprobación de producción pasan a formar parte de la ruta de entrega. El objetivo de control sigue siendo el mismo: cambio autorizado, probado, reversible y registrado. El riesgo es una ruta de omisión sin registro ni revisión, o un ingeniero que puede escribir, aprobar y desplegar sin una verificación independiente.

## Un ejemplo trabajado: las tres fallas de Riverbend en una página

El profesional construye una cronología. Catorce incidentes en cinco meses, once dentro de las 48 horas posteriores a un cambio de firewall. Nueve cambios fueron cambios de emergencia y ninguno tuvo una prueba de reversión registrada. La línea base de la pasarela no se había actualizado desde el trimestre anterior. El informe de parches mostraba que al 38 por ciento de los servidores expuestos a internet le faltaba una actualización crítica, y dos registros de problema tenían más de 120 días.

| Hallazgo | Declaración de riesgo | Responsable | Tratamiento | Fecha de revisión |
|---|---|---|---|---|
| Los cambios de emergencia de firewall omiten la revisión | Una regla no probada puede bloquear el tráfico de liquidación | Gerente de red | Agregar revisión por pares y actualización de línea base dentro de un día hábil | 30 días |
| Línea base no actualizada después de cambios | Producción difiere del estado aprobado | Líder de plataforma | Automatizar la captura de línea base y la alerta de deriva | 90 días |
| Parches críticos faltantes en hosts expuestos a internet | Una vulnerabilidad conocida puede explotarse antes de la próxima ventana de parches | Gerente de infraestructura | Clasificar los hosts por niveles, acortar la ventana y registrar excepciones con vencimiento | 30 días |

Cada tratamiento tiene un responsable y una fecha de revisión.

:::exam-lens Conectar las operaciones diarias con las decisiones de riesgo y control

Las operaciones diarias generan señales que deben conectarse con decisiones de riesgo y control. Compruebe que puede separar un incidente de un problema, una aprobación de cambio de un control de cambio, una línea base de configuración de un inventario de activos, y un despliegue de parches de una instalación de parches verificada. La decisión es rastrear la señal hasta una causa, un responsable y un tratamiento. Las confusiones comunes incluyen tratar el cierre rápido de incidentes como prueba de riesgo bajo, tratar el ticket de cambio como prueba de que el cambio se probó, y tratar el informe de la herramienta de parches como prueba de que la actualización está activa.

:::

## De vuelta al comité de riesgos de Riverbend

La vista de una página cambia la conversación: el comité pregunta qué ruta de cambio permite que una regla no probada llegue a producción, y los registros de problema obtienen responsables. El informe de parches obtiene niveles de activos, y la actualización de la línea base pasa a formar parte del cierre del cambio.

La gestión de operaciones hace visible el riesgo mientras aún hay tiempo de actuar. Esa es la contribución del profesional: convertir tickets de incidentes, registros de cambio, brechas de parches y problemas abiertos en decisiones.
