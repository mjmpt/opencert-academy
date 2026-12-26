---
id: ccst-l-5.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.5
lang: es
title: Comandos show de Cisco para obtener evidencia de dispositivos
summary: Ejecutar e interpretar comandos show básicos de Cisco, incluidos show run, show cdp neighbors, show ip interface brief, show ip route,
  show version y show mac address-table.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Un ingeniero en una llamada solicita cinco lecturas de un switch de sucursal antes de autorizar una visita en sitio. El resumen breve de interfaces para localizar el puerto caído. La lista de vecinos para comprobar las conexiones físicas de cableado. La tabla de enrutamiento para explicar una subred faltante. La configuración en ejecución para auditar el cambio. La salida de versión para confirmar la versión de software y el tiempo de actividad. Cada comando responde una pregunta precisa. El personal de nivel inicial que puede ejecutar comandos show bajo dirección preserva el tiempo de los expertos y recopila evidencia en la que los ingenieros confían. La naturaleza de solo lectura de los comandos show permite solicitarlos ampliamente con seguridad y los vuelve poderosos en combinación.
:::

## Lo que necesita saber

### Evidencia de interfaces y vecinos

`show ip interface brief` resume cada interfaz con dirección IP, estado operacional y estado del protocolo de línea. `up up` significa que el enlace y el protocolo están saludables. `down down` suele significar ausencia de enlace físico o un puerto apagado administrativamente combinado con falta de señal. `up down` comúnmente significa que existe señal de enlace mientras el protocolo de línea falló, como una discrepancia de keepalive o encapsulación en enlaces tipo serial, o un problema de velocidad y dúplex en algunos medios. El texto `administratively down` separa los apagados intencionales de las fallas. La tabla breve es la primera captura que solicita todo diagnóstico remoto.

`show cdp neighbors` enumera los vecinos de Cisco Discovery Protocol conectados directamente con identificador de dispositivo, interfaz local, puerto remoto, capacidad y plataforma. La evidencia de vecinos demuestra adyacencia física e identidad de dispositivo sin confiar en etiquetas de cables. Un switch que debería conectarse a otro switch pero muestra una computadora de escritorio expone errores de parcheo al instante. CDP opera en capa 2 y no necesita alcanzabilidad IP. Los laboratorios y sitios con múltiples fabricantes también utilizan vecinos LLDP mediante el comando análogo `show lldp neighbors`. La ausencia de vecinos en un puerto con luz de enlace sugiere descubrimiento deshabilitado, un par que no habla el protocolo o una clase de punto final silencioso.

Los contadores de interfaz amplían la vista breve. `show interfaces` añade totales de paquetes, errores, descartes, reinicios y tiempos de última entrada o salida. Los errores de entrada crecientes en un puerto implican cableado u óptica. Los descartes de salida implican congestión. Las colisiones en enlaces half duplex heredados implican discrepancia de dúplex. Tomar contadores antes y después de una prueba convierte impresiones en tasas. Los ingenieros suben esta escalera solo hasta donde el síntoma lo exige, razón por la cual la evidencia breve va primero.

### Evidencia de enrutamiento y direccionamiento

`show ip route` imprime la tabla de enrutamiento con códigos que marcan orígenes conectados, estáticos y aprendidos dinámicamente. Gateway of last resort nombra la ruta predeterminada. Cada entrada incluye prefijo, máscara, siguiente salto o interfaz de salida, y valores de distancia más métrica dentro del par de corchetes. El orden de lectura sigue la coincidencia de prefijo más largo en la lógica de reenvío, no el orden de impresión. Una subred de sucursal faltante con una ruta predeterminada presente sugiere sumarización hacia una ruta predeterminada que el lado lejano no puede devolver, o una ruta estática escrita hacia el siguiente salto equivocado. Las rutas conectadas demuestran únicamente direccionamiento de interfaz, nunca salud de extremo a extremo.

`show running-config` imprime la configuración activa, incluidas interfaces, direccionamiento, pertenencia a VLAN, referencias de listas de acceso y ajustes de gestión. Existen formas de salida selectiva para detalles de sección, como secciones de interfaz y bloques de funciones, para mantener legibles las respuestas. La configuración en ejecución difiere de la configuración de inicio guardada para el reinicio. Los cambios viven en memoria de ejecución hasta que se escriben. Las auditorías comparan el estado en ejecución con el estado previsto del registro de cambios. Los secretos aparecen enmascarados en las salidas modernas, aunque las exportaciones sin procesar siguen la política de manejo.

