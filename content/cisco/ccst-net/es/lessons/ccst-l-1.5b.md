---
id: ccst-l-1.5b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: es
title: 'Servicios de nombres y direcciones en profundidad: DNS y DHCP'
summary: Profundizar en la comprensión de DNS y DHCP, incluidos cachés, tipos de registros, intercambio DORA, concesiones, retransmisión (relay)
  y firmas de fallo.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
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
Una laptop de sucursal arranca cada mañana con un pequeño desastre. La dirección parece correcta, el correo falla por nombre y una impresora antigua mantiene un nombre de red desaparecido en un acceso directo. Tres días de tickets apuntan a tres culpables distintos hasta que alguien alinea la evidencia: la laptop renovó su concesión desde un agente de retransmisión, la caché del resolvedor conservaba una respuesta obsoleta y el registro de la impresora apuntaba a una dirección retirada. Los servicios de nombres y direcciones fallan en silencio y discuten a través de cachés. El dominio de DNS y DHCP convierte esas discusiones en veredictos de cinco minutos mediante nslookup y vistas de concesión.
:::

## Lo que necesita saber

### Intercambio DHCP, concesiones y comportamiento de retransmisión

DHCP comienza con un mensaje Discover de difusión desde un cliente sin concesión válida. Los servidores responden con mensajes Offer que llevan una dirección propuesta y parámetros. El cliente transmite por difusión un Request seleccionando una oferta y anunciando su reclamo. El servidor elegido confirma con una concesión que contiene dirección, máscara, opciones de puerta de enlace, servidores DNS, tiempo de concesión e identidad del servidor. Las iniciales DORA resumen la secuencia. Las solicitudes de renovación normalmente ocurren por unidifusión a la mitad del tiempo de vida de la concesión, con reenlace por difusión más adelante si falla la renovación. El vencimiento devuelve al cliente al comportamiento Discover y al posible respaldo 169.254 en sistemas Windows IPv4.

Los agentes de retransmisión resuelven el límite de difusión. Una interfaz de router o switch orientada a clientes puede reenviar difusiones DHCP como unidifusión hacia un servidor configurado, estampando datos de identidad de circuito que ayudan al servidor a asignar el ámbito correcto. Sin una retransmisión, un servidor DHCP central no puede escuchar difusiones de clientes desde otras subredes, y esas subredes quedan sin servicio pese a tener un servidor saludable. Las opciones de ámbito difieren por subred, por lo que la ubicación de la retransmisión y el diseño del ámbito van juntos. Las reservas vinculan la identidad de hardware de un cliente a una dirección fija ofrecida para impresoras, servidores e interfaces de administración que necesitan nombres estables.

La evidencia de concesión separa fallos de asignación de fallos de servicio. ipconfig /all en Windows muestra el estado habilitado de DHCP, la dirección del servidor, y las horas de obtención y vencimiento de la concesión. Las vistas de dhclient o systemd network en Linux exponen otorgamientos similares. La detección de direcciones duplicadas tras la asignación protege contra conflictos, y los registros de conflicto explican direcciones retiradas minutos después de ser asignadas. El agotamiento de capacidad del servidor se presenta cuando fallan los clientes nuevos mientras las renovaciones tienen éxito, una firma que las revisiones de tamaño del grupo confirman desde las estadísticas del servidor.

### Registros DNS, cachés y rutas del resolvedor

Las zonas DNS almacenan registros bajo nombres. Los registros A asignan nombres a direcciones IPv4. Los registros AAAA asignan nombres a direcciones IPv6. Los registros CNAME crean alias de nombres hacia nombres canónicos y no deben coexistir con otros datos en el mismo nodo. Los registros MX dirigen intercambiadores de correo con valores de preferencia. Los registros PTR admiten asignación inversa desde direcciones hacia nombres. Los registros SRV anuncian servicios con puertos para sistemas de directorio y colaboración. Los registros TXT transportan texto de directivas y verificación. Las tareas de soporte normalmente requieren fluidez con A, AAAA, CNAME, MX y PTR, además del reconocimiento de SRV y TXT en casos de descubrimiento de servicios.

