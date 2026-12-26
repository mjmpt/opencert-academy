---
id: cissp-l-1.2
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.2
lang: es
title: 'Conceptos de seguridad: confidencialidad, integridad, disponibilidad, autenticidad y no repudio'
summary: La tríada CIA y sus extensiones, los controles que protegen cada propiedad y cómo saber qué propiedad dañó un incidente.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
  title: SP 800-12 Rev. 1, An Introduction to Information Security (NIST)
  checked: 2026-11-23
  expect:
  - information security
- url: https://csrc.nist.gov/glossary/term/non_repudiation
  title: Non-repudiation, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - non-repudiation
- url: https://csrc.nist.gov/glossary/term/confidentiality
  title: Confidentiality (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - confidentiality
- url: https://csrc.nist.gov/glossary/term/availability
  title: Availability (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - availability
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
Un grupo hospitalario regional sufre tres sucesos distintos en un mismo trimestre. Una enfermera consulta por curiosidad el historial de una vecina. Un script de facturación redondea en silencio las unidades de dosis de un informe que usa la farmacia. Un ataque de ransomware deja fuera de servicio, durante nueve horas, el sistema de citas de los pacientes. La junta directiva le hace una sola pregunta al nuevo responsable de seguridad: "¿Qué perdimos exactamente en cada caso?". Responder exige un vocabulario preciso. El primer suceso dañó la confidencialidad, el segundo la integridad y el tercero la disponibilidad, y el registro de auditoría que demuestra quién miró qué es una cuestión de rendición de cuentas y de no repudio.
:::

## Lo que necesita saber
### La tríada CIA

Los tres objetivos clásicos de seguridad son la base de toda pregunta del CISSP.

- **Confidencialidad**: la información solo se revela a quienes están autorizados a verla. Las herramientas incluyen el cifrado, las listas de control de acceso, las etiquetas de clasificación, la necesidad de conocer y el enmascaramiento de datos.
- **Integridad**: la información y los sistemas solo se modifican de forma autorizada, y los cambios pueden detectarse. Las herramientas incluyen los hashes, las firmas digitales, el control de versiones, la validación de entradas, la gestión de cambios y la protección contra escritura. La integridad abarca la integridad de los datos (los valores son correctos) y la integridad del sistema (el sistema funciona como se pretende).
- **Disponibilidad**: los usuarios autorizados pueden acceder a la información y a los servicios cuando los necesitan. Las herramientas incluyen la redundancia, las copias de seguridad, el balanceo de carga, la planificación de capacidad, la aplicación de parches, la protección frente a DDoS y la recuperación probada.

La tríada es una forma de preguntarse para qué sirve un control. Una regla de cortafuegos sirve a la confidencialidad y a la disponibilidad. Un nodo en espera activo sirve a la disponibilidad. Una suma de comprobación sirve a la integridad. La mayoría de los controles afectan a más de un objetivo, y algunos obligan a sacrificar uno por otro: un control de acceso muy estricto puede reducir la disponibilidad, y una redundancia excesiva aumenta el número de copias que deben seguir siendo confidenciales.

### Ampliar la tríada

Los profesionales y las normas añaden más propiedades porque las tres por sí solas no cubren todas las necesidades.

| Propiedad | Significado | Control típico |
|---|---|---|
| Autenticidad | El origen o la identidad de los datos o de una persona es genuino | Firmas digitales, certificados, autenticación sólida |
| No repudio | Una parte no puede negar creíblemente una acción que realizó | Firmas digitales con claves protegidas, registros a prueba de manipulación, marcas de tiempo |
| Rendición de cuentas | Las acciones se pueden atribuir a una persona o a un proceso | Identificadores únicos, registro de auditoría, sin cuentas compartidas |
| Privacidad | Los datos personales se tratan con condiciones lícitas y justas | Minimización, consentimiento, límites de finalidad |
| Seguridad física | Los sistemas no dañan a las personas ni al mundo físico | Diseño a prueba de fallos, sistemas instrumentados de seguridad, anulación manual |

El no repudio merece atención. Depende de combinar la prueba de origen con la prueba de integridad. Un hash por sí solo muestra si el contenido cambió o no, pero no quién lo produjo. Una contraseña compartida no puede dar no repudio, porque varias personas podrían haberla usado. Las firmas hechas con una clave privada que controla una sola persona sí pueden darlo.

### El opuesto de la CIA

Algunos manuales nombran los fallos como la tríada DAD: divulgación, alteración, destrucción (o denegación). Asociar un incidente con la divulgación, la alteración o la destrucción es la vía más rápida hacia el objetivo correcto.

### Ideas relacionadas que el examen mezcla

- **Identificación, autenticación, autorización y contabilidad (AAA)**: quién dice ser, la prueba de esa afirmación, qué puede hacer y el registro de lo que hizo.
- **Defensa en profundidad**: controles en capas para que ningún fallo aislado rompa la protección.
- **Mínimo privilegio y necesidad de conocer**: conceda solo el acceso necesario para el trabajo.
- **Seguridad frente a usabilidad y coste**: los controles se eligen según el valor de los activos y el apetito de riesgo, no para maximizar la protección en todos los casos.
- **Garantía**: la confianza en que los controles funcionan como se pretende, obtenida mediante pruebas y evaluación.

### Asociar controles con objetivos

Un buen responsable puede mirar cualquier control y decir qué protege. El cifrado de disco completo protege la confidencialidad de los portátiles perdidos. La monitorización de la integridad de los archivos detecta cambios no autorizados en la configuración. Un SAI y un generador mantienen la energía disponible. La segregación de funciones reduce la probabilidad de fraude, que es sobre todo un problema de integridad. La gestión de cambios protege la integridad y la disponibilidad al impedir cambios sin probar.

## Cómo funciona en la práctica

### Clasificar un incidente por objetivo

Tomemos los tres sucesos del hospital y clasifiquémoslos.

| Suceso | Qué falló | Objetivo | Respuesta probable |
|---|---|---|---|
| Una enfermera lee el historial de una vecina | Acceso más allá de la necesidad de conocer | Confidencialidad (y rendición de cuentas) | Revisar los registros de acceso, aplicar sanciones según la política, añadir alertas sobre consultas de contactos conocidos, reformar la formación |
| Un script redondea los valores de dosis | Alteración no autorizada o errónea | Integridad | Restaurar desde datos verificados, añadir validación y revisión de la lógica del informe, pasar el cambio por la gestión de cambios |
| El ransomware deja fuera de servicio la programación de citas | Servicio no disponible durante nueve horas | Disponibilidad | Activar los planes de incidentes y de recuperación, restaurar desde copias de seguridad sin conexión, revisar la segmentación y los objetivos de tiempo de recuperación |

### Puntuar el impacto con la tríada

Muchas organizaciones valoran cada activo con un impacto bajo, moderado o alto para cada objetivo, que es el método que se usa en la categorización federal de Estados Unidos. El nivel general de un sistema es el más alto de los tres. Para el sistema de citas, un registro podría tener este aspecto.

```
Sistema:          Programación de citas de pacientes
Confidencialidad: Moderada  (nombres, tipos de cita)
Integridad:       Moderada  (una cita mal asignada provoca una atención perdida)
Disponibilidad:   Alta      (las consultas no pueden funcionar sin él)
General:          Alto
```

La valoración de disponibilidad alta justifica un nodo de conmutación por error, restauraciones probadas y un objetivo de recuperación de cuatro horas. El mismo razonamiento se aplica a mayor escala al elegir controles en los dominios posteriores.

### Elegir entre objetivos enfrentados

Supongamos que un laboratorio de investigación quiere compartir archivos sin restricciones por velocidad (disponibilidad, facilidad de uso), y que el equipo jurídico exige un control de acceso estricto (confidencialidad). La responsable no elige a ojo. Pregunta qué son los datos, qué exige la ley, cuánto costaría una pérdida, y propone un diseño: uso compartido abierto para los conjuntos de datos públicos y un entorno controlado con registro para los datos regulados. El examen premia las respuestas que vinculan el control con el valor del activo y con el requisito declarado.

:::predict Evidencia: una enfermera del hospital abrió el expediente de un vecino sin relación asistencial, un informe de farmacia contiene unidades de dosis redondeadas sin aviso y el sistema de programación no estuvo disponible durante nueve horas. ¿Qué objetivo de seguridad falló en cada caso?
El acceso al expediente es una falla de confidencialidad porque la información llegó a alguien que no la necesitaba para su trabajo. El cambio de dosis es una falla de integridad porque los valores usados para la atención ya no son fiables. La interrupción es una falla de disponibilidad porque el personal autorizado no pudo usar el sistema de programación cuando lo necesitó. El equipo debe conservar los registros pertinentes y evaluar cada caso según su propio impacto. Un incidente puede afectar a más de un objetivo, por lo que la clasificación inicial debe señalar el daño más claro en vez de forzar todas las consecuencias en una sola categoría. Por ejemplo, el acceso no autorizado también plantea cuestiones de rendición de cuentas, y una interrupción puede generar dudas de integridad si quedaron transacciones incompletas.
:::

:::warning Errores comunes
- **Llamar confidencialidad a cualquier problema de datos.** Los datos corruptos o alterados son integridad. Una caída del servicio es disponibilidad.
- **Suponer que el cifrado da integridad.** El cifrado simple oculta el contenido. Sin un MAC o un modo autenticado, un atacante puede seguir modificando el texto cifrado sin que se note.
- **Pensar que un hash da no repudio.** Muestra un cambio, no un origen. Para probar quién lo hizo hace falta una firma vinculada a una clave controlada.
- **Ignorar el coste de la disponibilidad.** La redundancia, las pruebas y el personal cuestan dinero. El nivel adecuado depende del impacto en el negocio.
- **Tratar la tríada como una lista de comprobación para todos los activos.** Pondera los tres objetivos por activo. Una página pública de marketing necesita mucho más integridad y disponibilidad que confidencialidad.
- **Olvidar la seguridad física.** En la tecnología operativa, la seguridad de las personas tiene prioridad sobre todos los demás objetivos.
:::

:::exam-lens Enfoque del examen
- Asocie un incidente o un control descrito con la confidencialidad, la integridad, la disponibilidad, la autenticidad, el no repudio o la rendición de cuentas.
- Explique por qué el no repudio necesita firmas digitales o una prueba equivalente, y no credenciales compartidas.
- Sopese las compensaciones entre objetivos y elija el control que corresponde al impacto en el negocio, no el control más fuerte en abstracto.
- Reconoce que la seguridad de las personas es la primera prioridad en caso de conflicto.
- Use el vocabulario CIA y DAD para describir con precisión el efecto de un ataque.
:::

## Resumen

- Confidencialidad, integridad y disponibilidad son los objetivos centrales, y DAD describe sus fallos.
- La autenticidad, el no repudio, la rendición de cuentas, la privacidad y la seguridad física amplían el modelo.
- El no repudio necesita prueba de origen e integridad, normalmente firmas hechas con una clave privada protegida.
- Valore el impacto por objetivo y deje que la valoración más alta determine la fortaleza del control.
- Los controles suelen servir a varios objetivos y a veces obligan a sacrificar uno por otro.
- El examen pide elegir la respuesta que se ajusta a la necesidad del negocio, no la medida técnica más fuerte.
