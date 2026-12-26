---
id: cc-l-4.1
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-4.1
lang: es
title: 'Fundamentos de redes para la seguridad: modelos, direccionamiento, puertos y protocolos'
summary: 'Los conocimientos de redes que necesita un profesional de seguridad: los modelos OSI y TCP/IP, el direccionamiento IPv4 e IPv6, los puertos comunes y sus alternativas seguras, y la seguridad Wi-Fi, con el lugar que ocupan los cortafuegos y las VPN.'
sources:
- url: https://csrc.nist.gov/glossary/term/firewall
  title: Firewall (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - firewall
- url: https://csrc.nist.gov/glossary/term/virtual_private_network
  title: Virtual private network (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - virtual private network
---

:::brief Un cambio de firewall confunde puertos cifrados y sin cifrar
Un nuevo analista del SOC en una cadena regional de venta en línea de electrónica recibe una alerta: "TCP saliente 23 desde 10.20.4.17 hacia 203.0.113.50". El analista senior le hace tres preguntas: qué protocolo usa ese puerto, si esa dirección es interna o externa y en qué capa bloquearía el tráfico un cortafuegos. El nuevo analista conoce bien los conceptos de seguridad, pero sabe poco de redes. El analista senior dedica una tarde a explicar los fundamentos de redes de los que depende cualquier puesto de seguridad.
:::

## Relacionar modelos de red, direccionamiento, puertos y protocolos

### Por qué importan las redes para la seguridad

La mayoría de los ataques viajan por redes. Para leer alertas, escribir reglas de cortafuegos o entender un incidente, necesita saber cómo se mueven los datos: direcciones, puertos, protocolos y las capas a las que pertenecen.

### El modelo OSI

El **modelo OSI** describe las redes en siete capas, desde las señales físicas hasta las aplicaciones:

1. **Física**: cables, señales de radio, conectores.
2. **Enlace de datos**: tramas en una red local, direcciones MAC, conmutadores, VLAN.
3. **Red**: direcciones IP y enrutamiento entre redes, enrutadores.
4. **Transporte**: entrega de extremo a extremo con TCP o UDP, números de puerto.
5. **Sesión**: establecimiento y gestión de sesiones entre aplicaciones.
6. **Presentación**: formatos de datos, codificación, cifrado y compresión.
7. **Aplicación**: protocolos con los que trabajan los usuarios y las aplicaciones, como HTTP, DNS y SMTP.

Una ayuda para recordarlo desde la capa 1 hacia arriba, en inglés: "Please Do Not Throw Sausage Pizza Away" (Physical, Data link, Network, Transport, Session, Presentation, Application).

### El modelo TCP/IP

El **modelo TCP/IP** es el modelo práctico de internet, con cuatro capas: **acceso a la red** (enlace), **internet** (IP), **transporte** (TCP/UDP) y **aplicación**. Se corresponde aproximadamente con las capas OSI 1 a 2, 3, 4 y 5 a 7.

### TCP y UDP

- **TCP** orientado a conexión y confiable. Establece una conexión con un **triple saludo** (SYN, SYN-ACK, ACK), numera los datos, confirma su recepción y reenvía los fragmentos perdidos. Lo usan la web, el correo y la transferencia de archivos.
- **UDP** sin conexión y rápido, sin garantía de entrega. Lo usan las consultas DNS, el streaming, la voz y muchos juegos.

### Direccionamiento IP

- Las direcciones **IPv4** tienen 32 bits, escritos como cuatro números, como 192.168.1.10. Hay unos 4.300 millones, insuficientes para cada dispositivo.
- Los **rangos privados** (RFC 1918) se usan dentro de las organizaciones y no se enrutan en internet: **10.0.0.0/8**, **172.16.0.0/12** y **192.168.0.0/16**. La **traducción de direcciones de red (NAT)** asigna direcciones privadas a públicas en el borde de la red.
- Las direcciones **IPv6** tienen 128 bits, escritos en grupos hexadecimales como 2001:db8::1, lo que da un espacio de direcciones enorme. Las herramientas de seguridad también deben manejar IPv6, o los atacantes pueden usarlo como un punto ciego.
- Las **subredes** dividen las redes en segmentos más pequeños, lo que ayuda tanto al enrutamiento como a la seguridad.

La dirección 10.20.4.17 de la alerta es una dirección privada interna; 203.0.113.50 es externa.

### Puertos comunes y alternativas seguras

Los puertos identifican los servicios en la capa de transporte. Los puertos conocidos van del 0 al 1023.

```text
Inseguro / texto plano           Alternativa segura
FTP      20/21                   SFTP 22 (sobre SSH) o FTPS 990
Telnet   23                      SSH 22
HTTP     80                      HTTPS 443
SMTP     25 (servidor a servidor) SMTP con STARTTLS 587 (envío)
POP3     110                     POP3S 995
IMAP     143                     IMAPS 993
SNMP v1/v2c 161                  SNMPv3
LDAP     389                     LDAPS 636
DNS      53                      DNS sobre TLS 853 / DNS sobre HTTPS 443
RDP      3389                    RDP detrás de VPN o pasarela, con MFA
```

Telnet por el puerto 23 envía todo, incluidas las contraseñas, en texto plano. Un Telnet saliente desde una estación de trabajo es sospechoso y debe investigarse.

### Cortafuegos

Un **cortafuegos** aplica reglas sobre qué tráfico puede pasar entre redes. Tipos:

- **De filtrado de paquetes**: permite o bloquea según la dirección IP, el puerto y el protocolo (capas 3 y 4). Rápido pero simple.
- **Con estado (stateful)**: sigue las conexiones, así que el tráfico de retorno de una conexión permitida se deja pasar automáticamente.
- **De nivel de aplicación / de nueva generación (NGFW)**: inspecciona los datos de la aplicación (capa 7), identifica las aplicaciones y los usuarios, y a menudo incluye prevención de intrusiones.
- **Cortafuegos de aplicaciones web (WAF)**: protege las aplicaciones web frente a ataques como la inyección SQL.

La buena práctica es **denegar por defecto**: bloquear todo y luego permitir solo lo necesario.

### VPN

Una **red privada virtual (VPN)** crea un túnel cifrado sobre una red no confiable, como internet. Usos comunes son el **acceso remoto** (una laptop a la oficina) y los enlaces **sitio a sitio** entre oficinas. Las tecnologías habituales son **IPsec** y las VPN **basadas en TLS**.

### Seguridad Wi-Fi

- **WPA3** es el estándar vigente y debe preferirse; **WPA2** con AES es aceptable donde no esté disponible WPA3.
- **WEP** y el **WPA** original están rotos y no deben usarse.
- El **modo empresarial** usa 802.1X con credenciales individuales por usuario, mejor que una sola frase de paso compartida.
- Separe la **red Wi-Fi de invitados** de las redes internas.

### Resolución de nombres y tiempo

Dos protocolos de soporte importan para la seguridad. **DNS** (puerto 53) convierte nombres en direcciones, así que los atacantes lo abusan para dominios de phishing y para la exfiltración de datos. **NTP** (puerto 123) mantiene los relojes sincronizados, algo necesario para correlacionar registros durante una investigación.

## Verificar puertos y protocolos durante la resolución de incidencias

El analista senior recorre la alerta:

```text
Alerta: TCP saliente 23 desde 10.20.4.17 -> 203.0.113.50
Capa 3: 10.20.4.17 es privada (10.0.0.0/8), estación de trabajo interna
        203.0.113.50 representa el destino externo del ejemplo
Capa 4: TCP puerto 23 = Telnet, inicio de sesión remoto en texto plano
Evaluación: las estaciones de trabajo nunca deberían hacer Telnet a internet;
            posible malware o uso indebido
Acciones:
  1. Revisar los registros del cortafuegos: ¿se permitió? (conjunto de reglas con estado)
  2. Aislar 10.20.4.17 si no hay explicación; consultar al equipo de endpoints
  3. Cambio de regla: denegar el 23 saliente por defecto; permitir SSH 22
     solo desde el servidor de salto de administración
```

### Qué encuentra la revisión de reglas del cortafuegos

Las reglas de salida permiten "cualquiera a cualquiera" en varios puertos por razones históricas. El equipo las reemplaza por reglas de salida con denegación por defecto y una lista corta de servicios permitidos: web (80 y 443) a través del proxy, DNS solo a los resolvedores internos y correo solo desde el servidor de correo.

### Cifrar el tráfico de administración

La revisión también encuentra conmutadores administrados por Telnet y SNMPv2c. Se pasan a SSH y SNMPv3 en un mes.

:::predict Si se permite TCP 80 en lugar de TCP 443 para un portal que exige TLS, ¿qué ocurre con los clientes HTTPS?
El tráfico HTTPS por TCP 443 permanece bloqueado hasta que la regla coincida con el puerto y protocolo cifrado.
:::

:::warning No abrir rangos amplios de puertos para desbloquear una sola aplicación
- **Confundir las capas OSI**: IP es de la capa 3; TCP/UDP y los puertos son de la capa 4.
- **Pensar que las direcciones privadas son seguras.** Simplemente no se enrutan en internet.
- **Olvidar IPv6** en las reglas del cortafuegos y en la monitorización.
- **Permitir protocolos en texto plano** como Telnet, FTP y HTTP para datos sensibles.
- **Tratar una VPN como protección total.** Cifra el túnel; los endpoints siguen necesitando seguridad.
:::

:::exam-lens Reconocer puertos y protocolos comunes en decisiones de seguridad
- Nombrar las capas OSI y ubicar en ellas los dispositivos y protocolos comunes.
- Comparar TCP y UDP y describir el triple saludo.
- Reconocer los rangos IPv4 privados y los fundamentos de IPv6.
- Relacionar los puertos comunes con sus protocolos y elegir alternativas seguras.
- Describir los tipos de cortafuegos, las VPN y los estándares de seguridad Wi-Fi.

Puntos clave:

- El modelo OSI tiene siete capas; TCP/IP tiene cuatro.
- TCP es confiable y basado en conexión; UDP es rápido y sin conexión.
- 10/8, 172.16/12 y 192.168/16 son los rangos IPv4 privados.
- Prefiera SSH, HTTPS, SFTP, LDAPS y SNMPv3 frente a los protocolos en texto plano.
- Los cortafuegos aplican reglas; las VPN cifran túneles; WPA3 protege el Wi-Fi.
:::