`show ip interface` añade detalles de dirección por interfaz, máscara, helpers y direccionamiento secundario más allá de la forma breve. `show arp` y las vistas de vecinos IPv6 enumeran asignaciones resueltas de capa 3 a capa 2 en dispositivos enrutados, la contraparte del router frente a las tablas MAC de los switches. La configuración de direcciones helper explica el DHCP entre subredes cuando funcionan los relés. Cada comando expande una faceta que el resumen breve demostró necesaria en lugar de reemplazarlo.

### Evidencia de identidad, tablas de conmutación y versión

`show version` informa el modelo de hardware, la versión y el nombre de imagen de software, el registro de configuración, el tiempo de actividad, el motivo del último reinicio y los números de serie. La evidencia de versión determina qué funciones y sintaxis de comandos aplican. El tiempo de actividad distingue la inestabilidad crónica de un dispositivo reiniciado hace cinco minutos. Los códigos de motivo del último reinicio, como fallo de energía o recarga por usuario, orientan la siguiente pregunta. Los resúmenes de licencia y memoria en plataformas mayores completan la imagen de identidad. Fotografiar la etiqueta frontal junto con pegar la salida de `show version` cierra de forma permanente las discusiones de identidad.

`show mac address-table` enumera las direcciones MAC aprendidas con asignaciones de VLAN y puerto, más las entradas estáticas. Las entradas dinámicas caducan con el tiempo. Las entradas estáticas persisten por diseño. Las direcciones seguras aparecen ligadas a puertos cuando aplica seguridad de puerto. La resolución de problemas usa la tabla para demostrar dónde habló por última vez un dispositivo silencioso y qué VLAN le pertenece. La ausencia de entrada para un dispositivo activo apunta a patrones de tráfico, desbordamiento de tabla o un apagado por seguridad de puerto. La guía de ingeniería rige cualquier acción de borrado, porque limpiar tablas provoca tormentas controladas de inundación en switches ocupados.

`show vlan brief` resume las VLAN, su estado y los puertos miembros en modo acceso. La verificación de enlaces troncales usa `show interfaces trunk` bajo dirección de ingeniería. El estado de spanning tree aparece mediante resúmenes de `show spanning-tree` cuando bucles o puertos bloqueados confunden los síntomas. La disciplina de nivel inicial es constante: ejecute el comando de solo lectura indicado por el ingeniero, pegue la salida relevante completa, no cambie nada e indique la hora y el nombre de host del dispositivo junto a la evidencia. El dominio de los comandos show convierte a los ingenieros remotos en aliados en lugar de dictadores frustrados.

## Cómo funciona en la práctica

Recopile las cinco lecturas estándar de un switch de laboratorio mediante una sesión de consola o Secure Shell. Los encabezados de salida se muestran como formas de texto para práctica de tickets.

```
Sesión de evidencia de laboratorio
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-config interface gigabitethernet1/0/24
```

La salida de versión confirma modelo, línea de software y tiempo de actividad antes de interpretar. El resumen breve de interfaces localiza puertos caídos. Los vecinos demuestran los pares físicos. La tabla de rutas explica la alcanzabilidad de subredes en este dispositivo. La ubicación en la tabla MAC demuestra la VLAN y el puerto para un host conocido. La sección de configuración en ejecución de la interfaz demuestra direccionamiento, modo de switchport y estado shutdown del puerto sospechoso. Cinco comandos, cinco hechos independientes. Combinados, suelen acorralar la falla antes de contemplar cualquier cambio de configuración.

| Comando | Pregunta que responde | Campos clave | Uso inmediato |
| --- | --- | --- | --- |
| show version | Qué dispositivo y software es | Modelo, imagen, uptime, motivo de reinicio | Comprobaciones de identidad y funciones |
| show ip interface brief | Qué interfaces están activas | Dirección, estado, protocolo | Localización de puerto caído |
| show cdp neighbors | Quién está conectado físicamente | Dispositivo, puerto local, puerto remoto | Prueba de parcheo |
| show ip route | Hacia dónde va el tráfico después | Prefijo, siguiente salto, códigos | Diagnóstico de subred faltante |
| show mac address-table | Dónde se aprendieron los hosts | MAC, VLAN, puerto, tipo | Ubicación obsoleta o VLAN errónea |
| show running-config | Qué está configurado ahora | Secciones de interfaz y funciones | Auditoría de cambios |

