---
id: netp-l-3.5
exam: netplus
lang: es
title: "Métodos de acceso y gestión de la red: VPN, acceso remoto y gestión fuera de banda"
summary: "Cómo llegan a las redes los usuarios y los administradores: VPN de sitio a sitio y de cliente, túneles completos y divididos, escritorio remoto, SSH, APIs y consolas, servidores de salto, y gestión en banda frente a gestión fuera de banda."
---

## Escenario

Una empresa industrial tiene una sede central, dos fábricas y 80 comerciales que trabajan en remoto. Hoy, las redes de las fábricas se conectan por Internet sin cifrado a un servidor de archivos, los comerciales usan un puerto de escritorio remoto expuesto a Internet, y los ingenieros de red gestionan los conmutadores con Telnet por la red de producción. Cuando el mes pasado falló un conmutador de núcleo, los ingenieros perdieron el acceso a todos los demás dispositivos, porque el tráfico de gestión pasaba por ese conmutador. La revisión de seguridad pide conexiones seguras y un diseño de gestión que funcione incluso durante una caída.

## Lo que necesita saber
### VPN de sitio a sitio

Una **VPN de sitio a sitio** conecta redes completas a través de Internet mediante un túnel cifrado entre dos pasarelas (cortafuegos o routers). Los usuarios no instalan nada. El conjunto de protocolos habitual es **IPsec**:

- **IKE (Internet Key Exchange)**, en UDP 500 (y UDP 4500 con paso por NAT), negocia las claves y las asociaciones de seguridad.
- **ESP (Encapsulating Security Payload)** cifra y autentica el tráfico; **AH** solo autentica y casi nunca se usa.
- El **modo túnel** cifra el paquete original completo (se usa entre pasarelas); el **modo transporte** cifra solo la carga útil (se usa entre hosts).

Las alternativas incluyen los túneles **GRE** (sin cifrado por sí solos, a menudo combinados con IPsec), las redes MPLS de proveedor y las superposiciones SD-WAN.

### VPN de cliente (acceso remoto)

Una **VPN de cliente a sitio** conecta un único dispositivo a la red. Las opciones son clientes IPsec, **VPN SSL/TLS** (a menudo sobre TCP 443, que atraviesa la mayoría de cortafuegos) y VPN **sin cliente** que publican aplicaciones web a través de un portal en el navegador.

- **Túnel completo**: todo el tráfico del dispositivo pasa por la VPN, así que la empresa puede inspeccionarlo y filtrarlo. Más ancho de banda consumido en el enlace de la empresa.
- **Túnel dividido**: solo el tráfico de la empresa pasa por la VPN; el tráfico de Internet sale directamente. Menos carga, pero menos visibilidad y control.

### Protocolos de gestión remota

| Método | Puerto | Uso | Notas |
|---|---|---|---|
| SSH | TCP 22 | CLI cifrada a dispositivos de red y servidores | Sustituye a Telnet (TCP 23, texto plano) |
| RDP | TCP 3389 | Escritorio remoto de Windows | No lo exponga nunca directamente a Internet; use VPN o una pasarela |
| VNC | TCP 5900 y superiores | Escritorio remoto en muchas plataformas | Cifra y restringe |
| GUI HTTPS | TCP 443 | Interfaces web de gestión | Desactiva HTTP |
| APIs | Normalmente HTTPS | Automatización, controladores, nube | Usa tokens y mínimo privilegio |
| Consola | Serie o USB | Acceso directo a un dispositivo | Necesaria para la primera configuración y la recuperación |

### Servidores de salto y bastiones

Un **servidor de salto** (bastion host) es un sistema reforzado al que los administradores se conectan primero, con MFA y registro, antes de llegar a las interfaces de gestión. Reduce cuántos sistemas aceptan inicios de sesión de administrador y registra las sesiones.

### Gestión en banda frente a gestión fuera de banda

- La **gestión en banda** usa la misma red que transporta el tráfico de usuarios. Es sencilla, pero si esa red falla, pierde el acceso para arreglarla.
- La **gestión fuera de banda (OOB)** usa una ruta separada: una red de gestión dedicada, **servidores de consola** conectados a los puertos serie de los dispositivos, o un enlace móvil o un enlace de Internet independiente. Sigue funcionando cuando la red de producción está caída.
- Una **VLAN de gestión** dedicada con listas de acceso es un término medio: separada lógicamente, compartida físicamente.

### Elegir el método de acceso adecuado

