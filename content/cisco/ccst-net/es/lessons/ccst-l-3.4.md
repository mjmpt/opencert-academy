---
id: ccst-l-3.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.4
lang: es
title: Configuración y comprobación de la conectividad en sistemas operativos cliente
summary: Demuestre cómo configurar y comprobar la conectividad de red en Windows, Linux, macOS, Android e iOS mediante utilidades cotidianas y
  ajustes inalámbricos.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
Un lote de bienvenida llega con un portátil Windows, una estación de trabajo Linux, un Mac prestado por diseño, un teléfono Android y un iPhone para pruebas. Cada dispositivo debe unirse al Wi-Fi de la oficina, obtener una dirección por DHCP, resolver el nombre del servidor de archivos y demostrar accesibilidad antes de cerrar el ticket de entrega. Las pantallas de configuración difieren enormemente. La lógica es idéntica en todas partes: unirse a la red correcta, obtener una dirección, confirmar la puerta de enlace, confirmar DNS, confirmar el destino. La competencia de nivel inicial consiste en guiar cualquiera de estos sistemas por las mismas cinco comprobaciones sin buscar menús idénticos.
:::

## Lo que necesita saber

### Las cinco comprobaciones que nunca cambian

La primera comprobación es la asociación o el enlace. En redes cableadas, la luz de enlace y la velocidad negociada demuestran la ruta del cable. En Wi-Fi, el cliente debe asociarse con el identificador de conjunto de servicios previsto y autenticarse. La segunda comprobación es el direccionamiento. DHCP debe proporcionar una dirección IPv4, máscara, puerta de enlace y servidor DNS, o un perfil administrado debe suministrar ajustes equivalentes. Una dirección alternativa 169.254 en Windows indica falla de DHCP incluso cuando la asociación tuvo éxito. La tercera comprobación es la accesibilidad de la puerta de enlace, normalmente mediante un ping a la dirección de la puerta de enlace predeterminada.

La cuarta comprobación es la resolución de nombres. Haga ping al destino por nombre. El éxito por dirección con falla por nombre aísla el problema en DNS. La quinta comprobación es la accesibilidad del destino por el puerto de servicio real, como abrir una página web interna o un recurso compartido de archivos por nombre. Las utilidades del sistema operativo difieren, pero cada una expone datos de dirección, datos de puerta de enlace, datos de resolución y herramientas de prueba. Los técnicos que memorizan resultados en lugar de rutas de menú se mueven entre plataformas sin fricción.

Los ajustes de cliente inalámbrico merecen atención temprana. La preferencia de banda, la rotación de direcciones privadas en teléfonos, las reglas de conexión automática de VPN y los certificados caducados imitan fallas de red. Un teléfono conectado a la red oculta equivocada con señal fuerte supera a la red correcta con señal débil en la lógica del cliente bajo algunos valores predeterminados. Nombrar la red conectada en el ticket evita horas de conjeturas del lado del servidor. Fotografíe la pantalla de Wi-Fi cuando un usuario no pueda describir el estado en términos de red.

### Utilidades de Windows, Linux y macOS

Windows expone los datos de dirección mediante Configuración, las vistas de red del Panel de control y el comando `ipconfig`. `ipconfig` muestra direcciones IPv4 e IPv6, máscaras, puertas de enlace y servidores DNS en forma compacta. `ipconfig /all` añade estado DHCP, tiempos de concesión, dirección MAC y detalles del adaptador. `ping` prueba la accesibilidad por eco. `tracert` revela saltos enrutados. `nslookup` consulta directamente un servidor DNS elegido. `netsh wlan show interfaces` informa la red Wi-Fi conectada, banda, canal, señal y tasas de recepción o transmisión, que es la forma más rápida de confirmar que el portátil se unió a la red prevista a una tasa razonable.

Linux expone los mismos hechos mediante la familia de comandos `ip`. `ip address show` lista interfaces, direcciones y estado del enlace. `ip route show` lista rutas predeterminadas y conectadas. `ip neighbor show` lista direcciones de capa de enlace resueltas. `ping` envía solicitudes de eco ICMP con control de conteo. `resolvectl status` en sistemas basados en systemd muestra servidores DNS por interfaz, cachés y dominios aprendidos. Los administradores gráficos de red reflejan estos datos en paneles de configuración. La salida de comandos pertenece a los tickets porque las capturas de pantalla de paneles son más difíciles de comparar entre visitas.

macOS ubica el estado de red en Ajustes del Sistema y en los paneles de preferencias de Red, con las funciones integradas de cada interfaz, incluidas Wi-Fi, Ethernet, VPN y adaptadores de bases. Las herramientas de terminal incluyen `ifconfig` para detalle de interfaz, `route -n get default` para la puerta de enlace predeterminada, `ping` para pruebas de eco y los comandos `scutil` además de `networksetup` para inspección más profunda. Mantener pulsada la tecla Option al abrir el menú Wi-Fi revela canal, banda y tasas negociadas en versiones compatibles. Los nombres de plataforma cambian. Las cinco comprobaciones siguen siendo la lista de verificación.

### Comprobaciones de cliente en Android e iOS