### Comparar el estado de las interfaces con la evidencia de enrutamiento

El resultado de `show ip interface brief` puede indicar si una interfaz está habilitada administrativamente y si su protocolo de línea está activo. No confirma que la interfaz tenga la dirección correcta, que se pueda alcanzar un dispositivo vecino ni que exista una ruta más allá de ella. Sigue el recorrido descrito en el ticket: identifica el puerto conectado al host, confirma la VLAN o el contexto de direccionamiento esperado en los registros aprobados y consulta la tabla de enrutamiento para el prefijo de destino. Que ese prefijo no aparezca es una evidencia útil, pero no permite determinar qué protocolo de enrutamiento, puerta de enlace o política debería proporcionarlo.

Usa `show ip route` para registrar la mejor ruta que conoce actualmente el dispositivo y su siguiente salto o interfaz de salida. Si no aparece la ruta, compara con un equipo equivalente que funcione correctamente o con el diseño aprobado, y pide al responsable de enrutamiento que revise el anuncio de origen y la política. Si la ruta existe pero el tráfico sigue fallando, registra el siguiente salto y prueba el siguiente límite de la red en vez de añadir una ruta duplicada. Comprueba también la ruta de retorno. La evidencia de enrutamiento de ida no confirma que las respuestas puedan volver al host de la sucursal.

Limita la recopilación a consultas de solo lectura, salvo que se apruebe un cambio. Una ruta propuesta puede desviar tráfico ajeno al problema o crear una ruta asimétrica si se adivinan el prefijo y el siguiente salto. Guarda la salida de los comandos junto con el nombre del dispositivo, la hora, el host de origen y el prefijo de destino. Estos datos permiten que otro técnico reproduzca la observación y la compare con un registro de cambios. Usa comandos de versión o de vecinos solo si responden una pregunta concreta, como confirmar la identidad del dispositivo o una conexión adyacente, y no como sustituto de la evidencia de la ruta que falta.

:::predict Un ticket de cambio indica que un host de una sucursal no puede llegar a una subred de servidores. La interfaz conectada al host está activa, pero `show ip route` no muestra ninguna entrada para el prefijo del servidor. ¿Qué debe recopilar el técnico antes de proponer un cambio de ruta?
Registra las salidas exactas de la interfaz y de la ruta junto con la identidad del dispositivo y la hora. Después, verifica con el responsable de red cuál es la puerta de enlace prevista y de dónde debe proceder la ruta. Una interfaz activa demuestra el estado del enlace, no la conectividad con una subred remota. No inventes una ruta estática basándote solo en el destino. Confirma primero la topología aprobada y la ruta de retorno.
:::

:::warning Errores comunes
- Interpretar un puerto caído sin comprobar el estado administrativo en la salida breve.
- Confiar en etiquetas de cables por encima de la evidencia de vecinos.
- Leer el orden de impresión de rutas en lugar de la lógica de coincidencia de prefijo más largo.
- Confundir la configuración en ejecución con la configuración de inicio guardada.
- Limpiar tablas o cambiar ajustes sin dirección de ingeniería.
:::

:::exam-lens Enfoque del examen
- `show ip interface brief` es el primer resumen de salud de puertos.
- Los vecinos CDP demuestran adyacencia física en capa 2.
- `show ip route` usa códigos más lógica de coincidencia de prefijo más largo.
- `show version` fija el contexto de modelo, software y tiempo de actividad.
- Las tablas MAC vinculan hosts a VLAN y puerto.
:::

## Resumen

- Los comandos show de solo lectura son una recopilación segura de evidencia.
- Los resúmenes breves habilitan el paso hacia detalles más profundos de interfaz.
- La evidencia de vecinos audita las afirmaciones sobre cableado físico.
- Las secciones en ejecución auditan una interfaz a la vez.
- Pegue la salida con el nombre de host y la marca de tiempo en los tickets.
