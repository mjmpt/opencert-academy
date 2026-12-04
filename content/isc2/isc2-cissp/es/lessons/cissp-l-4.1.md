---
id: cissp-l-4.1
exam: isc2-cissp
lang: es
title: "Principios de diseño seguro en las arquitecturas de red"
summary: "Modelos OSI y TCP/IP, IPv4 e IPv6, protocolos seguros, segmentación y microsegmentación, SDN y SD-WAN, redes inalámbricas y celulares, CDN y protocolos convergentes, aplicados a un rediseño real."
---

## Escenario

Un fabricante tiene una única red plana. Los PC de oficina, las cámaras IP, los controles del edificio, los PLC de la fábrica y la base de datos del ERP comparten una misma VLAN y un mismo rango de direcciones. Un contratista conecta un portátil infectado en una sala de reuniones, y en una hora un gusano se ha extendido a todos los equipos Windows, incluidas las estaciones HMI de la línea de producción. La planta se detiene dos días. El consejo aprueba un rediseño de la red con una única instrucción: "Asegúrense de que un solo dispositivo infectado nunca más pueda alcanzarlo todo". La arquitecta de seguridad debe diseñar una arquitectura que separe el tráfico según la confianza y la finalidad, use protocolos seguros y tenga en cuenta las redes inalámbricas, la nube y las sedes remotas.

## Lo que necesita saber
### Modelos de red

El **modelo OSI** tiene siete capas: física, de enlace de datos, de red, de transporte, de sesión, de presentación y de aplicación. El **modelo TCP/IP** tiene cuatro: enlace, internet, transporte y aplicación. El personal de seguridad usa los modelos para situar protocolos, ataques y controles:

| Capa (OSI) | Ejemplos | Ataques típicos | Controles típicos |
|---|---|---|---|
| 1 Física | Cables, radio | Intercepción, interferencias | Protección física, fibra |
| 2 Enlace de datos | Ethernet, Wi-Fi, ARP | Suplantación ARP, inundación de MAC | Seguridad de puerto, 802.1X, inspección dinámica de ARP |
| 3 Red | IP, ICMP, enrutamiento | Suplantación de IP, secuestro de rutas | Filtrado, uRPF, IPsec |
| 4 Transporte | TCP, UDP | Inundación SYN, escaneo de puertos | Cortafuegos con estado, cookies SYN |
| 5 a 7 | TLS, HTTP, DNS, SQL | Inyección, secuestro de sesión | WAF, codificación segura, TLS |

### IPv4 e IPv6

IPv4 usa direcciones de 32 bits, con rangos privados (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16) y NAT. IPv6 usa direcciones de 128 bits (RFC 8200), tiene un espacio de direcciones enorme, sustituye ARP por el descubrimiento de vecinos y se diseñó con soporte para IPsec. Los riesgos de seguridad de IPv6 son sobre todo operativos: equipos con IPv6 activado por defecto que nadie monitoriza, túneles de transición que llevan IPv6 dentro de IPv4 saltándose los filtros, y anuncios de router falsos. La regla es sencilla: gestione IPv6 de forma deliberada, o desactívelo donde no se usa, pero nunca lo ignore.

### Protocolos seguros

Sustituya los protocolos en texto claro por versiones protegidas: Telnet por SSH, FTP por SFTP o FTPS, HTTP por HTTPS, SNMPv1 y v2c por SNMPv3, LDAP por LDAPS o LDAP con StartTLS, y el DNS sin protección por DNSSEC para la integridad, además de transportes DNS cifrados cuando la política lo permita. **IPsec** protege el tráfico en la capa de red, y **TLS** en las capas de transporte y de aplicación.

### Segmentación

La segmentación limita hasta dónde puede moverse un atacante o un gusano.

| Técnica | Cómo | Fortaleza | Uso típico |
|---|---|---|---|
| Segmentación física | Conmutadores y cables separados | Fuerte; costosa | Redes de alta seguridad u OT |
| Segmentación lógica | VLAN, VRF, subredes con cortafuegos entre ellas | Flexible; depende de un filtrado correcto | Zonas empresariales |
| Microsegmentación | Política por carga de trabajo, a menudo en software del host o del hipervisor | Detallada; limita el movimiento este-oeste | Centros de datos, nube |
| Entrehierro (air gap) | Ninguna conexión de red | La más fuerte; carga operativa | Sistemas muy críticos |

Un modelo de **zonas** agrupa los sistemas según la confianza y la función, como usuario, servidor, gestión, invitados, IoT y OT. El tráfico entre zonas pasa por puntos de aplicación con reglas explícitas. Las ideas de confianza cero llevan esto más lejos: ninguna confianza implícita por el hecho de estar en una determinada red.

### Protocolos convergentes

