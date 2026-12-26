---
id: cissp-l-7.13
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.13
lang: es
title: Participar en la planificación y los ejercicios de continuidad del negocio
summary: 'Cómo apoya la seguridad a la continuidad del negocio: alcance y gobierno del proyecto, el análisis de impacto en el negocio, las estrategias
  de recuperación, el desarrollo del plan, los ejercicios y el mantenimiento, y los controles de seguridad que deben seguir activos durante una
  interrupción.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - business impact analysis
- url: https://csrc.nist.gov/pubs/sp/800/84/final
  title: SP 800-84, Guide to Test, Training, and Exercise Programs for IT Plans and Capabilities (NIST)
  checked: 2026-11-25
  expect:
  - exercise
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
El plan de continuidad de una distribuidora nacional de alimentos lo escribió el equipo de instalaciones y cubre incendios e inundaciones en la sede. Llega en cambio un escenario de tipo pandemia: el 40 por ciento del personal del almacén enferma o se aísla durante tres semanas, un proveedor clave de envases cierra y el personal de oficina trabaja desde casa con dispositivos personales porque no hay suficientes portátiles. Los pedidos se retrasan, y un atacante aprovecha la confusión con facturas falsas de proveedores. El consejo pide al CISO que se incorpore al programa de continuidad del negocio y que se asegure de que el próximo plan cubra a las personas, a los proveedores y a la tecnología, y mantenga la seguridad operativa durante la interrupción.
:::

## Lo que necesita saber
### Continuidad del negocio y recuperación ante desastres

La **continuidad del negocio (BC)** mantiene en marcha las funciones críticas del negocio durante y después de una interrupción, a un nivel aceptable. La **recuperación ante desastres (DR)** restaura los sistemas de TI que sostienen esas funciones. La BC es más amplia: cubre a las personas, las instalaciones, los proveedores, los procesos y las comunicaciones, además de la tecnología. Los planes de DR son una parte del programa de BC.

### Gobierno y alcance

Un programa de BC necesita el **respaldo de la alta dirección**, un patrocinador, un responsable del programa y un alcance definido (qué sedes, procesos y escenarios cubre). Los profesionales de seguridad contribuyen al equipo del programa junto con las unidades de negocio, instalaciones, RR. HH., jurídico, TI y comunicación.

### Análisis de impacto en el negocio

El **análisis de impacto en el negocio (BIA)** analiza las funciones del negocio y el efecto que tendría una interrupción sobre ellas. Pasos:

1. Identificar las funciones y procesos del negocio, con sus propietarios.
2. Determinar el impacto de la interrupción a lo largo del tiempo: financiero, operativo, legal y regulatorio, reputacional y daño a las personas.
3. Fijar el **tiempo máximo tolerable de inactividad (MTD)** para cada función y derivar el **RTO** y el **RPO** de los sistemas de apoyo.
4. Identificar las dependencias: sistemas de TI, datos, personas, competencias, proveedores e instalaciones.
5. Ordenar las funciones por criticidad.

La seguridad aporta datos clave: qué datos son sensibles, qué controles son obligatorios por ley incluso en una crisis y de qué dependencias (como el proveedor de identidad o la gestión de claves) depende todo lo demás.

### Evaluación de riesgos para la continuidad

Junto con el BIA, una evaluación de riesgos identifica las amenazas más probables para interrumpir el negocio: fenómenos naturales, fallos de suministros, ciberataques como el ransomware, fallos de proveedores, pandemias y pérdida de personal clave. Muchos planes usan hoy enfoques **independientes del escenario**, que planifican la pérdida de un recurso (sede, personal, TI, proveedor) en lugar de planificar cada causa posible.

### Estrategias de recuperación

| Recurso perdido | Estrategias de ejemplo |
|---|---|
| Sede | Oficinas alternativas, teletrabajo, acuerdos mutuos |
| Personas | Formación cruzada, procedimientos documentados, planes de sucesión, personal temporal |
| Sistemas de TI | Sitios de DR, recuperación en la nube, soluciones manuales alternativas |
| Proveedores | Segundas fuentes, existencias de seguridad, cláusulas contractuales de continuidad |
| Datos | Copias de seguridad, replicación, copias sin conexión |

### Desarrollo del plan

El plan de BC documenta los roles, los criterios de activación, los procedimientos para seguir operando las funciones críticas, las listas de contactos, los planes de comunicación y el vínculo con los planes de DR, de gestión de crisis y de respuesta a incidentes. Los planes son concisos, orientados a la acción y están disponibles cuando los sistemas normales no lo están.

### Seguridad durante una interrupción

Las interrupciones crean huecos de seguridad que los atacantes aprovechan:

- Personal que trabaja desde lugares nuevos y con dispositivos que no conoce.
- Procesos de emergencia que se saltan las aprobaciones normales, como los pagos urgentes a proveedores.
- Mesas de ayuda saturadas que restablecen contraseñas sin comprobaciones adecuadas.
- Phishing y fraude que imitan las comunicaciones de crisis.

La planificación de seguridad mantiene los controles críticos: opciones de acceso remoto seguro aprobadas de antemano, una reserva de dispositivos gestionados o escritorios virtuales seguros, una verificación de pagos que siga siendo obligatoria, una comprobación de identidad para los restablecimientos en la mesa de ayuda y una monitorización que continúe en el sitio alternativo.

### Ejercicios y mantenimiento

Los planes se ejercitan con ejercicios de mesa, ejercicios funcionales y pruebas completas, tal como describe NIST SP 800-84. Los ejercicios revisan los planes, forman al personal y revelan carencias. El programa se mantiene: los planes se revisan al menos una vez al año, después de cambios importantes y después de sucesos reales, con control de versiones y distribución a las personas que los necesitan.

