---
id: ccst-l-1.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: es
title: Aplicaciones y protocolos
summary: Describir TCP, UDP, FTP, SFTP, TFTP, HTTP, HTTPS, DHCP, DNS, ICMP y NTP según función, transporte, puerto y confiabilidad.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc9110.txt
  title: HTTP Semantics (RFC 9110)
  checked: 2026-12-09
  expect:
  - Hypertext Transfer Protocol
  - HTTP semantics
- url: https://www.rfc-editor.org/rfc/rfc959.txt
  title: File Transfer Protocol (RFC 959)
  checked: 2026-12-09
  expect:
  - File Transfer Protocol
  - data connection
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
- url: https://www.rfc-editor.org/rfc/rfc5905.txt
  title: Network Time Protocol Version 4 (RFC 5905)
  checked: 2026-12-09
  expect:
  - Network Time Protocol
  - synchronization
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
Un usuario informa que la unidad compartida funciona, las páginas web cargan lento, el reloj de la impresora se desfasa por minutos y una laptop nueva muestra una dirección que comienza con 169.254. Cinco quejas suenan desconectadas hasta que los nombres de protocolo las ordenan. La unidad compartida usa servicios de archivos sobre TCP. Las páginas web usan HTTP sobre TCP, asegurado como HTTPS. La deriva horaria apunta a NTP. Una dirección en 169.254.0.0/16 señala fallo de DHCP y direccionamiento automático local. Cada protocolo tiene una tarea, un transporte y puertos comunes. El soporte de nivel inicial consiste en gran medida en reconocer qué servicio nombrado es dueño del síntoma.
:::

## Lo que necesita saber

### Opciones de transporte: confiabilidad TCP frente a velocidad UDP

TCP proporciona un flujo de bytes orientado a la conexión y confiable. Los puntos finales completan un saludo en tres vías, los números de secuencia ordenan el flujo, los acuses de recibo confirman la recepción, los segmentos perdidos se retransmiten y los controles de flujo y congestión regulan el envío. TCP es adecuado para tráfico web, transferencia de archivos, envío de correo, shell seguro y cualquier servicio donde los bytes perdidos corrompan el resultado. El costo es sobrecarga y espera en cabeza de línea: un segmento perdido puede retrasar datos posteriores hasta que llegue la retransmisión porque la aplicación receptora espera los bytes en orden.

UDP proporciona datagramas sin conexión, sin saludo, sin retransmisión y sin garantía de orden. El tamaño de encabezado es pequeño y la latencia es predecible, lo que resulta adecuado para consultas DNS, DHCP, NTP, multimedia en flujo continuo, voz y juegos en línea. Las aplicaciones que necesitan confiabilidad sobre UDP deben construirla por sí mismas o tolerar pérdidas ocasionales. DNS usa mayormente el puerto UDP 53 para consultas cortas y cambia a TCP para respuestas grandes o transferencias de zona. Las ofertas y solicitudes DHCP viajan por difusión UDP. NTP usa el puerto UDP 123 con marcas de tiempo intercambiadas en ambos sentidos.

Un reflejo útil para el examen empareja cada aplicación con su transporte. FTP, SFTP, HTTP, HTTPS, SSH y SMTP corren sobre TCP. DNS, DHCP, TFTP, consultas SNMP, NTP, medios RTP y herramientas impulsadas por ICMP tienen comportamiento de datagrama, mientras que ICMP mismo se sitúa junto a IP en lugar de ir dentro de TCP o UDP. TFTP es la excepción instructiva entre los nombres de transferencia de archivos: a pesar de su tarea de transferencia de archivos, viaja sobre el puerto UDP 69 e intercambia funciones por simplicidad, razón por la cual aparece en contextos de arranque y configuración de dispositivos.

### Protocolos web y de transferencia de archivos

FTP es un protocolo antiguo de transferencia de archivos que usa el puerto TCP 21 para control y conexiones de datos separadas. Envía credenciales y contenidos de archivos sin cifrado a menos que se añada una variante segura explícita. SFTP es un protocolo distinto con un nombre similar. SFTP se ejecuta como subsistema de SSH sobre el puerto TCP 22 y cifra credenciales y datos. FTPS envuelve FTP en TLS y es una tercera variante. Las opciones del examen aprovechan los nombres casi idénticos. Relacione la propiedad de seguridad: FTP simple expone los datos, SFTP asegura la transferencia dentro de SSH, FTPS asegura FTP con certificados.

