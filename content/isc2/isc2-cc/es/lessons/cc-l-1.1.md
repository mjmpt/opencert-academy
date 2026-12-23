---
id: cc-l-1.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-1.1
lang: es
title: 'Conceptos de ciberseguridad: la tríada CIA, autenticación, no repudio y privacidad'
summary: Los objetivos que cumple cada control de seguridad (confidencialidad, integridad y disponibilidad), cómo la autenticación y el no repudio vinculan las acciones con las personas, y cómo la privacidad limita los datos personales que una organización debe conservar.
sources:
- url: https://csrc.nist.gov/glossary/term/confidentiality
  title: Confidentiality (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - authorized restrictions
- url: https://csrc.nist.gov/glossary/term/integrity
  title: Integrity (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - improper information modification
- url: https://csrc.nist.gov/glossary/term/availability
  title: Availability (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - timely and reliable access
- url: https://csrc.nist.gov/glossary/term/non_repudiation
  title: Non-repudiation (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - non-repudiation
- url: https://csrc.nist.gov/glossary/term/multi_factor_authentication
  title: Multi-factor authentication (NIST CSRC glossary)
  checked: 2026-12-23
  expect:
  - multi-factor authentication
---

:::brief Una brecha en el portal de nóminas expone fallos de CIA y no repudio
Una clínica dental llama a su contratista de TI tres veces en una semana. El lunes, una recepcionista envió por correo electrónico una lista de pacientes a la dirección equivocada. El miércoles, alguien cambió el precio de un tratamiento en el sistema de facturación y nadie puede decir quién lo hizo. El viernes, el sistema de citas estuvo caído cuatro horas porque su único servidor falló. El dueño de la clínica le hace al contratista una pregunta razonable: "¿Son tres problemas separados o uno solo?" La respuesta del contratista es que son ambas cosas. Cada llamada corresponde a un objetivo de seguridad que falló, y cada uno necesita un tipo de solución distinto.
:::

## Relacionar la tríada CIA, autenticación, no repudio y privacidad

### La tríada CIA

Casi cualquier decisión de seguridad sirve a uno o más de tres objetivos, que suelen llamarse **tríada CIA**.

- **Confidencialidad**: la información solo se revela a personas, procesos o dispositivos autorizados para verla. NIST la describe como la preservación de restricciones autorizadas de acceso y divulgación. El correo del lunes rompió la confidencialidad. Controles típicos: cifrado, listas de control de acceso, etiquetas de datos, reglas de necesidad de conocer y capacitación del personal.
- **Integridad**: la información y los sistemas están protegidos contra modificaciones o destrucción indebidas, y los cambios pueden detectarse. El cambio de precio del miércoles rompió la integridad. Controles típicos: permisos, aprobación de cambios, registros de auditoría, hashes y firmas digitales, validación de entradas.
- **Disponibilidad**: los usuarios autorizados tienen acceso oportuno y confiable a la información y a los sistemas cuando lo necesitan. La caída del viernes rompió la disponibilidad. Controles típicos: redundancia, copias de seguridad, planificación de capacidad, parches y protección contra denegación de servicio.

La seguridad es un equilibrio. Bloquear cada archivo tras tres aprobaciones protege la confidencialidad, pero perjudica la disponibilidad. Dejar todo abierto es cómodo, pero perjudica la confidencialidad y la integridad. El punto de equilibrio correcto depende del valor de la información y de la tolerancia al riesgo de la organización.

### Autenticación, autorización y contabilidad

Tres ideas relacionadas suelen aparecer juntas.

- **Identificación** es una afirmación: "Soy el usuario jsilva."
- **Autenticación** comprueba esa afirmación. Los factores son de tres tipos: algo que **sabe** (contraseña, PIN), algo que **tiene** (aplicación en el teléfono, token de hardware, tarjeta inteligente) y algo que **es** (huella dactilar, rostro, voz).
- **Autorización** decide qué puede hacer una identidad ya autenticada, por ejemplo leer historiales de pacientes pero no cambiar precios.
- **Contabilidad** (o auditoría) registra lo que hizo la identidad, para que las acciones puedan revisarse después.

### Autenticación multifactor

La **autenticación multifactor (MFA)** usa al menos **dos tipos de factor distintos**. Una contraseña más un código de un solo uso de una aplicación del teléfono es MFA. Una contraseña más una pregunta de seguridad sigue siendo un solo tipo de factor, porque ambas cosas son algo que sabe. La MFA bloquea la mayoría de los ataques que dependen de contraseñas robadas o adivinadas, por eso es uno de los controles más eficaces que una organización pequeña puede activar.

### No repudio

El **no repudio** significa que una persona no puede negar de forma creíble haber realizado una acción, como enviar un mensaje o aprobar un pago. Necesita dos cosas: una **autenticación sólida** que vincule la acción con una sola persona, y un **registro que no pueda alterarse** sin que se detecte, como una firma digital o un registro de auditoría protegido. Las cuentas compartidas destruyen el no repudio, porque cualquiera de varias personas pudo haber actuado. Si el sistema de facturación hubiera usado cuentas nominales y guardado registros de cambios por usuario, la pregunta del miércoles tendría respuesta en minutos.

### Privacidad

La **privacidad** es el derecho de las personas a controlar cómo se recopila, usa, comparte y conserva su información personal. Seguridad y privacidad se superponen, pero no son lo mismo:

- La seguridad protege los datos contra acceso, cambio o pérdida no autorizados.
- La privacidad decide **qué datos personales debe recopilar, para qué fin y durante cuánto tiempo**.

Leyes como el Reglamento General de Protección de Datos (RGPD) de la Unión Europea y muchas leyes nacionales y estatales fijan reglas para los datos personales: recopilar solo lo necesario (minimización de datos), informar a las personas sobre lo que se hace con sus datos, conservarlos no más de lo necesario y protegerlos. Una clínica que guarda los datos bancarios completos de sus pacientes "por si acaso" tiene un problema de privacidad, aunque su base de datos esté bien protegida.

### La IA y la tríada

El temario de 2026 reparte temas de IA en todos los dominios. Los mismos tres objetivos se aplican a los sistemas de IA:

- Un chatbot que revela los registros de otro cliente cuando alguien lo pregunta con astucia rompe la **confidencialidad**.
- Un conjunto de datos de entrenamiento envenenado por un atacante, de modo que el modelo da respuestas erróneas, rompe la **integridad**.
- Un punto de acceso al modelo inundado de solicitudes costosas hasta que deja de responder rompe la **disponibilidad**.

```oca-walkthrough
{
  "id": "cc-l-1-1-cia-assurance-flow",
  "mode": "flow",
  "platform": "ISC2 Security Principles",
  "title": "Propiedades clave de seguridad a lo largo de una transacción",
  "caption": "Confidentiality, Integrity, Availability y Non-Repudiation protegen distintos aspectos de una solicitud empresarial.",
  "trademark": "Diagrama ilustrativo alineado con el esquema oficial del examen ISC2 Certified in Cybersecurity (CC). ISC2 y Certified in Cybersecurity son marcas comerciales de ISC2, Inc. OpenCert Academy no está afiliada a ISC2.",
  "nodes": [
    {
      "id": "auth",
      "label": "Authentication",
      "sub": "Verificar identidad"
    },
    {
      "id": "conf",
      "label": "Confidentiality",
      "sub": "Evitar divulgación"
    },
    {
      "id": "integ",
      "label": "Integrity",
      "sub": "Evitar alteración"
    },
    {
      "id": "avail",
      "label": "Availability",
      "sub": "Mantener el servicio"
    },
    {
      "id": "nonrep",
      "label": "Non-Repudiation",
      "sub": "Prueba de la acción"
    }
  ],
  "steps": [
    {
      "label": "1. Autenticar al solicitante",
      "note": "Confirmar que el usuario o servicio es quien dice ser antes de conceder acceso.",
      "activeNodes": [
        "auth"
      ]
    },
    {
      "label": "2. Proteger la confidencialidad",
      "note": "Aplicar cifrado y controles de acceso para impedir la lectura no autorizada.",
      "activeNodes": [
        "conf"
      ]
    },
    {
      "label": "3. Verificar la integridad",
      "note": "Usar hashes, firmas o sumas de verificación para detectar cambios no autorizados.",
      "activeNodes": [
        "integ"
      ]
    },
    {
      "label": "4. Mantener la disponibilidad",
      "note": "Asegurar que los usuarios autorizados puedan acceder al servicio cuando lo necesiten.",
      "activeNodes": [
        "avail"
      ]
    },
    {
      "label": "5. Registrar el no repudio",
      "note": "Conservar registros o firmas digitales para impedir que el emisor niegue una acción.",
      "activeNodes": [
        "nonrep"
      ]
    }
  ]
}
```

## Aplicar las propiedades de seguridad en el análisis de incidentes

El contratista escribe un plan de una página para la clínica, agrupando las soluciones por objetivo:

```text
Confidencialidad (correo del lunes)
  - El cliente de correo advierte al enviar fuera del dominio de la clínica
  - Las listas de pacientes solo se envían por la mensajería segura del sistema de gestión
  - Capacitación de 30 minutos sobre el manejo de datos de pacientes
Integridad (cambio de precio del miércoles)
  - Cuentas nominales para cada miembro del personal; se elimina el acceso compartido de "recepción"
  - Los cambios de precio requieren aprobación del gerente y se registran con usuario y hora
Disponibilidad (caída del viernes)
  - Segundo servidor o sistema de citas en la nube con conmutación por error
  - Copias de seguridad nocturnas, probadas cada mes restaurándolas en una máquina de prueba
Autenticación
  - MFA en el correo y en el sistema de gestión de la clínica
Privacidad
  - Revisar qué campos de pacientes se almacenan; dejar de recopilar datos bancarios que no se necesitan
```

### Relacionar cada control con un objetivo

Cuando el dueño pregunta por qué la MFA está en la lista, el contratista la vincula con la tríada. La MFA protege la confidencialidad, porque una contraseña robada por sí sola ya no abre el correo. También respalda la integridad y el no repudio, porque cada acción queda vinculada a una persona verificada. Cada control del plan tiene al menos un objetivo asociado. Un control que no sirve a ningún objetivo es un costo sin beneficio.

### Medir si funcionó

Tres meses después, el contratista comprueba: no se reportaron correos a pacientes enviados por error, cada cambio de precio tiene un aprobador en el registro y el sistema de citas sobrevivió a una prueba en la que se apagó el servidor principal. Cada objetivo tiene ahora evidencia, no solo una política escrita.

### Verificar el resultado con una muestra de evidencias

La clínica debe verificar cada objetivo con evidencias que correspondan a ese objetivo. Para la confidencialidad, el administrador puede revisar una muestra pequeña de mensajes salientes con listas de pacientes y confirmar que se usó el canal seguro aprobado. Para la integridad, compare una muestra de cambios de precios de tratamientos con la aprobación del gerente y la cuenta nominal del registro de auditoría. Para la disponibilidad, anote el resultado de una prueba de restauración programada y confirme que el personal puede acceder al sistema de citas después de una prueba planificada de conmutación por error. Estas comprobaciones no demuestran que todos los eventos fueran seguros; muestran si los controles funcionan en la ruta revisada.

Anote qué se comprobó, cuándo, el resultado y quién responde por el control. Si un registro muestra una cuenta compartida, la clínica no puede vincular una acción con seguridad a una persona, aunque el sistema haya anotado un nombre de usuario. Si falla una restauración, el equipo tiene pruebas de una brecha de disponibilidad y puede abrir un elemento correctivo de riesgo. La revisión de privacidad es distinta: enumere los campos del paciente que realmente necesita el proceso de citas, elimine los que carezcan de un propósito aprobado y defina una regla de conservación para los demás. Ese rastro permite revisar la decisión sin recopilar datos de pacientes adicionales.

:::predict Un atacante altera el importe de una factura firmada sin volverla ilegible ni detener el sistema. ¿Qué propiedad falló primero?
Falló la integridad porque los datos se modificaron sin autorización. Después conviene revisar autenticación y no repudio para verificar el origen.
:::

:::warning No confundir confidencialidad con privacidad o integridad
- **Pensar que el cifrado protege la integridad por sí solo.** El cifrado protege sobre todo la confidencialidad. Los hashes y las firmas detectan los cambios.
- **Llamar MFA a dos contraseñas.** Los factores deben ser de tipos distintos.
- **Confundir autenticación con no repudio.** El no repudio también necesita un registro confiable y a prueba de manipulaciones.
- **Tratar la privacidad como si fuera solo seguridad.** La privacidad también pregunta si los datos deberían recopilarse.
- **Ignorar la disponibilidad** porque parece un asunto de operaciones. Una caída también es un fallo de seguridad.
:::

:::exam-lens Distinguir cada concepto clave de ciberseguridad según el síntoma
- Clasificar un incidente o un control como confidencialidad, integridad o disponibilidad.
- Distinguir identificación, autenticación, autorización y contabilidad.
- Reconocer una MFA real y por qué usa tipos de factor distintos.
- Explicar qué necesita el no repudio y por qué las cuentas compartidas lo rompen.
- Explicar la privacidad como control sobre los datos personales, incluida la minimización de datos.

Puntos clave:

- La confidencialidad, la integridad y la disponibilidad son los tres objetivos centrales de seguridad.
- La autenticación comprueba la identidad con factores que sabe, tiene o es.
- La MFA combina al menos dos tipos de factor distintos.
- El no repudio necesita autenticación sólida más un registro a prueba de manipulaciones.
- La privacidad regula qué datos personales se recopilan, por qué y durante cuánto tiempo.
:::
