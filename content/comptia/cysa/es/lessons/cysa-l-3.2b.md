---
id: cysa-l-3.2b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-3.2
lang: es
title: Planes, playbooks, ejercicios y servicios de CSIRT para responder a incidentes
summary: Cómo crear y mantener un plan de respuesta a incidentes y playbooks, realizar ejercicios de mesa y funcionales, definir servicios de
  CSIRT y conectar la respuesta con continuidad del negocio y recuperación ante desastres.
origin: ai-draft
sources:
- url: https://www.first.org/standards/frameworks/csirts/csirt_services_framework_v2.1
  title: CSIRT Services Framework version 2.1 (FIRST)
  checked: 2026-11-24
  expect:
  - csirt
- url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
  title: SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)
  checked: 2026-11-24
  expect:
  - incident response
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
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
Después del incidente en el sistema de pago, la junta del minorista aprueba un proyecto para recuperar la preparación ante incidentes. El responsable de seguridad debe entregar un plan actualizado, playbooks para los cinco tipos de incidente más probables, un primer ejercicio de mesa con ejecutivos y una descripción clara de las tareas del CSIRT interno y las contratadas. Todo debe estar listo antes de la temporada de ventas de fin de año.
:::

## Lo que necesita saber

### Plan de respuesta a incidentes

Un **plan de respuesta a incidentes (IRP)** es un documento de alto nivel aprobado por la dirección. Suele incluir:

- Propósito, alcance, incluidos sistemas, instalaciones, nube y SaaS, y definiciones.
- **Funciones y responsabilidades**, incluido el comandante del incidente y la autoridad para tomar decisiones, como quién puede detener servicios.
- **Niveles de gravedad** y vías de **escalamiento** con objetivos de tiempo de respuesta.
- Reglas de **comunicación**: actualizaciones internas, informes a ejecutivos, revisión legal y declaraciones para clientes y medios.
- **Contactos externos**: autoridades, reguladores, aseguradora cibernética, proveedor de respuesta y proveedores importantes.
- Reglas de **manejo y retención de pruebas**.
- Enlaces a **playbooks**, planes de **continuidad del negocio (BC)** y **recuperación ante desastres (DR)**.
- Calendario de revisión y responsable.

### Playbooks y runbooks

Los **playbooks** describen paso a paso la respuesta a un tipo de incidente, con puntos de decisión. Los **runbooks** detallan procedimientos técnicos y a menudo se automatizan en SOAR. Playbooks habituales:

| Playbook | Pasos principales |
|---|---|
| Phishing | Analizar el mensaje, buscarlo y eliminar copias de buzones, bloquear indicadores y restablecer credenciales de quienes hicieron clic |
| Ransomware | Aislar, preservar pruebas, identificar variante y alcance, proteger copias, restaurar y notificar |
| Cuenta vulnerada | Deshabilitar o restablecer, revocar sesiones y tokens, revisar actividad y reglas del buzón |
| Vulneración de aplicación web | Retirar del servicio, capturar pruebas, aplicar parches, reconstruir y comprobar exposición de datos |
| Pérdida o exfiltración de datos | Determinar alcance de datos, valorar obligaciones de notificación y bloquear el canal |

Un buen playbook define **quién** ejecuta cada paso, las **herramientas**, los **puntos de aprobación** y las **pruebas** que se deben recopilar.

### Ejercicios

| Tipo | Actividad | Impacto en sistemas |
|---|---|---|
| Simulación de mesa | Analizar un escenario mediante una conversación | Ninguno |
| Revisión o recorrido de lista | Revisar los pasos del plan con cada equipo | Ninguno |
| Funcional o de simulación | Los equipos realizan pasos concretos, como restaurar un servidor o activar una cadena de llamadas | Limitado |
| A gran escala o en vivo | Simulación realista entre equipos, a veces con actividad de equipo rojo | Mayor |

Los ejercicios detectan brechas en contactos, autoridad para decidir, herramientas y comunicación. Los ejercicios de mesa con ejecutivos son especialmente valiosos: ponen a prueba decisiones de pago de rescate, interrupción de servicios y declaraciones públicas.

### Servicios CSIRT

**CSIRT Services Framework** de FIRST agrupa servicios en áreas como **gestión de eventos de seguridad de la información**, **gestión de incidentes de seguridad de la información**, **gestión de vulnerabilidades**, **conocimiento de la situación** y **transferencia de conocimientos**. Definir qué servicios ofrece el equipo, a quién y en qué horario establece expectativas claras. Muchas organizaciones combinan un equipo interno con servicios contratados, como detección y respuesta gestionadas (MDR) o un contrato de respuesta a incidentes.