### Gestión de crisis y vínculo con los demás planes

Una interrupción grave necesita un equipo de gestión de crisis formado por directivos que toman decisiones estratégicas, aprueban las declaraciones externas y fijan las prioridades, mientras que los equipos de BC y de DR se ocupan del trabajo operativo. Los planes deben remitir unos a otros: el plan de respuesta a incidentes puede activar el plan de BC, que a su vez puede activar el plan de DR. Los disparadores y los traspasos claros evitan que dos equipos trabajen sobre el mismo problema mientras un tercer problema queda sin atender.

## Cómo funciona en la práctica

### Las partes de seguridad del plan de BC mejorado de la distribuidora

```text
Resultados del BIA (funciones principales):
  Recepción de pedidos      MTD 24 h   depende de: ERP, identidad, centro de llamadas, EDI
  Expedición del almacén    MTD 12 h   depende de: WMS, personal, camiones, proveedor de envases
  Pagos a proveedores       MTD 5 días depende de: finanzas del ERP, portal bancario, aprobaciones

Requisitos de seguridad añadidos al plan:
  Teletrabajo: 300 escritorios virtuales en reserva; ningún dispositivo personal para acceder al ERP
  Pagos: verificación por llamada de vuelta en cualquier cambio de datos bancarios, incluso en una crisis
  Mesa de ayuda: script de comprobación de identidad para los restablecimientos; personal adicional
  formado de antemano
  Comunicaciones: se informa al personal de que los mensajes de crisis llegan solo por un canal
  Monitorización: cobertura de SIEM y EDR confirmada para los escritorios virtuales y el sitio alternativo
  Proveedores: segundo proveedor de envases cualificado; revisión de seguridad hecha de antemano

Calendario de ejercicios: mesa cada trimestre (escenarios rotatorios: ransomware, falta de personal,
  fallo de proveedor); ejercicio funcional anual
```

### Un estímulo de mesa que prueba la seguridad

```text
Estímulo a T+2 h: "Cuentas por pagar recibe un correo del director general del proveedor de envases
pidiendo pagar una factura urgente a una nueva cuenta bancaria para que el suministro no se detenga."
Respuesta esperada: seguir el procedimiento de llamada de vuelta; no pagar; informar a seguridad.
```

:::predict El distribuidor solo tiene existencias de portátiles administrados para dos semanas, mientras que la escasez de personal y el cierre de un proveedor podrían durar tres semanas. ¿Qué medida de continuidad debería priorizar el programa antes de activarse?
El programa debe identificar qué funciones de almacén y pedidos tienen que continuar, asignar los dispositivos administrados a esos puestos y acordar una alternativa segura para el resto del personal. Debe confirmar la alternativa con operaciones, seguridad y el responsable del proveedor. Los dispositivos personales no deben convertirse en una solución improvisada por defecto, ya que podrían carecer de controles aprobados de identidad, supervisión y datos. El BIA debe registrar las dependencias de personal y dispositivos, el impacto empresarial de perder cada función y el tiempo disponible antes de que ese impacto sea inaceptable. Los objetivos de recuperación deben reflejar esas decisiones empresariales, no la capacidad del sistema que resulte más fácil restaurar. El próximo ejercicio debe probar conjuntamente la escasez de dispositivos y la interrupción del proveedor, e incluir quién puede aprobar fuentes alternativas y cómo recibe el personal instrucciones verificadas. Un ejercicio satisfactorio asigna responsables y plazos a las brechas, y luego los revisa en la siguiente evaluación. Por ejemplo, el responsable del servicio puede reservar los dispositivos restantes para el personal de despacho y organizar un conjunto aprobado de equipos prestados para la tercera semana. Registre quién recogerá cada equipo prestado y confirme que puede ejecutar la aplicación de despacho antes de que se agoten las existencias. Si un proveedor no puede cumplir esa fecha, escale la carencia mientras aún haya otra opción disponible.
:::

:::warning Errores comunes
- **Tratar la BC como un proyecto solo de TI o de instalaciones.** Necesita a todas las funciones del negocio.
- **Saltarse el BIA.** Sin él, las prioridades y los RTO son suposiciones.
- **Planificar solo la pérdida de la sede.** Los escenarios de personal, de proveedores y de ciberataque son igual de probables.
- **Eliminar los controles de seguridad en una crisis.** Los atacantes explotan exactamente esos huecos.
- **Planes que nadie ejercita.** Los ejercicios encuentran las carencias antes de que lo haga un suceso real.
- **Planes desactualizados.** Revíselos tras los cambios y, como mínimo, cada año.
:::

:::exam-lens Enfoque del examen
- Distingue la continuidad del negocio de la recuperación ante desastres.
- Describa los pasos y los resultados de un BIA, incluidos el MTD, el RTO y el RPO.
- Recomiende estrategias de recuperación para la pérdida de sedes, personas, TI y proveedores.
- Explique cómo apoya la seguridad a la BC y qué controles deben seguir activos durante una interrupción.
- Describa los ejercicios de BC y el mantenimiento del plan.
:::

## Resumen

- La BC mantiene las funciones críticas en marcha; la DR restaura la TI que las sostiene.
- El programa necesita respaldo de la dirección, un alcance definido y participación de varias funciones.
- El BIA ordena las funciones y fija el MTD, el RTO y el RPO a partir del impacto a lo largo del tiempo.
- Planifique la pérdida de recursos: sedes, personas, TI, datos y proveedores.
- Mantenga los controles de seguridad activos durante las interrupciones; los atacantes van a por las crisis.
- Ejercite los planes con regularidad y manténgalos al día.
