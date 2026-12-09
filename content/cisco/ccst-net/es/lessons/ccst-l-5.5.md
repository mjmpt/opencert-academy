---
id: ccst-l-5.5
exam: ccst-net
lang: es
title: "Comandos show de Cisco para obtener evidencia de dispositivos"
summary: "Ejecutar e interpretar comandos show básicos de Cisco, incluidos show run, show cdp neighbors, show ip interface brief, show ip route, show version y show mac address-table."
---

## Escenario

Un ingeniero en una llamada solicita cinco lecturas de un switch de sucursal antes de autorizar una visita en sitio. El resumen breve de interfaces para localizar el puerto caído. La lista de vecinos para comprobar las conexiones físicas de cableado. La tabla de enrutamiento para explicar una subred faltante. La configuración en ejecución para auditar el cambio. La salida de versión para confirmar la versión de software y el tiempo de actividad. Cada comando responde una pregunta precisa. El personal de nivel inicial que puede ejecutar comandos show bajo dirección preserva el tiempo de los expertos y recopila evidencia en la que los ingenieros confían. La naturaleza de solo lectura de los comandos show permite solicitarlos ampliamente con seguridad y los vuelve poderosos en combinación.

## Lo que necesita saber

### Evidencia de interfaces y vecinos

`show ip interface brief` resume cada interfaz con dirección IP, estado operacional y estado del protocolo de línea. `up up` significa que el enlace y el protocolo están saludables. `down down` suele significar ausencia de enlace físico o un puerto apagado administrativamente combinado con falta de señal. `up down` comúnmente significa que existe señal de enlace mientras el protocolo de línea falló, como una discrepancia de keepalive o encapsulación en enlaces tipo serial, o un problema de velocidad y dúplex en algunos medios. El texto `administratively down` separa los apagados intencionales de las fallas. La tabla breve es la primera captura que solicita todo diagnóstico remoto.

`show cdp neighbors` enumera los vecinos de Cisco Discovery Protocol conectados directamente con identificador de dispositivo, interfaz local, puerto remoto, capacidad y plataforma. La evidencia de vecinos demuestra adyacencia física e identidad de dispositivo sin confiar en etiquetas de cables. Un switch que debería conectarse a otro switch pero muestra una computadora de escritorio expone errores de parcheo al instante. CDP opera en capa 2 y no necesita alcanzabilidad IP. Los laboratorios y sitios con múltiples fabricantes también utilizan vecinos LLDP mediante el comando análogo `show lldp neighbors`. La ausencia de vecinos en un puerto con luz de enlace sugiere descubrimiento deshabilitado, un par que no habla el protocolo o una clase de punto final silencioso.

Los contadores de interfaz amplían la vista breve. `show interfaces` añade totales de paquetes, errores, descartes, reinicios y tiempos de última entrada o salida. Los errores de entrada crecientes en un puerto implican cableado u óptica. Los descartes de salida implican congestión. Las colisiones en enlaces half duplex heredados implican discrepancia de dúplex. Tomar contadores antes y después de una prueba convierte impresiones en tasas. Los ingenieros suben esta escalera solo hasta donde el síntoma lo exige, razón por la cual la evidencia breve va primero.

### Evidencia de enrutamiento y direccionamiento

`show ip route` imprime la tabla de enrutamiento con códigos que marcan orígenes conectados, estáticos y aprendidos dinámicamente. Gateway of last resort nombra la ruta predeterminada. Cada entrada incluye prefijo, máscara, siguiente salto o interfaz de salida, y valores de distancia más métrica dentro del par de corchetes. El orden de lectura sigue la coincidencia de prefijo más largo en la lógica de reenvío, no el orden de impresión. Una subred de sucursal faltante con una ruta predeterminada presente sugiere sumarización hacia una ruta predeterminada que el lado lejano no puede devolver, o una ruta estática escrita hacia el siguiente salto equivocado. Las rutas conectadas demuestran únicamente direccionamiento de interfaz, nunca salud de extremo a extremo.

`show running-configuration` imprime la configuración activa, incluidas interfaces, direccionamiento, pertenencia a VLAN, referencias de listas de acceso y ajustes de gestión. Existen formas de salida selectiva para detalles de sección, como secciones de interfaz y bloques de funciones, para mantener legibles las respuestas. La configuración en ejecución difiere de la configuración de inicio guardada para el reinicio. Los cambios viven en memoria de ejecución hasta que se escriben. Las auditorías comparan el estado en ejecución con el estado previsto del registro de cambios. Los secretos aparecen enmascarados en las salidas modernas, aunque las exportaciones sin procesar siguen la política de manejo.

`show ip interface` añade detalles de dirección por interfaz, máscara, helpers y direccionamiento secundario más allá de la forma breve. `show arp` y las vistas de vecinos IPv6 enumeran asignaciones resueltas de capa 3 a capa 2 en dispositivos enrutados, la contraparte del router frente a las tablas MAC de los switches. La configuración de direcciones helper explica el DHCP entre subredes cuando funcionan los relés. Cada comando expande una faceta que el resumen breve demostró necesaria en lugar de reemplazarlo.

