---
id: netp-l-4.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-4.2]
lang: es
title: "Ataques de red y su impacto"
summary: "Los ataques que debe reconocer un administrador de red: DoS y DDoS, ataques en la ruta (on-path), envenenamiento de ARP y de DNS, salto de VLAN, inundación de MAC, DHCP y puntos de acceso no autorizados, gemelo malvado, phishing y otra ingeniería social, y malware."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/denial_of_service
    title: "Denial of service (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["denial"]
  - url: https://csrc.nist.gov/glossary/term/man_in_the_middle_attack
    title: "Man-in-the-middle attack (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["attack"]
  - url: https://csrc.nist.gov/glossary/term/spoofing
    title: "Spoofing (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["spoofing"]
  - url: https://csrc.nist.gov/glossary/term/social_engineering
    title: "Social engineering (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["social engineering"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-24
    expect: ["address resolution protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Suplantación ARP intercepta tráfico en una planta de invitados sin protección
El mismo martes, llegan tres incidencias al equipo de red de una universidad. La biblioteca informa de que los estudiantes conectados al Wi-Fi ven advertencias de certificado en el portal del estudiante. La oficina de finanzas comunica que el conmutador de su ala "se ha vuelto lento", y alguien ha visto tráfico de los PC de finanzas en el portátil de un estudiante. Y la web pública es inaccesible porque recibe varios gigabits por segundo de tráfico basura. Cada incidencia es un ataque distinto. Esta lección cubre los ataques de red que debe reconocer, qué hacen y qué los detiene.
:::

## Reconocer DDoS, envenenamiento ARP/DNS, salto de VLAN y phishing

### Ataques contra la disponibilidad

- **Denegación de servicio (DoS)**: una sola fuente satura un servicio con tráfico o peticiones, o explota un fallo para tumbarlo.
- **Denegación de servicio distribuida (DDoS)**: muchas fuentes (a menudo una **botnet** de dispositivos comprometidos) atacan a la vez. Los tipos incluyen inundaciones volumétricas (UDP, ICMP), ataques de protocolo (inundaciones SYN que agotan las tablas de conexiones) e inundaciones de capa de aplicación (muchas peticiones HTTP). Los ataques de **amplificación y reflexión** envían peticiones pequeñas con origen falsificado a servicios como resolutores DNS abiertos o servidores NTP, que responden con mensajes grandes a la víctima.
- Defensas: protección DDoS del proveedor o de la nube y limpieza de tráfico, limitación de tasa, cookies SYN, y no ejecutar uno mismo resolutores abiertos ni reflectores.

### Ataques en la ruta (hombre en el medio)

El atacante se coloca entre dos partes para leer o alterar el tráfico.

- **Suplantación o envenenamiento de ARP**: ARP no tiene autenticación, así que un atacante envía respuestas ARP falsas que afirman que la IP de la puerta de enlace corresponde a la MAC del atacante. El tráfico pasa entonces por el atacante. Defensa: **inspección dinámica de ARP** en los conmutadores, con los datos de DHCP snooping.
- **Envenenamiento o suplantación de DNS**: el atacante introduce registros falsos en la caché de un resolutor, o responde a las consultas antes que el servidor real, enviando a los usuarios a sitios falsos. Defensas: validación DNSSEC, resolutores seguros, DNS cifrado.
- **Servidor DHCP no autorizado**: entrega la dirección del atacante como puerta de enlace o servidor DNS. Defensa: **DHCP snooping**, que solo confía en las ofertas DHCP de los puertos de enlace ascendente.
- **Gemelo malvado (evil twin)**: un punto de acceso falso con el mismo SSID que uno real. Los clientes se conectan y su tráfico pasa por el atacante. Defensas: 802.1X con validación del certificado del servidor, prevención de intrusiones inalámbricas, formación de usuarios para que respeten las advertencias de certificado.
- **Punto de acceso no autorizado**: un AP no autorizado conectado a la red cableada, que crea una puerta trasera abierta. Defensa: escaneo inalámbrico y 802.1X en los puertos del conmutador.

### Ataques contra conmutadores

- **Inundación de MAC**: el atacante envía tramas con muchas MAC de origen falsas para llenar la tabla MAC. Algunos conmutadores entonces inundan todo el tráfico como un concentrador, de modo que el atacante ve las tramas de otros usuarios. Defensa: **seguridad de puerto** que limita las MAC por puerto.
- **Salto de VLAN**: mediante **suplantación de conmutador** (negociar una troncal con un puerto del conmutador que negocia troncales automáticamente) o **doble etiquetado** (abusando de la VLAN nativa), el atacante envía tráfico a VLAN a las que no debería llegar. Defensas: deshabilitar la troncalización automática en los puertos de acceso, configurar los puertos de acceso de forma explícita, usar una VLAN nativa sin uso y etiquetarla.

### Ataques de credenciales y de ingeniería social

- **Phishing** (correo), **smishing** (SMS), **vishing** (voz), **spear phishing** (dirigido), **whaling** (directivos).
- **Tailgating** y **piggybacking**: seguir a alguien a través de una puerta segura.
- **Shoulder surfing** (mirar por encima del hombro) y **dumpster diving** (rebuscar en la basura).
- **Ataques a contraseñas**: fuerza bruta, diccionario, password spraying (una contraseña común contra muchas cuentas), credential stuffing (reutilizar contraseñas filtradas).

### Malware

Virus, gusanos (que se propagan por la red), troyanos, ransomware, spyware, rootkits y agentes de botnet. Los gusanos y el ransomware usan la red para propagarse, por eso la segmentación limita el daño.

### Mapa de ataques y defensas

| Ataque | Defensa principal de red |
|---|---|
| DDoS | Servicio de protección DDoS, limitación de tasa, filtrado en origen |
| Envenenamiento de ARP | Inspección dinámica de ARP |
| DHCP no autorizado | DHCP snooping |
| Inundación de MAC | Seguridad de puerto |
| Salto de VLAN | Puertos de acceso estáticos, sin troncalización automática, VLAN nativa etiquetada y sin uso |
| Gemelo malvado, AP no autorizado | 802.1X con validación de certificado, IPS inalámbrico |
| Envenenamiento de DNS | Validación DNSSEC, resolutores seguros |
| Phishing | Filtrado de correo, MFA, formación |

### Leer las pruebas

La mayoría de los ataques dejan rastro en las herramientas que ya tiene: registros de los conmutadores para las infracciones de seguridad de puerto y los cambios de MAC, contadores de descartes del DHCP snooping y de la inspección de ARP, informes de APs no autorizados del controlador inalámbrico, registros de cortafuegos y de flujo para las inundaciones, y registros DNS para consultas inusuales.

## Asignar cada vector de ataque a su capa OSI e impacto

El equipo de la universidad trabaja las tres incidencias:

1. **Advertencias de certificado en la biblioteca**: un escaneo inalámbrico encuentra un segundo AP que emite el SSID de estudiantes con mucha potencia en la sala de lectura, conectado a un portátil. Es un **gemelo malvado**. El equipo lo retira, activa en el controlador inalámbrico la detección y contención de APs no autorizados, y recuerde a los estudiantes que nunca acepten advertencias de certificado.
2. **Conmutador de finanzas**: los registros del conmutador muestran miles de direcciones MAC nuevas en un mismo puerto en un minuto. Es una **inundación de MAC**, que hizo que el conmutador inundara el tráfico de finanzas por todos los puertos. El equipo configura la seguridad de puerto y el DHCP snooping con la inspección dinámica de ARP:

```
ip dhcp snooping
ip dhcp snooping vlan 10,20
ip arp inspection vlan 10,20
interface range GigabitEthernet1/0/1 - 46
 switchport mode access
 switchport port-security
 switchport port-security maximum 3
 switchport port-security violation restrict
interface GigabitEthernet1/0/48
 ip dhcp snooping trust
 ip arp inspection trust
```

3. **DDoS sobre la web**: los datos de flujo muestran tráfico UDP desde miles de fuentes por el puerto 123, un ataque de **amplificación NTP**. El equipo activa el servicio de limpieza DDoS del proveedor y traslada el sitio detrás de una CDN con protección DDoS.

Cada incidente se documenta con el nombre del ataque, las pruebas y el control añadido.

Combine DHCP snooping, DAI y seguridad de puerto junto con monitoreo de DNS y flujos de borde.

:::predict ¿Qué función de switch mitiga el envenenamiento ARP validando enlaces IP-MAC con DHCP snooping?
Dynamic ARP Inspection (DAI) descarta paquetes ARP falsificados que no coinciden con la tabla confiable de DHCP snooping.
:::

:::warning Evitar dejar DHCP snooping deshabilitado en switches de acceso
- **Ignorar las advertencias de certificado.** A menudo son la única señal visible de un ataque en la ruta.
- **Puertos de acceso dejados en modo de troncal dinámica.** Habilita la suplantación de conmutador. Configure el modo de acceso de forma explícita.
- **Sin DHCP snooping.** Cualquier dispositivo puede convertirse en servidor DHCP. Actívelo y confíe solo en los enlaces ascendentes.
- **Ejecutar resolutores DNS o servidores NTP abiertos.** Se usan para amplificar ataques contra terceros. Restringelos.
- **Tratar el phishing solo como un problema del usuario.** Añade filtrado y MFA para que un solo clic no comprometa la red.
- **Redes planas.** Los gusanos y el ransomware se propagan a todas partes. Segmente.
:::

:::exam-lens Identificar firmas de ataque, capas objetivo y primeras mitigaciones
- Identifique los ataques DoS, DDoS, de amplificación y de reflexión, y sus defensas.
- Reconoce los ataques en la ruta: envenenamiento de ARP, envenenamiento de DNS, DHCP no autorizado, gemelo malvado, AP no autorizado.
- Explique la inundación de MAC y el salto de VLAN, y las funciones de los conmutadores que los detienen.
- Identifique los ataques de ingeniería social y de contraseñas, y el impacto del malware en las redes.

Puntos clave:

- Los ataques DDoS agotan el ancho de banda, las tablas de conexiones o las aplicaciones; use protección en origen.
- Los ataques en la ruta abusan de la confianza en ARP, DNS, DHCP y Wi-Fi; las funciones de conmutadores e inalámbricas los bloquean.
- La inundación de MAC y el salto de VLAN atacan a los conmutadores; la seguridad de puerto y los modos de puerto estrictos los detienen.
- La ingeniería social y los ataques de contraseñas atacan a las personas; MFA y la formación reducen el riesgo.
- La segmentación limita hasta dónde puede propagarse el malware.
:::
