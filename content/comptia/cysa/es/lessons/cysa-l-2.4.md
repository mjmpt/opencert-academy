---
id: cysa-l-2.4
exam: cysa
lang: es
title: Tipos de controles, riesgo y programa de gestión de vulnerabilidades
summary: Categorías y funciones de controles, gestión de parches y configuración, tratamiento de riesgos, excepciones y gestión de la superficie de ataque.
---

## Escenario

Un nuevo responsable de cumplimiento pregunta por qué algunos controles del registro se etiquetan como «preventivos» y otros como «detectivos», por qué la política del firewall es «técnica» y la política de uso aceptable es «administrativa», y por qué la dirección firmó una «aceptación del riesgo» para un sistema heredado. Estas etiquetas influyen en auditorías, presupuestos y orden de trabajo. Esta lección presenta los conceptos de tipos de controles y tratamiento de riesgos, que la siguiente convierte en un programa de gestión de vulnerabilidades.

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
Control                                  Category    Function
Network isolation to 3 hosts             Technical   Preventive (compensating)
File integrity monitoring on shares      Technical   Detective
Weekly access review by data owner       Operational Detective
Decommission plan with date              Managerial  Corrective
Backup copy offline, restore test        Technical   Corrective
```

**Paso 4: documente y apruebe.** La entrada del registro de riesgos incluye el responsable, director de ingeniería; tratamiento, mitigar de forma provisional; riesgo residual, medio; próxima revisión, en 90 días; y la aprobación. Si el responsable decide aceptar el riesgo, el registro debe indicarlo, con fecha y firma.

**Paso 5: mida.** Informe las excepciones abiertas, su antigüedad y cuántas vencieron. Una excepción vencida sin decisión es una falla de gobernanza.

### Cómo distinguir un control de una respuesta al riesgo

Pregunte: «¿Es algo que implementamos o una decisión sobre el riesgo?». Implementar MFA es un control. Decidir contratar un seguro es transferir el riesgo. Escribir una política es un control directivo. Decidir, con aprobación, no implementar MFA en un sistema es aceptar el riesgo.

## Errores habituales

- **Confundir categoría y función.** Técnica describe cómo se implementa. Preventiva describe lo que hace. Un control tiene ambas características.
- **Suponer que todo control compensatorio es equivalente.** Debe proporcionar protección comparable y se debe verificar.
- **Aceptar riesgos sin responsable.** Seguridad no puede aceptar el riesgo del negocio en nombre del negocio.
- **Tratar la transferencia como eliminación del riesgo.** El seguro paga después de la pérdida. El incidente sigue ocurriendo.
- **Tratar cifras precisas como hechos.** Las estimaciones cuantitativas son aproximadas. Documente las suposiciones.
- **No fijar una fecha de revisión.** Los riesgos cambian. Una entrada del registro sin revisión pierde vigencia.

## Enfoque del examen

- Clasifique un control por categoría y función.
- Reconozca controles compensatorios y detectivos en un escenario.
- Elija y justifique una respuesta al riesgo: mitigar, transferir, evitar o aceptar.
- Calcule SLE y ALE con los valores proporcionados.
- Explique cómo la gestión de vulnerabilidades usa conceptos de riesgo.

## Resumen

- Los controles tienen una categoría, administrativa, operativa, técnica o física, y una función, preventiva, detectiva, correctiva, disuasoria, compensatoria, directiva o de respuesta.
- Las respuestas al riesgo son mitigar, transferir, evitar y aceptar. Regístrelas con un responsable.
- El riesgo residual es el que permanece después de los controles.
- SLE y ALE expresan en términos monetarios aproximados el riesgo y permiten comparar opciones.
- Los hallazgos de vulnerabilidad son riesgos que se deben valorar, tratar y revisar.
