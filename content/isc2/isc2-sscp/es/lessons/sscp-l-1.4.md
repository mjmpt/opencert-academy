---
id: sscp-l-1.4
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-1.4
lang: es
title: Documentación y mantenimiento de controles de seguridad
summary: Los controles documentados declaran propósito, responsable, ajustes, evidencia y fecha de revisión. Los ajustes no documentados derivan,
  y la deriva convierte controles aprobados en riesgo desconocido. Los registros de controles enlazan cada requisito con el ajuste y la prueba
  que demuestra su funcionamiento. Las revisiones se programan por riesgo y cambio, no solo por el calendario de auditoría. Los registros deben
  poder leerlos una persona administradora nueva sin tradición oral.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: NIST SP 800-92, Guide to Computer Security Log Management (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Computer Security Log Management
- url: https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
  title: OWASP Logging Cheat Sheet (OWASP)
  checked: 2026-12-10
  expect:
  - Logging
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
Una auditoría pregunta cómo aplica la mesa de ayuda el bloqueo de cuenta tras intentos repetidos de inicio de sesión. La persona técnica responsable dice que el ajuste se aplicó hace dos años, pero nadie puede producir el estándar, las capturas de pantalla ni el último resultado de prueba, y una comprobación puntual encuentra tres servidores con umbrales distintos. La auditoría registra un hallazgo sobre la documentación de controles mientras la persona técnica argumenta que el control funciona en la práctica. Esta lección muestra cómo escribir registros de controles que sobrevivan a los cambios de personal, prueben la intención y atrapen la deriva antes de que lo haga una auditoría o un atacante.
:::

## Lo que necesita saber

### Qué contiene un registro completo de control

Un registro útil de control responde a seis preguntas sin ayuda de la persona autora original. Qué riesgo o requisito aborda el control. Quién es responsable de él y quién lo opera a diario. Qué ajuste, regla o procedimiento exacto está aprobado, incluidos valores y alcance. Cómo se evidencia el cumplimiento, como una exportación de configuración, un extracto de registro o un ticket de prueba. Cuándo se verificó por última vez y cuándo vence la siguiente revisión. Qué excepciones existen y quién las aceptó. Esa estructura convierte una afirmación vaga como «el bloqueo está activado» en una declaración comprobable: la política de dominio fija cinco fallos en diez minutos, los servidores heredan el ajuste de dominio, la evidencia es una exportación de ajustes más un resultado con cuenta de prueba, la revisión es trimestral y la persona responsable es quien lidera identidad. El examen favorece enunciados donde un control existe pero no puede probarse ni repetirse. La solución rara vez es un producto nuevo. Es un registro lo bastante completo para que una persona sucesora reproduzca el ajuste y para que una auditoría lo pruebe sin entrevistar a la persona autora.

### Enlazar requisitos con ajustes y pruebas

La trazabilidad conecta tres elementos que suelen archivarse separados: el requisito, la implementación y la verificación. Una regulación o un estándar interno declara el resultado necesario. Un estándar o una hoja de construcción declara el ajuste exacto elegido para este entorno. Un resultado de prueba demuestra que el ajuste produce el resultado, por ejemplo una prueba de bloqueo con una cuenta ficticia o una prueba de restauración en una carpeta aislada. Las brechas aparecen cuando falta cualquier enlace. Un requisito sin ajuste deja a la ingeniería adivinando. Un ajuste sin prueba puede parecer correcto mientras una anulación local cambia el comportamiento en silencio, exactamente la deriva que encontró la auditoría. Una prueba sin requisito desperdicia esfuerzo en ajustes que nadie pidió. Mapear los tres enlaces en un registro sencillo permite al equipo responder con rapidez a las preguntas de auditoría y permite a una persona recién incorporada ver por qué se eligió un valor. En los enunciados de examen, prefiera la respuesta que completa la cadena frente a la respuesta que solo afirma que el control está presente.

### Deriva, excepciones y registros de cambio

Los controles derivan cuando correcciones locales, cambios de emergencia y restablecimientos a valores por defecto alteran ajustes aprobados sin actualizar el registro. La deriva es normal en entornos ocupados, y por eso los controles documentados necesitan detección. Las exportaciones periódicas de configuración comparadas con la línea base aprobada atrapan cambios silenciosos. Los cambios de emergencia aún necesitan un registro, aunque el papeleo se complete después del incidente, porque la siguiente persona de ingeniería debe saber si el ajuste temporal debe permanecer. Las excepciones pertenecen al mismo registro con medidas compensatorias, una persona responsable y una fecha de vencimiento. Una excepción sin vencimiento se vuelve permanente por negligencia. Los registros de cambio cierran el ciclo al enlazar cada modificación con un ticket, una persona aprobadora y una prueba. Cuando una auditoría pregunta por qué existe una regla de firewall, el registro más el registro de cambio deben responder sin arqueología. Quienes mantienen esa cadena breve y actual pasan la semana de auditoría respondiendo preguntas en lugar de buscar capturas de pantalla.

### Ciclos de revisión y responsabilidad

Las revisiones deben programarse por riesgo y ritmo de cambio, con el calendario como respaldo y no como único disparador. Las reglas expuestas a Internet, el acceso privilegiado y las rutas de pago merecen comprobaciones frecuentes. Los ajustes internos estables pueden necesitar revisión anual. Las revisiones por evento importan igual: una actualización de plataforma, una reestructuración del equipo o un incidente grave deben provocar una revisión del control aunque la fecha no haya vencido. Cada control necesita una persona responsable nombrada que pueda cambiar el ajuste, aceptar una excepción o retirar el control cuando el riesgo desaparezca. La responsabilidad sin autoridad produce registros que nadie actualiza. La autoridad sin responsabilidad produce deriva que nadie nota. El examen pone a prueba este equilibrio con enunciados sobre personal que se marcha, reglas huérfanas y estándares que citan productos retirados. La respuesta defendible nombra una persona responsable, fija un disparador de revisión, actualiza el registro en el momento del cambio y guarda la evidencia donde una persona sucesora pueda encontrarla.

## Cómo funciona en la práctica

La persona responsable de la mesa de ayuda reescribe el registro de bloqueo según el estándar de las seis preguntas y adjunta evidencia. El extracto siguiente es la entrada terminada del registro.

```text
Registro de control: bloqueo de cuenta tras inicios de sesión fallidos
Requisito: sección 3.2 de la norma de identidad, limitar los intentos de adivinación en línea
Configuración aprobada: 5 fallos en 10 minutos bloquean la cuenta durante 15 minutos
Alcance: todos los servidores y estaciones de trabajo unidos al dominio, sin anulaciones locales
Responsable: líder de identidad; operador: líder del servicio de asistencia
Evidencia: exportación de la política más una prueba en la cuenta testlock fechada este mes
Revisión: comparación trimestral de exportaciones y después de cualquier cambio en la plataforma de identidad
Excepciones: ninguna vigente; la última excepción para el escáner heredado venció en marzo
Vínculo de cambio: el ticket CHG-2291 aplicó la configuración y el ticket CHG-2410 eliminó la anulación

Método de comprobación trimestral:
  Exporte la configuración efectiva de una muestra de servidores en cada grupo.
  Compare los valores con la configuración aprobada anterior y registre las diferencias.
  Vuelva a probar con la cuenta ficticia y archive el resultado junto con la exportación.
```

La entrada reescrita habría respondido a la auditoría en minutos. Requisito, ajuste, alcance, responsable, evidencia y fecha de revisión están todos presentes, y el método de comprobación puntual muestra cómo se atrapará la deriva. Observe el lenguaje sobre anulaciones locales: el fallo anterior no fue mala intención, sino tres servidores que divergieron en silencio. Los estándares de documentación evitan esa divergencia al hacer el valor aprobado localizable y rutinaria la comparación. Para los enunciados de examen, traduzca toda pregunta de documentación a las seis preguntas. Si una opción no puede nombrar a la persona responsable, la evidencia o el disparador de revisión, describe tradición oral, no un control mantenido.

### Comparación

| Elemento del registro | Versión débil | Versión lista para auditoría |
| --- | --- | --- |
| Requisito | El bloqueo lo exige una política | Estándar de identidad sección 3.2 con el resultado declarado |
| Ajuste | Bloqueo activado | 5 fallos en 10 minutos, bloqueo de 15 minutos, alcance enumerado |
| Evidencia | La persona técnica recuerda haberlo aplicado | Exportación de política más prueba fechada con cuenta ficticia |
| Responsabilidad | Equipo de TI | Persona responsable de identidad nombrada con operadora nombrada |
| Revisión | Cuando alguien lo recuerda | Comparación trimestral más tras cambios de plataforma |
| Excepciones | Acuerdo verbal con un proveedor | Entrada en registro con responsable y fecha de vencimiento |

Juzgue un registro de control según si una persona sucesora puede reproducir y probar el ajuste solo con el registro. Todo lo inferior es memoria, no documentación.

:::predict El registro de controles exige una revisión semanal. El analista muestra 12 informes completados para un trimestre con 13 revisiones programadas. ¿Qué debe solicitar el revisor antes de registrar un incumplimiento?
Identifique la semana faltante y solicite la evidencia fechada de la revisión o una excepción aprobada. La generación del informe y su revisión son eventos distintos. Compruebe la decisión del revisor y el seguimiento de cada semana muestreada.
:::

:::warning Errores comunes
- Registrar que un control está activado sin los valores aprobados, el alcance ni la evidencia.
- Guardar el requisito, las capturas de los ajustes y los resultados de pruebas en tickets separados sin enlace.
- Permitir que los cambios de emergencia permanezcan indocumentados tras terminar el incidente.
- Conceder excepciones verbalmente sin responsable, medida compensatoria ni fecha de vencimiento.
- Revisar solo según el calendario de auditoría mientras plataformas y equipos cambian alrededor del control.
:::

:::exam-lens Enfoque del examen
- Describa los seis elementos de un registro completo de control y detecte el ausente en un enunciado.
- Enlace requisito, ajuste aprobado y evidencia de verificación en una cadena trazable.
- Detecte la deriva de configuración con comparaciones de línea base y registros de cambio.
- Gestione excepciones con responsables, medidas compensatorias y fechas de vencimiento.
- Active revisiones a partir del riesgo y los eventos de cambio además del calendario programado.
:::

## Resumen

- Los controles documentados declaran propósito, responsable, ajustes, evidencia y fecha de revisión.
- Los ajustes no documentados derivan, y la deriva convierte controles aprobados en riesgo desconocido.
- Los registros de controles enlazan cada requisito con el ajuste y la prueba que demuestra su funcionamiento.
- Las revisiones se programan por riesgo y cambio, no solo por el calendario de auditoría.
- Los registros deben poder leerlos una persona administradora nueva sin tradición oral.
