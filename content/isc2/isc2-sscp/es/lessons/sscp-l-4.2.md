---
id: sscp-l-4.2
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-4.2
lang: es
title: Investigaciones forenses y manejo de evidencia
summary: La forense preserva la evidencia para que los hallazgos resistan el escrutinio legal, de recursos humanos y de seguros. El orden de volatilidad
  decide qué se captura primero, desde la memoria antes que las imágenes de disco. La cadena de custodia registra cada persona que maneja un elemento
  de evidencia, cada acción y cada transferencia. La verificación mediante hash prueba que las copias coinciden con los originales cuando las
  comprobaciones quedan registradas. El análisis separa los hechos probados de la inferencia y declara los límites con claridad.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/86/final
  title: NIST SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Integrating Forensic Techniques into Incident Response
- url: https://csrc.nist.gov/pubs/sp/800/61/r2/final
  title: NIST SP 800-61 Rev. 2, Computer Security Incident Handling Guide (NIST)
  checked: 2026-12-10
  expect:
  - Computer Security Incident Handling Guide
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: NIST SP 800-92, Guide to Computer Security Log Management (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Computer Security Log Management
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
Una estación de trabajo usada por un contratista despedido debe examinarse después de que finanzas encuentra cambios de pago no autorizados. La gerencia quiere la máquina borrada y reemitida el viernes, mientras recursos humanos y asesoramiento jurídico necesitan saber a qué accedió el contratista y si se tomaron datos de clientes. La persona examinadora debe proteger la evidencia, responder preguntas fácticas dentro de su autoridad y producir un informe en el que ambas partes puedan confiar. Esta lección cubre los principios forenses que mantienen creíble una investigación interna: orden de volatilidad, registros de custodia, hashes de verificación e informes cuidadosos.
:::

## Lo que necesita saber

### Propósito, autoridad y alcance

La investigación forense responde a preguntas definidas sobre eventos pasados usando evidencia preservada. La autoridad procede de la política de empleo, contratos, órdenes judiciales o consentimiento, y el alcance limita qué sistemas, cuentas y datos pueden examinarse. La práctica forense moderna se integra con la respuesta a incidentes, de modo que quienes responden capturan la evidencia volátil antes de que la contención la destruya. El privilegio legal y las reglas de privacidad de las personas empleadas dan forma a qué puede recopilarse y quién puede ver los resultados, sobre todo entre jurisdicciones. El rol de la persona examinadora es neutral: establecer hechos, preservar originales, documentar métodos para que otra persona examinadora pueda repetir el trabajo y declarar límites donde la evidencia no estuvo disponible o fue alterada. Las investigaciones internas suelen apoyar procesos de recursos humanos, reclamaciones de seguros o preguntas regulatorias sin convertirse en casos penales. Los enunciados de examen ponen a prueba la disciplina de alcance con peticiones de buscar cuentas personales, leer archivos no relacionados o entregar imágenes sin procesar a gerencias. Las respuestas correctas mantienen el alcance acordado, protegen el material privado no relacionado encontrado incidentalmente y derivan las cuestiones legales al asesoramiento jurídico.

### Orden de volatilidad y adquisición

La evidencia decae a ritmos distintos, lo que se llama orden de volatilidad. Las conexiones de red, el contenido de la memoria y los procesos en ejecución desaparecen al reiniciar o perder energía. Los archivos de disco persisten más pero cambian cuando los sistemas escriben registros y datos temporales. La persona examinadora captura primero los elementos más volátiles: memoria viva y estado de red donde sea lícito y seguro, después imágenes de disco mediante bloqueadores de escritura o métodos verificados de obtención de imágenes, y luego registros ya preservados en el centro. Fotografiar pantallas, anotar procesos en ejecución y registrar desfases de hora del sistema ayudan a la correlación posterior. Se hacen copias de trabajo desde los originales, y el análisis ocurre sobre copias para que los originales permanezcan prístinos. El cálculo de hash en la adquisición y en cada punto de verificación prueba que las copias coinciden con los originales, con valores registrados en las notas de custodia. Quienes reinician una máquina sospechosa para instalar herramientas han destruido la primera capa de evidencia. Las opciones de examen deben respetar el orden de volatilidad y la verificación de adquisición. La rapidez importa, pero capturar con rapidez en el orden correcto supera a una imagen perfecta de una memoria vacía tras reiniciar.

### Cadena de custodia y manejo

La cadena de custodia es la vida documentada de un elemento de evidencia desde su incautación o recepción hasta su almacenamiento, análisis y devolución o eliminación. Cada entrada registra identificadores del elemento, valores de hash cuando corresponda, quién tuvo el elemento, cuándo, por qué accedió a él y dónde se almacenó. El embalaje a prueba de manipulación, el almacenamiento con llave y los registros de acceso apoyan el rastro documental. Las interrupciones en la custodia no siempre destruyen una investigación, pero invitan a impugnar que la evidencia fue alterada o intercambiada, lo cual debilita los resultados en recursos humanos, cuestiones legales y seguros. El manejo digital refleja la disciplina física: preservación central de registros antes de la rotación, copias de análisis de solo lectura, notas de sincronización horaria y versiones de herramientas registradas en el informe. Los datos personales en la evidencia necesitan minimización, límites de acceso y retención bajo orientación legal. Los enunciados de examen plantan brechas de custodia con casualidad, como una unidad pasada de mano en mano durante un fin de semana sin registro. La corrección es un registro de custodia iniciado en la recopilación, no reconstruido de memoria después.

### Análisis e informe

El análisis examina copias en busca de artefactos pertinentes para las preguntas acordadas: uso de cuentas, acceso y creación de archivos, ejecución de programas, conexiones de red, recuperación de elementos eliminados cuando las herramientas lo permiten, y reconstrucción de cronologías entre fuentes. Las personas examinadoras distinguen observación de inferencia. Una línea de registro que muestra un inicio de sesión correcto es una observación. La afirmación de que una persona concreta estaba ante el teclado es una inferencia que necesita corroboración como registros de credenciales o imágenes de cámara. Los informes declaran métodos, herramientas, alcance, hallazgos ligados a referencias de pruebas, explicaciones alternativas consideradas y limitaciones. Los hallazgos negativos importan: ninguna evidencia de exfiltración en las fuentes examinadas no prueba que no ocurriera en otra parte. Los hallazgos alimentan la erradicación del incidente, las decisiones de recursos humanos por canales autorizados y las correcciones de controles. Compartir más allá de las personas destinatarias con necesidad de conocer viola la privacidad y el alcance. Las respuestas de examen deben informar hechos dentro del alcance, etiquetar la inferencia, preservar los originales para un nuevo examen y evitar afirmaciones legales concluyentes que pertenecen al asesoramiento jurídico o a los tribunales.

## Cómo funciona en la práctica

La persona examinadora preserva la estación de trabajo del contratista bajo un registro de custodia. El extracto siguiente muestra los pasos de adquisición y la verificación mediante hash.

```text
Extracto del registro de adquisición, estación de trabajo WS-4471
Autorización: solicitud de RR. HH. y legal INV-88; alcance limitado a la estación de trabajo y las cuentas de la empresa
Primero, capturar los datos volátiles:
  Se fotografió la pantalla; la hora del sistema tenía una desviación de +42 segundos respecto de NTP
  Se enumeraron los procesos en ejecución y las conexiones de red a partir de la captura de memoria activa
  Imagen de memoria capturada en la unidad de evidencias; sha256 registrado en el registro de custodia
Adquisición de disco:
  El examinador retiró la unidad después del apagado y conectó un bloqueador de escritura
  Se creó una imagen de disco en una copia de análisis; sha256 coincidió al principio y al final
  Unidad original sellada, etiquetada y almacenada en un armario de evidencias cerrado con llave
Entradas de custodia: examinador, responsable de evidencia digital, ubicación de almacenamiento, fechas y motivos
Análisis solo en copias; originales intactos; no se abrieron archivos personales ajenos al caso
```

El orden de volatilidad impulsó la secuencia: memoria y estado vivo antes del apagado, imagen de disco mediante un bloqueador de escritura, hashes en cada etapa y análisis confinado a copias. El registro de custodia comenzó en la recopilación y las exclusiones de alcance protegieron material que la investigación no tenía autoridad para abrir. La notación del desfase horario evita conflictos falsos de cronología después. Para el examen, haga cuatro preguntas a todo enunciado forense. ¿Estaban definidos la autoridad y el alcance? ¿Se capturó la evidencia volátil en orden? ¿Pueden la custodia y los hashes probar la integridad? ¿Separa el informe hechos de inferencias dentro de límites? Fallar en cualquiera debilita toda la investigación.

### Comparación

| Capa de evidencia | Volatilidad | Regla de manejo |
| --- | --- | --- |
| Conexiones de red y memoria | Se pierden al reiniciar o perder energía | Capture en vivo primero donde sea lícito y seguro |
| Procesos en ejecución y pantallas | Cambian en minutos | Fotografe y enumere antes del apagado |
| Imágenes de disco | Persisten pero mutan con escrituras del sistema | Bloqueador de escritura, hash de originales y copias |
| Registros centrales | Rotan según calendario | Preserve exportaciones antes de que la retención las elimine |
| Elementos en papel y físicos | Pueden perderse o intercambiarse | Embalaje sellado con entradas de custodia |

Capture en orden de volatilidad, verifique con hashes y analice copias. Un reinicio rápido destruye primero la evidencia más frágil.

:::predict Una transferencia de evidencias tiene un recibo firmado y el tamaño de archivo coincide, pero el custodio receptor registra un resumen de integridad diferente. ¿Qué debe hacer el custodio antes del análisis?
Mantenga separada la copia recibida y documente la discrepancia. Confirme con el remitente el algoritmo, la identidad del archivo y los valores registrados. Siga el procedimiento de evidencias para verificar u obtener una copia de reemplazo documentada. El tamaño del archivo y el recibo no demuestran que el contenido sea idéntico.
:::

:::warning Errores comunes
- Reiniciar una máquina sospechosa en vivo antes de capturar memoria y estado de red.
- Analizar evidencia original en lugar de copias de trabajo verificadas.
- Pasar unidades de mano en mano sin entradas de custodia, fechas ni motivos.
- Buscar más allá del alcance autorizado en material personal no relacionado.
- Informar inferencias sobre una persona como hechos probados desde una sola línea de registro.
:::

:::exam-lens Enfoque del examen
- Defina la autoridad, el alcance y los deberes neutrales de la persona examinadora antes de recopilar evidencia.
- Capture la evidencia en orden de volatilidad desde el estado vivo hasta las imágenes de disco.
- Mantenga la cadena de custodia con personas que la manejan, motivos, almacenamiento y valores de hash.
- Verifique las copias contra los originales y analice solo copias de trabajo.
- Informe observaciones, inferencias, alternativas y límites dentro del alcance.
:::

## Resumen

- La forense preserva la evidencia para que los hallazgos resistan el escrutinio legal, de recursos humanos y de seguros.
- El orden de volatilidad decide qué se captura primero, desde la memoria antes que las imágenes de disco.
- La cadena de custodia registra cada persona que maneja un elemento de evidencia, cada acción y cada transferencia.
- La verificación mediante hash prueba que las copias coinciden con los originales cuando las comprobaciones quedan registradas.
- El análisis separa los hechos probados de la inferencia y declara los límites con claridad.
