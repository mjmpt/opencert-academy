---
id: cissp-l-4.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-4.3
lang: es
title: Implementar canales de comunicación seguros
summary: Proteger la voz, el vídeo y la colaboración, el acceso remoto con VPN, ZTNA y bastiones, las comunicaciones de datos con TLS e IPsec,
  la conectividad con terceros, y las redes virtualizadas y en la nube.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc4303.html
  title: RFC 4303, IP Encapsulating Security Payload (IETF)
  checked: 2026-12-12
  expect:
  - inner IP header
- url: https://www.rfc-editor.org/rfc/rfc4302.html
  title: RFC 4302, IP Authentication Header (IETF)
  checked: 2026-12-12
  expect:
  - origin authentication
- url: https://csrc.nist.gov/pubs/sp/800/52/r2/final
  title: SP 800-52 Rev. 2, Guidelines for TLS Implementations (NIST)
  checked: 2026-11-25
  expect:
  - transport layer security
- url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
  title: SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)
  checked: 2026-11-25
  expect:
  - ipsec
- url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
  title: SP 800-46 Rev. 2, Enterprise Telework, Remote Access and BYOD Security (NIST)
  checked: 2026-11-25
  expect:
  - telework
- url: https://csrc.nist.gov/pubs/sp/800/58/final
  title: SP 800-58, Security Considerations for Voice Over IP Systems (NIST)
  checked: 2026-11-25
  expect:
  - voice over ip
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
Una empresa de logística revisa sus canales de comunicación tras un casi-incidente. Un proveedor de mantenimiento llega a los controladores de las cintas transportadoras del almacén a través de una VPN permanente entre sedes que le da acceso a toda la red interna. El personal remoto usa un antiguo dispositivo VPN SSL con una vulnerabilidad conocida. Las reuniones del consejo se realizan en un servicio de vídeo que nadie de seguridad ha revisado, y el tráfico VoIP del centro de llamadas comparte una red plana con los PC de los usuarios. El CISO pide a la arquitecta de seguridad un documento de diseño único que cubra cada canal: quién lo usa, qué protege y qué controles necesita.
:::

## Lo que necesita saber
### Los canales se diseñan según su uso

No existe un único "canal seguro". Cada uso tiene sus propios usuarios, datos, riesgos y necesidades de rendimiento. Las preguntas de diseño son siempre las mismas: quién se conecta, a qué, con qué datos, desde qué dispositivos, y cómo se autentica, cifra, limita y monitoriza el canal.

### Voz, vídeo y colaboración

La voz sobre IP usa un protocolo de **señalización**, normalmente SIP, para establecer las llamadas, y un protocolo de **medios**, RTP, para transportar el audio y el vídeo. La NIST SP 800-58 analiza los riesgos de la VoIP. Controles:

- cifrar la señalización (SIP sobre TLS) y los medios (SRTP);
- colocar los teléfonos y los servidores de voz en una VLAN de voz separada con calidad de servicio;
- reforzar los servidores de llamadas y las pasarelas, y protegerse frente al **fraude de telefonía**, en el que los atacantes usan el sistema para realizar llamadas caras;
- mantener operativas las llamadas de emergencia durante las caídas.

Las plataformas de videoconferencia y de colaboración necesitan controles de reunión (códigos de acceso, salas de espera, controles del anfitrión), un cifrado adecuado al contenido, cifrado de extremo a extremo para las reuniones sensibles cuando esté disponible, ajustes de retención y grabación, reglas para compartir con externos y una revisión de dónde se almacenan los datos.

### Acceso remoto

