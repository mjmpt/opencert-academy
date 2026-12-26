---
id: ccst-l-3.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.3
lang: es
title: Dispositivos finales en la red
summary: Describa los dispositivos finales, incluidos dispositivos IoT, computadoras, dispositivos móviles, teléfonos IP, impresoras y servidores,
  según su función y necesidades de soporte.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Un ticket de instalaciones enumera un lector de tarjetas que dejó de informar, una impresora que desapareció de la cola de impresión, un teléfono sin tono de marcado y un servidor con un disco dañado. Cuatro dispositivos, un armario de switches, cuatro rutas de soporte diferentes. Las computadoras navegan y procesan. Los teléfonos transportan voz. Las impresoras aceptan trabajos. Los servidores alojan servicios compartidos. Los dispositivos de Internet de las cosas detectan e informan con interfaces mínimas. Nombrar el tipo de dispositivo final indica al técnico qué credenciales, protocolos y repuestos aplican. Adivinar desperdicia la visita porque una impresora no puede reiniciarse mediante una sesión de navegador que nunca tuvo.
:::

## Lo que necesita saber

### Dispositivos finales de usuario: computadoras y dispositivos móviles

Las computadoras de escritorio y portátiles son dispositivos finales de propósito general. Ejecutan aplicaciones de usuario, almacenan datos de usuario bajo reglas de políticas y presentan la superficie de diagnóstico más completa: registros del sistema operativo, utilidades de red, cachés del navegador y herramientas de seguridad de punto final. Las computadoras administradas reciben parches, certificados y configuraciones desde sistemas centrales. Los dispositivos personales en la misma LAN suelen recibir acceso a la red con menos controles bajo políticas de traer su propio dispositivo. El esfuerzo de soporte escala según los derechos de administración. Un portátil administrado bloqueado y un portátil doméstico abierto exigen conversaciones distintas.

Los dispositivos móviles incluyen teléfonos y tabletas que se desplazan entre celdas Wi-Fi, cobertura celular y periféricos Bluetooth. Sus limitaciones son la batería, la conectividad intermitente, consolas de administración más pequeñas y reglas de energía del sistema operativo que pausan el tráfico en segundo plano. La inscripción en administración de dispositivos móviles suministra perfiles Wi-Fi, ajustes VPN, certificados y borrado remoto para datos corporativos. Un teléfono que alcanza el correo electrónico mediante datos celulares mientras falla en el Wi-Fi de la oficina ha demostrado la ruta al buzón y ha aislado la falla a la asociación WLAN, los certificados o la política local.

La variedad de periféricos complica ambas clases. Las estaciones de acoplamiento convierten un puerto del portátil en Ethernet, pantallas y dispositivos USB. Los auriculares operan por Bluetooth, audio USB o hardware de teléfono IP. Las impresoras y escáneres se conectan por red o por USB local. Cada periférico hereda la ruta de red del dispositivo final o falla de forma independiente de ella. Las notas del ticket deben nombrar el dispositivo exacto bajo prueba. La frase la red de la computadora está rota oculta si la falla afectó a Ethernet, Wi-Fi, emparejamiento Bluetooth o un controlador de la base.

### Dispositivos finales de infraestructura: servidores, impresoras y teléfonos

Los servidores prestan servicios compartidos: archivos compartidos, directorio, DNS, DHCP, aplicaciones web, bases de datos y servicios de impresión. Múltiples clientes dependen de cada servidor, por lo que las fallas de servidor se presentan como incidentes multiusuario. El soporte de servidores añade verificación de copias de seguridad, monitoreo de servicios, comprobación de recursos y ventanas de cambio. Un servidor que responde a ping pero falla en los inicios de sesión puede tener fallas de directorio, hora o aplicación en lugar de fallas de red. El diseño de redundancia decide si la caída de un servidor es una interrupción o un evento sin impacto.

Las impresoras de red son servidores especializados con un motor de impresión acoplado. Escuchan protocolos de impresión, retienen trabajos en cola, informan el estado del papel y del tóner y a menudo exponen una página web de administración. Las fallas de impresión se dividen en fallas de cola en las computadoras cliente, fallas del administrador de colas en servidores de impresión y fallas de dispositivo en la propia impresora. El direccionamiento estático o las reservas DHCP mantienen estables las ubicaciones de las impresoras para que los usuarios puedan encontrarlas tras los reinicios. Una impresora que cambia de dirección cada noche genera confusión recurrente que las reservas eliminan de forma permanente.

Los teléfonos IP son dispositivos finales de voz que se registran en un sistema de control de llamadas sobre la LAN o la WAN. Separan las VLAN de voz de los datos bajo teléfonos de escritorio, toman alimentación a través de Ethernet cuando es compatible y necesitan tratamiento de calidad de servicio para los flujos de voz. Un teléfono sin tono de marcado puede carecer de PoE, etiquetado VLAN, opciones DHCP para el descubrimiento del control de llamadas o credenciales de registro. Las fallas de un aparato permanecen locales en un escritorio. Las fallas del control de llamadas silencian pisos enteros. La clase de dispositivo final apunta a las primeras comprobaciones.

### IoT y dispositivos finales especializados

Los dispositivos de Internet de las cosas incluyen sensores, cámaras, lectores de tarjetas, termostatos, dispositivos médicos, controladores industriales, iluminación inteligente y electrodomésticos con interfaz de red. Muchos ejecutan software integrado con funciones limitadas, actualizaciones poco frecuentes, credenciales predeterminadas sin cambiar y protocolos anteriores a las expectativas modernas de seguridad. Su modelo de soporte prioriza el inventario: conocer la lista de dispositivos, direcciones, propietarios, rutas de actualización y ubicación en la red antes de que los incidentes obliguen a descubrirlos. Los dispositivos IoT no administrados en VLAN de usuarios representan un riesgo de seguridad además de un punto ciego de soporte.

