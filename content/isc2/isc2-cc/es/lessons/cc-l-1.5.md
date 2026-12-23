---
id: cc-l-1.5
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-1.5
lang: es
title: 'Conducta profesional y ética: el Código de Ética de ISC2 en la práctica'
summary: El preámbulo del Código de Ética de ISC2 y sus cuatro cánones en orden de prioridad, cómo aplicarlos a dilemas reales del trabajo, y cómo un profesional reporta una posible infracción.
sources:
- url: https://www.isc2.org/ethics
  title: ISC2 Code of Ethics
  checked: 2026-12-23
  expect:
  - code of ethics
  - protect society
- url: https://www.isc2.org/about/governance/professional-conduct-committee
  title: ISC2 Professional Conduct (Ethics) Committee
  checked: 2026-12-23
  expect:
  - ethical misconduct
---

:::brief Un gerente pide ocultar un hallazgo de auditoría antes del lanzamiento
Un analista de seguridad junior en una empresa de nóminas descubre que un compañero ha estado leyendo los registros salariales de otros empleados sin ninguna razón de negocio. La misma semana, el gerente del analista le pide que firme un informe de escaneo de vulnerabilidades como "limpio", aunque quedan abiertos dos hallazgos críticos, porque mañana hay una demostración para un cliente. El analista tiene la certificación CC de ISC2 y recuerda haber aceptado un código de ética. Quiere saber qué exige realmente el código y en qué orden.
:::

## Aplicar los cuatro cánones del ISC2 Code of Ethics en orden

### Por qué un código de ética

Los profesionales de seguridad tienen acceso a sistemas e información sensibles, y sus recomendaciones afectan la seguridad y el dinero de otras personas. Un código de ética fija expectativas de conducta que van más allá de lo que exige la ley. Cada miembro de ISC2, incluidos los titulares de CC, acepta seguir el **Código de Ética de ISC2**. Incumplirlo puede llevar a una queja, a una revisión ética y a la pérdida de la certificación.

### El preámbulo

El preámbulo establece que la seguridad y el bienestar de la sociedad y el bien común, el deber hacia los mandantes (empleadores y clientes) y el deber de los miembros entre sí exigen que los miembros cumplan, y sean vistos cumpliendo, los más altos estándares de conducta ética. El cumplimiento estricto del código es una condición de la certificación.

### Los cuatro cánones, en orden

El código tiene **cuatro cánones**. Cuando entran en conflicto, el **orden importa**: los cánones anteriores tienen prioridad.

1. **Proteger a la sociedad, el bien común, la confianza pública necesaria y la infraestructura.**
   Piense primero en el público en general. Ejemplos: no ocultar una falla que pone en riesgo la seguridad pública; apoyar prácticas seguras que mantienen la confianza en los sistemas.
2. **Actuar con honor, honestidad, justicia, responsabilidad y legalidad.**
   Decir la verdad, cumplir los compromisos, respetar la ley, evitar los conflictos de interés, dar asesoramiento justo y preciso.
3. **Prestar servicios diligentes y competentes a los mandantes.**
   Los mandantes son su empleador, sus clientes y aquellos a quienes sirve. Haga bien su trabajo, manténgase dentro de su competencia, proteja su información confidencial y mantenga sus habilidades actualizadas.
4. **Promover y proteger la profesión.**
   Apoye a otros profesionales, comparta conocimientos, evite acciones que dañen la reputación de la profesión y no se asocie profesionalmente con quienes la socaven.

Una ayuda para recordarlo: **sociedad, honor, mandantes, profesión**.

### Aplicar el orden

El orden resuelve los conflictos. Si un empleador (canon 3) pide algo deshonesto (canon 2) o dañino para el público (canon 1), gana el canon superior. La lealtad a un empleador nunca justifica mentir ni poner en peligro al público.

### Reportar infracciones

Para presentar una queja formal ante ISC2, identifique el canon afectado y explique qué perjuicio le causó la conducta. Para los cánones 1 y 2, cualquier persona que alegue haber sufrido un perjuicio puede presentar una queja. Para el canon 3, solo puede hacerlo el empleador del miembro o un cliente con una relación contractual. Para el canon 4, debe hacerlo otro profesional certificado o con licencia que se adhiera a un código de ética. El Professional Conduct Committee examina las pruebas aportadas y formula recomendaciones a la junta. No investiga por cuenta del denunciante.

### La ética más allá del código

La mayoría de las organizaciones también tienen su propio **código de conducta** y su **política de uso aceptable**. El personal de seguridad suele tener acceso privilegiado, así que la expectativa es mayor: usar el acceso solo para el trabajo asignado, respetar la privacidad, informar los conflictos de interés y nunca usar los hallazgos para obtener beneficios personales.

### La IA y la ética

Las preguntas éticas ahora incluyen la IA: usar herramientas de IA solo de las formas que aprueba la organización, no introducir datos confidenciales en modelos públicos, ser honesto cuando la IA produjo parte de un informe, y plantear inquietudes cuando un sistema de IA podría dañar a personas por decisiones sesgadas o inseguras.

### Conflictos de interés

Un **conflicto de interés** surge cuando intereses personales podrían influir en el juicio profesional. Ejemplos: recomendar un producto de una empresa en la que tiene acciones, auditar un sistema que usted construyó, o contratar como proveedor a la empresa de un familiar. La respuesta honesta es **revelar** el conflicto a su gerente y, cuando sea necesario, apartarse de la decisión. Ocultar un conflicto infringe el canon 2, aunque la decisión en sí fuera correcta.

