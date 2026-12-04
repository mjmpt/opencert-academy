---
id: netp-l-1.4
exam: netplus
lang: es
title: "Puertos y protocolos comunes"
summary: "Los números de puerto y los protocolos de transporte de los servicios que todo técnico de red debe conocer, y cómo encontrarlos en un sistema en funcionamiento."
---


## Escenario

Se está escribiendo una nueva política de cortafuegos para un pequeño centro de datos. El equipo de seguridad entrega al técnico de red una lista de aplicaciones: un portal web, un buzón SFTP para proveedores, un relé de correo, un sistema de monitorización, un servicio de directorio y una base de datos. Para cada línea, el cortafuegos necesita un protocolo (TCP o UDP) y un puerto. Un número equivocado rompe la aplicación o abre un agujero. El técnico tiene que conocer de memoria los puertos comunes y confirmar los que no le suenan en un sistema real.

## Lo que necesita saber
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

## Cómo funciona en la práctica

Construya la tabla de reglas del cortafuegos a partir de la lista que entregó el equipo de seguridad.

| Aplicación | Permitir desde | Hacia | Protocolo/puerto |
|---|---|---|---|
| Portal web | Internet | Servidores web | TCP 443 |
| SFTP de proveedores | IP de los proveedores | Servidor SFTP | TCP 22 |
| Relé de correo | Internet | Pasarela de correo | TCP 25 |
| Monitorización | Servidor de monitorización | Todos los dispositivos | UDP 161 (SNMP), ICMP |
| Directorio | Servidores | Controladores de dominio | TCP/UDP 389, TCP 636 |
| Base de datos | Servidores de aplicaciones | Servidor de BD | TCP 1433 |

Después verifica en qué escucha realmente cada servidor. En un servidor web Windows:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

Los puertos 3389 y 445 están abiertos en todas las interfaces. Ninguno está en la lista de este servidor, así que deben restringirse o cerrarse. En Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

Para probar la accesibilidad desde otra máquina sin un cliente de la aplicación:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP es más difícil de probar porque no hay handshake. Un puerto silencioso puede estar abierto o filtrado.

Los nombres por defecto en Windows y Linux asocian números con servicios en el archivo `services` (`C:\Windows\System32\drivers\etc\services` o `/etc/services`), por eso las herramientas muestran `ms-sql-s` en lugar de `1433`.

## Errores comunes

- **Mezclar puertos seguros y en texto plano.** 143 frente a 993, 110 frente a 995, 389 frente a 636, y 80 frente a 443 difieren en el cifrado.
- **Olvidar que DNS también usa TCP.** Bloquear TCP 53 rompe las respuestas grandes y las transferencias de zona.
- **Abrir puertos "por si acaso".** Cada puerto abierto es superficie de ataque. Permita solo lo que la aplicación necesita.
- **Memorizar solo los nombres.** El examen da un número y pide el servicio, o al revés.
- **Suponer que el puerto demuestra el servicio.** Cualquier cosa puede correr en cualquier puerto. Una captura de paquetes o un banner muestran el protocolo real.
- **Olvidar los números de protocolo.** ESP y GRE no tienen puertos. Filtrar el "puerto 50" no tiene sentido.

## Enfoque del examen

- Asocie un servicio con su puerto y protocolo de transporte, incluida la variante segura.
- Elija TCP o UDP para una aplicación según su necesidad de fiabilidad.
- Reconoce números de protocolo como ESP, AH, GRE e ICMP.
- Escriba o interpreta una regla de permiso sencilla para un servicio descrito.
- Use netstat o ss para determinar qué está escuchando.

## Resumen

- Los puertos del 0 al 1023 son bien conocidos, y los clientes usan puertos altos efímeros.
- Conoce SSH 22, DNS 53, DHCP 67 y 68, HTTP 80, HTTPS 443, SMB 445, RDP 3389, SNMP 161, NTP 123 y syslog 514.
- TCP ofrece entrega fiable y ordenada, UDP ofrece poca sobrecarga.
- Los protocolos seguros suelen usar un puerto distinto de su gemelo en texto plano.
- Los protocolos de capa 3 como ICMP, ESP, AH y GRE usan números de protocolo en lugar de puertos.