HTTP es el protocolo de transferencia web definido por semántica de solicitudes y respuestas, métodos como GET y POST, códigos de estado y encabezados. HTTP sin cifrar usa el puerto TCP 80 y transporta contenido legible por cualquier dispositivo en la ruta. HTTPS envuelve HTTP en TLS sobre el puerto TCP 443, autenticando el servidor con un certificado y cifrando el intercambio. Una advertencia de certificado en un navegador apunta a problemas de identidad HTTPS, no a fallos de Ethernet. Las redirecciones del puerto 80 al puerto 443 son un comportamiento normal del sitio, mientras que una regla que bloquea el puerto 443 produce fallo de conexión después de que DNS y el enrutamiento tengan éxito.

Las tareas de soporte en transferencia de archivos siguen los puertos de protocolo. Un firewall que permite el puerto 22 pero bloquea el puerto 21 rompe FTP mientras SFTP funciona. Las conexiones de datos de FTP pasivo frente a activo complican las reglas de firewall porque los canales de datos usan puertos y dirección adicionales. TFTP no requiere autenticación ni cifrado, por lo que su nicho restante es el aprovisionamiento local confiable de dispositivos. Las pautas de mesa de ayuda nunca deben enviar credenciales de producción mediante FTP simple o TFTP cuando hay disponible transferencia administrada por SFTP o HTTPS.

### Protocolos de infraestructura detrás de cada síntoma

DHCP asigna automáticamente dirección IP, máscara de subred, puerta de enlace predeterminada y direcciones de servidores DNS a los clientes. El intercambio clásico es Discover, Offer, Request, Acknowledgement, a menudo enseñado como DORA. Un cliente que no logra obtener una concesión puede configurar una dirección local de enlace 169.254 en IPv4. Esa dirección alcanza solo a pares del enlace local, si acaso, y explica una laptop que parece cableada pero no llega a nada más allá de su propio segmento. Los temporizadores de renovación normalmente refrescan las concesiones antes del vencimiento, por lo que una pérdida intermitente de dirección puede deberse a fallos del servidor DHCP o de la retransmisión (relay).

DNS convierte nombres en direcciones y contiene muchos tipos de registros. Los registros A y AAAA devuelven direcciones IPv4 e IPv6. Los registros CNAME crean alias de un nombre a otro. Los registros MX nombran servidores de correo. Los registros PTR admiten búsquedas inversas. Los navegadores, los sistemas operativos y los servidores almacenan respuestas en caché, cada uno con un tiempo de vida (TTL). Un ping por dirección IP que tiene éxito mientras un ping por nombre falla aísla DNS. Un ping por nombre que resuelve a la dirección incorrecta apunta a caché, ediciones en el archivo hosts o ajustes mal configurados del resolvedor.

ICMP transporta errores y mensajes de diagnóstico junto a IP. Echo Request y Echo Reply impulsan ping. Los mensajes Time Exceeded ayudan a traceroute a revelar los saltos. Los códigos Destination Unreachable explican problemas de red, host y puerto. Los firewalls suelen limitar ICMP, por lo que el silencio es una evidencia débil. NTP mantiene los relojes sincronizados usando el puerto UDP 123 y servidores jerárquicos llamados estratos. La deriva de reloj rompe la validación de certificados, la correlación de registros, las afirmaciones de autenticación y las marcas de tiempo de archivos. Una computadora adelantada por minutos puede rechazar certificados HTTPS válidos porque el navegador cree que el certificado aún no es válido o ya expiró.

## Cómo funciona en la práctica

Desde una laptop Windows, pruebe la resolución de nombres, el tráfico echo y la asignación de direcciones. Los resultados separan DNS, manejo de ICMP y estado de DHCP.

```
Comprobaciones en Windows
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 printer.local
nslookup fileserver
w32tm /query /status
```