El método depende de quién necesita acceso, a qué y desde dónde:

| Necesidad | Buena elección |
|---|---|
| Sucursal con la sede central, siempre activa | VPN IPsec de sitio a sitio o SD-WAN |
| Portátiles del personal a aplicaciones internas | VPN de cliente con MFA, o acceso de red de confianza cero por aplicación |
| Socio a una sola aplicación web | Portal sin cliente o una aplicación publicada con federación, no acceso completo a la red |
| Administrador a dispositivos de red | SSH o HTTPS desde una red de gestión o un servidor de salto, con TACACS+ y MFA |
| Administrador durante una caída de la red | Servidor de consola fuera de banda por un enlace separado |
| Automatización y orquestación | APIs sobre HTTPS con tokens limitados a la tarea |

El **acceso de red de confianza cero (ZTNA)** es una alternativa más reciente a las VPN de cliente: en lugar de colocar el dispositivo en la red, un intermediario conecta al usuario con una sola aplicación a la vez, tras comprobar su identidad y el estado del dispositivo. Sea cual sea el método, aplica el mínimo privilegio, registra las sesiones y revisa los accesos con regularidad, porque las rutas de acceso remoto son de los primeros sitios que prueban los atacantes.

## Cómo funciona en la práctica

El nuevo diseño de la empresa:

1. **Fábricas**: túneles IPsec de sitio a sitio desde el cortafuegos de cada fábrica hasta el cortafuegos de la sede central, con IKEv2, certificados y cifrado AES-GCM. Solo las subredes necesarias están en la política del túnel.
2. **Comerciales**: un cliente VPN SSL con MFA, en túnel completo para que el filtrado web se aplique también en el Wi-Fi de los hoteles. El puerto RDP expuesto queda cerrado; el personal usa el escritorio remoto solo dentro de la VPN.
3. **Ingenieros**: Telnet deshabilitado en todos los dispositivos, solo SSH, y desde la subred de gestión:

```
ip domain-name corp.example
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 transport input ssh
 access-class MGMT-ONLY in
 login local
ip access-list standard MGMT-ONLY
 permit 10.99.0.0 0.0.0.255
```

4. **Servidor de salto**: los ingenieros se conectan a un host de salto reforzado con MFA; los registros de sesión van al SIEM.
5. **Fuera de banda**: un servidor de consola en el rack de cada sede está cableado a los puertos de consola del conmutador de núcleo, el cortafuegos y el router, y es accesible a través de un router móvil con su propia VPN. Cuando el conmutador de núcleo vuelva a fallar, los ingenieros seguirán llegando a la consola de cada dispositivo.

## Errores comunes

- **Gestión por Telnet y HTTP.** Las credenciales viajan en texto plano. Use SSH y HTTPS.
- **RDP abierto a Internet.** Es un punto de entrada frecuente del ransomware. Ponlo detrás de una VPN o de una pasarela con MFA.
- **Gestión solo en banda.** Una caída le deja fuera. Añada acceso fuera de banda para los dispositivos críticos.
- **Túnel dividido sin otros controles.** Los dispositivos navegan por Internet sin la protección de la empresa. Use protección de endpoint o elija túnel completo.
- **Cuentas de administrador compartidas.** No hay responsabilidad individual. Use cuentas individuales con autenticación centralizada (RADIUS o TACACS+).
- **Túneles IPsec con ajustes que no coinciden.** Las propuestas de la fase 1 o la fase 2 que no coinciden impiden que el túnel se levante. Documente los parámetros y haga que coincidan.

## Enfoque del examen

- Compare las VPN de sitio a sitio y de cliente, los túneles completos y divididos, y las VPN IPsec y SSL/TLS.
- Elija métodos de gestión: SSH, RDP, VNC, GUI HTTPS, APIs y consola.
- Explique los servidores de salto y por qué reducen el riesgo.
- Distingue la gestión en banda de la fuera de banda y cuándo se necesita cada una.

## Resumen

- Las VPN de sitio a sitio unen redes; las VPN de cliente conectan dispositivos; IPsec y TLS son los protocolos habituales.
- Los túneles completos dan control; los túneles divididos ahorran ancho de banda.
- Use SSH, HTTPS y APIs con una autenticación fuerte; evite Telnet y el RDP expuesto.
- Los servidores de salto centralizan y registran el acceso administrativo.
- La gestión fuera de banda mantiene el acceso a los dispositivos durante las caídas de la red.
