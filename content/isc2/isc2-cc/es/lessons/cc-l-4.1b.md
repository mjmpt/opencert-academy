---
id: cc-l-4.1b
exam: isc2-cc
lang: es
title: "\"Amenazas y defensas de red: DDoS, hombre en el medio, malware, IDS e IPS\""
summary: "Los ataques comunes contra las redes y los equipos conectados a ellas (denegación de servicio, hombre en el medio, suplantación, malware y trucos de canal lateral), y las defensas que los detectan o los detienen: IDS, IPS, antimalware, filtrado y monitorización."
---

## Escenario

El Black Friday, el sitio web de una tienda en línea de electrónica se vuelve muy lento. El tráfico es 40 veces el normal y proviene de miles de direcciones. La misma semana, un vendedor de un hotel se conecta a una red Wi-Fi gratuita llamada "Hotel_Guest_Free" y después descubre que su contraseña de correo fue cambiada. Y la herramienta de endpoints de una computadora del almacén informa de un archivo que está cifrando las unidades compartidas. El equipo de seguridad debe explicar cada ataque a la dirección y decir qué defensas lo habrían detenido o detectado.

## Lo que necesita saber
### Denegación de servicio

Un ataque de **denegación de servicio (DoS)** intenta dejar un sistema no disponible saturándolo o explotando un fallo. Un ataque de **denegación de servicio distribuida (DDoS)** usa muchas fuentes, a menudo una **botnet** de dispositivos infectados, lo que dificulta bloquearlo por dirección. Tipos:

- **Volumétrico**: satura el enlace de red con tráfico, como las inundaciones UDP o los ataques de amplificación que abusan de servidores DNS o NTP abiertos.
- **De protocolo**: agota los recursos del servidor o del cortafuegos, como una **inundación SYN** que inicia muchos saludos TCP y nunca los completa.
- **De capa de aplicación**: envíe muchas solicitudes con apariencia legítima, como búsquedas repetidas en una tienda web, para agotar la aplicación.

Defensas: **servicios de protección DDoS** de proveedores o de plataformas de nube que absorben y filtran el tráfico, **redes de distribución de contenido (CDN)**, limitación de tasa, cookies SYN, capacidad adicional y un plan de respuesta acordado con el proveedor de internet.

### Hombre en el medio y ataques en la ruta

En un ataque de **hombre en el medio (MITM)** o **en la ruta (on-path)**, el atacante se sitúa en secreto entre dos partes, leyendo o alterando el tráfico. Ejemplos:

- **Wi-Fi gemelo malvado (evil twin)**: un punto de acceso falso con un nombre que parece confiable.
- **Suplantación ARP (o envenenamiento)**: en una red local, el atacante reclama la dirección IP de otro dispositivo para que el tráfico pase por él.
- **Suplantación DNS**: envía respuestas DNS falsas para que los usuarios lleguen a un sitio falso.
- **Secuestro de sesión**: roba un token de sesión para tomar el control de una sesión iniciada.

Defensas: cifrado con autenticación (**TLS/HTTPS**, VPN), verificación de certificados, HSTS en los sitios web, **DNSSEC** donde esté disponible, funciones de los conmutadores contra la suplantación ARP y concienciación de los usuarios sobre el Wi-Fi público.

### Suplantación y otros ataques

- **Suplantación de IP**: falsificar la dirección de origen de los paquetes, a menudo usada en DDoS.
- **Suplantación de MAC**: cambiar la dirección de hardware de un dispositivo para evadir un control de acceso simple a la red.
- **Repetición (replay)**: capturar tráfico válido, como un mensaje de autenticación, y enviarlo de nuevo. Se defiende con marcas de tiempo, nonces y tokens de sesión.
- **Ataques a contraseñas por red**: fuerza bruta, relleno de credenciales con contraseñas filtradas, pulverización de contraseñas comunes en muchas cuentas. Se defienden con MFA, bloqueo o limitación de intentos, y monitorización.

### Malware

El **malware** es software diseñado para causar daño. Tipos:

- **Virus**: se adjunta a archivos y se propaga cuando estos se ejecutan.
- **Gusano (worm)**: se propaga por sí mismo a través de las redes, sin acción del usuario.
- **Troyano**: se hace pasar por software útil, pero contiene funciones maliciosas.
- **Ransomware**: cifra los datos o los roba y exige un pago.
- **Spyware** y **keyloggers**: recogen información en secreto.
- **Rootkit**: se oculta en lo profundo del sistema para mantener un acceso privilegiado.
- **Agente de botnet**: permite al atacante controlar el dispositivo de forma remota como parte de un grupo.
- **Malware sin archivos**: se ejecuta en memoria usando herramientas integradas, dejando pocos archivos.

Defensas: antimalware y **detección y respuesta en endpoints (EDR)**, parches, mínimo privilegio, listas de aplicaciones permitidas, filtrado de correo y web, segmentación de red y copias de seguridad offline frente al ransomware.