El ping a la puerta de enlace prueba la alcanzabilidad IP local. El ping a printer.local prueba el nombre más la dirección resuelta. nslookup consulta directamente a un servidor DNS y muestra qué servidor respondió, separando problemas de caché del resolvedor de problemas de datos del servidor. ipconfig /all muestra si DHCP proporcionó la dirección, la puerta de enlace y el servidor DNS, o si el adaptador recurrió a 169.254. La consulta del reloj revela el estado de sincronización, lo que importa cuando los certificados HTTPS parecen inválidos. Un ticket, cuatro protocolos, cuatro veredictos distintos.

| Servicio | Transporte | Puerto común | Tarea principal |
| --- | --- | --- | --- |
| HTTP | TCP | 80 | Transferencia web sin cifrar |
| HTTPS | TCP con TLS | 443 | Transferencia web cifrada |
| FTP | TCP | 21 control | Transferencia de archivos antigua |
| SFTP | TCP SSH | 22 | Transferencia de archivos cifrada |
| TFTP | UDP | 69 | Transferencia local simple de archivos |
| DHCP | UDP | 67 y 68 | Asignación de direcciones |
| DNS | UDP mayormente, TCP cuando es necesario | 53 | Resolución de nombres |
| ICMP | Junto a IP | Sin puerto | Errores y echo |
| NTP | UDP | 123 | Sincronización de reloj |

### Revisión de ticket resuelto: relaciona cada síntoma con su servicio

La dirección 169.254 es la pista más clara de que la laptop no obtuvo su configuración DHCP habitual, así que primero revisa el estado del enlace y los detalles de la concesión, en lugar de intentar reparar la impresora o el navegador. La unidad compartida y las páginas web usan protocolos de aplicación basados en TCP, pero su rendimiento puede tener causas distintas; una página lenta por sí sola no demuestra que TCP esté averiado. El reloj de la impresora apunta a la configuración o disponibilidad de NTP, y se debe comparar su hora con la fuente configurada. Confirma que el nombre de la unidad compartida se resuelva y que se pueda alcanzar el extremo del servicio de archivos antes de probar los permisos del usuario. Para el acceso web, distingue la búsqueda de DNS de la conexión con el servicio HTTPS. Anota qué protocolo y servicio esperado corresponden a cada comprobación. El nombre de un protocolo acota el dominio del fallo, pero el técnico aún necesita un resultado observado en ese límite. Esta secuencia evita juntar síntomas sin relación en un único incidente impreciso de «red» y entrega al siguiente equipo de soporte un registro reproducible.

:::predict Una laptop nueva tiene una dirección 169.254, el reloj de la impresora está mal y los usuarios informan de páginas lentas. ¿Qué síntoma debe investigarse primero y por qué?
Empieza por la concesión DHCP y la evidencia del enlace de la laptop, porque 169.254.0.0/16 indica direccionamiento automático local al no obtenerse la configuración habitual. Comprueba por separado la hora de la impresora frente a NTP y distingue la búsqueda de nombres web del tiempo de conexión HTTPS, en lugar de tratar los tres síntomas como un solo fallo.
:::

:::warning Errores comunes
- Confundir SFTP con FTPS, o suponer que FTP cifra el tráfico.
- Tratar ICMP como un servicio TCP o UDP con un número de puerto.
- Llamar a una dirección 169.254 una dirección de internet enrutada.
- Culpar a los servidores web por errores de certificado causados por relojes desfasados.
- Interpretar un ping fallido como prueba de que DNS está roto cuando el ping por IP también falla.
:::

:::exam-lens Enfoque del examen
- TCP es confiable y ordenado. UDP es sin conexión y de baja sobrecarga.
- FTP es transferencia simple de archivos sobre TCP, SFTP es transferencia sobre SSH en el puerto 22, TFTP es puerto UDP 69.
- HTTP puerto 80 es sin cifrar, HTTPS puerto 443 añade TLS.
- DHCP proporciona datos de dirección. DNS proporciona nombres. ICMP proporciona errores y echo. NTP proporciona hora.
- Conozca de memoria los puertos 53, 67 y 68, 69, 80, 123, 443 y 22.
:::

## Resumen

- El reconocimiento de protocolos asigna rápidamente los síntomas a sus responsables.
- El éxito de ping por IP con fallo por nombre aísla DNS.
- El fallo de DHCP suele dejar una dirección local de enlace 169.254.
- La salud del reloj respalda HTTPS y la confianza en los registros.
- La seguridad en transferencia de archivos depende de FTP frente a SFTP frente a FTPS.
