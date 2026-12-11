---
id: sscp-l-6.7
exam: isc2-sscp
lang: es
title: "Seguridad y monitorización de dispositivos del Internet de las Cosas"
summary: "['El inventario IoT identifica dispositivos, responsables, flujos de datos y vías de actualización antes de fijar controles.', 'Los valores por defecto débiles, el firmware sin parche y las dependencias en la nube crean los principales riesgos IoT.', 'La segmentación confina los dispositivos limitados a rutas estrechas sin alcanzabilidad general de red.', 'La monitorización vigila el comportamiento porque muchos endpoints IoT no pueden ejecutar agentes.', 'La responsabilidad de ciclo de vida cubre comprobaciones de adquisición, cambios de credenciales, actualizaciones y eliminación.']"
---

## Escenario

Un almacén instala sensores de temperatura, lectores de credenciales y unidades de cámara de tres proveedores, todos uniéndose a la misma red que los portátiles de oficina. Meses después los sensores informan a una nube del proveedor con credenciales de fábrica en claro, las cámaras llaman a casa a direcciones inesperadas, y nadie sabe qué dispositivos aún reciben actualizaciones. La gerencia de operaciones quiere los beneficios de sensado sin dar a dispositivos limitados una ruta hacia sistemas de oficina. Esta lección cubre el inventario IoT, el reforzado mediante adquisición, la segmentación y la monitorización por comportamiento para dispositivos que no pueden protegerse a sí mismos.

## Lo que necesita saber

### Inventario IoT y perfil de riesgo

Los dispositivos del Internet de las Cosas perciben, activan o registran en el mundo físico: sensores, cámaras, lectores de credenciales, controles de edificios, accesorios médicos y controladores industriales. Su perfil de riesgo difiere del de los portátiles. Muchos se envían con credenciales por defecto, parcheo limitado, vías oscuras de actualización y dependencias de gestión en la nube. Pueden guardar datos sensibles como vídeo, ubicaciones, lecturas de salud o eventos de acceso. El inventario debe capturar tipo de dispositivo, persona responsable, ubicación, versión de firmware, vía de gestión, datos enviados, dependencia en la nube del proveedor y horizonte de soporte. Los escaneos de descubrimiento más los registros de adquisición más los recorridos físicos encuentran dispositivos que nadie registró, como un sensor de un contratista visitante dejado atrás. Cada clase de dispositivo recibe después una valoración de riesgo basada en sensibilidad de datos, alcance de red e impacto en la seguridad física. Los enunciados de examen señalan el riesgo IoT con contraseñas de fábrica, llamadas desconocidas a la nube o firmware sin soporte. El primer remedio es un inventario con responsable, porque los controles no pueden asignarse a dispositivos que los registros oficiales niegan que existan.

### Requisitos de adquisición y reforzado

La seguridad empieza en la compra. Los requisitos de adquisición deben exigir credenciales únicas por dispositivo con cambio forzado en la configuración, actualizaciones de firmware firmadas, prácticas de divulgación de vulnerabilidades, cifrado para la gestión y las rutas de datos, un periodo de soporte declarado y un método seguro de retirada. Los valores de fábrica compartidos en una línea de producto fallan en cuanto los manuales los publican. Las interfaces de gestión deben autenticar con fuerza, desactivar servicios sin uso y evitar exponer paneles web a redes generales. El acceso físico importa porque muchos dispositivos carecen de alarmas antimanipulación, de modo que puertos y botones de restablecimiento necesitan atención en las decisiones de colocación. Los proveedores que prometen comodidad en la nube deben declarar qué datos salen del sitio, hacia qué regiones y bajo qué retención. Las respuestas de examen deben desplazarse a la izquierda hacia los términos de adquisición cuando hay flotas implicadas. Reforzar mil dispositivos con credenciales por defecto uno a uno es menos fiable que negarse a comprar los siguientes mil.

### Segmentación para dispositivos limitados

Los dispositivos IoT suelen necesitar rutas estrechas: los sensores informan a un colector, las cámaras transmiten a un grabador, los controladores aceptan comandos de un servicio de gestión, y casi nada necesita navegar por recursos compartidos de oficina ni por Internet general. Las redes dedicadas de dispositivos, las VLAN y las reglas de firewall imponen esos flujos con denegación por defecto en el resto. Las dependencias en la nube del proveedor complican las reglas de salida y merecen listas explícitas de destinos con revisión cuando los proveedores cambian endpoints. Las elecciones entre salida local y grabación central afectan la privacidad y la resiliencia. Los dispositivos relacionados con la seguridad necesitan cuidado especial, porque el bloqueo agresivo puede romper procesos físicos, de modo que los cambios pasan por pruebas operativas y ventanas de cambio. Los enunciados de examen plantan dispositivos IoT en redes de usuarios alcanzando servidores sensibles. La corrección segmenta primero las clases de dispositivos, y después permite solo flujos documentados. Un sensor que necesita alcanzar un colector nunca necesita la base de datos de finanzas, suponga lo que suponga la guía de instalación del proveedor.

### Monitorizar dispositivos que no pueden ejecutar agentes