Existen cachés en resolvedores stub, sistemas operativos, navegadores y servidores recursivos. Cada respuesta en caché lleva un tiempo de vida (TTL) elegido por la zona autoritativa. Las respuestas negativas para nombres inexistentes se almacenan en caché brevemente según la directiva de la zona. Por lo tanto, el éxito obsoleto y el fallo obsoleto se corrigen solos según calendarios de TTL que los usuarios frustrados perciben como aleatoriedad. Vaciar una caché local es un diagnóstico que demuestra la participación de la caché cuando la siguiente consulta cambia. Las correcciones permanentes residen en los datos autoritativos, las elecciones de TTL y la configuración del resolvedor.

La selección del resolvedor da forma a cada consulta. DHCP puede entregar resolvedores organizacionales, proxies de router o resolvedores públicos según el diseño. Las listas de búsqueda de sufijos de dominio expanden nombres cortos antes de consultar. Los archivos hosts anulan todo DNS para los nombres listados en cada plataforma. Los transportes DNS cifrados cambian quién puede observar las consultas y qué resolvedor responde, mientras la directiva empresarial controla las elecciones en flotas administradas. nslookup contra un servidor nombrado omite la caché local y la lógica de sufijos, razón por la cual su línea de encabezado del servidor importa más que la respuesta por sí sola durante incidentes.

### Firmas de fallo que separan ambos servicios

Las firmas de fallo DHCP incluyen direcciones de respaldo 169.254, conflictos de dirección duplicada, direcciones correctas con puertas de enlace incorrectas procedentes de servidores no autorizados (rogue) y concesiones de un ámbito incorrecto después de traslados. Un servidor DHCP no autorizado en una LAN compite con el servidor legítimo y gana en ocasiones, lo que explica puertas de enlace incorrectas intermitentes sin ningún patrón aparente. Funciones de switch como DHCP snooping contrarrestan los servidores no autorizados en redes administradas. El agotamiento del ámbito y la mala configuración de la retransmisión siguen siendo las causas constantes en diseños documentados.

Las firmas de fallo DNS incluyen éxito por dirección con fallo por nombre, respuestas de dirección incorrectas por cachés obsoletas o ediciones en hosts, retardos lentos de resolución que desaparecen con destinos IP y fallos de un solo nombre que persisten tras cambiar de resolvedor. Las respuestas IPv6 AAAA pueden afectar a clientes de doble pila cuando las rutas IPv6 están incompletas, produciendo demoras mientras IPv4 respondería al instante. Probar ambas familias por nombre evita declarar DNS saludable a partir de una respuesta solo IPv4 durante incidentes IPv6.

El orden combinado de evidencia es fijo. Lea primero la concesión para conocer la dirección, la puerta de enlace y los resolvedores configurados. Haga ping a la puerta de enlace por dirección para demostrar la ruta local. Haga ping al destino por dirección para demostrar la ruta enrutada. Consulte el nombre de destino con nslookup tanto contra el resolvedor configurado como contra un resolvedor conocido como válido. Compare respuestas y tipos de registros. Cada resultado exonera a un servicio e incrimina al otro con evidencia sobre la que un proveedor o un ingeniero sénior puede actuar sin repetir la visita.

## Cómo funciona en la práctica

Ejecute el orden combinado de evidencia en una laptop Windows donde el correo por nombre falla mientras las pruebas por dirección pasan.

```
Orden de evidencia en Windows
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 203.0.113.25
nslookup mail.example-office.test
nslookup mail.example-office.test 192.168.20.53
ipconfig /displaydns
```

La salida de la concesión nombra al resolvedor configurado. Las respuestas de puerta de enlace y dirección de destino despejan la validez de la asignación DHCP y la alcanzabilidad enrutada. El nslookup predeterminado expone el encabezado del servidor que responde para compararlo con una consulta directa al resolvedor conocido. La vista displaydns muestra las respuestas en caché y los valores TTL restantes. Las respuestas divergentes entre rutas incriminan a la caché o a la selección del resolvedor. Respuestas incorrectas idénticas en un servidor conocido como válido incriminan a los datos autoritativos de la zona. DHCP queda exonerado o incriminado por los campos de la concesión antes de que comience la teoría de DNS.

