---
id: cysa-l-2.2b
exam: cysa
lang: es
title: Lectura de resultados de nmap, escáneres web y postura en nube
summary: Cómo interpretar resultados de mapeadores de red, escáneres de aplicaciones web e informes de errores de configuración en la nube.
---

## Escenario

El mismo día recibe tres resultados: un escaneo de mapeo de una subred nueva, un informe de escaneo web del portal de clientes y un informe de postura de una suscripción de nube recién abierta. Cada uno tiene su propia terminología. Los equipos que leen solo la página de resumen corrigen lo que resalta la herramienta y pasan por alto la frase importante de las pruebas. Esta lección enseña a leer cada tipo de resultado y obtener la decisión necesaria.

## Lo que necesita saber

### Resultados de un mapeador de red

Nmap es el escáner de puertos y herramienta de identificación de servicios estándar de código abierto. Una ejecución habitual identifica puertos abiertos, nombres y versiones de servicios y, de forma opcional, el sistema operativo y los resultados de scripts.

Estados de puerto:

| Estado | Significado |
| --- | --- |
| open | Un servicio acepta conexiones |
| closed | El host respondió, pero no hay un proceso escuchando |
| filtered | Se descartaron los sondeos, normalmente por un firewall |
| open\|filtered | No se puede determinar, habitual en UDP |

Opciones frecuentes: `-sS` escanea TCP mediante SYN; `-sT` establece conexiones; `-sU` escanea UDP; `-sV` detecta versiones de servicios; `-O` estima el sistema operativo; `-A` combina varias funciones; `-p-` escanea los 65.535 puertos TCP; `-sC` ejecuta scripts predeterminados; `-oA name` escribe todos los formatos; `-Pn` omite la detección de hosts cuando ICMP está bloqueado.

### Resultados del escáner de aplicaciones web

Los escáneres web, como OWASP ZAP, Burp Suite, Nikto y herramientas comerciales DAST, rastrean una aplicación, envían solicitudes preparadas y evalúan las respuestas. Los hallazgos suelen incluir nombre de alerta, nivel de riesgo y confianza, URL y parámetro, cadena de ataque enviada y pruebas de la respuesta. Las categorías se relacionan con áreas de riesgo de OWASP Top 10, como inyección, controles de acceso deficientes, fallas criptográficas, configuración insegura y componentes vulnerables.

Detalles importantes:

- **Confianza** indica cuán seguro está el resultado. Una respuesta que devuelve un `<script>` reflejado es una señal fuerte de cross-site scripting. Una pequeña diferencia en el tiempo de respuesta es débil.
- **Escaneo autenticado** llega a las páginas detrás del inicio de sesión, donde está la mayor parte de la lógica del negocio. Un escaneo sin autenticación puede probar solo la página de inicio de sesión.
- **Cobertura.** ¿Qué partes alcanzó el rastreador? Una aplicación de página única con llamadas de API puede ser invisible sin una definición de API o tráfico grabado.
- **Encabezados de seguridad ausentes**, como `Content-Security-Policy`, `Strict-Transport-Security` y `X-Content-Type-Options`, son hallazgos comunes de bajo riesgo, aunque los dos primeros importan en aplicaciones sensibles.

### Resultados de postura en nube

La gestión de postura de seguridad en nube y las herramientas abiertas, como Prowler, ScoutSuite y los servicios propios del proveedor, comparan la configuración con buenas prácticas y referencias: almacenamiento público, volúmenes sin cifrar, políticas IAM demasiado amplias, registro desactivado o grupos de seguridad expuestos a Internet. La mayoría de los resultados son errores de configuración, no CVE. Para cada uno revise el identificador del recurso, cuenta o suscripción, región, comprobación, evidencia de la configuración real y solución.

Priorice según exposición y datos: un bucket público con exportaciones de clientes es más urgente que una etiqueta ausente.

### Datos que debe extraer

Con cualquier herramienta, responda cinco preguntas: cuál es el activo, qué problema tiene, qué pruebas existen, cuán grave es en este contexto y cómo se corrige.

## Cómo funciona en la práctica

**Nmap.** Escanee la subred nueva.

```text
$ nmap -sS -sV -p- -T4 --open -oA new-subnet 10.20.30.0/24

Nmap scan report for 10.20.30.15
PORT      STATE SERVICE  VERSION
22/tcp    open  ssh      OpenSSH 8.9p1 Ubuntu 3ubuntu0.6
80/tcp    open  http     nginx 1.18.0
3306/tcp  open  mysql    MySQL 8.0.35
Service Info: OS: Linux

Nmap scan report for 10.20.30.22
PORT      STATE    SERVICE      VERSION
135/tcp   open     msrpc        Microsoft Windows RPC
445/tcp   open     microsoft-ds
3389/tcp  open     ms-wbt-server Microsoft Terminal Services
5985/tcp  filtered wsman
```

