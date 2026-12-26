---
id: cysa-l-2.4
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.4
lang: es
title: Tipos de controles, riesgo y programa de gestión de vulnerabilidades
summary: Categorías y funciones de controles, gestión de parches y configuración, tratamiento de riesgos, excepciones y gestión de la superficie
  de ataque.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/compensating_controls
  title: Compensating controls (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - compensating
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (Center for Internet Security)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessments
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-23
  expect:
  - controls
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
Un nuevo responsable de cumplimiento pregunta por qué algunos controles del registro se etiquetan como «preventivos» y otros como «detectivos», por qué la política del firewall es «técnica» y la política de uso aceptable es «administrativa», y por qué la dirección firmó una «aceptación del riesgo» para un sistema heredado. Estas etiquetas influyen en auditorías, presupuestos y orden de trabajo. Esta lección presenta los conceptos de tipos de controles y tratamiento de riesgos, que la siguiente convierte en un programa de gestión de vulnerabilidades.
:::

## Lo que necesita saber

### Categorías de controles

Los controles de seguridad se agrupan según quién o qué los ejecuta.

| Categoría | Significado | Ejemplos |
| --- | --- | --- |
| Administrativa o de gestión | Políticas, riesgos y decisiones de gobernanza | Política de seguridad, evaluación de riesgos y revisión de proveedores |
| Operativa | Prácticas diarias realizadas por personas | Capacitación de seguridad, gestión de incidentes y guardias físicas |
| Técnica | Implementada mediante hardware, software o configuración | Reglas de firewall, MFA, cifrado y EDR |
| Física | Protege el entorno físico | Cerraduras, tarjetas, cámaras y cercas |

NIST SP 800-53 organiza su catálogo en familias de controles, como control de acceso, auditoría y rendición de cuentas, gestión de configuración, respuesta a incidentes y evaluación de riesgos. Muchas organizaciones relacionan sus controles con esas familias.

### Funciones de los controles

Un control también tiene un propósito:

| Función | Propósito | Ejemplo |
| --- | --- | --- |
| Preventiva | Impedir que ocurra un evento | Parches, MFA y segmentación de red |
| Detectiva | Advertir de un evento mientras ocurre o después | Alertas SIEM, IDS, revisión de registros y supervisión de integridad de archivos |
| Correctiva | Reducir el daño y restaurar después de un evento | Restaurar una copia, volver a crear una imagen o aplicar una corrección |
| Disuasoria | Desanimar a los atacantes | Avisos, cámaras visibles y advertencias legales |
| Compensatoria | Sustituir un control habitual que no es viable | Aislar un sistema que no puede parchearse y aumentar la supervisión |
| Directiva | Indicar a las personas qué hacer | Políticas, normas y procedimientos |
| De respuesta | Actuar durante un incidente | Playbook de contención |

Un mismo mecanismo puede cumplir varias funciones. Un firewall impide conexiones no autorizadas y las detecta mediante registros.

### Conceptos de riesgo

- El **riesgo** es la posibilidad de pérdida: combina la probabilidad de que una amenaza explote una vulnerabilidad con el impacto. NIST SP 800-30 describe la evaluación de riesgos como la identificación de amenazas, vulnerabilidades, probabilidad e impacto.
- El **riesgo inherente** existe antes de los controles. El **riesgo residual** permanece después. La **apetencia** y la **tolerancia al riesgo** expresan cuánto está dispuesta a aceptar una organización.
- **Opciones de respuesta al riesgo:**
  - **Mitigar o reducir:** aplicar controles.
  - **Transferir o compartir:** un seguro o contrato traslada el impacto financiero.
  - **Evitar:** detener la actividad arriesgada.
  - **Aceptar:** convivir deliberadamente con el riesgo residual, con aprobación.
- **Registro de riesgos.** Lista de riesgos con seguimiento, responsable, valoración, tratamiento y fecha de revisión.
- **Términos cuantitativos.** La expectativa de pérdida única (SLE) es el valor del activo multiplicado por el factor de exposición. La expectativa de pérdida anual (ALE) es SLE multiplicada por la tasa de ocurrencia anual. Si una falla puede causar una pérdida de 200.000 en un evento con una probabilidad anual del 10 %, ALE es 20.000. Un control que cuesta 5.000 al año resulta fácil de justificar.

### Gestión de vulnerabilidades como proceso de riesgo

La gestión de vulnerabilidades es un ciclo continuo de identificación, evaluación, tratamiento e informe. Usa términos de riesgo: cada hallazgo se valora y se trata con una de las opciones anteriores.

### Otros términos del objetivo

- **Gestión de la superficie de ataque.** Descubrimiento continuo de activos expuestos.
- **Día cero.** Vulnerabilidad para la que el proveedor aún no ofrece una corrección. La respuesta se centra en detección, controles compensatorios y acción rápida.
- **Políticas, normas y procedimientos.** La política define intención, la norma fija requisitos y el procedimiento indica los pasos.
- **Marcos.** CIS Critical Security Controls ofrece un conjunto priorizado de salvaguardas. Muchas organizaciones lo usan para decidir qué implementar primero.

## Cómo funciona en la práctica

Clasifique y trate un hallazgo real.

**Hallazgo:** un servidor de archivos heredado ejecuta un sistema operativo sin soporte. Almacena planos de ingeniería y está previsto sustituirlo el próximo año.

**Paso 1: valore el riesgo.** Probabilidad: media, accesible desde la red de ingeniería y sin parches. Impacto: alto, propiedad intelectual. Nivel: alto. Estimación anual: valor del activo 500.000, factor de exposición 0,4, por lo que SLE es 200.000. Una tasa de ocurrencia anual de 0,25 da ALE de 50.000.

**Paso 2: elija una respuesta.** Opciones:

| Opción | Costo anual | Riesgo residual |
| --- | --- | --- |
| Aceptar | 0 | Alto, ALE 50.000 |
| Sustituir ahora | 120.000, pago único | Bajo |
| Aislar y supervisar, compensatorio | 8.000 | Medio, ALE reducido a unos 10.000 |
| Transferir mediante seguro cibernético | Prima de 15.000 | Cubre el impacto financiero, pero permanece la pérdida de datos |

Recomienda aislar y supervisar ahora y sustituirlo según el calendario. Se justifica gastar 8.000 para reducir ALE en 40.000.

**Paso 3: registre los controles por tipo.**

```text
Control                                  Categoría    Función
Aislamiento de red para 3 hosts          Técnico     Preventivo (compensatorio)
Supervisión de integridad de archivos en recursos compartidos    Técnico     Detectivo
Revisión semanal de acceso por el propietario de datos    Operativo     Detectivo
Plan de retirada con fecha                Gerencial   Correctivo
Copia de seguridad sin conexión y prueba de restauración       Técnico     Correctivo
```

**Paso 4: documente y apruebe.** La entrada del registro de riesgos incluye el responsable, director de ingeniería; tratamiento, mitigar de forma provisional; riesgo residual, medio; próxima revisión, en 90 días; y la aprobación. Si el responsable decide aceptar el riesgo, el registro debe indicarlo, con fecha y firma.

**Paso 5: mida.** Informe las excepciones abiertas, su antigüedad y cuántas vencieron. Una excepción vencida sin decisión es una falla de gobernanza.

### Cómo distinguir un control de una respuesta al riesgo

Pregunte: «¿Es algo que implementamos o una decisión sobre el riesgo?». Implementar MFA es un control. Decidir contratar un seguro es transferir el riesgo. Escribir una política es un control directivo. Decidir, con aprobación, no implementar MFA en un sistema es aceptar el riesgo.

### Ejemplo trabajado: clasificar controles y opciones de tratamiento

El responsable de un servicio de nómina informa que no se puede desplegar una actualización antes del procesamiento de fin de mes. El equipo cuenta con una política de acceso, un proceso de aprobación de cambios, una restricción de red y una revisión diaria de actividad privilegiada. Estas medidas tienen funciones distintas. La política y el proceso de aprobación orientan el comportamiento. La restricción de red es una salvaguarda técnica que limita quién puede acceder al servicio. La revisión de actividad es una medida de detección. Ninguno de estos datos demuestra por sí solo que se haya corregido la vulnerabilidad subyacente.

La evaluación de riesgos comienza por el límite del sistema y su función empresarial. El analista confirma qué datos de nómina se procesan, quién depende del servicio y si se puede acceder al componente vulnerable mediante las conexiones permitidas. El responsable del servicio documenta las consecuencias de una interrupción durante el plazo de procesamiento. Luego, operaciones comprueba si se puede probar la actualización en un sistema representativo y si hay un despliegue reversible. El análisis considera tanto el riesgo de dejar la falla como el riesgo operativo de cambiar el servicio bajo presión.

El equipo evalúa opciones de tratamiento. Puede reducir el riesgo limitando la accesibilidad y supervisando el acceso restante mientras prepara un parche probado. Puede evitar el riesgo deshabilitando temporalmente la función afectada si el negocio puede operar sin ella. Puede transferir parte del impacto financiero mediante un contrato o seguro adecuado, reconociendo que la transferencia no elimina la exposición técnica. Un líder autorizado puede aceptar el riesgo residual durante un período definido. Cada opción tiene un responsable y un requisito de evidencia.

El registro de decisión identifica al aprobador, declara el alcance, enlaza la evidencia de exposición y las salvaguardas, y fija una fecha de revisión anterior al siguiente ciclo importante de procesamiento. También identifica al responsable del parche y las condiciones que activan una reevaluación inmediata, como un cambio del acceso de red o información nueva sobre explotación. Durante la revisión, el equipo verifica que los controles declarados sigan funcionando y que la actualización prevista haya llegado a las pruebas. Si cambian las condiciones, la aceptación anterior ya no responde a la pregunta de riesgo actual. Así se mantienen conectados el funcionamiento de los controles y la gobernanza de riesgos, sin confundirlos.

:::predict Un departamento quiere aceptar el riesgo de un sistema sin parches porque la ventana de mantenimiento coincide con un plazo empresarial. ¿Qué debe distinguir el analista de seguridad en su recomendación?
Explique la probabilidad y el impacto actuales, los controles que ya reducen la exposición y el riesgo restante. Identifique quién tiene autoridad para aceptar ese riesgo residual y durante cuánto tiempo. El analista puede recomendar una decisión, pero una excepción aprobada es una decisión de gobernanza, no un control técnico ni una prueba de corrección. Establezca una fecha de revisión y un plan concreto de tratamiento para que la decisión pueda cambiar si cambian las circunstancias.
:::

```oca-lab
{
  "id": "cysa-24-control-risk-branch-v1",
  "type": "branch",
  "title": "Revise una decisión temporal de riesgo",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "No se puede actualizar la nómina antes del fin de mes. Se verificó la restricción de red y el responsable del sistema solicita una excepción. ¿Cuál es el siguiente paso de gobernanza?",
      "choices": [
        {
          "label": "Marcar la vulnerabilidad como corregida porque el acceso está restringido",
          "verdict": "avoid",
          "outcome": "La falla no resuelta desaparece del registro de correcciones.",
          "explain": "Una salvaguarda compensatoria puede reducir el riesgo, pero no elimina la condición vulnerable."
        },
        {
          "label": "Presentar el riesgo residual y las salvaguardas a un responsable de riesgos autorizado",
          "verdict": "best",
          "outcome": "La decisión la toma un aprobador responsable con evidencia de alcance definido.",
          "explain": "El analista explica el riesgo y los controles; el responsable autorizado acepta o rechaza el riesgo residual.",
          "next": "review"
        }
      ]
    },
    "review": {
      "prompt": "El aprobador acepta el riesgo hasta fin de mes. ¿Qué debe incluir el registro de excepción?",
      "choices": [
        {
          "label": "Responsable, alcance, evidencia de controles, vencimiento, fecha de revisión y ticket de parches",
          "verdict": "best",
          "outcome": "La decisión temporal se puede comprobar y revisar.",
          "explain": "Un registro fechado vincula el riesgo residual aceptado con el tratamiento y la validación continuos."
        },
        {
          "label": "Una nota permanente que indique que el negocio aprobó el retraso",
          "verdict": "avoid",
          "outcome": "Nadie responde por la reevaluación o la corrección.",
          "explain": "La aprobación necesita alcance, responsabilidad y un punto final para seguir teniendo sentido."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Confundir categoría y función.** Técnica describe cómo se implementa. Preventiva describe lo que hace. Un control tiene ambas características.
- **Suponer que todo control compensatorio es equivalente.** Debe proporcionar protección comparable y se debe verificar.
- **Aceptar riesgos sin responsable.** Seguridad no puede aceptar el riesgo del negocio en nombre del negocio.
- **Tratar la transferencia como eliminación del riesgo.** El seguro paga después de la pérdida. El incidente sigue ocurriendo.
- **Tratar cifras precisas como hechos.** Las estimaciones cuantitativas son aproximadas. Documente las suposiciones.
- **No fijar una fecha de revisión.** Los riesgos cambian. Una entrada del registro sin revisión pierde vigencia.
:::

:::exam-lens Enfoque del examen
- Clasifique un control por categoría y función.
- Reconozca controles compensatorios y detectivos en un escenario.
- Elija y justifique una respuesta al riesgo: mitigar, transferir, evitar o aceptar.
- Calcule SLE y ALE con los valores proporcionados.
- Explique cómo la gestión de vulnerabilidades usa conceptos de riesgo.
:::

## Resumen

- Los controles tienen una categoría, administrativa, operativa, técnica o física, y una función, preventiva, detectiva, correctiva, disuasoria, compensatoria, directiva o de respuesta.
- Las respuestas al riesgo son mitigar, transferir, evitar y aceptar. Regístrelas con un responsable.
- El riesgo residual es el que permanece después de los controles.
- SLE y ALE expresan en términos monetarios aproximados el riesgo y permiten comparar opciones.
- Los hallazgos de vulnerabilidad son riesgos que se deben valorar, tratar y revisar.
