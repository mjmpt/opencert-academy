---
id: sscp-l-1.3
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-1.3
lang: es
title: 'Controles de seguridad: categorías, tipos y selección'
summary: 'Los controles se seleccionan para reducir el riesgo a un nivel aceptable para un activo concreto. Las categorías describen el propósito:
  preventivo, detectivo, correctivo, disuasivo, de recuperación y compensatorio. Los tipos describen la implementación: técnico, administrativo,
  físico y lógico. Un control compensatorio equilibra un control ausente mientras se construye una solución permanente. La selección de controles
  pondera eficacia, costo, usabilidad y cobertura de la ruta de ataque.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://csrc.nist.gov/projects/cybersecurity-framework
  title: NIST Cybersecurity Framework (NIST)
  checked: 2026-12-10
  expect:
  - Cybersecurity Framework
- url: https://csrc.nist.gov/glossary/term/access_control
  title: NIST glossary, access control (NIST)
  checked: 2026-12-10
  expect:
  - access control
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
Un pequeño comercio minorista debe proteger los datos de pago con tarjeta en un ordenador que también ejecuta el sistema de inventario de la tienda. El proveedor del software de pago prohíbe cambios en ese ordenador, de modo que las herramientas habituales de parcheo y monitorización no pueden instalarse en él. La persona propietaria pide al profesional que elija controles que aún reduzcan el riesgo, que documente por qué se eligió cada control y que indique al evaluador qué brechas permanecen abiertas. Esta lección cubre el vocabulario que usan los evaluadores, controles preventivos, detectivos, correctivos, disuasivos, de recuperación y compensatorios, en los tipos técnico, administrativo y físico, para que el comercio construya un conjunto defendible en lugar de comprar un solo producto.
:::

## Lo que necesita saber

### Categorías por propósito

Las categorías de control describen qué hace el control en la vida de un incidente. Los controles preventivos detienen el intento, como la autenticación antes del acceso o una regla de firewall que bloquea un puerto. Los controles detectivos revelan el intento o la brecha, como la monitorización de registros, la detección de intrusos o una comprobación de conciliación. Los controles correctivos reparan el daño tras la detección, como restaurar un archivo desde una copia de seguridad o corregir un error de permisos. Los controles disuasivos desalientan el intento, como pancartas de advertencia, iluminación y cámaras visibles, aunque rara vez detienen solos a un actor decidido. Los controles de recuperación restauran el servicio y los datos tras un evento grave. Los controles compensatorios equilibran un control ausente o impracticable, por ejemplo el aislamiento de red y la monitorización de transacciones alrededor de una máquina que no puede aceptar el agente estándar. Los diseños sólidos combinan las categorías en secuencia: prevenga lo que pueda, detecte lo que pase, corrija rápido y recupere por completo. Los enunciados de examen suelen preguntar a qué categoría pertenece una medida nombrada, de modo que ancle cada ejemplo a su verbo: detener, revelar, reparar, desalentar o restaurar.

### Tipos por implementación

Los tipos de control describen cómo se implementa la medida. Los controles técnicos usan sistemas y software: firewalls, cifrado, listas de acceso, autenticación y parcheo automático. Los controles administrativos usan personas y procesos: políticas, estándares, capacitación, verificaciones de antecedentes y procedimientos de incidentes. Los controles físicos usan el entorno construido: cerraduras, credenciales, vallas, guardias y cámaras. Un solo objetivo suele necesitar los tres tipos. La protección de los datos de tarjeta necesita una regla técnica para las rutas de red, una regla administrativa sobre quién puede manejar tarjetas y cómo se notifican los incidentes, y control físico de la sala que guarda el ordenador de pago. Quienes redactan exámenes explotan la confusión de tipos al ofrecer una solución técnica para un problema de personas, como comprar software de filtrado cuando el personal comparte contraseñas. También aparece el error inverso: escribir una política cuando un bloqueo técnico automático detendría con fiabilidad la acción dañosa. Haga corresponder el tipo con el modo de fallo. El error humano y el mal uso necesitan proceso y capacitación más barreras técnicas, mientras que las sondas de red necesitan reglas técnicas más monitorización.

### Selección de controles frente al riesgo

La selección de controles parte de los activos y el riesgo, no de un catálogo de productos. Enumere los activos valiosos, las amenazas creíbles contra ellos y las debilidades que un atacante o un accidente podría usar. Después elija controles que rompan las rutas probables, en orden de prioridad, a un costo que la organización pueda sostener. Un servidor web expuesto a Internet necesita parcheo, configuración reforzada, validación de entradas en la aplicación, registro y una restauración probada, porque cada capa cubre una ruta distinta. Un proyector interno necesita mucho menos. La eficacia importa más que la moda: una corrección sencilla de permisos que retira la escritura al alumnado supera a una plataforma costosa de monitorización que solo observa el daño. El costo incluye tiempo del personal, falsas alarmas, fricción para los usuarios y mantenimiento, no solo el precio de la licencia. Las valoraciones ayudan a comparar opciones, pero el profesional aún debe preguntar si el control cubre este activo, esta amenaza y esta debilidad. Cuando los recursos obligan a elegir, financie primero el control que elimina la ruta mejor clasificada y registre con honestidad el riesgo restante.

### Controles compensatorios y riesgo residual