Lectura: el host .15 expone MySQL (3306) en un servidor web. Que una base de datos escuche en toda la subred es un problema de diseño aunque no haya una CVE. Restrinja la escucha a localhost o al servidor de aplicaciones. El host .22 es Windows y tiene SMB y RDP accesibles. ¿Es lo previsto en esta subred? Compare con el diseño del firewall. `5985` aparece como filtrado, así que algo bloquea WinRM, quizá el firewall del host. Documente la observación, no la dé por explicada.

**Escáner web.** Este es un extracto de ZAP:

```text
Alert: SQL Injection  Risk: High  Confidence: Medium
URL: https://portal.example.com/orders?customer=1042
Parameter: customer
Attack: 1042' AND '1'='1
Evidence: HTTP/1.1 200 OK (response differs from baseline by 3,812 bytes)
Alert: Content Security Policy Header Not Set  Risk: Medium  Confidence: High
Alert: Cookie without Secure Flag  Risk: Low  Confidence: Medium
```

La inyección SQL tiene confianza media. Repítala con una solicitud manual que use una condición verdadera y otra falsa (`' AND '1'='1` frente a `' AND '1'='2`) y compare las respuestas. Si difieren de forma coherente, probablemente sea real. Envíe las pruebas a desarrollo, junto con el parámetro vulnerable y la corrección: usar consultas parametrizadas. El encabezado CSP ausente es un problema real y sencillo de resolver, pero tiene menos prioridad que la inyección.

**Postura en nube.** Esta es una fila del informe:

```text
Check: s3_bucket_public_access  Severity: critical  Status: FAIL
Resource: arn:aws:s3:::acme-exports-prod   Region: eu-west-1
Detail: Block Public Access disabled; bucket policy grants s3:GetObject to Principal "*"
```

Confirme qué objetos contiene el bucket y quién es su responsable. Si guarda exportaciones de clientes, trátelo como posible incidente de exposición de datos. Antes de corregirlo, revise los registros de acceso en busca de lecturas desde direcciones desconocidas. Si cierra el bucket sin investigar, ya no podrá determinar si alguien accedió a los datos. Luego active Block Public Access y elimine el principal comodín.

**Relacione los tres hallazgos.** Una base de datos expuesta en la subred, un parámetro inyectable en el portal que se conecta con ella y un bucket público con exportaciones forman una cadena. Un atacante podría alcanzar los datos por cualquiera de esas tres rutas. Preséntelos como una sola historia de riesgo.

### Qué resultado responde cada pregunta

| Pregunta | Resultado que debe leer |
| --- | --- |
| ¿Qué es accesible en la red? | Resultados del escaneo de puertos |
| ¿Es vulnerable la versión de un servicio? | Escaneo autenticado, no solo el banner |
| ¿Puede un atacante inyectar datos en este formulario? | Hallazgo DAST y prueba manual |
| ¿Está expuesto este recurso de nube? | Informe de postura y luego registros de acceso |
| ¿Se corrigió el problema? | Nuevo escaneo con el mismo método |

## Errores habituales

- **Leer solo la columna de gravedad.** El campo de pruebas determina si el hallazgo es real.
- **Interpretar filtrado como cerrado.** Filtrado significa que un dispositivo bloqueó el sondeo. El servicio aún podría existir.
- **Usar una sola configuración de tiempo y puertos.** `-T4` es rápido, pero puede pasar por alto servicios en redes lentas. Los escaneos predeterminados omiten muchos puertos. Use `-p-` para descubrirlos.
- **Corregir el error de nube antes de revisar accesos.** Preserve y revise los registros; después corrija.
- **Confiar sin validar en hallazgos de baja confianza.** Repita la comprobación o márquelos como no confirmados.
- **Omitir los límites del escaneo no autenticado.** Indique qué no pudo alcanzar el escáner.

## Enfoque del examen

- Interprete los estados de puerto y los servicios de nmap e indique qué implica cada resultado.
- Evalúe un hallazgo web por su confianza, pruebas y validación manual.
- Reconozca errores de configuración de nube y el orden correcto ante una posible exposición.
- Relacione hallazgos distintos para identificar una ruta de ataque.
- Elija el paso de validación que confirme o refute un resultado.

## Resumen

- Interprete estados de puerto, cadenas de versión y resultados filtrados de un mapeador.
- Valide hallazgos web según su confianza, cobertura autenticada y reproducción manual.
- Los resultados de postura en nube describen hechos de configuración. Priorícelos según exposición y datos.
- Pregunte siempre cuál es el activo, qué problema tiene, cuáles son las pruebas, cuál es el riesgo en contexto y cómo corregirlo.
- Relacione hallazgos en rutas de ataque para explicar el riesgo.
