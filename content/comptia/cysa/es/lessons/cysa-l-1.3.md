---
id: cysa-l-1.3
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-1.3
lang: es
title: Herramientas para determinar si una actividad es maliciosa
summary: Captura de paquetes, datos de flujo, SIEM, SOAR, EDR, sandboxes, servicios de reputación y análisis de encabezados de correo, y cuándo
  usar cada herramienta.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/security_orchestration_automation_and_response
  title: Security orchestration, automation, and response (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - orchestration
- url: https://csrc.nist.gov/glossary/term/endpoint_detection_and_response
  title: Endpoint detection and response (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - endpoint
- url: https://csrc.nist.gov/glossary/term/sandbox
  title: Sandbox (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - sandbox
- url: https://www.rfc-editor.org/rfc/rfc7011
  title: RFC 7011, IP Flow Information Export (IPFIX) protocol
  checked: 2026-11-23
  expect:
  - ipfix
- url: https://www.rfc-editor.org/rfc/rfc7489
  title: RFC 7489, Domain-based Message Authentication, Reporting, and Conformance (DMARC)
  checked: 2026-11-23
  expect:
  - dmarc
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
El SOC recibe una alerta sobre un adjunto sospechoso que informó un usuario. Durante la misma hora, el equipo DNS ve consultas a un dominio registrado hace dos días y el equipo de red tiene una captura de un puerto espejo del switch. Tres analistas recurren a tres herramientas distintas. Un buen analista elige la herramienta según la pregunta, no por familiaridad. Esta lección organiza las principales familias de herramientas: qué pregunta responde cada una, qué no puede revelar y cómo se combinan.
:::

## Lo que necesita saber

### Análisis de paquetes y flujos

- **Captura de paquetes (PCAP).** Guarda el contenido completo del tráfico. Herramientas: Wireshark con interfaz gráfica, y tcpdump y tshark en línea de comandos. Es útil para revisar protocolos y cargas, y demostrar qué cruzó la red. Almacenar capturas es costoso y el contenido cifrado no se puede leer sin las claves.
- **Datos de flujo.** NetFlow, IPFIX (RFC 7011 define IPFIX) y sFlow resumen las comunicaciones: origen, destino, puertos, bytes, paquetes y horarios. No incluyen cargas, pero son baratos, se pueden conservar mucho tiempo y ayudan a buscar beaconing, volúmenes de exfiltración y movimiento lateral.
- **IDS/IPS de red.** Suricata y Snort comparan firmas y anomalías de protocolo con el tráfico. Zeek, antes conocido como Bro, genera registros estructurados de conexiones, DNS, HTTP y TLS. Facilita la búsqueda de amenazas porque cada conexión se convierte en una fila consultable.

Un filtro breve de captura y un filtro de visualización de Wireshark:

```text
tcpdump -i eth0 -w case417.pcap host 10.20.14.37 and port 443
tshark -r case417.pcap -Y "dns.qry.name contains \"parcel-track\"" -T fields -e frame.time -e ip.src -e dns.qry.name
```

### Herramientas de endpoint y host

- **EDR y XDR.** Endpoint Detection and Response registra inicios de procesos, actividad de archivos y del registro, y conexiones de red. También permite aislar un host de forma remota. XDR amplía la cobertura al correo, la identidad y la nube. El glosario de NIST describe EDR como herramientas que registran y almacenan comportamientos del endpoint y usan análisis de datos para detectar actividad sospechosa.
- **Antivirus y antimalware.** Usan firmas y detección heurística. Son necesarios, pero no bastan.
- **Sysmon.** Controlador gratuito de Microsoft que añade al registro de Windows eventos detallados de procesos, red, carga de imágenes y DNS.
- **Herramientas forenses de memoria y disco** para investigaciones más profundas, como Volatility para imágenes de memoria y Autopsy para imágenes de disco.

### Herramientas de correo y web

- **Gateways de correo seguro** puntúan mensajes, ejecutan adjuntos en un entorno aislado y reescriben enlaces.
- **Análisis manual o automatizado de encabezados** revela la ruta real de envío y los resultados de SPF, DKIM y DMARC. RFC 7489 describe DMARC.
- **Proxies web y gateways web seguros** registran URL, categorías y descargas.

### Análisis y enriquecimiento

- **Sandboxes.** Un sandbox es un entorno aislado donde se ejecuta un archivo sospechoso para observar su comportamiento: archivos que crea, cambios del registro y llamadas de red. Existe evasión de sandboxes, por ejemplo, esperas largas y comprobaciones de hardware virtual. Un resultado limpio no demuestra que el archivo sea seguro.
- **Búsqueda de hashes y reputación.** Calcule SHA-256 y consulte servicios de inteligencia de amenazas. Que nadie haya visto antes un archivo ya es una señal.
- **WHOIS y DNS pasivo.** Muestran la fecha de registro, el registrador y las resoluciones históricas de un dominio. Los dominios con menos de un mes merecen sospecha.
- **Servicios de análisis de URL y archivos** en su TIP o mediante servicios abiertos.

### SIEM y SOAR

Un SIEM agrega registros, los normaliza y ejecuta búsquedas de correlación. Una plataforma SOAR, que en el glosario de NIST significa orquestación, automatización y respuesta de seguridad, ejecuta playbooks para reunir contexto y actuar: enriquecer una IP, consultar EDR, abrir un ticket o bloquear una URL. Juntos permiten que un equipo pequeño gestione miles de alertas.

## Cómo funciona en la práctica

Investigue las tres pistas con la herramienta adecuada para cada una.

**1. El adjunto.** Calcule el hash y envíelo al sandbox.

```text
$ sha256sum invoice_4471.xlsm
9b74c9897bac770ffc029102a200c5de3a1ffb5a1f1a6c4c5d4a1e0f0c2b3a77  invoice_4471.xlsm
$ olevba invoice_4471.xlsm | grep -i -E "AutoOpen|Shell|powershell|URLDownloadToFile"
AutoOpen   | Runs when the document is opened
Shell      | May run an executable file or a system command
```

El informe del sandbox muestra que `winword.exe` inicia `powershell.exe`, establece una conexión con `parcel-track.example` y deja un archivo en `%TEMP%`. Veredicto: malicioso.

**2. La pista de DNS.** Consulte DNS pasivo y los registros de su propio resolver.

```text
index=dns query="*.parcel-track.example" earliest=-2d
| stats count dc(src_ip) as hosts values(src_ip) as sources by query
```

Cuatro hosts internos hicieron consultas. WHOIS indica que el dominio se creó hace 48 horas.

**3. La captura de paquetes.** Abra el PCAP con un filtro para el primer host infectado y siga el flujo TCP de la descarga HTTP. Confirme que el hash de la carga coincide con el del archivo creado por el sandbox. La captura también muestra un handshake TLS cuyo certificado es autofirmado y cuyo asunto es `localhost`, una señal habitual de infraestructura de malware.

**4. Contenga y amplíe la respuesta.** Use EDR para aislar los cuatro hosts y un playbook SOAR para bloquear el dominio en el proxy y el resolver DNS, abrir un ticket y avisar a los responsables. El playbook registra cada paso y crea la cadena de pruebas a medida que se ejecuta.

### Cómo elegir la herramienta

| Pregunta | Herramienta adecuada | Límite |
| --- | --- | --- |
| ¿Este beacon es regular? | Datos de flujo o registro conn de Zeek | No incluye la carga |
| ¿Qué contenía la descarga? | PCAP o registro del proxy con el hash del archivo | El tráfico cifrado no es legible |
| ¿Qué hizo el proceso en el host? | EDR o Sysmon | Solo registra lo que capta el sensor |
| ¿Qué hace este archivo? | Sandbox o análisis estático | Puede evadir el análisis |
| ¿Este dominio es nuevo o ya es malicioso? | WHOIS, DNS pasivo o fuente de inteligencia | La infraestructura nueva no tiene historial |
| ¿Cuántos hosts están afectados? | Búsqueda en SIEM | Depende de la cobertura de registros |
| ¿Cómo actuar rápidamente a escala? | Playbook SOAR | Un playbook defectuoso automatiza errores |

### Ejemplo trabajado: seleccionar herramientas y controlar la respuesta

Un analista recibe un archivo adjunto sospechoso y un informe de que varios usuarios lo abrieron. Primero calcula y registra el hash del archivo a partir de la copia preservada. La inspección estática puede identificar características del documento sin ejecutarlo. Si hace falta revisar el comportamiento, envíelo a un entorno aislado aprobado para ese fin y capture el identificador y la hora del informe. Luego consulte los registros del solucionador de nombres para el dominio y compare los resultados con los registros de procesos del endpoint. DNS indica qué hosts buscaron el nombre; EDR ayuda a determinar qué proceso hizo la solicitud y qué ocurrió en el host. Una captura de paquetes puede añadir detalles si existe para el intervalo pertinente, aunque el contenido cifrado podría seguir inaccesible. Antes de pedir a SOAR que bloquee un dominio o aísle sistemas, valide el indicador e identifique posibles efectos empresariales. Una dirección de alojamiento compartido puede servir a servicios ajenos. Exija que la guía operativa registre la evidencia, la lista de destinos, la aprobación y el resultado de la acción. Si falta información de un sensor, indique ese límite al informar cuántos hosts están afectados. Cada herramienta seleccionada debe responder una pregunta definida y dejar un registro reproducible.

:::predict Evidencia: un entorno aislado observó que un documento iniciaba PowerShell y se conectaba a un dominio nuevo, los registros del solucionador muestran que cuatro hosts internos lo consultaron y un hash de archivo de endpoint coincide con el artefacto del entorno aislado. ¿Cuál es la siguiente decisión operativa?
Confirme los cuatro hosts y la evidencia en EDR y SIEM; luego aplique el proceso de respuesta aprobado para aislar y bloquear con alcance definido. Haga que una persona revise cualquier acción automatizada de gran impacto. La evidencia coincidente respalda que se trata de un incidente común y deja un rastro de acciones revisable.
:::

:::warning Errores habituales
- **Usar PCAP cuando bastan los datos de flujo.** Las capturas completas consumen almacenamiento. Empiece con flujos y DNS; capture paquetes solo para responder preguntas concretas.
- **Confiar en un análisis limpio del sandbox.** El malware con demoras o que reconoce el entorno puede quedarse inactivo. Combine el resultado con análisis estático y reputación.
- **Ejecutar muestras en una red de producción.** Use sistemas de análisis aislados con salida de red controlada.
- **Ejecutar automatizaciones SOAR sin revisar en producción.** Bloquear una dirección de CDN por error puede interrumpir un servicio del negocio. Añada aprobaciones para acciones de gran impacto.
- **Olvidar preservar las pruebas.** Calcule hashes y guarde archivos y capturas con un registro de quién los manejó.
- **Recopilar datos que nadie consulta.** Cada fuente debe responder una pregunta definida.
:::

:::exam-lens Enfoque del examen
- Relacione una pregunta con la familia adecuada: paquetes, flujos, endpoints, correo, sandbox, SIEM o SOAR.
- Interprete salidas sencillas de herramientas, como un filtro tcpdump, una consulta de hash o un veredicto de sandbox.
- Explique qué puede demostrar un sandbox y qué no.
- Describa cómo SOAR acelera el triaje y en qué casos se mantiene la aprobación humana.
- Reconozca los límites de cada fuente ante el cifrado y la evasión.
:::

## Resumen

- Los flujos muestran quién se comunicó y cuánto tráfico hubo. Los paquetes muestran el contenido y los endpoints muestran qué se ejecutó.
- Los sandboxes revelan comportamientos, pero se pueden evadir. La reputación y el DNS pasivo aportan contexto.
- Un SIEM correlaciona registros y SOAR ejecuta los pasos repetibles.
- Elija la herramienta más sencilla que responda la pregunta y recurra a herramientas más profundas cuando haga falta.
- Proteja y documente cada artefacto que recopile.