La mayoría de los dispositivos limitados no pueden ejecutar agentes de endpoint, de modo que el comportamiento de red se convierte en su telemetría. Las líneas base capturan destinos normales, volúmenes, horarios y ventanas de actualización. Las desviaciones como países nuevos contactados, escaneo súbito, volumen inusual de salida o inicios de sesión de gestión a horas raras activan la investigación. Los registros de flujos, las consultas DNS, los registros de proxy y los registros de pasarela de dispositivos alimentan esa monitorización. Las auditorías periódicas de firmware y configuración atrapan la deriva y las actualizaciones perdidas donde los dispositivos apoyan informes. Los informes de manipulación física y las alertas de dispositivo ausente se unen a la monitorización tecnológica. El ajuste de alertas necesita contexto operativo, porque un despliegue de firmware cambia legítimamente los destinos en toda la flota. Las respuestas de examen deben monitorizar el comportamiento desde la red, conciliar las alertas con las ventanas de mantenimiento y mantener un inventario actualizable. Las flotas IoT fallan en silencio por diseño e informan felizmente a atacantes que heredaron la contraseña por defecto. La vigilancia por comportamiento es el órgano sensor compensatorio.

## Cómo funciona en la práctica

El almacén inventaría dispositivos y segmenta cada clase. El extracto siguiente muestra las reglas de flujo resultantes y las comprobaciones de monitorización.

```text
IoT segmentation extract, warehouse devices
Inventory classes found: temperature sensors, badge readers, cameras, vendor gateway
Network design:
  Sensors -> collector VLAN on report port only, no office or internet paths except vendor update window
  Badge readers -> access controller only, events forwarded to security log platform
  Cameras -> recorder and viewing workstations by named application path
  Vendor gateway -> approved vendor cloud destinations listed in firewall object
Monitoring checks weekly:
  New destination addresses per device class reviewed against vendor list
  Outbound volume anomalies and after hours management logins investigated
  Firmware versions compared with support status, unsupported units isolated
Defaults audit: every device credential unique, factory accounts disabled, evidence filed
```

La segmentación convirtió una preocupación vaga en flujos aplicables. Cada clase de dispositivo conservó las rutas que su función exige y perdió la alcanzabilidad general, mientras la dependencia en la nube del proveedor se convirtió en una lista explícita revisada de destinos en lugar de confianza silenciosa. La monitorización por comportamiento vigila lo que los agentes no pueden, conciliada con las ventanas de actualización para que el cambio legítimo no oculte anomalías reales. Para el examen, inventaríe primero con responsables y firmware, compre con seguridad con deberes de credenciales y actualizaciones, segmente por clase de dispositivo y monitorice el comportamiento de red. Los dispositivos limitados necesitan redes diseñadas en torno a sus límites.

### Comparación

| Control IoT | Realidad del dispositivo | Aplicación en el almacén |
| --- | --- | --- |
| Inventario | Los dispositivos llegan operados por proveedores y proyectos | Responsable, firmware y clasificación de datos por unidad |
| Términos de adquisición | Los valores por defecto persisten en flotas | Credenciales únicas, actualizaciones firmadas, periodo de soporte exigidos |
| Segmentación | Los dispositivos necesitan flujos fijos estrechos | Sensores solo al colector, cámaras solo al grabador |
| Monitorización por comportamiento | Sin espacio para agentes de endpoint | Líneas base de destinos y volúmenes por clase de dispositivo |
| Respuesta de ciclo de vida | El firmware sin soporte permanece silencioso | Aísle o sustituya al fin del soporte con decisión de la persona responsable |

La propiedad del inventario, los deberes de adquisición, la segmentación estrecha y la monitorización del comportamiento de red compensan dispositivos que no pueden protegerse a sí mismos.

## Errores comunes

- Unir sensores y cámaras a la red de oficina con alcanzabilidad general.
- Dejar credenciales por defecto de fábrica en su sitio porque los dispositivos parecen poco importantes.
- Confiar en destinos en la nube del proveedor sin una lista explícita revisada.
- Esperar agentes de endpoint en dispositivos que no pueden ejecutarlos.
- Ignorar las fechas de fin de soporte hasta que dispositivos sin parche siguen siendo críticos para la seguridad.

## Enfoque del examen

- Inventaríe dispositivos IoT con responsables, firmware, flujos de datos y dependencias en la nube.
- Fije deberes de adquisición para credenciales, actualizaciones firmadas, cifrado y periodos de soporte.
- Segmente las clases de dispositivos a flujos documentados estrechos con denegación por defecto en el resto.
- Monitorice las líneas base de comportamiento de red para destinos, volúmenes e inicios de sesión.
- Sustituya o aísle dispositivos sin soporte al fin del ciclo de vida con decisiones de responsables.

## Resumen

- El inventario IoT identifica dispositivos, responsables, flujos de datos y vías de actualización antes de fijar controles.
- Los valores por defecto débiles, el firmware sin parche y las dependencias en la nube crean los principales riesgos IoT.
- La segmentación confina los dispositivos limitados a rutas estrechas sin alcanzabilidad general de red.
- La monitorización vigila el comportamiento porque muchos endpoints IoT no pueden ejecutar agentes.
- La responsabilidad de ciclo de vida cubre comprobaciones de adquisición, cambios de credenciales, actualizaciones y eliminación.
