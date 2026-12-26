---
id: cissp-l-1.6
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.6
lang: es
title: Políticas, estándares, procedimientos, directrices y líneas base
summary: La jerarquía de documentos, quién aprueba cada nivel, cómo se relacionan entre sí y cómo mantenerlos actualizados.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/12/r1/final
  title: SP 800-12 Rev. 1, An Introduction to Information Security (NIST)
  checked: 2026-11-23
  expect:
  - information security
- url: https://csrc.nist.gov/glossary/term/baseline_configuration
  title: Baseline configuration, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - baseline configuration
- url: https://csrc.nist.gov/glossary/term/security_policy
  title: Security policy (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - security policy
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
Una startup de tecnología sanitaria ha pasado de 20 a 300 empleados en dos años. Durante una auditoría de un cliente, el evaluador pide ver la "política de seguridad de la información", el "estándar de contraseñas" y el "procedimiento para revocar accesos". La startup presenta un único documento de 40 páginas que mezcla intenciones generales, configuraciones concretas, capturas de pantalla paso a paso y consejos personales. Nadie sabe qué partes son obligatorias, quién las aprobó o cuándo se revisaron por última vez. El auditor escribe un hallazgo. Al nuevo responsable de seguridad se le pide rehacer el conjunto de documentación para que directivos, administradores y personal general reciban lo que necesitan.
:::

## Lo que necesita saber
### La jerarquía de la documentación

La documentación de seguridad forma capas. Cada capa responde a una pregunta distinta para un lector distinto.

| Capa | Pregunta que responde | ¿Obligatoria? | Público | Estabilidad |
|---|---|---|---|---|
| Política | ¿Qué exige la organización y por qué? | Sí | Todos, aprobada por la alta dirección | Cambia poco |
| Estándar | ¿Qué tecnología, configuración o medida concreta debe usarse? | Sí | Personal de TI y de seguridad | Cambia con la tecnología |
| Línea base | ¿Qué configuración mínima se aplica a una clase de sistemas? | Sí | Administradores | Se actualiza con los cambios de versión |
| Procedimiento | ¿Cuáles son los pasos exactos para hacer una tarea? | Sí, cuando se realiza la tarea | Operadores | Cambia con frecuencia |
| Directriz | ¿Qué consejo ayuda a hacerlo bien? | No, recomendada | Cualquiera | Flexible |

Las políticas son amplias y breves. Una política dice "el acceso a datos confidenciales debe aprobarlo el propietario de los datos y revisarse con regularidad". Un estándar dice "las aprobaciones usan el formulario de solicitud de acceso y las revisiones se hacen cada trimestre". Un procedimiento guía a un administrador para eliminar una cuenta en el directorio.

### Tipos de política

- **Política organizativa (de programa)**: fija la finalidad, el alcance y la autoridad del programa de seguridad, y la firma la alta dirección.
- **Política específica de un tema**: cubre un asunto concreto, como el uso aceptable, el trabajo remoto, los dispositivos móviles o el cifrado.
- **Política específica de un sistema**: se aplica a un sistema o clase concreta, como la plataforma de nóminas.

Las políticas deben indicar quién está cubierto, qué se exige, quién lo hace cumplir, qué ocurre en caso de incumplimiento y cómo se solicitan las excepciones.

### Redactar políticas que funcionen

- Lenguaje sencillo y enunciados breves de requisitos ("debe", "no debe").
- Alcance y propiedad claros.
- Vinculadas a los objetivos del negocio y a las obligaciones legales.
- Aprobadas por alguien con autoridad, comunicadas a todas las personas afectadas y reconocidas por el personal.
- Respaldadas por consecuencias, que RR. HH. y el área legal deben apoyar.
- Revisadas al menos una vez al año y tras cambios importantes o incidentes.

### Desarrollar el conjunto paso a paso

1. Determine la necesidad: ley, contrato, riesgo, hallazgo de auditoría o incidente.
2. Redacte con aportaciones de legal, RR. HH., TI y los propietarios del negocio.
3. Revise y corrija.
4. Obtenga la aprobación del órgano que autoriza.
5. Publique y forme al personal.
6. Mida el cumplimiento y gestione las excepciones.
7. Revise y retire o actualice.

### Excepciones y dispensas

A veces no se puede cumplir una norma. Una excepción documentada indica el requisito, el motivo, el riesgo aceptado, los controles compensatorios, el responsable y una fecha de caducidad. Las excepciones se registran y se revisan. Una excepción sin fecha de fin se convierte en un hueco permanente oculto.

### Líneas base

Una línea base define la configuración mínima segura para un tipo de sistema, por ejemplo, un sistema operativo de servidor, una base de datos o un dispositivo de red. Los puntos de referencia del sector, como los de CIS o las guías de endurecimiento de los fabricantes, son puntos de partida habituales. La adaptación ajusta la línea base a las necesidades de la organización, y las desviaciones se documentan. Las líneas base conectan la política con la gestión de configuración y facilitan producir evidencias para la auditoría.

### La ley y la regulación dan forma al contenido

Algunas políticas las exige la ley o un contrato, como la respuesta a brechas o la retención de registros. Referencie la fuente, para que, cuando cambie la norma, el propietario de la política sepa qué documentos actualizar.

## Cómo funciona en la práctica

### Reestructurar las 40 páginas de la startup

1. Enumere cada afirmación del documento y etiquétela como intención, requisito, configuración, paso o consejo.
2. Traslade las intenciones a una política de seguridad de la información de dos a cuatro páginas.
3. Traslade los requisitos a estándares por tema: autenticación, cifrado, registro, retención, terceros.
4. Traslade las configuraciones a líneas base, una por plataforma.
5. Traslade los pasos a procedimientos que sean propiedad de los equipos que los ejecutan.
6. Ponga los consejos en directrices, por ejemplo, una hoja de consejos para el gestor de contraseñas.

Una pequeña tabla de trazabilidad mantiene coherente el conjunto.

| Enunciado de la política | Estándar | Línea base | Procedimiento |
|---|---|---|---|
| El acceso a los datos de pacientes se limita a la necesidad y se revisa | Estándar de control de acceso v2.1 | Convención de nombres de grupos del directorio y línea base de MFA | Procedimiento de revisión trimestral de accesos |
| Los datos en tránsito y en reposo se cifran | Estándar de criptografía v1.4 | Línea base de configuración TLS | Procedimiento de renovación de certificados |
| Quien se va pierde el acceso de inmediato | Estándar de alta, cambio y baja | Línea base de automatización del ciclo de vida de cuentas | Lista de comprobación de baja para los responsables |

### Un registro de excepción de ejemplo

```
ID de excepción:  EX-0231
Requisito:        MFA en todas las consolas de administración (Estándar de control de acceso 4.2)
Sistema:          Controlador de laboratorio heredado, sin soporte de MFA
Riesgo aceptado:  Medio, revisado por el CISO
Compensatorio:    Host de salto dedicado con MFA, consola accesible solo desde él,
                  grabación de sesiones, revisión trimestral
Responsable:      Responsable de operaciones de laboratorio
Caduca:           2027-03-31 (sustituir el controlador, proyecto PRJ-88)
```

### Ciclo de revisión

Un calendario enumera cada documento, su responsable, la fecha de aprobación y la siguiente revisión. Los desencadenantes fuera del calendario incluyen un incidente grave, una fusión, una nueva normativa o una nueva tecnología. El historial de versiones registra qué cambió y quién lo aprobó. Los documentos retirados se archivan para la auditoría.

:::predict Una persona administradora descubre que el procedimiento escrito indica desactivar cuentas en un día, mientras que la política aprobada exige eliminarlas sin demora y la norma de identidad establece un límite de cuatro horas. ¿Qué instrucción rige el trabajo?
La norma de cuatro horas es el control obligatorio específico, y el procedimiento debe corregirse para que coincida. La persona administradora aplica el requisito aprobado más estricto, registra la discrepancia y remite la corrección del documento a su responsable. Un procedimiento no puede debilitar una política o norma de manera tácita.
:::
```oca-lab
{
  "id": "cissp-1-6-doc-control",
  "type": "branch",
  "title": "Resolver un procedimiento de acceso contradictorio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un procedimiento permite eliminar una cuenta el siguiente día hábil, pero la norma de acceso aprobada exige hacerlo en un plazo de cuatro horas. ¿Qué debe hacer la persona administradora de guardia?",
      "choices": [
        {
          "label": "Aplicar el límite de cuatro horas e informar del conflicto en el procedimiento a su responsable.",
          "verdict": "best",
          "outcome": "El acceso se elimina dentro del plazo obligatorio y se registra la brecha documental.",
          "explain": "Un procedimiento no puede rebajar el control exigido por una norma aprobada.",
          "next": "second"
        },
        {
          "label": "Seguir el procedimiento porque describe los pasos operativos.",
          "verdict": "avoid",
          "outcome": "La cuenta podría permanecer activa más allá del límite aprobado.",
          "explain": "El detalle operativo no autoriza un requisito menos estricto."
        }
      ]
    },
    "second": {
      "prompt": "La persona responsable del procedimiento pregunta cómo resolver la discrepancia. ¿Cuál es la vía de actualización adecuada?",
      "choices": [
        {
          "label": "Permitir que cada persona administradora elija un plazo según su carga de trabajo.",
          "verdict": "avoid",
          "outcome": "La eliminación de cuentas sería incoherente entre los equipos.",
          "explain": "La discreción del personal no puede sustituir un límite obligatorio aprobado."
        },
        {
          "label": "Pida a la persona responsable del documento que revise y apruebe el procedimiento y después comunique el cambio.",
          "verdict": "best",
          "outcome": "Los pasos escritos coinciden con el requisito que rige.",
          "explain": "La revisión controlada conserva la responsabilidad, la aprobación y un registro operativo útil."
        }
      ]
    }
  }
}
```
### Cerrar la brecha documental

La persona administradora registra el conflicto en el sistema de cambios e incluye enlaces a la norma aprobada y al procedimiento obsoleto. La acción inmediata sobre la cuenta respeta el límite de cuatro horas. La persona responsable del documento comprueba si otros equipos usan el mismo procedimiento, actualiza los pasos y el historial de aprobaciones, e informa a quienes operan el sistema cuándo entra en vigor la revisión. Una fecha de revisión y una persona responsable identificada evitan que la corrección quede como un archivo sin seguimiento. El personal puede seguir usando una pauta como consejo útil, pero no debe presentarse como una regla obligatoria ni utilizarse para anular la norma aprobada.

:::warning Errores comunes
- **Mezclar las capas.** Una política llena de comandos caduca rápido y confunde a los directivos.
- **Políticas que nadie aprobó ni leyó.** Un documento sin aprobar no tiene autoridad, y uno que nadie lee no se seguirá.
- **Sin cumplimiento.** Las normas sin consecuencias ni monitorización son deseos.
- **Excepciones permanentes.** Fije una caducidad y controles compensatorios.
- **Tratar las directrices como obligatorias.** Las directrices son consejos, y el examen espera que sepa la diferencia.
- **Copiar una plantilla sin cambios.** La política debe ajustarse al riesgo, la cultura y el entorno legal de la organización.
:::

:::exam-lens Enfoque del examen
- Clasifique un enunciado dado como política, estándar, línea base, procedimiento o directriz.
- Sabe que la alta dirección aprueba la política y es responsable de ella.
- Reconoce el valor de adaptar una línea base y de documentar las desviaciones.
- Comprende el ciclo de vida de la política: necesidad, redacción, aprobación, comunicación, cumplimiento y revisión.
- Elija respuestas que relacionen los documentos con los objetivos del negocio y las obligaciones legales.
:::

## Resumen

- La política enuncia la intención requerida. Los estándares, las líneas base y los procedimientos la concretan. Las directrices aconsejan.
- La dirección aprueba y hace cumplir la política, y el personal la reconoce.
- Las líneas base dan una configuración mínima segura que se puede auditar.
- Las excepciones requieren aceptación del riesgo, controles compensatorios y una fecha de fin.
- Revise según un calendario y tras desencadenantes como incidentes o cambios legales.
- Mantenga separadas las capas para que cada lector encuentre lo que necesita.
