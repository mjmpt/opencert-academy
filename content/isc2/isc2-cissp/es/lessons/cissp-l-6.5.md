---
id: cissp-l-6.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.5
lang: es
title: Realizar o facilitar auditorías de seguridad
summary: Auditorías internas, externas y de terceros, desde la planificación hasta el informe, evidencias de auditoría y muestreo, independencia
  del auditor, y cómo se usan los informes SOC 1, SOC 2 y SOC 3 y los exámenes Tipo I y Tipo II.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/audit
  title: Audit (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - audit
- url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
  title: SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - assessing security and privacy controls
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
Una empresa de software vende una plataforma de RR. HH. en la nube a grandes empleadores. Cada cliente empresarial envía un cuestionario de seguridad de 300 preguntas, y dos de ellos quieren enviar a sus propios auditores a las instalaciones. El director comercial calcula que la empresa dedica una persona a tiempo completo al año a responder cuestionarios. Al mismo tiempo, la propia empresa depende de un proveedor de alojamiento en la nube y de un procesador de nóminas, y nunca ha revisado sus informes de auditoría. El CISO propone dos cambios: encargar un examen SOC 2 Tipo II independiente para dar a los clientes un único informe de confianza, y empezar a revisar los informes SOC de los proveedores críticos de la empresa.
:::

## Lo que necesita saber
### Qué es una auditoría

Una **auditoría** es una revisión y un examen independientes de registros y actividades para evaluar si los controles son adecuados, asegurar el cumplimiento de las políticas y procedimientos establecidos y recomendar cambios. Tres ideas la definen: la **independencia** del auditor, los **criterios** frente a los que se audita (una norma, una regulación, un contrato o una política interna) y las **evidencias** que respaldan cada conclusión.

### Tipos de auditoría

| Tipo | Realizada por | Para quién | Ejemplo |
|---|---|---|---|
| Auditoría interna | La función de auditoría interna de la organización | La dirección y el comité de auditoría del consejo | Revisión de la gestión de accesos frente a la política |
| Auditoría externa | Un auditor externo contratado por la organización | La organización y, a menudo, partes externas | Auditoría de estados financieros; auditoría de certificación |
| Auditoría de terceros | Una parte independiente en nombre de otra parte | Clientes, reguladores, socios | Visita de auditoría de un cliente (derecho de auditoría); inspección de un regulador; examen SOC que usan los clientes |

Los equipos de seguridad **realizan** auditorías (auditorías internas, auditorías de proveedores) y también las **facilitan** (apoyando a los auditores que examinan la organización).

### El proceso de auditoría

1. **Planificación**: defina objetivos, criterios, alcance y calendario; entiende el área; evalúa el riesgo para concentrar el esfuerzo.
2. **Trabajo de campo**: recopile evidencias mediante inspección de documentos y configuraciones, entrevistas, observación y repetición de los controles.
3. **Análisis**: compare las evidencias con los criterios; identifique las excepciones y sus causas.
4. **Informe**: hallazgos, su importancia y recomendaciones; respuestas de la dirección con responsables y fechas.
5. **Seguimiento**: verifique que las acciones acordadas se han completado.

### Evidencias de auditoría y muestreo

Las evidencias deben ser **suficientes** (en cantidad) y **apropiadas** (pertinentes y fiables). Las evidencias generadas por los sistemas o obtenidas directamente por el auditor suelen ser más fiables que las declaraciones de las personas auditadas. Cuando un control se ejecuta miles de veces, los auditores usan el **muestreo**: prueban una selección de casos, como 25 solicitudes de acceso de un total de 3.000, y sacan conclusiones sobre toda la población. El tamaño de la muestra depende de la frecuencia con la que se ejecuta el control y de cuánta seguridad se necesita.

### Facilitar bien una auditoría

- Acuerda pronto el alcance, el calendario y las solicitudes de evidencias.
- Designe un único coordinador y lleve un registro de las solicitudes y las respuestas.
- Aporte las evidencias directamente desde los sistemas siempre que sea posible, con fechas.
- Responde a la pregunta formulada; no aportes material sin relación ni especule.
- Siga los hallazgos hasta su cierre después del informe.

### Informes SOC

Los informes **System and Organization Controls (SOC)** del AICPA son una forma habitual de que las organizaciones de servicios den garantías a sus clientes.

| Informe | Enfoque | Público |
|---|---|---|
| SOC 1 | Controles relevantes para la información financiera de los clientes | Dirección de los clientes y auditores financieros |
| SOC 2 | Controles relevantes para los Trust Services Criteria: seguridad, disponibilidad, integridad del procesamiento, confidencialidad y privacidad | Clientes y socios bajo acuerdo de confidencialidad (NDA) |
| SOC 3 | Resumen de un examen SOC 2 para uso general | El público; marketing |

Cada informe SOC 1 y SOC 2 puede ser:

- **Tipo I**: la opinión del auditor sobre el **diseño** de los controles en un **momento concreto**;
- **Tipo II**: la opinión del auditor sobre el diseño y la **eficacia operativa** de los controles durante un **periodo**, normalmente de seis a doce meses.

El Tipo II ofrece una garantía mucho más sólida, porque demuestra que los controles funcionaron de verdad a lo largo del tiempo.

### Usar el informe SOC de un proveedor

Leer un informe SOC 2 es algo más que comprobar que existe. Revise el **alcance** (qué servicios y ubicaciones), el **periodo**, la **opinión** (sin salvedades o con excepciones), las **excepciones** señaladas en las pruebas y los **controles complementarios de entidad usuaria**: los controles que debe operar el cliente para que funcionen los controles del proveedor, como la gestión de sus propios usuarios. Revise también las **organizaciones subcontratadas** en las que se apoya el proveedor y si están incluidas o excluidas del alcance.

## Cómo funciona en la práctica

### El proyecto SOC 2

```text
Mes 1-2   Preparación: elegir los Trust Services Criteria (seguridad, disponibilidad,
          confidencialidad); asignar controles; corregir carencias; recopilar políticas
Mes 3     Examen SOC 2 Tipo I (diseño en un momento concreto) -> primer informe para
          los clientes que esperan
Mes 4-9   Periodo de observación: los controles funcionan; evidencias recopiladas de forma continua
Mes 10    Trabajo de campo SOC 2 Tipo II: el auditor toma muestras de solicitudes de acceso,
          cambios, incidentes y copias de seguridad durante todo el periodo
Mes 11    Se emite el informe; los cuestionarios se responden con "véase el informe SOC 2" más
          una breve carta puente para cubrir la brecha hasta el siguiente periodo
```

### Revisar el informe del proveedor de alojamiento

```text
Informe: SOC 2 Tipo II, periodo del 1 de enero al 31 de diciembre, seguridad + disponibilidad
Opinión: sin salvedades
Excepciones: 2 de 25 bajas muestreadas se desactivaron tras 3 días (objetivo: 1 día)
  -> pedir al proveedor el estado de la corrección
Controles complementarios de entidad usuaria: el cliente gestiona sus propios usuarios de
  la consola y la MFA
  -> confirmar que nuestro proceso cubre esto
Subcontratada: la colocación del centro de datos queda excluida del alcance -> solicitar el
  informe de ese proveedor
```

### Comprobar si el informe de un proveedor abarca el servicio

Un procesador de nómina envía a la empresa de la plataforma de RR. HH. un informe SOC 2 Type II. El título parece pertinente, pero la persona encargada de compras revisa la descripción del servicio y descubre que el informe abarca la plataforma nacional de nómina del procesador, no el servicio de identidad independiente que usa el personal de la empresa. El período del informe termina dos meses antes de la revisión actual. Una de las revisiones de acceso muestreadas también presenta una excepción, y el informe incluye MFA administrada por el cliente como un control complementario de la entidad usuaria. La persona revisora registra en la evaluación del proveedor la brecha de alcance, la diferencia de período, la excepción y la responsabilidad del cliente. La persona responsable de compras solicita al procesador evidencia de aseguramiento para el servicio de identidad y el estado de la excepción de la revisión de acceso. Dentro de la empresa, se verifica el proceso propio de MFA de la plataforma de RR. HH. Esta revisión no trata la opinión del auditor como garantía general para todos los servicios del proveedor. Relaciona la evidencia de aseguramiento con el servicio concreto en uso y con los controles que el cliente aún debe operar. La persona revisora guarda el informe y las notas de evaluación en el expediente del proveedor para que, en una renovación posterior, se puedan comparar los mismos límites del servicio y los asuntos pendientes.

:::predict El informe Type II del procesador de nómina abarca su plataforma nacional, pero la plataforma de RR. HH. también depende de un servicio de identidad independiente que queda fuera del alcance. ¿Puede compras considerar que el informe ofrece aseguramiento para ambos servicios?
No. Registre el alcance indicado en el informe y solicite evidencia adecuada para el servicio de identidad. Revise también el período, las excepciones y los controles complementarios de la entidad usuaria, y luego verifique internamente el control de MFA a cargo del cliente. Un informe independiente solo respalda conclusiones sobre los servicios y controles que realmente abarca.
:::

```oca-lab
{
  "id": "cissp-65-supplier-report-branch",
  "type": "branch",
  "title": "Revisar el alcance del aseguramiento de un proveedor",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Un procesador de nómina proporciona un informe SOC 2 Type II que abarca su plataforma nacional de nómina. La plataforma de RR. HH. también usa un servicio de identidad independiente que el informe omite. ¿Cuál es la evaluación adecuada?",
      "choices": [
        {
          "label": "Considere que el informe cubre todos los servicios que vende el procesador porque ambos servicios tienen el mismo proveedor.",
          "verdict": "avoid",
          "outcome": "La evaluación afirma que existe aseguramiento más allá del alcance del informe.",
          "explain": "La relación con un proveedor no demuestra que se haya examinado un servicio omitido. La conclusión debe basarse en la declaración de alcance."
        },
        {
          "label": "Registre la brecha de alcance y solicite evidencia de aseguramiento para el servicio de identidad antes de ampliar la conclusión.",
          "verdict": "best",
          "outcome": "La revisión del proveedor relaciona la evidencia con los servicios que realmente se usan.",
          "explain": "El alcance del informe limita lo que respalda su opinión. Se necesita evidencia del servicio de identidad independiente para evaluar esa dependencia.",
          "next": "controls"
        }
      ]
    },
    "controls": {
      "prompt": "El informe enumera MFA administrada por el cliente como control complementario de la entidad usuaria e incluye una excepción en una revisión de acceso. ¿Qué debe hacer el cliente a continuación?",
      "choices": [
        {
          "label": "Suponga que el auditor probó la MFA del cliente y cierre la excepción porque la opinión general no contiene salvedades.",
          "verdict": "avoid",
          "outcome": "Un control a cargo del cliente y una excepción informada quedan sin examinar.",
          "explain": "Los controles complementarios de la entidad usuaria siguen siendo responsabilidad del cliente. Una opinión general no elimina las excepciones de pruebas individuales."
        },
        {
          "label": "Verifique su propio proceso de MFA y solicite al proveedor el estado de corrección de la excepción.",
          "verdict": "best",
          "outcome": "Se da seguimiento a las responsabilidades tanto del cliente como del proveedor.",
          "explain": "El cliente debe operar los controles complementarios. Antes de completar la evaluación del proveedor, también se debe conocer el estado y el impacto de la excepción."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar un informe Tipo I como prueba de funcionamiento.** Solo cubre el diseño en un momento concreto.
- **Archivar los informes SOC de los proveedores sin leerlos.** Las excepciones y los controles de entidad usuaria importan.
- **Ignorar las organizaciones subcontratadas excluidas del alcance.** Parte del servicio puede quedar fuera del informe.
- **Auditores que auditan su propio trabajo.** La independencia es lo que da valor a la auditoría.
- **Aportar declaraciones en lugar de evidencias del sistema.** Los auditores necesitan evidencias fiables y fechadas.
- **No seguir los hallazgos de auditoría hasta su cierre.** El seguimiento forma parte del ciclo de auditoría.
:::

:::exam-lens Enfoque del examen
- Distingue las auditorías internas, externas y de terceros, y quién depende de cada una.
- Describa el proceso de auditoría, la calidad de las evidencias y el muestreo.
- Compare SOC 1, SOC 2 y SOC 3, y Tipo I frente a Tipo II.
- Explique cómo revisar el informe SOC de un proveedor, incluidos los controles de entidad usuaria y las organizaciones subcontratadas.
- Describa cómo facilitar una auditoría de forma eficaz.
:::

## Resumen

- Una auditoría es independiente, usa criterios definidos y se apoya en evidencias suficientes y apropiadas.
- Las auditorías internas, externas y de terceros sirven a públicos distintos.
- El muestreo permite a los auditores probar con eficiencia los controles frecuentes.
- SOC 1 cubre los controles de la información financiera, SOC 2 los Trust Services Criteria y SOC 3 es un resumen público.
- El Tipo I evalúa el diseño en un momento concreto; el Tipo II evalúa la eficacia operativa durante un periodo.
- Lea los informes de los proveedores atendiendo al alcance, al periodo, a las excepciones, a los controles de entidad usuaria y a las organizaciones subcontratadas.