### Relación con BC y DR

Los incidentes pueden activar la **continuidad del negocio**, que mantiene procesos críticos, quizá de forma manual, y la **recuperación ante desastres**, que restaura sistemas de TI. El IRP debe indicar cuándo el comandante activa BC o DR. Las prioridades de recuperación deben corresponder al análisis de impacto en el negocio (BIA) y a los objetivos RTO/RPO.

### Informes posteriores a la acción

Todo ejercicio e incidente real debe terminar con un informe posterior a la acción: qué ocurrió, qué funcionó, qué no y qué mejoras se asignan con responsables y fechas. Haga seguimiento hasta completarlas, como en cualquier proyecto. Sin este paso, las mismas debilidades reaparecen en el siguiente ejercicio y la dirección pierde confianza en el programa.

### Coordinación con terceros

Los incidentes actuales suelen incluir proveedores de nube y SaaS, proveedores de servicios gestionados y procesadores de pagos. El plan debe indicar sus contactos para incidentes, plazos contractuales de notificación y pruebas que pueden aportar, como registros de auditoría. Pruebe los contactos durante los ejercicios: un número del proveedor que lleva a ventas puede hacer perder horas durante un incidente real.

## Cómo funciona en la práctica

Plan de preparación del minorista:

```text
Mes 1
  - Reescribir el IRP: añadir alcance de nube y SaaS, derechos de decisión (el CIO puede desconectar el sistema de pago),
    matriz de gravedad, turnos de guardia 24/7 y contactos externos
  - Firmar el contrato de retención de respuesta a incidentes; confirmar los requisitos de notificación de la aseguradora
Mes 2
  - Guías operativas: phishing, ransomware, cuenta comprometida, compromiso Web y exfiltración de datos
  - Automatizar el triaje de phishing en SOAR (análisis de encabezados, detonación de URL y purga de buzones)
Mes 3
  - Ejercicio de mesa con CEO, CFO, CIO, equipo legal y comunicaciones: ransomware el viernes negro por la mañana
    Hallazgos: no había una declaración de contención preaprobada; se desconocía el tiempo de restauración de la copia de seguridad; la aseguradora
    no figuraba en la lista de contactos
  - Ejercicio funcional: restaurar la base de datos de pedidos desde la copia de seguridad -> 9 horas (objetivo: 4)
Acciones
  - Preparar declaraciones; probar restauraciones trimestralmente; actualizar la lista de contactos; mejorar el diseño de copias de seguridad
```

### Mantenga los planes actualizados

Los planes pierden vigencia rápidamente. Revise el IRP después de cada incidente importante y al menos una vez al año, actualice trimestralmente las listas de contactos y retire playbooks que ya no correspondan al entorno. Guarde el plan donde los responsables puedan acceder durante una interrupción, incluidas copias impresas o sin conexión, porque el incidente podría interrumpir los sistemas donde está guardado.

### Medición de preparación

Mida indicadores sencillos: fecha del último ejercicio de cada playbook, porcentaje de personal de guardia capacitado, tiempo para reunir al equipo de respuesta durante un ejercicio y tiempo para restaurar sistemas críticos en pruebas. Estas métricas muestran a la dirección si mejora la preparación.

### Lista de preparación

Antes de períodos de máxima actividad, haga una comprobación breve: confirme los turnos de guardia, pruebe los contactos, verifique las líneas de emergencia de la aseguradora y del proveedor, confirme que se restauraron copias recientemente, revise que los playbooks se actualizaron en los últimos seis meses y que hay copias sin conexión del plan. Una lista de diez puntos que revisa el comandante en una hora evita sorpresas durante incidentes.

Registre cada revisión con fecha y nombre de quien la realizó. Corrija cualquier elemento fallido antes del período de máxima actividad y guarde la lista junto al plan para repetirla el próximo año.

### Ejemplo trabajado: convertir un hallazgo de ejercicio en preparación operativa

Durante un ejercicio de mesa, el comandante del incidente solicita registros de auditoría en la nube, pero el contacto indicado dirige a una cola general de soporte. El equipo no debe considerar terminado el ejercicio solo porque el plan menciona un proveedor. La persona coordinadora registra el retraso, identifica al responsable del contrato y confirma el canal de incidentes documentado del proveedor y los datos de cuenta requeridos. El área legal y compras revisan los términos de servicio aplicables, mientras que el responsable técnico confirma qué tipos de registros puede proporcionar el servicio y cómo se autentican las solicitudes.