| Método | Qué proporciona | Controles principales |
|---|---|---|
| VPN de acceso remoto IPsec | Acceso a nivel de red desde un cliente | MFA, certificados de dispositivo, comprobaciones de postura, política de túnel dividido |
| VPN basada en TLS | Acceso a red o aplicación mediante un navegador o cliente | Dispositivo parcheado, MFA, comprobaciones de postura |
| Acceso de red de confianza cero (ZTNA) | Acceso a aplicaciones concretas, no a la red | Comprobaciones de identidad y dispositivo en cada petición, mínimo privilegio |
| Pasarela de escritorio remoto | Sesiones de escritorio remoto a través de una pasarela | MFA, sin exposición directa del escritorio remoto a internet |
| Bastión o host de salto | Acceso administrativo a sistemas sensibles | MFA, grabación de sesiones, acceso justo a tiempo |

La NIST SP 800-46 cubre el teletrabajo y el acceso remoto, incluido el riesgo de los dispositivos personales no gestionados. La tendencia se aleja del acceso completo a la red y se acerca al **acceso por aplicación**, con comprobaciones continuas de la identidad y del estado del dispositivo.

### Comunicaciones de datos

**TLS** protege los datos en tránsito para la web, el correo, las API y otros muchos protocolos. La NIST SP 800-52 Rev. 2 guía la configuración: usar TLS 1.2 como mínimo, soportar TLS 1.3, usar conjuntos de cifrado aprobados con secreto hacia delante y gestionar los certificados con cuidado.

**IPsec**, descrito en la NIST SP 800-77, protege el tráfico IP entre hosts y redes:

| Elemento | Función |
|---|---|
| Cabecera de autenticación (AH) | Integridad y autenticación del origen; sin confidencialidad |
| Carga de seguridad encapsulada (ESP) | Puede cifrar y autenticar el tráfico según los algoritmos elegidos |
| Modo transporte | Protege la carga útil; se usa de host a host |
| Modo túnel | Encapsula el paquete completo; se usa de pasarela a pasarela y en VPN |
| IKE | Negocia las claves y las asociaciones de seguridad |

**SSH** protege las sesiones administrativas y la transferencia de archivos (SFTP). Los servicios seguros de transferencia de archivos sustituyen a FTP y a los adjuntos de correo para el intercambio masivo de datos.

### Conectividad con terceros

Los proveedores, socios y suministradores a menudo necesitan acceso. Controles:

- un contrato y un acuerdo de seguridad de interconexión que defina qué se conecta, quién es responsable y cómo se notifican los incidentes;
- acceso limitado a los sistemas y puertos concretos que se necesitan, a través de una zona dedicada;
- autenticación sólida para cada persona, no cuentas compartidas del proveedor;
- acceso con caducidad, activado para la ventana de mantenimiento y desactivado después;
- registro, grabación de sesiones para el acceso administrativo y revisión periódica.

### Redes virtualizadas y en la nube

Los conmutadores virtuales, las redes superpuestas como VXLAN, las redes definidas por software y las nubes privadas virtuales de la nube transportan tráfico que nunca toca un cortafuegos físico. Se aplican los mismos principios: segmentación con grupos de seguridad y políticas de red, cifrado del tráfico entre sedes y nubes, registros de flujo para la visibilidad y control de cambios para la configuración de red escrita como código.

## Cómo funciona en la práctica

### El documento de diseño de canales

```text
Canal: mantenimiento de los controladores de las cintas por parte del proveedor
  Antes: VPN permanente entre sedes, acceso completo a la red interna
  Después: los ingenieros del proveedor usan ZTNA o un bastión en la OT-DMZ, cuentas
           individuales con MFA, acceso activado por ticket aprobado durante 8 horas,
           sesiones grabadas, solo se permiten los puertos de gestión de los controladores

Canal: acceso remoto del personal
  Antes: antiguo dispositivo VPN SSL con vulnerabilidad conocida
  Después: dispositivo parcheado ya; migrar a ZTNA para las aplicaciones de negocio en
           un plazo de 6 meses; certificado de dispositivo + MFA; comprobación de postura
           del cifrado de disco y de EDR

Canal: reuniones de vídeo del consejo
  Después: plataforma aprobada, SSO + MFA, sala de espera, cifrado de extremo a extremo
           para las sesiones del consejo, grabación desactivada por defecto, retención según
           la política legal

Canal: VoIP del centro de llamadas
  Después: VLAN de voz con QoS, SIP sobre TLS y SRTP, servidor de llamadas reforzado,
           alertas por volumen inusual de llamadas internacionales (fraude de telefonía)
```

