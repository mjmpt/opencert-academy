---
id: netp-l-1.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: es
title: "Puertos y protocolos comunes"
summary: "Los números de puerto y los protocolos de transporte de los servicios que todo técnico de red debe conocer, y cómo encontrarlos en un sistema en funcionamiento."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9110
    title: "RFC 9110, HTTP Semantics (IETF)"
    checked: 2026-12-23
    expect: ["method"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, SSH Transport Layer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["transport"]
  - url: https://www.rfc-editor.org/rfc/rfc5321
    title: "RFC 5321, Simple Mail Transfer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["smtp"]
  - url: https://www.rfc-editor.org/rfc/rfc6335
    title: "RFC 6335, Service Name and Port Number Procedures (IETF)"
    checked: 2026-12-23
    expect: ["Service Name and Port Number Procedures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Auditoría de firewall detecta puertos administrativos sin cifrar en el borde
Se está escribiendo una nueva política de cortafuegos para un pequeño centro de datos. El equipo de seguridad entrega al técnico de red una lista de aplicaciones: un portal web, un buzón SFTP para proveedores, un relé de correo, un sistema de monitorización, un servicio de directorio y una base de datos. Para cada línea, el cortafuegos necesita un protocolo (TCP o UDP) y un puerto. Un número equivocado rompe la aplicación o abre un agujero. El técnico tiene que conocer de memoria los puertos comunes y confirmar los que no le suenan en un sistema real.
:::

## Memorizar puertos TCP/UDP esenciales y riesgos de texto plano

### Cómo funcionan los puertos

Un puerto es un número de 16 bits (de 0 a 65535) en la capa 4 que identifica una aplicación en un host. La Autoridad de Números Asignados de Internet (IANA) los agrupa así:

- **Puertos bien conocidos** del 0 al 1023, asignados a servicios estándar.
- **Puertos registrados** del 1024 al 49151, registrados por fabricantes.
- **Puertos dinámicos o efímeros** del 49152 al 65535, que usan los clientes como puertos de origen (muchos sistemas operativos usan rangos ligeramente distintos).

Un **socket** es la combinación de dirección IP, protocolo y puerto. Un servidor **escucha** en un puerto y un cliente se conecta desde un puerto efímero aleatorio, así que cada conexión se identifica por cuatro valores: IP de origen, puerto de origen, IP de destino y puerto de destino.

### La tabla de puertos esencial

| Puerto | Protocolo | Servicio | Notas |
|---|---|---|---|
| 20, 21 | TCP | Datos y control de FTP | Texto plano, evitar |
| 22 | TCP | SSH, SCP, SFTP | Shell remota y transferencia de archivos cifradas |
| 23 | TCP | Telnet | Texto plano, sustituir por SSH |
| 25 | TCP | SMTP | Correo de servidor a servidor |
| 53 | UDP y TCP | DNS | TCP para transferencias de zona y respuestas grandes |
| 67, 68 | UDP | Servidor DHCP, cliente | |
| 69 | UDP | TFTP | Sin autenticación |
| 80 | TCP | HTTP | |
| 110 | TCP | POP3 | Recuperación de correo en texto plano |
| 123 | UDP | NTP | |
| 143 | TCP | IMAP | |
| 161, 162 | UDP | Agente SNMP, traps | v3 añade seguridad |
| 389 | TCP y UDP | LDAP | Consultas de directorio |
| 443 | TCP | HTTPS | HTTP sobre TLS (y QUIC usa UDP 443) |
| 445 | TCP | SMB | Compartición de archivos de Windows |
| 514 | UDP | Syslog | A menudo TCP 514 o 6514 (TLS) |
| 587 | TCP | Envío SMTP (submission) | Del cliente al servidor de correo, con STARTTLS |
| 636 | TCP | LDAPS | LDAP sobre TLS |
| 993, 995 | TCP | IMAPS, POP3S | Recuperación de correo sobre TLS |
| 1433 | TCP | Microsoft SQL Server | |
| 1521 | TCP | Base de datos Oracle | |
| 3306 | TCP | MySQL / MariaDB | |
| 3389 | TCP | Escritorio remoto (RDP) | |
| 5060, 5061 | TCP y UDP | SIP, SIP sobre TLS | Señalización de VoIP |

Los sustitutos seguros siguen un patrón: Telnet por SSH, FTP por SFTP o FTPS, HTTP por HTTPS, LDAP por LDAPS, SNMPv1 o v2c por SNMPv3.

### TCP frente a UDP

| Característica | TCP | UDP |
|---|---|---|
| Conexión | Primero un handshake | Ninguna |
| Fiabilidad | Con acuse de recibo y retransmisión | Mejor esfuerzo |
| Orden | Secuenciado | No garantizado |
| Sobrecarga | 20 bytes mínimo de cabecera | 8 bytes |
| Uso típico | Web, correo, transferencia de archivos, SSH | Consultas DNS, DHCP, voz, vídeo, NTP, SNMP |

TCP también aporta control de flujo mediante la ventana y control de congestión. Una aplicación puede combinar ambos: DNS usa UDP para las consultas normales y TCP cuando la respuesta es demasiado grande para un solo datagrama.

### Números de protocolo IP

No todos los protocolos usan puertos. Los protocolos de capa 3 se identifican por el número de protocolo de la cabecera IP: ICMP es 1, TCP es 6, UDP es 17, GRE es 47, ESP es 50, AH es 51 y OSPF es 89. Un cortafuegos que debe permitir IPsec necesita permitir el protocolo 50 (ESP), además de UDP 500 (IKE) y UDP 4500 (paso por NAT).

### Cómo encontrar puertos en un sistema en funcionamiento

Puede preguntar al sistema operativo qué está escuchando. En Windows use `netstat -ano` y en Linux `ss -tuln`.

```oca-lab
{
  "id": "netp-l-1-4-port-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Endurecimiento de puertos en firewall de borde (first-match)",
  "prompt": "Configure las reglas para permitir TCP 443 (HTTPS) y TCP 22 (SSH desde admin_net), bloqueando Telnet (TCP 23) y HTTP (TCP 80).",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "rules": [
    {
      "id": "deny-telnet",
      "effect": "DENY",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": false
    },
    {
      "id": "allow-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "enabled": true
    },
    {
      "id": "allow-ssh-admin",
      "effect": "ALLOW",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "allow-telnet-old",
      "effect": "ALLOW",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "deny-all",
      "effect": "DENY",
      "subject": "*",
      "action": "*",
      "resource": "*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Cliente de internet accede al portal por TCP 443",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "expect": "ALLOW",
      "explain": "El tráfico HTTPS coincide con allow-https."
    },
    {
      "label": "Subred admin conecta al bastión por SSH (TCP 22)",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "expect": "ALLOW",
      "explain": "SSH cifrado desde admin_net coincide con allow-ssh-admin."
    },
    {
      "label": "Cliente de internet intenta Telnet por TCP 23",
      "subject": "internet",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "expect": "DENY",
      "explain": "Active deny-telnet encima de allow-telnet-old (first-match)."
    },
    {
      "label": "Cliente de internet intenta HTTP por TCP 80",
      "subject": "internet",
      "action": "tcp:80",
      "resource": "edge/portal",
      "expect": "DENY",
      "explain": "El deny-all implícito bloquea TCP 80 no autorizado."
    }
  ]
}
```

## Refuerza los servicios sustituyendo protocolos inseguros

Crea la tabla de reglas del firewall para la lista que proporcionó el equipo de seguridad.

| Aplicación | Permitir desde | Destino | Protocolo/puerto |
|---|---|---|---|
| Portal web | Internet | servidores web | TCP 443 |
| SFTP del proveedor | IP del proveedor | servidor SFTP | TCP 22 |
| Retransmisión de correo | Internet | puerta de enlace de correo | TCP 25 |
| Monitorización | servidor de monitorización | todos los dispositivos | UDP 161 (SNMP), ICMP |
| Directorio | servidores | controladores de dominio | TCP/UDP 389, TCP 636 |
| Base de datos | servidores de aplicaciones | servidor de base de datos | TCP 1433 |

Después, verifica en qué puertos escucha realmente cada servidor. En un servidor web Windows:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

Los puertos 3389 y 445 están abiertos en todas las interfaces. Ninguno figura en la lista de este servidor, así que deben restringirse o cerrarse. En Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

Para probar la conectividad desde otra máquina sin un cliente de aplicación:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP es más difícil de probar porque no hay handshake. Un puerto silencioso puede estar abierto o filtrado.

Los nombres por defecto en Windows y Linux asocian números con servicios en el archivo `services` (`C:\Windows\System32\drivers\etc\services` o `/etc/services`), por eso las herramientas muestran `ms-sql-s` en lugar de `1433`.

Verifique siempre protocolo y dirección en tickets de firewall: permitir solo TCP 53 rompe consultas DNS UDP 53 normales.

### Validar un cambio de puertos antes de cerrar el ticket

Para el cambio del gateway perimetral, registre el responsable de la aplicación, el rango de origen, el host de destino, el protocolo de transporte, el puerto, la justificación y la fecha de caducidad o revisión. La regla solicitada para el portal HTTPS es TCP 443 desde Internet hasta la capa web. SSH es TCP 22 solo desde la subred administrativa hasta el bastion host. Telnet TCP 23 y HTTP sin cifrar TCP 80 siguen denegados. No copie un puerto de una consulta de nombres de servicio sin comprobar la aplicación y la dirección reales: que un puerto esté registrado no demuestra qué servicio se ejecuta allí. Durante la ventana de mantenimiento, confirme el portal por HTTPS, que una persona administradora autorizada llega al bastion por SSH y que un origen sin autorización no puede alcanzar SSH. Vuelva a comprobar los puertos en escucha del host y los registros de firewall para ver las decisiones permitidas y denegadas esperadas. Si TCP 3389 o 445 aparece en el host público sin una función documentada, restrínjalo mediante el cambio aprobado en lugar de suponer que no supone riesgo. Una conexión TCP exitosa solo demuestra que respondió un proceso en escucha, no que la aplicación tenga autenticación correcta o sea segura. Actualice el inventario y adjunte al ticket la evidencia de las reglas antes y después.

:::predict ¿Qué puerto TCP transporta SFTP y en qué se diferencia de FTPS?
SFTP funciona sobre SSH en TCP 22, mientras FTPS añade TLS sobre FTP clásico (TCP 21).
:::

:::warning Evitar confundir consultas DNS por UDP con transferencias de zona por TCP
- **Mezclar puertos seguros y en texto plano.** 143 frente a 993, 110 frente a 995, 389 frente a 636, y 80 frente a 443 difieren en el cifrado.
- **Olvidar que DNS también usa TCP.** Bloquear TCP 53 rompe las respuestas grandes y las transferencias de zona.
- **Abrir puertos "por si acaso".** Cada puerto abierto es superficie de ataque. Permita solo lo que la aplicación necesita.
- **Memorizar solo los nombres.** El examen da un número y pide el servicio, o al revés.
- **Suponer que el puerto demuestra el servicio.** Cualquier cosa puede correr en cualquier puerto. Una captura de paquetes o un banner muestran el protocolo real.
- **Olvidar los números de protocolo.** ESP y GRE no tienen puertos. Filtrar el "puerto 50" no tiene sentido.
:::

:::exam-lens Mapear números de puerto y protocolos de transporte con precisión
- Asocie un servicio con su puerto y protocolo de transporte, incluida la variante segura.
- Elija TCP o UDP para una aplicación según su necesidad de fiabilidad.
- Reconoce números de protocolo como ESP, AH, GRE e ICMP.
- Escriba o interpreta una regla de permiso sencilla para un servicio descrito.
- Use netstat o ss para determinar qué está escuchando.

Puntos clave:

- Los puertos del 0 al 1023 son bien conocidos, y los clientes usan puertos altos efímeros.
- Conoce SSH 22, DNS 53, DHCP 67 y 68, HTTP 80, HTTPS 443, SMB 445, RDP 3389, SNMP 161, NTP 123 y syslog 514.
- TCP ofrece entrega fiable y ordenada, UDP ofrece poca sobrecarga.
- Los protocolos seguros suelen usar un puerto distinto de su gemelo en texto plano.
- Los protocolos de capa 3 como ICMP, ESP, AH y GRE usan números de protocolo en lugar de puertos.
:::