Los dispositivos finales especializados sacrifican generalidad a cambio de idoneidad. Los terminales de pago protegen las rutas de datos de tarjetas, las impresoras de etiquetas sirven a almacenes, las cajas de punto de venta combinan funciones de computadora y periférico y los reproductores de cartelería digital reproducen contenido en bucle desde servidores. Los contratos de soporte del proveedor suelen regir estas clases. El personal de soporte técnico clasifica por impacto, preserva registros e involucra a los proveedores con modelos exactos de dispositivo y versiones de firmware. Fotografiar etiquetas y registrar números de serie ahorra visitas de retorno.

Cada dispositivo final necesita una identidad en la red: una dirección, un nombre cuando sea posible, un registro de puerto de switch o asociación inalámbrica y un propietario. Los sistemas de tickets que capturan esos campos convierten fallas repetidas en patrones. Una falla de impresora ligada a un puerto de switch implica cableado. La misma falla de impresora que se mueve con el dispositivo implica al dispositivo. Los registros de dispositivos finales convierten anécdotas en evidencia apta tanto para el razonamiento de escenarios del examen como para el escalado real con proveedores.

## Cómo funciona en la práctica

Elabore el inventario de los dispositivos finales de un switch desde una PC de administración en Windows mediante la caché ARP y luego relacione cada dirección con una clase de dispositivo mediante pruebas de servicio.

```
Inventario de vecinos en Windows
arp -a
ipconfig

Inventario de vecinos en Linux
ip neighbor show
ip address show

Posibles servicios según el comportamiento de los puertos
Página de administración en el puerto 443: posible impresora o teléfono
Puerto 22 abierto con banner: posible servidor o dispositivo IoT
Actividad en el puerto 5060 o 5061: posible sistema telefónico IP
```

La caché ARP o de vecinos enumera las direcciones que realmente han hablado en el enlace, incluidas impresoras y teléfonos que los usuarios olvidan mencionar. Una página de administración web en una impresora confirma su identidad más rápido que las etiquetas de activos en un armario oscuro. Los sistemas telefónicos se anuncian mediante tráfico de registro y ajustes dedicados de control de llamadas. Los servidores revelan sus funciones mediante nombres DNS y puertos de servicio abiertos. Primero inventariar, segundo reemplazar, tercero reconfigurar. La secuencia evita cambiar hardware sano por una falla de cableado.

| Clase de dispositivo final | Función principal | Superficie típica de soporte | Pista del alcance de falla |
| --- | --- | --- | --- |
| Computadora | Aplicaciones y datos de usuario | Registros y utilidades del SO | Un usuario o escritorio |
| Dispositivo móvil | Acceso portátil | Perfil MDM y estado de radio | Sigue a la persona |
| Servidor | Servicios compartidos | Estado del servicio y respaldos | Muchos usuarios a la vez |
| Impresora | Salida impresa | Cola, spooler, página del equipo | Fallan trabajos, funciona navegar |
| Teléfono IP | Llamadas de voz | Registro y VLAN | Tono de marcado y calidad |
| Dispositivo IoT | Detectar, controlar, informar | Consola de proveedor, inventario | Función acotada, horas raras |

:::predict Evidencia: llegan cuatro informes desde un mismo armario de comunicaciones: un lector de tarjetas dejó de informar, una impresora desapareció de la cola, un teléfono no tiene tono de marcado y un servidor informa de un disco averiado. ¿Debe tratar el técnico todos los casos como una sola caída de red?
No. Los síntomas corresponden a distintos tipos de dispositivos y vías de soporte. Comprueba la conectividad del lector de tarjetas y la vía de contacto con su responsable o proveedor; analiza por separado la cola o el servicio de impresión y la impresora; verifica la alimentación del teléfono y su conexión al servicio; y sigue el proceso de incidentes de almacenamiento del servidor. Averigua si hay usuarios afectados además de quienes usan estos dispositivos antes de declarar un fallo de red compartido. Registra la identidad, la dirección, la ubicación y el alcance de cada dispositivo.
:::

:::warning Errores comunes
- Tratar una impresora como una computadora pequeña con un inicio de sesión de propósito general.
- Ignorar el inventario IoT hasta que un dispositivo desconocido provoque un incidente.
- Depurar un teléfono de escritorio cuando el registro de control de llamadas falló en todo el edificio.
- Permitir que DHCP renumere impresoras cada noche en lugar de reservar direcciones.
- Probar la red sin nombrar qué clase de dispositivo final falló.
:::

:::exam-lens Enfoque del examen
- Las computadoras y móviles sirven a personas. Los servidores sirven a todos.
- Las impresoras presentan colas y páginas de administración. Los teléfonos presentan estado de registro.
- Los dispositivos IoT necesitan inventario, propietarios y rutas de actualización.
- Los registros de dispositivos finales vinculan dirección, puerto y propietario para fallas repetidas.
- El alcance de la falla revela la clase de dispositivo antes de sacar herramientas.
:::

## Resumen

- Nombre la clase de dispositivo final para elegir las primeras pruebas.
- El estado de administración determina la evidencia y los controles disponibles.
- Los servidores concentran el impacto. Las impresoras y teléfonos aíslan el impacto.
- El crecimiento de IoT convierte el inventario en un deber de seguridad.
- Las reservas de direcciones estabilizan impresoras y dispositivos especializados.
