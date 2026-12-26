---
id: sscp-l-6.5
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-6.5
lang: es
title: 'Dispositivos y servicios de seguridad de redes: firewall, IDS, IPS y proxies'
summary: Los firewalls imponen la política de rutas; los sistemas de intrusión detectan o bloquean patrones hostiles. Los proxies terminan e inspeccionan
  el tráfico de aplicación en puntos controlados. Los dispositivos solo fallan con seguridad cuando la colocación, el comportamiento ante derivación
  y las actualizaciones están diseñados. Los conjuntos de reglas necesitan pruebas, ajuste y responsabilidad como el software bajo control de
  cambios. El registro de dispositivos alimenta la monitorización pero nunca sustituye la segmentación y el parcheo.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
  title: NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)
  checked: 2026-12-10
  expect:
  - Guidelines on Firewalls and Firewall Policy
- url: https://csrc.nist.gov/pubs/sp/800/94/final
  title: NIST SP 800-94, Guide to Intrusion Detection and Prevention Systems (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Intrusion Detection and Prevention Systems
- url: https://owasp.org/www-project-top-ten/
  title: OWASP Top 10 (OWASP)
  checked: 2026-12-10
  expect:
  - OWASP Top 10
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: NIST SP 800-92, Guide to Computer Security Log Management (NIST)
  checked: 2026-12-10
  expect:
  - Guide to Computer Security Log Management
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
Un comercio minorista instala un dispositivo de prevención de intrusiones en el borde de Internet, descubre que descarta tráfico válido de pagos cada vez que se actualizan las firmas y lo deriva durante una semana mientras el proveedor promete una corrección. Durante esa semana la pasarela funciona sin inspección y nadie registra la excepción. Esta lección explica qué hace realmente cada dispositivo de red, dónde pertenece y cómo operar dispositivos para que el valor protector sobreviva a actualizaciones, fallos y al entusiasmo del personal por los conmutadores de derivación.
:::

## Lo que necesita saber

### Roles y colocación de firewalls

Los firewalls imponen la política de límites entre zonas de confianza. Los filtros de paquetes juzgan direcciones y puertos, los firewalls con estado siguen contextos de conexión, los firewalls conscientes de la aplicación inspeccionan protocolos con más profundidad, y los firewalls de aplicaciones web se especializan en amenazas HTTP contra aplicaciones publicadas. La colocación decide el valor. Los firewalls de borde enfrentan el ruido de Internet, los firewalls internos imponen cruces de zonas, los firewalls de host protegen sistemas individuales, y los grupos de seguridad en la nube actúan como filtros distribuidos con estado para cargas de trabajo. Las reglas necesitan denegación por defecto, flujos de privilegio mínimo y registro de intentos denegados. Los pares de alta disponibilidad reducen puntos únicos de fallo, las interfaces de gestión residen en rutas protegidas y las copias de configuración apoyan la recuperación. Los enunciados de examen ponen a prueba capa y colocación a la vez. Un firewall de aplicaciones web no puede sustituir la segmentación de red, y un filtro de paquetes de borde no puede detener ataques de entrada de aplicación. Haga corresponder el tipo de dispositivo con ruta, amenaza y profundidad de inspección antes de ajustar funciones.

### Detección y prevención de intrusiones

Los sistemas de detección de intrusiones observan el tráfico o la telemetría del host y alertan ante patrones sospechosos. La detección basada en firmas empareja patrones conocidos de ataque con rapidez, la detección de anomalías de protocolo señala tráfico malformado, y los métodos basados en comportamiento puntúan la rareza frente a líneas base. Los sistemas de prevención de intrusiones se sitúan en línea y pueden bloquear el tráfico coincidente, intercambiando riesgo de falsos positivos por poder de detención. Los sensores de red ven flujos que cruzan, los sensores de host ven el comportamiento local de procesos y archivos tras la llegada. La colocación en puntos de agregación maximiza la visibilidad, mientras derivaciones y spans deben manejar la carga sin perder evidencia en silencio. El ajuste decide el valor operativo. Las reglas necesitan pruebas contra el tráfico local, procesos de actualización con ventanas de cambio, y retroalimentación desde incidentes. Los enunciados de examen sobre alertas sin bloqueo apuntan a detección, mientras el bloqueo en línea con ruptura del negocio apunta a ajuste de prevención. Ninguno sustituye parchear el servicio vulnerable que ambos sistemas siguen informando.

### Proxies y pasarelas de aplicación

Los proxies terminan conexiones y originan otras nuevas, y sitúan un intermediario inspeccionado entre las partes. Los proxies directos sirven a usuarios internos que alcanzan destinos aprobados de Internet con autenticación, categorización y registro. Los proxies inversos protegen aplicaciones públicas, terminan TLS, imponen límites de peticiones, ocultan orígenes y aplican reglas de aplicaciones web. Las pasarelas de correo inspeccionan mensajes antes de la entrega, y las pasarelas de API autentican llamadas de servicio con límites de ritmo y comprobaciones de esquema. El valor del proxy procede de la política en la capa de aplicación: destinos permitidos, subidas inspeccionadas, categorías bloqueadas e identidades registradas. Los riesgos incluyen deberes de privacidad para el tráfico inspeccionado, despliegue de certificados para la interceptación TLS y límites de rendimiento como punto único. Los enunciados de examen que describen usuarios navegando a cualquier parte o servidores públicos expuestos directamente apuntan a un control de proxy ausente. Elija control directo para la salida y control inverso para la publicación, con exenciones estrechas, registradas y revisadas.

### Operar dispositivos ante fallos y cambios

Los dispositivos son sistemas de producción con modos de fallo. Los diseños de fallo abierto dejan pasar el tráfico sin inspección durante una caída y preservan la disponibilidad a costa de la seguridad. Los diseños de fallo cerrado detienen las rutas protegidas y preservan la política a costa del negocio. La elección pertenece a los registros de arquitectura por cruce, no a un valor por defecto de proveedor que nadie leyó. Las actualizaciones de firmas y firmware necesitan despliegue por etapas con reversión, porque una actualización defectuosa que deriva la inspección durante una semana es un incidente no declarado. Los conmutadores de derivación y las reglas de emergencia necesitan alertas de vencimiento y aprobación de responsable. La planificación de capacidad cubre la carga de inspección de tráfico cifrado, el volumen de registro y la sincronización de alta disponibilidad. La monitorización de salud vigila aciertos de reglas, paquetes descartados, estado de actualizaciones y exactitud de reloj. Las respuestas de examen deben tratar los cambios de dispositivos como cualquier cambio con consecuencias: probar, ventana, reversión, registro y revisión. El hardware protector operado informalmente se convierte en hardware decorativo con procedimientos de derivación.

## Cómo funciona en la práctica

El comercio corrige las operaciones de dispositivos tras la semana de derivación. El extracto siguiente muestra las decisiones de colocación y un patrón de regla de detección de muestra revisado por el equipo de guardia.

```text
Registro de ubicación de dispositivos, puerta de enlace del minorista
Cortafuegos perimetral con estado: denegación predeterminada de entrada; solo se permiten los servicios de tienda publicados
Cortafuegos de aplicaciones Web delante de la aplicación de tienda: reglas HTTP en modo de bloqueo para ataques conocidos
Sensor de prevención de intrusiones en línea en el cruce de zonas: firmas actualizadas en ventanas escalonadas
Proxy de reenvío para la salida de oficina: solo categorías aprobadas; cargas registradas por usuario
Comportamiento ante fallos registrado:
  La ruta de la tienda falla de forma cerrada ante tráfico no inspeccionado; eludir el control requiere aprobación del líder de guardia
  El ticket de elusión vence en 24 horas y genera una alerta automática de revisión
Patrón de actualización de firmas:
  Probar primero la actualización en la unidad en espera, comprobar el tráfico de pagos y luego promoverla a la unidad activa
Intención de detección de muestra revisada semanalmente:
  Alerta ante fallos de autenticación repetidos desde un origen hacia rutas de administración de la tienda
```

La colocación hace corresponder ahora las amenazas con puntos de inspección en lugar de apilar productos en un solo borde. La capa web recibe reglas de aplicación, los cruces de zonas reciben prevención de intrusiones, y la salida de oficina recibe política de proxy. El comportamiento ante fallos y el vencimiento de la derivación impiden que un atajo de mantenimiento se convierta en exposición permanente sin inspección. Las actualizaciones de firmas por etapas protegen el tráfico de pagos de que la cura cause la interrupción. Para el examen, nombre el trabajo del dispositivo, sitúelo en la ruta donde ese trabajo importa, declare el comportamiento de fallo abierto o cerrado y envuelva actualizaciones y derivaciones en control de cambios. El registro por sí solo nunca compensa un control derivado.

### Comparación

| Dispositivo | Posición y trabajo | Riesgo operativo principal |
| --- | --- | --- |
| Firewall con estado | Límite de zona que impone la política de flujos | Deriva de reglas y aperturas temporales amplias |
| Firewall de aplicaciones web | Frente a aplicaciones HTTP publicadas | Falsos positivos que bloquean peticiones válidas de clientes |
| Prevención de intrusiones | Sensor en línea que puede bloquear coincidencias | Firmas defectuosas descartadas o derivadas en silencio |
| Proxy directo | Intermediario de salida para usuarios internos | Categorías demasiado amplias y exenciones no revisadas |
| Proxy inverso | Punto de entrada de aplicación publicada | Exposición del origen si es directamente alcanzable rodeándolo |

Haga corresponder la profundidad de inspección con la ruta y la amenaza. El comportamiento ante fallos, las actualizaciones por etapas y el vencimiento de derivaciones forman parte de la configuración del dispositivo, no son ocurrencias tardías.

:::predict Un sensor genera una alerta y el registro de la aplicación indica que la solicitud se completó. El responsable del servicio esperaba que el dispositivo bloqueara la solicitud. ¿Qué registro debe inspeccionar primero el analista?
Compruebe la ubicación aprobada y la política activa para esa ruta de tráfico. Un sensor pasivo puede informar de actividad mientras la aplicación sigue recibiendo tráfico. Incluso un dispositivo en línea puede estar configurado para alertar ante una regla concreta. Correlacione la acción de la regla con el registro del dispositivo y el evento del servicio antes de declarar que falló la aplicación del control. Si se requiere prevención, revise el cambio de política propuesto y su impacto en el tráfico legítimo antes del despliegue.
:::

:::warning Errores comunes
- Derivar la prevención de intrusiones durante una semana sin ticket, responsable ni revisión de vencimiento.
- Esperar que un filtro de paquetes detenga ataques de entrada de aplicación que no puede inspeccionar.
- Dejar servidores de origen directamente alcanzables rodeando proxies inversos destinados a ocultarlos.
- Aplicar actualizaciones de firmas a producción sin prueba en espera ni reversión.
- Tratar los registros de dispositivos como sustituto de parchear defectos informados repetidamente.
:::

:::exam-lens Enfoque del examen
- Sitúe firewalls y filtros de aplicaciones web por límite, capa y amenaza inspeccionada.
- Distinga alertas de detección del bloqueo en línea de prevención, y ajuste ambos.
- Use proxies directos para la política de salida y proxies inversos para el control de publicación.
- Decida y registre el comportamiento de fallo abierto o cerrado por cruce.
- Controle actualizaciones, derivaciones y capacidad mediante cambios y monitorización de salud.
:::

## Resumen

- Los firewalls imponen la política de rutas; los sistemas de intrusión detectan o bloquean patrones hostiles.
- Los proxies terminan e inspeccionan el tráfico de aplicación en puntos controlados.
- Los dispositivos solo fallan con seguridad cuando la colocación, el comportamiento ante derivación y las actualizaciones están diseñados.
- Los conjuntos de reglas necesitan pruebas, ajuste y responsabilidad como el software bajo control de cambios.
- El registro de dispositivos alimenta la monitorización pero nunca sustituye la segmentación y el parcheo.