| Firma | Servicio probable | Prueba decisiva | Dirección de corrección permanente |
| --- | --- | --- | --- |
| Dirección 169.254 | DHCP | La vista de concesión no muestra otorgamiento | Servidor, retransmisión, ámbito, ruta de cable |
| Puerta de enlace incorrecta de forma intermitente | DHCP no autorizado o error de ámbito | Revisión de identidad del servidor de concesión | Retirar el no autorizado, corregir ámbitos y retransmisiones |
| Ping IP funciona, nombre falla | DNS | nslookup frente a ping por dirección | Corrección de datos del resolvedor o de caché |
| El nombre resuelve mal | Caché DNS o archivo hosts | Comparación con consulta directa al servidor | Datos autoritativos, vaciado como prueba |
| Nombres lentos, direcciones rápidas | Familia DNS o ruta | Consultas A y AAAA | Ruta del resolvedor e integridad de IPv6 |

### Revisión de ticket resuelto: distingue una concesión de un registro de nombre

La dirección de la laptop parece correcta, pero eso solo confirma la configuración que tiene ahora. Comprueba la fuente de la concesión y la hora de renovación para confirmar que el relay entregó una oferta vigente para la subred correcta. Luego consulta el resolver configurado para el servicio de correo y compara la respuesta con el registro vigente esperado. Una caché local obsoleta puede conservar un resultado antiguo incluso después de que cambie el registro autoritativo, así que anota si una consulta nueva desde otro cliente o resolver da un resultado distinto. El acceso directo de la impresora es un problema de registro aparte: si su nombre apunta a una dirección retirada, vaciar la caché de la laptop no actualizará el registro ni corregirá la dirección de la impresora. Coordina la corrección con quien administra la zona y luego verifica la respuesta desde el resolver de la sucursal cuando venza la caché pertinente. Registra por separado la evidencia DHCP y DNS en el ticket, porque una renovación correcta no demuestra que funcionen los nombres y una respuesta DNS correcta no demuestra que el equipo tenga una concesión válida. Así se evitan reinicios repetidos que borran evidencia sin corregir el origen.

:::predict La laptop de la sucursal renovó su concesión a través de un relay, el correo falla al buscarlo por nombre y el acceso directo a la impresora resuelve a una dirección retirada. ¿Qué debe comprobarse por separado?
Verifica el origen, la subred y el estado de renovación de la concesión de la laptop; luego revisa por separado la respuesta del correo del resolver y el registro de la impresora. Compara los resultados obsoletos de la caché con una consulta nueva y confirma que se propague el registro corregido. Una concesión DHCP válida no puede corregir datos DNS.
:::

:::warning Errores comunes
- Culpar a los generadores DNS cuando el cliente nunca recibió una concesión.
- Vaciar cachés repetidamente como cura permanente para datos autoritativos incorrectos.
- Ignorar servidores DHCP no autorizados detrás de puertas de enlace incorrectas intermitentes.
- Probar solo nombres IPv4 durante demoras de doble pila.
- Dejar que las impresoras cambien de dirección cada noche en lugar de reservar concesiones.
:::

:::exam-lens Enfoque del examen
- DORA resume Discover, Offer, Request y Acknowledgement.
- Las retransmisiones transportan difusiones DHCP a través de límites enrutados.
- Las reservas estabilizan direcciones de infraestructura.
- Las cachés convierten las respuestas DNS en evidencia temporizada por TTL.
- nslookup contra un servidor nombrado separa la caché de la autoridad.
:::

## Resumen

- La evidencia de concesión va antes que la evidencia de nombres en orden.
- Las fuentes de asignación no autorizadas explican fallos intermitentes de puerta de enlace.
- Las familias de registros importan en incidentes de doble pila.
- Las consultas directas demuestran fallos del resolvedor o de la zona.
- Las reservas eliminan la confusión de renumeración en dispositivos fijos.