### Detección y prevención de intrusiones

- Un **sistema de detección de intrusiones (IDS)** monitoriza el tráfico o la actividad de los equipos y **avisa** sobre comportamientos sospechosos. Es **detectivo** y normalmente se coloca para observar una copia del tráfico.
- Un **sistema de prevención de intrusiones (IPS)** se sitúa **en línea** y puede **bloquear** el tráfico malicioso en tiempo real. Es **preventivo**, pero un falso positivo puede bloquear tráfico legítimo.
- Los **basados en red** (NIDS/NIPS) observan el tráfico de la red; los **basados en host** (HIDS/HIPS) se ejecutan en un solo sistema.
- Métodos de detección: **basados en firmas** (patrones conocidos, pocos falsos positivos, no detectan ataques nuevos) y **basados en anomalías o comportamiento** (desviaciones de una línea base, pueden detectar ataques nuevos, pero generan más falsos positivos).

### Monitorización y registro

Los cortafuegos, los IDS/IPS, los servidores y los endpoints producen registros. Un **SIEM** los recoge y los correlaciona, de modo que un patrón que atraviesa varios sistemas, como muchos inicios de sesión fallidos seguidos de un acceso correcto desde un país nuevo, se convierte en una sola alerta.

### La IA en los ataques y las defensas de red

Los atacantes usan la IA para redactar phishing convincente y automatizar los escaneos. Los defensores usan aprendizaje automático en la detección de anomalías y en el EDR. La detección basada en IA aún necesita ajustes y revisión humana.

### Canales laterales y ataques físicos a la red

Algunos ataques no necesitan malware. Un atacante puede conectar un dispositivo pequeño a un puerto de red libre en una sala de reuniones, o instalar un punto de acceso Wi-Fi no autorizado. La seguridad de puertos, el NAC y los escaneos inalámbricos periódicos detectan o bloquean estos casos.

## Cómo funciona en la práctica

La explicación del equipo a la dirección:

```text
Lentitud del Black Friday: DDoS de capa de aplicación desde una botnet
  Habría ayudado: protección DDoS en la nube + CDN, límites de tasa en la búsqueda,
                  reglas de WAF, plan acordado previamente con el proveedor de internet
Wi-Fi del hotel: MITM de gemelo malvado; el vendedor inició sesión en una página de correo falsa
  Habría ayudado: VPN siempre activa en las laptops, MFA en el correo, capacitación
Computadora del almacén: ransomware (troyano desde un adjunto de factura falsa)
  Detectado por: EDR (comportamiento de cifrado), contenido aislando la computadora
  Habría ayudado más: filtrado de adjuntos de correo, sin derechos de administrador,
                      carpetas compartidas segmentadas, copias de seguridad offline
Monitorización: IDS en el borde de internet, modo IPS tras el ajuste; reglas del SIEM
```

### Ajustar el IPS

El equipo de red primero ejecuta el nuevo sistema en modo IDS durante un mes. Elimina los falsos positivos, como una herramienta de respaldo que parece una exfiltración de datos. Solo entonces pasa al modo IPS, bloqueando en línea las firmas de exploits conocidos.

### Probar el plan de DDoS

También realizan una prueba planificada con su proveedor de protección DDoS, confirmando que el tráfico pasa al servicio de limpieza en pocos minutos y que la tienda sigue accesible.

## Errores comunes

- **Confundir IDS e IPS.** El IDS avisa; el IPS bloquea en línea.
- **Pensar que un cortafuegos por sí solo detiene un DDoS.** Las inundaciones grandes saturan el enlace antes de que actúe el cortafuegos.
- **Llamar virus a todo el malware.** Hay que conocer el gusano, el troyano, el ransomware y el rootkit.
- **Suponer que los sitios HTTPS siempre son seguros.** Un sitio de phishing también puede tener un certificado válido.
- **Confiar solo en las firmas**, que no detectan los ataques nuevos.

## Enfoque del examen

- Describir los ataques DoS y DDoS y sus defensas.
- Describir los ataques MITM como el wi-fi gemelo malvado, la suplantación ARP y la suplantación DNS.
- Identificar los tipos de malware por su comportamiento.
- Distinguir IDS de IPS, basado en red de basado en host, y detección por firmas de detección por anomalías.

## Resumen

- El DDoS usa muchas fuentes para saturar la disponibilidad; la protección en la nube y las CDN ayudan.
- Los atacantes MITM se sitúan entre las partes; el cifrado y la autenticación defienden.
- Los tipos de malware se diferencian por cómo se propagan y qué hacen.
- El IDS detecta; el IPS previene en línea. Los métodos por firmas y por anomalías se complementan.
- Un SIEM correlaciona los registros de muchas fuentes en alertas útiles.