### Confidencialidad de lo que conoce

El trabajo de seguridad expone a los profesionales a información sensible: datos salariales, investigaciones, vulnerabilidades, incidentes. El canon 3 incluye proteger la información confidencial de los mandantes. No comente los hallazgos con amigos, no publique detalles del incidente de un empleador en redes sociales, ni reutilice datos de un cliente en un ejemplo de capacitación sin permiso. La confidencialidad continúa después de dejar un trabajo.

### Competencia

El canon 3 también exige un servicio **competente**. Si una tarea está fuera de sus habilidades, dilo y pide ayuda en lugar de adivinar. Mantener sus habilidades actualizadas mediante educación continua forma parte de ese deber, y por eso las certificaciones de ISC2 exigen créditos de educación profesional continua.

## Resolver deberes en conflicto mediante escalado ético documentado

El analista trabaja las dos situaciones:

```text
Situación 1: compañero consultando registros salariales
  Canon 2 (honesto, legal) y canon 3 (proteger los datos confidenciales del mandante)
  Acción: no investigar por cuenta propia ni confrontar en público; informar al gerente
          o al responsable de seguridad con hechos (qué se vio, cuándo, en qué sistema)
  No hacer: leer los registros uno mismo "para confirmar"; compartir chismes

Situación 2: el gerente pide firmar el escaneo como "limpio"
  El canon 2 (honestidad) prevalece sobre el canon 3 (servicio al empleador)
  El canon 1 puede aplicar si las fallas exponen datos de nómina de clientes
  Acción: negarse a firmar un informe falso; ofrecer uno honesto:
          "dos hallazgos críticos abiertos, plan de remediación, riesgo aceptado por X"
  Escalar a la dirección de seguridad si la presión continúa
```

### Una alternativa honesta

El analista propone una versión del informe que es verdadera y que aun así ayuda a la demostración: hallazgos listados, una fecha de remediación para cada uno y una línea para que el gerente acepte formalmente el riesgo hasta entonces. El gerente firma la aceptación. El analista ha servido al empleador (canon 3) sin romper la honestidad (canon 2).

### Documentar las decisiones

El analista guarda notas breves de ambas conversaciones: fechas, qué se pidió y qué se hizo. Si surgen preguntas más adelante, hay un registro de que actuó de buena fe.

### Escalar con hechos y proteger las evidencias

La primera obligación del analista no es realizar una investigación privada. No abra los registros salariales del compañero para demostrar lo ocurrido, no exporte más datos ni distribuya capturas en un chat amplio. Anote solo los hechos observados durante el trabajo autorizado: fecha y hora, sistema, cuenta que muestra la vista de auditoría aprobada y la solicitud exacta de falsear el resultado del escaneo. Conserve el informe existente y los registros pertinentes según el proceso de manejo de evidencias de la organización, y limite las notas a las personas que las necesitan para revisar la inquietud.

Como el gerente participa en la solicitud de firmar un informe falso, el analista debe usar la vía alternativa designada, como la dirección de seguridad, cumplimiento o el canal de notificación de la política de la organización. Indique qué se sabe, qué sigue sin verificarse y qué decisión se solicita. El informe debe enumerar los dos hallazgos abiertos y su estado, sin declarar que el sistema está limpio. Si la dirección acepta el riesgo restante, registre a la persona autorizada para asumirlo y la decisión en el flujo de trabajo aprobado; el analista no debe presentar esa aceptación como prueba de que los hallazgos se corrigieron. Los cánones de ISC2 orientan el juicio profesional, mientras que el proceso de notificación del empleador gestiona el registro laboral. Un informe factual y limitado protege la confidencialidad y ofrece a las personas revisoras una base justa para actuar.

:::predict Un empleador pide retrasar la divulgación de un fallo grave de seguridad para proteger el precio de la acción. ¿Qué canon prevalece?
Proteger a la sociedad, el bien común, la confianza pública necesaria y la infraestructura tiene máxima prioridad.
:::

:::warning No anteponer la lealtad al empleador a la seguridad pública
- **Poner primero al empleador** cuando su petición es deshonesta o daña al público.
- **Tomar la justicia por propia mano**, por ejemplo investigar la cuenta de un compañero sin autoridad.
- **Usar el acceso privilegiado por curiosidad.**
- **Pensar que el código solo se aplica en el trabajo.** Cubre la conducta profesional en general.
- **Olvidar el orden de los cánones** cuando dos deberes entran en conflicto.
:::

:::exam-lens Evaluar escenarios éticos frente a los cuatro cánones
- Enunciar los cuatro cánones y su orden.
- Aplicar el orden para resolver un conflicto entre deberes.
- Reconocer conductas honestas, legales y competentes en un escenario.
- Saber que los miembros aceptan el código como condición de la certificación y que las quejas siguen un proceso formal.

Puntos clave:

- Todo miembro de ISC2 acepta el Código de Ética.
- Orden de los cánones: proteger a la sociedad; actuar con honor y legalidad; servir con diligencia a los mandantes; promover la profesión.
- Los cánones superiores prevalecen cuando los deberes entran en conflicto.
- Reporte las inquietudes por los canales adecuados y con hechos.
- El acceso privilegiado conlleva un deber de cuidado mayor.
:::