El informe posterior asigna al responsable del contrato la actualización de la hoja de contactos y al líder del CSIRT la incorporación de una lista breve para solicitar evidencia en la guía pertinente. El responsable del plan actualiza tanto la copia en línea como la copia sin conexión. Una segunda prueba incluye una inyección para comprobar si el analista de guardia encuentra la ruta y si el proveedor confirma la solicitud por el canal previsto. El resultado se registra con fecha, participantes y limitación restante.

El mismo método se aplica a la autoridad de decisión. Si nadie sabe quién puede desconectar el sistema de pago, la dirección debe designar a un aprobador y definir un suplente de escalamiento. La guía operativa debe identificar a la persona que ejecuta la acción, el punto de aprobación, la evidencia que se debe conservar y el responsable de comunicaciones. Así, quienes responden cuentan con suficiente estructura para actuar y pueden ejercer su criterio según el incidente.

:::predict El plan del incidente contiene un número antiguo de la aseguradora, el proveedor de nube tiene una ruta de escalamiento separada y faltan tres semanas para el ejercicio de temporada festiva; ¿qué debe priorizar la persona coordinadora?
Verificar primero los contactos activos y las rutas de notificación contractuales, luego probarlas en el ejercicio y asignar responsables a las brechas. Un plan que menciona un servicio, pero no ofrece a quienes responden un contacto funcional, no permite coordinarse a tiempo. La persona coordinadora debe comprobar quién puede autorizar la desconexión del servicio, dónde se guardan las copias sin conexión del plan y qué equipo responde por las solicitudes de evidencia en la nube. El ejercicio de mesa podrá probar entonces una decisión realista y exponer si el CSIRT interno, el proveedor y el servicio contratado conocen sus límites. Asigne a cada hallazgo una persona responsable y una fecha; repita las pruebas de las correcciones importantes antes de la temporada alta.
:::

```oca-lab
{
  "id": "cysa-32b-readiness-branch",
  "type": "branch",
  "title": "Resuelva una brecha de contactos detectada en el ejercicio",
  "start": "contact",
  "nodes": {
    "contact": {
      "prompt": "Durante un ejercicio de mesa, el contacto del proveedor de nube indicado en el plan dirige a soporte general. ¿Qué debe hacer la persona coordinadora antes de terminar el ejercicio?",
      "choices": [
        {
          "label": "Confirmar la ruta de incidentes del contrato con su responsable y documentar el canal verificado.",
          "verdict": "best",
          "outcome": "Quienes responden obtienen una ruta de escalamiento utilizable.",
          "explain": "El responsable puede verificar el contacto específico del servicio y los datos requeridos en la solicitud.",
          "next": "authority"
        },
        {
          "label": "Dejar la entrada como está porque aparece el nombre del proveedor.",
          "verdict": "avoid",
          "outcome": "La respuesta podría retrasarse en una cola general.",
          "explain": "Un nombre sin una ruta probada no demuestra que haya soporte para incidentes."
        }
      ]
    },
    "authority": {
      "prompt": "El ejercicio también muestra que nadie sabe quién puede aislar el sistema de pago. ¿Qué debe registrar el responsable del plan?",
      "choices": [
        {
          "label": "Pedir a quienes responden que decidan durante una interrupción real.",
          "verdict": "avoid",
          "outcome": "Una decisión de gran impacto sigue sin estar clara.",
          "explain": "El plan necesita un aprobador responsable y un suplente de escalamiento."
        },
        {
          "label": "Nombrar al aprobador, al suplente, a quien ejecuta la acción y la fecha de revisión en la guía operativa.",
          "verdict": "best",
          "outcome": "El próximo ejercicio puede verificar la autoridad de decisión.",
          "explain": "Las funciones específicas vuelven accionable y revisable la decisión de contención."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Guardar planes sin probarlos.**
- **Usar playbooks sin responsables ni puntos de decisión.**
- **No involucrar a ejecutivos** hasta que haya un incidente real.
- **Desconocer el tiempo de restauración de copias** hasta que se necesite.
- **Suponer que el proveedor MDR se ocupa de todo.** Aclare las responsabilidades.
:::

:::exam-lens Enfoque del examen
- Describa el contenido de un plan de respuesta a incidentes.
- Explique los playbooks y runbooks y dé ejemplos.
- Compare ejercicios de mesa, recorridos, funcionales y a gran escala.
- Explique los servicios CSIRT y la relación con planes BC y DR.
:::

## Resumen

- El IRP define funciones, gravedad, escalamiento, comunicación y contactos.
- Los playbooks orientan la respuesta por tipo de incidente; los runbooks describen pasos técnicos.
- Los ejercicios revelan brechas antes de que haya incidentes reales.
- Defina con claridad servicios CSIRT y responsabilidades contratadas.
- Conecte la respuesta con continuidad del negocio y recuperación ante desastres.