Muchos servicios que usaban redes separadas ahora funcionan sobre IP: almacenamiento (iSCSI, FCoE), voz y vídeo (VoIP), controles de edificios y protocolos industriales. La convergencia ahorra dinero, pero pone el tráfico crítico junto al tráfico ordinario. Dé a los tráficos convergentes sus propios segmentos, calidad de servicio y una monitorización que entienda esos protocolos.

### Redefinición de software y SD-WAN

**SDN** separa el plano de control del plano de datos. Un controlador central decide cómo fluye el tráfico y programa los conmutadores mediante API. Sus ventajas son la política central y los cambios rápidos. El riesgo principal es la concentración: quien controla el controlador controla la red. Protéjalo con autenticación sólida, una red de gestión separada, seguridad de las API y control de cambios.

**SD-WAN** dirige el tráfico por varios enlaces WAN, como banda ancha, MPLS y LTE, según una política central. A menudo se combina con la seguridad entregada desde la nube en un modelo **SASE**. Las **nubes privadas virtuales** aplican las mismas ideas de segmentación con subredes, tablas de rutas y grupos de seguridad.

### Redes inalámbricas, celulares y distribución de contenidos

Wi-Fi debe usar WPA3, o al menos WPA2 con autenticación empresarial (802.1X con EAP), SSID y segmentos separados para los invitados y para IoT, y monitorización de puntos de acceso no autorizados, tal como describe la NIST SP 800-153. Otras tecnologías inalámbricas, como Bluetooth, Zigbee, los enlaces por satélite y las redes 4G o 5G privadas, necesitan cada una su propia revisión de riesgos. Las **redes de distribución de contenidos** guardan en caché el contenido cerca de los usuarios y absorben los grandes ataques DDoS antes de que lleguen al origen.

## Cómo funciona en la práctica

### El rediseño del fabricante

```text
Zona            Contenido                        Puede llegar a
USUARIO         PC de oficina, impresoras        SERVIDOR (puertos de aplicación), INTERNET mediante proxy
SERVIDOR        ERP, servidores de archivos y correo   BD solo en los puertos de base de datos
BD              Base de datos del ERP            Nada en salida salvo las copias de seguridad
GESTIÓN         Hosts de salto, monitorización   Todas las zonas en los puertos de gestión
OT              PLC, HMI, historiador            Solo OT-DMZ
OT-DMZ          Réplica del historiador, relé de parches   SERVIDOR (informes), OT (parches, según calendario)
IOT             Cámaras, controles del edificio  Solo su controlador
INVITADOS       Wi-Fi de visitantes              Solo INTERNET
```

Cada zona es una VLAN y una subred. Un cortafuegos aplica las reglas entre zonas, con denegación por defecto. La zona OT nunca habla directamente con la red de oficina. Las cargas de servidor del centro de datos reciben microsegmentación, para que un servidor comprometido no pueda escanear a sus vecinos.

### Resultados que comprobar

- Un portátil de prueba en la zona USUARIO no puede llegar a ninguna dirección OT.
- Los protocolos de gestión (SSH, SNMPv3) solo funcionan desde la zona GESTIÓN.
- IPv6 está gestionado completamente con las mismas reglas, o desactivado en los segmentos que no lo usan.

## Errores comunes

- **Segmentar sin filtrar.** Las VLAN por sí solas no detienen el tráfico si el enrutamiento entre ellas está abierto.
- **Ignorar el tráfico este-oeste.** La mayor parte de la propagación de un gusano ocurre dentro de la red; la microsegmentación lo aborda.
- **Dejar IPv6 sin gestionar.** IPv6 activado por defecto y los túneles pueden saltarse los controles de IPv4.
- **Poner el controlador SDN en una red de usuarios.** Es un objetivo de alto valor y necesita su propia zona protegida.
- **Mezclar IoT y OT con los sistemas de oficina.** Los dispositivos débiles se convierten en puntos de entrada; aíslelos.
- **Mantener protocolos de gestión en texto claro.** Telnet y SNMPv1 exponen las credenciales.

## Enfoque del examen

- Relacione protocolos, ataques y controles con las capas OSI y TCP/IP.
- Explique las consideraciones de seguridad de IPv6.
- Elija sustitutos seguros para los protocolos en texto claro.
- Compare la segmentación física, lógica y microsegmentación, y los entrehierros.
- Describa las consideraciones de seguridad de SDN, SD-WAN, las redes inalámbricas y las CDN.

## Resumen

- Los modelos OSI y TCP/IP ayudan a situar ataques y controles.
- IPv6 debe gestionarse de forma deliberada; un IPv6 sin monitorizar salta los controles.
- Use SSH, SFTP, HTTPS, SNMPv3, LDAPS, IPsec, TLS y DNSSEC en lugar de protocolos en texto claro.
- Segmente por confianza y función; la microsegmentación detiene la propagación este-oeste.
- Proteja los controladores SDN y aísle el tráfico convergente, IoT y OT.
- Protege Wi-Fi con WPA3 o WPA2 empresarial, y usa las CDN para absorber DDoS.
