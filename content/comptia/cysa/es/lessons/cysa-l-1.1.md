---
id: cysa-l-1.1
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.1
lang: es
title: Arquitectura de sistemas y redes en las operaciones de seguridad
summary: Cómo el registro, los sistemas operativos, la nube, los contenedores, la identidad, el cifrado y la segmentación determinan lo que puede
  observar y detener un analista.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/92/final
  title: Guide to Computer Security Log Management (NIST SP 800-92)
  checked: 2026-12-13
  expect:
  - Guide to Computer Security Log Management
- url: https://csrc.nist.gov/pubs/sp/800/92/r1/ipd
  title: SP 800-92 Rev. 1 (initial public draft), Cybersecurity Log Management Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - log management
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-11-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/glossary/term/attack_surface
  title: Attack surface (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - attack surface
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
Llega un ticket por fraude de nómina. Alguien cambió los datos bancarios de 14 empleados un viernes por la noche. La aplicación de RR. HH. indica que el cambio se hizo desde la cuenta de un gerente. El gateway VPN muestra que esa cuenta inició sesión desde Lisboa a las 21:58. El controlador de dominio muestra que la misma cuenta se autenticó desde la oficina a las 21:55. Un colega del equipo de análisis afirma que los registros no prueban nada porque el reloj del servidor de aplicaciones está adelantado siete minutos. Tiene tres fuentes de registros, un reloj que va adelantado y un gerente que pide una cronología para el lunes. Esta lección trata de la infraestructura que permite construirla: de dónde vienen los registros, cómo se recopilan y qué los hace fiables.
:::

## Lo que necesita saber

### Por qué la arquitectura importa en las operaciones de seguridad

Un analista de SOC no trabaja sobre una página en blanco. Cada alerta que usted clasifica depende de lo que registra el entorno, cuánto tiempo conserva esos datos y cómo llegan a un lugar donde pueda buscarlos. Si un sistema no registra eventos, no puede detectar actividad en él. Si los registros solo se guardan en el host comprometido, un atacante puede borrarlos. Las decisiones de arquitectura tomadas meses antes determinan si una investigación lleva veinte minutos o nunca termina.

La guía de gestión de registros de NIST, SP 800-92, con una guía de planificación Rev. 1 en borrador, describe esta gestión como el proceso de generar, transmitir, almacenar, consultar y descartar datos de registro. Trátela como una canalización de cinco etapas e identifique la más débil.

### La canalización de registros

1. **Generación.** Los sistemas operativos, las aplicaciones, los dispositivos de red y los servicios en la nube generan eventos. Lo que registran depende de la configuración. Una instalación predeterminada de Windows no guarda las líneas de comandos de procesos en el evento 4688 hasta que habilite esa directiva de auditoría y la opción adicional de línea de comandos.
2. **Recopilación y transporte.** Los agentes (Windows Event Forwarding, Beats, demonios syslog) o las consultas sin agente (sondeo de API para SaaS) mueven los eventos a un recopilador. El transporte debe ser fiable y estar protegido: use syslog sobre TLS (RFC 5425), en vez de UDP 514 sin cifrar, cuando importen las pérdidas o la manipulación.
3. **Normalización y análisis sintáctico.** Un firewall puede usar `src=10.1.4.22`, un evento de Windows `IpAddress` y un registro de nube `sourceIPAddress`. El SIEM asigna estos nombres a campos comunes para que una consulta encuentre todos los eventos.
4. **Almacenamiento y retención.** Use almacenamiento rápido para búsquedas recientes y almacenamiento frío, más barato, para el período de cumplimiento. La retención depende de políticas y regulaciones, no del espacio en disco.
5. **Análisis y respuesta.** Incluye reglas de correlación, paneles, búsquedas de amenazas y gestión de casos.

### La hora y la identidad conectan los eventos

La correlación necesita dos datos en cada evento: una marca de tiempo precisa y una identidad estable.

- **Hora.** Todos los sistemas deben sincronizarse con una fuente de confianza mediante NTP y los registros deben almacenarse en UTC. Una desviación de siete minutos, como en el escenario, vuelve poco fiable el orden de los hechos. ¿El acceso VPN ocurrió antes o después del cambio? Si una fuente no puede emitir UTC, conserve el desplazamiento de su zona horaria original.
- **Identidad.** Un sistema puede mostrar el nombre `jsmith`, otro `jsmith@corp.example` y un tercero un SID numérico. Una buena normalización los asocia con una sola persona. Sin ella, usted podría no advertir que tres alertas pertenecen a la misma cuenta.

### Origen de los registros

| Fuente | Eventos habituales | Motivo de interés para el analista |
| --- | --- | --- |
| Controlador de dominio | Inicios de sesión (4624, 4625), tickets Kerberos (4768, 4769), cambios de grupos (4728, 4732) | Abuso de cuentas y movimiento lateral |
| Endpoint (EDR, Sysmon) | Creación de procesos, conexiones de red, escritura de archivos | Qué se ejecutó y qué recursos utilizó |
| Firewall y proxy | Conexiones permitidas o denegadas, categorías de URL | Comando y control, exfiltración |
| Servidor DNS | Consultas y respuestas | Señales periódicas, túneles y dominios recién registrados |
| Gateway de correo | Seguimiento de mensajes, veredictos de adjuntos, resultados DMARC | Entrega de phishing y suplantación |
| Plano de control de la nube | Llamadas de API, inicios de sesión, cambios de directivas | Toma de cuentas y errores de configuración |
| Servidor web y WAF | Solicitudes, códigos de estado, coincidencias de reglas | Intentos de inyección y reconocimiento |

### Conceptos de arquitectura que debe reconocer en el examen

- **Segmentación.** Divide la red en zonas con rutas filtradas entre ellas (VLAN de usuarios, servidores, administración, invitados y OT). Limita el movimiento lateral y crea puntos de control con registros detallados. En una red plana, cada host puede alcanzar a muchos otros.
- **Zero Trust.** NIST SP 800-207 describe un enfoque que no confía de forma predeterminada en ninguna ubicación de red y evalúa cada solicitud según la identidad, el estado del dispositivo y el contexto. En operaciones significa más telemetría por solicitud: registros de decisiones de políticas, estado del dispositivo y autorización por sesión.
- **Defensa en profundidad.** Usa controles por capas para que el fallo de uno no produzca por sí solo una vulneración. Los registros deben mostrar cada capa y permitir detectar los fallos.
- **Superficie de ataque.** Es el conjunto de lugares donde un atacante puede intentar entrar o extraer datos: servicios expuestos, cuentas, API e integraciones de terceros. NIST la define como los puntos del límite de un sistema donde un atacante puede intentar entrar u obtener datos. Reducirla suele costar menos que detectar cada intento.
- **Registro híbrido y en la nube.** Los servicios de nube registran la actividad del plano de control, como llamadas de API, por separado de la actividad del sistema operativo invitado. Necesita ambas. El modelo de responsabilidad compartida define quién registra qué: el proveedor registra su plataforma y usted habilita y conserva los registros de su tenant.

## Cómo funciona en la práctica

Vuelva al caso de nóminas. Construya la cronología en cuatro pasos.

**1. Normalice la hora.** Consulte cada fuente y convierta los valores a UTC. La exportación VPN usa UTC. El controlador de dominio exporta hora local, que en invierno corresponde a UTC+0 en este ejemplo. La aplicación de RR. HH. informa UTC+0, pero su reloj tiene una desviación evidente. Mídala con un evento conocido: una tarea programada que aparece cada noche a las 02:00:00 tanto en los registros de la aplicación como en los del controlador muestra que el reloj de la aplicación marca 02:07:04. La desviación es de +7 minutos y 4 segundos. Tras corregirla, el cambio de RR. HH. ocurrió a las 21:56:12 UTC, después del inicio de sesión en la oficina (21:55:03) y antes del acceso VPN (21:58:20 UTC, sin cambios).

```text
# Domain controller, Security log (event 4624, logon type 3), UTC
2026-11-20T21:55:03Z EventID=4624 TargetUserName=mrodrigues LogonType=3 IpAddress=10.20.5.14 WorkstationName=PC-0412

# VPN gateway, UTC
2026-11-20T21:58:20Z user=mrodrigues action=login src_ip=89.115.40.77 geo=PT result=success

# HR app audit log, raw (clock ahead by 00:07:04)
2026-11-20T22:03:16Z user=mrodrigues action=UpdateBankDetails target=emp_00871
```

Tras corregir el reloj, el evento de RR. HH. ocurrió a las 21:56:12Z, 2 minutos y 8 segundos antes del acceso VPN desde Lisboa. El controlador de dominio registró un inicio de sesión anterior desde PC-0412. Conviene revisar ese equipo. Estos registros por sí solos no identifican el dispositivo que envió el cambio ni demuestran que PC-0412 estuviera comprometido.

**2. Busque por identidad.** Conserve los registros originales. Exporte la ventana del incidente de las tres fuentes a una tabla de trabajo llamada `events`. Asigne `TargetUserName` y `user` al campo `account`. Etiquete cada `source` como `dc`, `vpn` o `hr`. Guarde las marcas de tiempo registradas como segundos Unix en `raw_utc`. Esta consulta SQL resta 424 segundos solo a los registros de RR. HH. de esta ventana. Vuelva a verificar la desviación antes de aplicar ese ajuste a otro período.

```sql
SELECT source, raw_utc, raw_utc - CASE WHEN source = 'hr' THEN 424 ELSE 0 END AS corrected_utc
FROM events
WHERE account = 'mrodrigues'
ORDER BY corrected_utc
```

**3. Compruebe la cobertura.** El agente del endpoint PC-0412 no informó eventos entre las 21:30 y las 22:30. ¿El host estaba inactivo o dejó de registrar? Compruebe la hora del último indicador de actividad. Si el agente dejó de comunicar a las 21:29, esa interrupción es un hallazgo.

**4. Corrija la canalización.** Registre estas recomendaciones: aplique NTP con alertas si la desviación supera un segundo, envíe los registros de auditoría de la aplicación al SIEM en menos de un minuto en vez de cada noche y remítalos a un recopilador que el administrador de la aplicación no pueda modificar.

### Retención e integridad

Conserve los registros durante el tiempo que pueda tardar la detección más lenta prevista. Muchas intrusiones se descubren meses después de la entrada inicial. Proteja la integridad con almacenamiento WORM o encadenamiento de hashes, limite quién puede eliminar datos y reenvíe los registros fuera del host de inmediato. Así, alguien con privilegios root en el servidor no podrá reescribir el historial. Registre lo que exige la política, pero evite datos sensibles como contraseñas en parámetros de URL, números completos de tarjetas y tokens. Registrarlos crea otro repositorio que deberá proteger.

## Comparación de opciones de arquitectura

| Opción | Beneficio para las operaciones de seguridad | Costo o riesgo |
| --- | --- | --- |
| SIEM central con agentes | Una búsqueda entre fuentes y correlación de eventos | Mantenimiento de agentes, costo de ingesta, objetivo de alto valor |
| Recopilación de API sin agente | No instala software en SaaS ni en equipos de red | Límites de velocidad y retraso de eventos |
| Registros solo locales | Bajo costo | Se pierden tras una vulneración o un fallo de disco |
| Syslog sobre UDP | Sencillo y ligero | Puede haber pérdidas o suplantación |
| Syslog TLS o canal cifrado para agentes | Transporte fiable y confidencial | Gestión de certificados |
| Red segmentada | Puntos de control y menor alcance de una intrusión | Más reglas que mantener |
| Red plana | Fácil de operar | Movimiento lateral rápido y flujos ruidosos |

:::predict Evidencia: el reloj de la aplicación de RR. HH. adelanta 7 minutos y 4 segundos, el inicio de sesión de la estación precede al cambio bancario corregido y el inicio de sesión VPN ocurre después. ¿Qué puede establecer la cronología?
Establece el orden de los eventos después de la corrección y convierte PC-0412 en un host útil para investigar. No demuestra que la estación enviara el cambio ni que estuviera comprometida; compruebe la cobertura del endpoint y los registros de sesión o solicitud de la aplicación antes de afirmarlo.
:::

:::warning Errores habituales
- **Confiar en las marcas de tiempo sin comprobar el reloj.** Confirme la desviación mediante un evento compartido antes de construir una cronología. Compruebe la zona horaria por separado de la desviación del reloj.
- **Suponer que existe una fuente porque el producto la admite.** Verifique que la directiva de auditoría esté activa, el agente se ejecute y lleguen eventos. Una fuente silenciosa parece un host sin actividad.
- **Recopilarlo todo sin ajustar nada.** Terabytes de registros de depuración pueden ocultar los seis eventos necesarios. Determine qué pregunta responde cada fuente y recopile con ese propósito.
- **Permitir que los administradores modifiquen sus propios registros.** Si quien administra un servidor también puede borrar su historial de auditoría, no hay separación de funciones.
- **Ignorar los registros del plano de control de la nube.** Los registros del sistema operativo invitado no muestran a alguien que crea una clave de acceso por API.
- **Guardar secretos en registros.** Una línea de depuración con un bearer token es una credencial expuesta que alguien puede encontrar con una búsqueda.
:::

:::exam-lens Enfoque del examen
- Determine qué fuente de registros responde a una pregunta y qué hacer cuando las fuentes discrepan. Primero compruebe la sincronización horaria.
- Reconozca por qué los registros centralizados, protegidos y sincronizados son un requisito para detectar e investigar incidentes.
- Aplique segmentación, Zero Trust, defensa en profundidad y superficie de ataque a un escenario de operaciones.
- Distinga la recopilación con agente de la recopilación sin agente y el transporte fiable del transporte de mejor esfuerzo.
- Explique cómo las decisiones de retención e integridad afectan el cumplimiento y las investigaciones.
:::

## Resumen

- La detección depende de los eventos registrados, su transporte y el período de conservación.
- Use NTP en todas partes y almacene la hora en UTC para ordenar eventos de distintos sistemas.
- Normalice campos e identidades para seguir a una persona o un host entre fuentes con una sola consulta.
- Reenvíe los registros fuera del host de origen con rapidez y proteja su integridad.
- La segmentación y Zero Trust limitan el alcance de una intrusión y añaden telemetría en cada punto de decisión.
- Una fuente de registros silenciosa es un hallazgo hasta que demuestre que el host simplemente está inactivo.
