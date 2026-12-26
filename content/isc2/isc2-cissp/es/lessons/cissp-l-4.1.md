---
id: cissp-l-4.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.1
lang: es
title: Principios de diseño seguro en las arquitecturas de red
summary: Modelos OSI y TCP/IP, IPv4 e IPv6, protocolos seguros, segmentación y microsegmentación, SDN y SD-WAN, redes inalámbricas y celulares,
  CDN y protocolos convergentes, aplicados a un rediseño real.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/215/final
  title: SP 800-215, Guide to a Secure Enterprise Network Landscape (NIST)
  checked: 2026-11-25
  expect:
  - enterprise network
- url: https://csrc.nist.gov/glossary/term/software_defined_networking
  title: Software-defined networking (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - software
- url: https://csrc.nist.gov/pubs/sp/800/153/final
  title: SP 800-153, Guidelines for Securing Wireless Local Area Networks (NIST)
  checked: 2026-11-25
  expect:
  - wireless
- url: https://datatracker.ietf.org/doc/html/rfc8200
  title: RFC 8200, Internet Protocol, Version 6 (IPv6) Specification (IETF)
  checked: 2026-11-25
  expect:
  - ipv6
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
Un fabricante tiene una única red plana. Los PC de oficina, las cámaras IP, los controles del edificio, los PLC de la fábrica y la base de datos del ERP comparten una misma VLAN y un mismo rango de direcciones. Un contratista conecta un portátil infectado en una sala de reuniones, y en una hora un gusano se ha extendido a todos los equipos Windows, incluidas las estaciones HMI de la línea de producción. La planta se detiene dos días. El consejo aprueba un rediseño de la red con una única instrucción: "Asegúrense de que un solo dispositivo infectado nunca más pueda alcanzarlo todo". La arquitecta de seguridad debe diseñar una arquitectura que separe el tráfico según la confianza y la finalidad, use protocolos seguros y tenga en cuenta las redes inalámbricas, la nube y las sedes remotas.
:::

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

:::predict Evidencia: una laptop de un contratista se conectó a una VLAN compartida y se podía acceder a las HMI de la fábrica desde esa red. ¿Qué cambio de diseño reduce mejor la posibilidad de que vuelva a ocurrir?
Coloque los dispositivos de contratistas en un segmento restringido y elimine las rutas desde ese segmento hacia las HMI de la fábrica. Permita únicamente los flujos documentados a través de un límite OT controlado; luego aplique y pruebe una política IPv6 equivalente o deshabilite IPv6 donde no se use. Verifique la conectividad desde las zonas de contratistas, usuarios, administración e inalámbricas; la etiqueta de una VLAN por sí sola no demuestra el aislamiento. Pida a la persona responsable de la fábrica que confirme que la ruta de mantenimiento aprobada sigue funcionando mientras la red de contratistas permanece aislada de los equipos de producción.
:::
```oca-lab
{
  "id": "cissp-4-1-network-zones-v1",
  "type": "branch",
  "title": "Revisión de un límite de red",
  "start": "contractor",
  "nodes": {
    "contractor": {
      "prompt": "Una laptop de un contratista necesita acceso a Internet para una reunión, mientras que la red de HMI de la planta debe permanecer protegida. ¿A qué red debe conectarse?",
      "choices": [
        {
          "label": "Conectarla a la VLAN compartida de oficinas y planta por comodidad.",
          "verdict": "avoid",
          "outcome": "La laptop obtiene conectividad innecesaria con sistemas críticos.",
          "explain": "Un segmento compartido elimina el límite que el rediseño necesita."
        },
        {
          "label": "Colocarla en un segmento de invitados restringido, con acceso solo a Internet.",
          "verdict": "best",
          "outcome": "La laptop puede conectarse a Internet sin una ruta hacia los sistemas de la planta.",
          "explain": "El acceso se ajusta al nivel de confianza limitado del dispositivo y a la necesidad del negocio.",
          "next": "ipv6"
        }
      ]
    },
    "ipv6": {
      "prompt": "El firewall IPv4 bloquea el tráfico de usuarios hacia OT, pero IPv6 está habilitado y no tiene reglas revisadas. ¿Qué debe hacer el equipo?",
      "choices": [
        {
          "label": "Aplicar y probar una política IPv6 equivalente, o deshabilitar IPv6 donde no se use.",
          "verdict": "best",
          "outcome": "El límite cuenta con una política explícita y verificable para el tráfico habilitado.",
          "explain": "Una cobertura gestionada cierra la brecha sin depender de suposiciones."
        },
        {
          "label": "Suponer que las reglas IPv4 también cubren IPv6 automáticamente.",
          "verdict": "avoid",
          "outcome": "El equipo deja una ruta sin verificar fuera de la revisión de sus políticas.",
          "explain": "Las familias de direcciones requieren una cobertura de controles deliberada y probada."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Segmentar sin filtrar.** Las VLAN por sí solas no detienen el tráfico si el enrutamiento entre ellas está abierto.
- **Ignorar el tráfico este-oeste.** La mayor parte de la propagación de un gusano ocurre dentro de la red; la microsegmentación lo aborda.
- **Dejar IPv6 sin gestionar.** IPv6 activado por defecto y los túneles pueden saltarse los controles de IPv4.
- **Poner el controlador SDN en una red de usuarios.** Es un objetivo de alto valor y necesita su propia zona protegida.
- **Mezclar IoT y OT con los sistemas de oficina.** Los dispositivos débiles se convierten en puntos de entrada; aíslelos.
- **Mantener protocolos de gestión en texto claro.** Telnet y SNMPv1 exponen las credenciales.
:::

:::exam-lens Enfoque del examen
- Relacione protocolos, ataques y controles con las capas OSI y TCP/IP.
- Explique las consideraciones de seguridad de IPv6.
- Elija sustitutos seguros para los protocolos en texto claro.
- Compare la segmentación física, lógica y microsegmentación, y los entrehierros.
- Describa las consideraciones de seguridad de SDN, SD-WAN, las redes inalámbricas y las CDN.
:::

## Resumen

- Los modelos OSI y TCP/IP ayudan a situar ataques y controles.
- IPv6 debe gestionarse de forma deliberada; un IPv6 sin monitorizar salta los controles.
- Use SSH, SFTP, HTTPS, SNMPv3, LDAPS, IPsec, TLS y DNSSEC en lugar de protocolos en texto claro.
- Segmente por confianza y función; la microsegmentación detiene la propagación este-oeste.
- Proteja los controladores SDN y aísle el tráfico convergente, IoT y OT.
- Protege Wi-Fi con WPA3 o WPA2 empresarial, y usa las CDN para absorber DDoS.