### Comprobar un endpoint TLS

El equipo analiza sus endpoints públicos y corrige los que ofrecen TLS 1.0 o 1.1, cifrados débiles o certificados a punto de caducar, y añade la caducidad de los certificados a la monitorización. Los servicios internos también se revisan, porque los atacantes que entran en la red suelen encontrar protocolos antiguos en las interfaces de gestión y en las API internas que nadie había escaneado. Cada hallazgo recibe un responsable y una fecha en el registro de correcciones, y el escaneo se repite cada trimestre para que los servicios nuevos no vuelvan a configuraciones débiles.

:::predict Un proveedor solicita mediante un ticket de mantenimiento acceso a un controlador de una cinta transportadora durante una ventana de cuatro horas, pero la VPN actual también le da una ruta a los sistemas de oficina. ¿Qué canal debería aprobar el arquitecto?
Apruebe una ruta de aplicación con límite de tiempo a través de un bastión o una puerta de enlace ZTNA en la OT-DMZ. Identifique a cada ingeniero del proveedor, exija MFA, permita solo el servicio de administración del controlador y registre la sesión administrativa. El ticket debe indicar quién es el responsable del sistema, la ventana de mantenimiento, la tarea permitida y el contacto que puede detener el acceso. Al finalizar la ventana, la puerta de enlace debe retirar el permiso automáticamente. Una sola tarea de mantenimiento no justifica una ruta VPN amplia y permanente. Si el controlador no admite un proxy de aplicación, conserve la VPN, pero ubíquela en una zona dedicada y filtre los destinos y puertos. Revise la ruta y los registros después del trabajo. Este diseño aplica el mínimo privilegio en el límite de conexión y deja evidencia de que el acceso coincidió con el trabajo aprobado.
:::

:::warning Errores comunes
- **Dar a los proveedores un acceso VPN permanente a toda la red.** Límitelo a sistemas concretos y ventanas de tiempo.
- **Suponer que AH cifra.** AH verifica la integridad y el origen. Para obtener confidencialidad, configure ESP con cifrado.
- **Exponer el escritorio remoto directamente a internet.** Use una pasarela con MFA.
- **Dejar sin parchear los dispositivos VPN.** Están expuestos a internet y son objetivos habituales.
- **Ignorar la configuración de las herramientas de colaboración.** Los valores por defecto de grabación, retención y compartición externa filtran datos.
- **Olvidar las redes virtuales.** El tráfico entre máquinas virtuales también necesita segmentación y registro.
:::

:::exam-lens Enfoque del examen
- Elija controles para los canales de VoIP, vídeo y colaboración.
- Compare los métodos de acceso remoto: VPN, ZTNA, pasarelas de escritorio remoto y bastiones.
- Conoce los componentes y modos de IPsec, y los principios de configuración de TLS.
- Diseñe un acceso de terceros con mínimo privilegio, con caducidad y monitorizado.
- Aplique segmentación y cifrado a las redes virtualizadas y en la nube.
:::

## Resumen

- Diseñe cada canal para sus usuarios, datos y riesgos.
- Proteja la señalización VoIP con SIP sobre TLS y los medios con SRTP; segmente el tráfico de voz.
- Prefiera el acceso por aplicación (ZTNA) y los bastiones con MFA a las VPN de red completa.
- ESP con cifrado protege la confidencialidad. AH no cifra. El modo túnel encapsula todo el paquete IP original.
- Los terceros reciben un acceso individual, de mínimo privilegio, con caducidad y registrado.
- Las redes virtuales y en la nube necesitan la misma segmentación y monitorización que las físicas.
