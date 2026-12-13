---
id: cysa-l-3.2b
exam: cysa
lang: es
title: Planes, playbooks, ejercicios y servicios de CSIRT para responder a incidentes
summary: Cómo crear y mantener un plan de respuesta a incidentes y playbooks, realizar ejercicios de mesa y funcionales, definir servicios de CSIRT y conectar la respuesta con continuidad del negocio y recuperación ante desastres.
---

## Escenario

Después del incidente en el sistema de pago, la junta del minorista aprueba un proyecto para recuperar la preparación ante incidentes. El responsable de seguridad debe entregar un plan actualizado, playbooks para los cinco tipos de incidente más probables, un primer ejercicio de mesa con ejecutivos y una descripción clara de las tareas del CSIRT interno y las contratadas. Todo debe estar listo antes de la temporada de ventas de fin de año.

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
Month 1
  - Rewrite IRP: add cloud and SaaS scope, decision rights (CIO can take checkout offline),
    severity matrix, 24/7 on-call rota, external contacts
  - Sign IR retainer; confirm insurer's notification requirements
Month 2
  - Playbooks: phishing, ransomware, compromised account, web compromise, data exfiltration
  - Automate phishing triage in SOAR (header analysis, URL detonation, mailbox purge)
Month 3
  - Tabletop with CEO, CFO, CIO, legal, comms: ransomware on Black Friday morning
    Findings: no pre-approved holding statement; backup restore time unknown; insurer
    hotline not in contact list
  - Functional exercise: restore the order database from backup -> 9 hours (target 4)
Actions
  - Prepare statements; test restores quarterly; update contact list; improve backup design
```

### Mantenga los planes actualizados

Los planes pierden vigencia rápidamente. Revise el IRP después de cada incidente importante y al menos una vez al año, actualice trimestralmente las listas de contactos y retire playbooks que ya no correspondan al entorno. Guarde el plan donde los responsables puedan acceder durante una interrupción, incluidas copias impresas o sin conexión, porque el incidente podría interrumpir los sistemas donde está guardado.

### Medición de preparación

Mida indicadores sencillos: fecha del último ejercicio de cada playbook, porcentaje de personal de guardia capacitado, tiempo para reunir al equipo de respuesta durante un ejercicio y tiempo para restaurar sistemas críticos en pruebas. Estas métricas muestran a la dirección si mejora la preparación.

### Lista de preparación

Antes de períodos de máxima actividad, haga una comprobación breve: confirme los turnos de guardia, pruebe los contactos, verifique las líneas de emergencia de la aseguradora y del proveedor, confirme que se restauraron copias recientemente, revise que los playbooks se actualizaron en los últimos seis meses y que hay copias sin conexión del plan. Una lista de diez puntos que revisa el comandante en una hora evita sorpresas durante incidentes.

Registre cada revisión con fecha y nombre de quien la realizó. Corrija cualquier elemento fallido antes del período de máxima actividad y guarde la lista junto al plan para repetirla el próximo año.

## Errores habituales

- **Guardar planes sin probarlos.**
- **Usar playbooks sin responsables ni puntos de decisión.**
- **No involucrar a ejecutivos** hasta que haya un incidente real.
- **Desconocer el tiempo de restauración de copias** hasta que se necesite.
- **Suponer que el proveedor MDR se ocupa de todo.** Aclare las responsabilidades.

## Enfoque del examen

- Describa el contenido de un plan de respuesta a incidentes.
- Explique los playbooks y runbooks y dé ejemplos.
- Compare ejercicios de mesa, recorridos, funcionales y a gran escala.
- Explique los servicios CSIRT y la relación con planes BC y DR.

## Resumen

- El IRP define funciones, gravedad, escalamiento, comunicación y contactos.
- Los playbooks orientan la respuesta por tipo de incidente; los runbooks describen pasos técnicos.
- Los ejercicios revelan brechas antes de que haya incidentes reales.
- Defina con claridad servicios CSIRT y responsabilidades contratadas.
- Conecte la respuesta con continuidad del negocio y recuperación ante desastres.