Un control compensatorio reduce el riesgo cuando el control preferido no puede aplicarse directamente. El ordenador de pago del comercio no puede aceptar el agente de monitorización, por lo que el aislamiento en su propio segmento de red, las reglas estrictas de firewall solo hacia el procesador de pagos, el control físico de la sala y la conciliación diaria de transacciones equilibran juntos parte de la brecha. Los controles compensatorios se juzgan por si abordan el mismo riesgo, no por si se parecen al control ausente. También necesitan una persona responsable, una fecha de revisión y un plan para corregir la limitación raíz cuando sea posible. Tras aplicar controles, queda algo de riesgo. Ese resto es el riesgo residual, y una autoridad nombrada debe aceptarlo a sabiendas o financiar más trabajo. Aceptar el riesgo en silencio al ignorar un hallazgo no es el mismo acto. En los enunciados de examen, busque quién aceptó el riesgo y si el conjunto compensatorio cubre la misma ruta. Una respuesta que afirma que no queda riesgo tras los controles compensatorios, o que acepta riesgo sin autoridad, debe perder.

## Cómo funciona en la práctica

El profesional construye una matriz de controles de una página para el ordenador de pago. Cada fila nombra la ruta, la categoría y el tipo de control, y la evidencia que el evaluador puede inspeccionar.

```text
Extracto de matriz de controles: computadora de pago de la tienda
Ruta: Internet a la computadora de pago
  Control técnico preventivo: el cortafuegos solo permite tráfico desde la dirección del procesador
  Control administrativo de detección: el responsable concilia a diario los totales de transacciones
Ruta: uso indebido por parte del personal o robo de datos de tarjetas
  Control administrativo preventivo: procedimiento de manejo, sin números de tarjeta en papel
  Físico: sala de pagos cerrada con llave; lista de llaves revisada mensualmente
  Disuasorio: un letrero en la puerta indica que la zona de clientes está vigilada
Ruta: software malicioso en la computadora de pago
  Compensatorio: segmento aislado, sin navegación Web general y ventana mensual para parches del proveedor
  Correctivo: imagen de restauración guardada sin conexión y probada trimestralmente
Riesgo residual aceptado por el responsable: el agente no puede ejecutarse en este host; revisión en 6 meses
```

La matriz muestra por qué importan a la vez la categoría y el tipo. Las reglas de firewall previenen, la conciliación detecta, la imagen de restauración corrige y la señalización disuade, mientras las cerraduras y los procedimientos cubren el lado humano que el software no puede alcanzar. Las filas compensatorias reconocen con honestidad el agente ausente y combinan el aislamiento con comprobaciones de proceso, que es exactamente lo que un evaluador quiere ver. Observe la fecha de revisión del riesgo residual. Los acuerdos compensatorios derivan a medida que cambian redes y software, por lo que una aceptación sin fecha se convierte en riesgo olvidado. Para el examen, clasifique cada opción por verbo y por implementación antes de juzgarla. Después pregunte si el conjunto cubre la ruta completa del enunciado, incluidos detección y recuperación, y si algún riesgo restante tiene una persona responsable nombrada.

### Comparación

| Categoría | Verbo | Ejemplo en la tienda |
| --- | --- | --- |
| Preventivo | Detener el intento | Una regla de firewall permite solo tráfico del procesador |
| Detectivo | Revelar el intento o la brecha | Conciliación diaria de transacciones por la persona propietaria |
| Correctivo | Reparar el daño | Imagen de restauración sin conexión tras una actualización defectuosa |
| Disuasivo | Desalentar el intento | Señal en la puerta y cámara visible en la entrada |
| Compensatorio | Equilibrar un control ausente | Segmento aislado donde el agente estándar no puede ejecutarse |
| De recuperación | Restaurar servicio y datos | Restauración probada de una copia de seguridad en un ordenador de reserva |

Clasifique primero por verbo y después por implementación. Una política que revela un mal uso es detectiva y administrativa, mientras una cámara que desalienta el robo es disuasiva y física.

:::predict Un sensor de puerta envía una alerta después de que alguien entra. El evaluador solicita un control que impida el acceso sin una credencial válida. ¿El sensor existente cumple ese requisito?
El sensor detecta una entrada. El requisito se refiere a impedirla en la puerta, así que verifique cómo el lector de credenciales y la cerradura controlan el acceso. Mantenga la alerta como medio separado para detectar entradas inesperadas.
:::

:::warning Errores comunes
- Llamar preventivo a todo control cuando el registro y la monitorización son detectivos por propósito.
- Ofrecer un producto técnico para un problema de capacitación o dotación, o al revés.
- Afirmar que los controles compensatorios eliminan el riesgo por completo en lugar de reducir un resto nombrado.
- Aceptar el riesgo residual por silencio, sin autoridad, responsable ni fecha de revisión.
- Financiar el control más visible mientras la ruta de ataque mejor clasificada permanece abierta.
:::

:::exam-lens Enfoque del examen
- Clasifique los controles por propósito con los verbos detener, revelar, reparar, desalentar y restaurar.
- Clasifique los controles como tipos de implementación técnico, administrativo o físico.
- Seleccione controles a partir del valor del activo, la amenaza y la debilidad, ponderando costo y usabilidad.
- Juzgue los controles compensatorios según si cubren la misma ruta de riesgo.
- Distinga la aceptación formal del riesgo con responsable de ignorar un hallazgo.
:::

## Resumen

- Los controles se seleccionan para reducir el riesgo a un nivel aceptable para un activo concreto.
- Las categorías describen el propósito: preventivo, detectivo, correctivo, disuasivo, de recuperación y compensatorio.
- Los tipos describen la implementación: técnico, administrativo, físico y lógico.
- Un control compensatorio equilibra un control ausente mientras se construye una solución permanente.
- La selección de controles pondera eficacia, costo, usabilidad y cobertura de la ruta de ataque.