### Evidencia de identidad, tablas de conmutación y versión

`show version` informa el modelo de hardware, la versión y el nombre de imagen de software, el registro de configuración, el tiempo de actividad, el motivo del último reinicio y los números de serie. La evidencia de versión determina qué funciones y sintaxis de comandos aplican. El tiempo de actividad distingue la inestabilidad crónica de un dispositivo reiniciado hace cinco minutos. Los códigos de motivo del último reinicio, como fallo de energía o recarga por usuario, orientan la siguiente pregunta. Los resúmenes de licencia y memoria en plataformas mayores completan la imagen de identidad. Fotografiar la etiqueta frontal junto con pegar la salida de `show version` cierra de forma permanente las discusiones de identidad.

`show mac address-table` enumera las direcciones MAC aprendidas con asignaciones de VLAN y puerto, más las entradas estáticas. Las entradas dinámicas caducan con el tiempo. Las entradas estáticas persisten por diseño. Las direcciones seguras aparecen ligadas a puertos cuando aplica seguridad de puerto. La resolución de problemas usa la tabla para demostrar dónde habló por última vez un dispositivo silencioso y qué VLAN le pertenece. La ausencia de entrada para un dispositivo activo apunta a patrones de tráfico, desbordamiento de tabla o un apagado por seguridad de puerto. La guía de ingeniería rige cualquier acción de borrado, porque limpiar tablas provoca tormentas controladas de inundación en switches ocupados.

`show vlan brief` resume las VLAN, su estado y los puertos miembros en modo acceso. La verificación de enlaces troncales usa `show interfaces trunk` bajo dirección de ingeniería. El estado de spanning tree aparece mediante resúmenes de `show spanning-tree` cuando bucles o puertos bloqueados confunden los síntomas. La disciplina de nivel inicial es constante: ejecute el comando de solo lectura indicado por el ingeniero, pegue la salida relevante completa, no cambie nada e indique la hora y el nombre de host del dispositivo junto a la evidencia. El dominio de los comandos show convierte a los ingenieros remotos en aliados en lugar de dictadores frustrados.

## Cómo funciona en la práctica

Recopile las cinco lecturas estándar de un switch de laboratorio mediante una sesión de consola o Secure Shell. Los encabezados de salida se muestran como formas de texto para práctica de tickets.

```
Lab evidence session
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-configuration interface gigabitethernet1/0/24
```

La salida de versión confirma modelo, línea de software y tiempo de actividad antes de interpretar. El resumen breve de interfaces localiza puertos caídos. Los vecinos demuestran los pares físicos. La tabla de rutas explica la alcanzabilidad de subredes en este dispositivo. La ubicación en la tabla MAC demuestra la VLAN y el puerto para un host conocido. La sección de configuración en ejecución de la interfaz demuestra direccionamiento, modo de switchport y estado shutdown del puerto sospechoso. Cinco comandos, cinco hechos independientes. Combinados, suelen acorralar la falla antes de contemplar cualquier cambio de configuración.

| Comando | Pregunta que responde | Campos clave | Uso inmediato |
| --- | --- | --- | --- |
| show version | Qué dispositivo y software es | Modelo, imagen, uptime, motivo de reinicio | Comprobaciones de identidad y funciones |
| show ip interface brief | Qué interfaces están activas | Dirección, estado, protocolo | Localización de puerto caído |
| show cdp neighbors | Quién está conectado físicamente | Dispositivo, puerto local, puerto remoto | Prueba de parcheo |
| show ip route | Hacia dónde va el tráfico después | Prefijo, siguiente salto, códigos | Diagnóstico de subred faltante |
| show mac address-table | Dónde se aprendieron los hosts | MAC, VLAN, puerto, tipo | Ubicación obsoleta o VLAN errónea |
| show running-configuration | Qué está configurado ahora | Secciones de interfaz y funciones | Auditoría de cambios |

## Errores comunes

- Interpretar un puerto caído sin comprobar el estado administrativo en la salida breve.
- Confiar en etiquetas de cables por encima de la evidencia de vecinos.
- Leer el orden de impresión de rutas en lugar de la lógica de coincidencia de prefijo más largo.
- Confundir la configuración en ejecución con la configuración de inicio guardada.
- Limpiar tablas o cambiar ajustes sin dirección de ingeniería.

## Enfoque del examen

- `show ip interface brief` es el primer resumen de salud de puertos.
- Los vecinos CDP demuestran adyacencia física en capa 2.
- `show ip route` usa códigos más lógica de coincidencia de prefijo más largo.
- `show version` fija el contexto de modelo, software y tiempo de actividad.
- Las tablas MAC vinculan hosts a VLAN y puerto.

## Resumen

- Los comandos show de solo lectura son una recopilación segura de evidencia.
- Los resúmenes breves habilitan el paso hacia detalles más profundos de interfaz.
- La evidencia de vecinos audita las afirmaciones sobre cableado físico.
- Las secciones en ejecución auditan una interfaz a la vez.
- Pegue la salida con el nombre de host y la marca de tiempo en los tickets.