Android muestra el nombre de la red Wi-Fi conectada, detalle de intensidad de señal, banda de frecuencia, velocidad de enlace y las asignaciones de dirección IP, puerta de enlace, prefijo y DNS en la vista de detalles de red para la conexión guardada. El modo avión, el respaldo de datos móviles, los perfiles VPN y los ajustes de DNS privado por aplicación pueden redirigir el tráfico fuera de la ruta de la oficina. Probar con los datos móviles deshabilitados temporalmente demuestra si la propia ruta Wi-Fi de la oficina funciona. Las reglas de ahorro de batería que pausan la red en segundo plano explican retrasos de correo que desaparecen mientras la pantalla del teléfono permanece encendida.

iOS muestra la red conectada, el comportamiento de Asistencia para Wi-Fi, la rotación de dirección Wi-Fi privada y detalles relacionados con la puerta de enlace en un diseño menos expuesto que los sistemas de escritorio. Las vistas de ajustes confirman la conexión, mientras que una página de autoprueba en la red local demuestra accesibilidad desde el dispositivo. Las direcciones privadas rotatorias son funciones normales de privacidad y deben distinguirse de las fallas. Una red corporativa que autentica por dirección de hardware debe tener en cuenta la rotación o usar en su lugar acceso basado en certificados. Nombrar correctamente la función termina con muchos escalados falsos.

La secuencia de soporte permanece constante en sistemas móviles. Confirme el nombre de la red. Deshabilite las rutas de respaldo para una prueba. Lea la dirección y la puerta de enlace asignadas. Alcance un host de prueba local por dirección. Alcáncelo por nombre. Pruebe la aplicación real. Registre banda y señal donde estén disponibles. Las sucursales heredan la misma disciplina: una falla que sigue a un teléfono es un problema de perfil de cliente, mientras que una falla que afecta a todos los teléfonos en una sala es un problema de WLAN o puerta de enlace.

## Cómo funciona en la práctica

Ejecute las cinco comprobaciones en Windows primero y luego refléjelas en Linux. Las trazas de paquetes son innecesarias cuando todas las pruebas de dirección, puerta de enlace, resolución y destino pasan.

```
Windows
ipconfig /all
ping 192.168.20.1
ping fileserver
netsh wlan show interfaces

Linux
ip address show
ip route show
ping -c 4 192.168.20.1
ping -c 4 fileserver
ip -s link show
```

La salida de `ipconfig` en Windows nombra el adaptador, el estado DHCP, la dirección, la máscara, la puerta de enlace y DNS. Una dirección 169.254 detendría la secuencia en la segunda comprobación. En Linux, `ip route` muestra la ruta predeterminada a través de la misma puerta de enlace. Las respuestas desde la dirección de la puerta de enlace demuestran las comprobaciones uno a tres. Un ping exitoso por nombre añade la cuarta comprobación porque la resolución se completó. Las estadísticas de enlace de Linux exponen contadores de errores que apuntan a problemas de cableado o radio cuando aumentan. Ahora existen los mismos cinco veredictos en dos plataformas con dos vocabularios.

| Plataforma | Vista de dirección | Vista de puerta de enlace | Prueba de nombre |
| --- | --- | --- | --- |
| Windows | `ipconfig` y `ipconfig /all` | Mostrada por adaptador | `ping` nombre, `nslookup` |
| Linux | `ip address show` | `ip route show default` | `ping` nombre, `resolvectl status` |
| macOS | Ajustes de Red, `ifconfig` | `route get default` | `ping` nombre, consultas en Terminal |
| Android | Detalles de red Wi-Fi | Campos de vista de detalles | Navegador o app ping por nombre |
| iOS | Ajustes y detalles de Wi-Fi | Prueba con página local | Navegador por nombre local |

:::predict Una laptop con Windows tiene una dirección y una puerta de enlace válidas. El ping por dirección IP funciona, pero falla al hacer ping con el nombre del servidor de archivos. ¿Qué comprobación debería hacerse a continuación?
Compara el servidor DNS configurado y realiza una consulta de nombres, porque la prueba por IP que tuvo éxito ya demuestra que hay conectividad hasta el destino.
:::

:::warning Errores comunes
- Probar primero por nombre y declarar que DNS está roto cuando la asociación nunca se completó.
- Confiar en el respaldo de datos móviles como prueba de que el Wi-Fi de la oficina funciona.
- Ignorar la rotación de direcciones privadas y los datos de banda en teléfonos modernos.
- Aceptar una dirección 169.254 como direccionamiento asignado.
- Guardar capturas de pantalla sin nombre de red, dirección o texto de puerta de enlace.
:::

:::exam-lens Enfoque del examen
- Cinco comprobaciones: unión, dirección, puerta de enlace, resolución, destino.
- `ipconfig /all` añade evidencia de concesión DHCP en Windows.
- `ip address` e `ip route` reflejan los mismos hechos en Linux.
- Deshabilite las rutas de respaldo para una prueba móvil limpia.
- Registre nombre de red, banda, velocidad, dirección, puerta de enlace y DNS.
:::

## Resumen

- Las plataformas difieren en menús y coinciden en lógica.
- La evidencia de dirección separa fallas DHCP de fallas de enrutamiento.
- Las pruebas de nombre aíslan fallas del resolvedor tras el éxito de IP.
- Los detalles inalámbricos evitan confusiones con la red equivocada.
- Una prueba cableada exitosa sigue superando a la especulación inalámbrica.
