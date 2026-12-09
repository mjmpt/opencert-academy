---
id: ccst-l-5.3
exam: ccst-net
lang: es
title: "Comandos de diagnóstico e interpretación de resultados"
summary: "Ejecutar ping, ipconfig o ip, tracert o traceroute y nslookup e interpretar resultados, incluida la influencia del firewall sobre ICMP."
---

## Escenario

Un ticket dice que la intranet está caída desde una oficina. El navegador muestra un error de nombre, un colega insiste en que ayer el servidor respondía bien al ping y nadie registró qué dirección recibió el ping. Cuatro comandos pequeños terminan la confusión en minutos cuando se ejecutan en secuencia. ipconfig o ip revela el direccionamiento local. ping prueba la alcanzabilidad por eco en anillos crecientes. tracert revela los saltos enrutados. nslookup interroga directamente al DNS. La política del firewall está detrás de cada silencio, porque el eco ICMP puede filtrarse mientras los servicios reales pasan. La disciplina de interpretación decide si el resultado de un comando informa o induce a error.

## Lo que necesita saber

### Primero los comandos de dirección: ipconfig e ip

`ipconfig` en Windows sin modificadores muestra las direcciones IPv4 e IPv6, las máscaras de subred y las puertas de enlace predeterminadas por adaptador. `ipconfig /all` añade el estado DHCP, la adquisición y el vencimiento de la concesión, los servidores DNS, la dirección MAC y el detalle del sufijo específico de la conexión. `ip address show` en Linux enumera las interfaces con el estado de enlace, las direcciones, las longitudes de prefijo y los indicadores. `ip route show` revela las rutas conectadas y la ruta predeterminada con su puerta de enlace y métrica. Las vistas de Terminal en macOS `route` e `ifconfig` reflejan los mismos hechos. La evidencia de direcciones debe preceder a la teoría de alcanzabilidad porque la mayoría de los anillos de la secuencia de prueba dependen de ella.

Lea cuidadosamente el texto de estado del enlace. Un estado de interfaz down o dormant invalida todas las pruebas superiores en ese adaptador. Un indicador de portadora DOWN en Linux sugiere una falla de cable o de asociación inalámbrica. El mensaje media disconnected en Windows transmite el mismo significado. Una dirección 169.254 demuestra asociación sin éxito de DHCP. Las advertencias de dirección duplicada en los registros de eventos explican direcciones que desaparecen bajo las reglas de conflicto. Corrija los datos del adaptador local antes de trasladar la falla a servidores o proveedores.

Múltiples adaptadores multiplican las trampas. Una laptop con Wi-Fi, Ethernet, Ethernet de base de acoplamiento y adaptadores virtuales VPN contiene varias direcciones y posiblemente varias rutas predeterminadas con métricas. El tráfico sigue la ruta con mejor métrica, que puede viajar por la VPN de forma inesperada. Registrar los datos por adaptador y las rutas activas evita discutir sobre la salida de la interfaz equivocada. La sesión de comandos pertenece literalmente al ticket cuando la falla es sutil.

### Comandos de eco y ruta: ping y tracert

Ping envía solicitudes de eco ICMP e informa respuestas, tiempo en milisegundos, valores de tiempo de vida y estadísticas de pérdida. El ping de Windows envía por defecto cuatro ecos con una carga útil de 32 bytes. El ping de Linux se ejecuta hasta que se detiene, a menos que un recuento lo limite, y la forma `-c` con recuento aparece en los ejemplos de tickets porque la salida acotada se pega limpiamente. Pruebe en anillos: primero la puerta de enlace, luego un host en la misma subred, después una dirección remota por número y luego el host remoto por nombre. Cada éxito despeja un alcance mayor. Cada fallo localiza el corte en el segmento entre el último éxito y el primer fallo.

`tracert` en Windows y `traceroute` en Linux descubren saltos enrutados enviando sondas con valores crecientes de tiempo de vida. Cada router que expira una sonda devuelve un mensaje ICMP de tiempo excedido revelando su dirección. Los asteriscos significan que no llegó respuesta antes del tiempo de espera, lo que puede reflejar filtrado, limitación de tasa, rutas de retorno asimétricas o pérdida real. El último salto que responde antes del silencio marca el corte aproximado. Las rutas pueden diferir según la dirección, por lo que un traceroute desde el lado lejano suele contar la historia más clara. Los núcleos MPLS de proveedores pueden ocultar saltos por completo.

La influencia del firewall persigue a ambas herramientas. Muchos firewalls descartan o limitan la tasa de mensajes de eco ICMP y de tiempo excedido mientras permiten servicios TCP. Un ping silencioso junto con una página HTTPS que funciona suele significar filtrado de eco, no muerte de la red. A la inversa, un ping perfecto con una aplicación rota apunta a una falla de puerto, servicio, DNS, certificado o autenticación por encima de la capa de eco. Ping demuestra manejo de ICMP más alcanzabilidad IP para ese protocolo. Nunca demuestra por sí solo la salud de la aplicación.

### Consulta de nombres: nslookup y lógica del resolvedor

`nslookup` consulta directamente a un servidor DNS e informa el servidor que responde más los registros devueltos. Omite el comportamiento de la caché local del resolvedor, lo que lo hace decisivo cuando las cachés mienten. Consulte registros A para IPv4, registros AAAA para IPv6, registros MX para enrutamiento de correo y consultas inversas tipo PTR disponibles en cada implementación. Compare el servidor DNS utilizado por defecto por `nslookup` frente al servidor configurado en la salida de `ipconfig /all`. Una respuesta de un resolvedor no autorizado u obsoleto explica los fallos del navegador mientras las consultas directas al servidor correcto tienen éxito.

Las cachés del resolvedor del sistema operativo añaden una segunda capa. En Windows, `ipconfig /displaydns` muestra respuestas en caché con sus valores de tiempo de vida. Vaciar la caché es una prueba, nunca una cura permanente, porque los datos autoritativos incorrectos regresan en la siguiente consulta. Los archivos hosts anulan al DNS en todas las plataformas y siguen siendo una fuente frecuente de bromas y fallas heredadas. Las reglas de sufijos de búsqueda pueden reescribir nombres cortos en nombres completamente calificados de forma inesperada. Cada capa se prueba preguntando directamente a la capa siguiente.

Los tipos de registro apuntan a los síntomas. El fallo repetido de nombre para un host mientras otros nombres se resuelven apunta a ese registro o a los datos de su zona. Que fallen todos los nombres apunta a la configuración del resolvedor, la alcanzabilidad DNS local o la ruta de red hacia el resolvedor. Las respuestas con direcciones erróneas apuntan a controles contra envenenamiento de caché, ediciones en el archivo hosts o errores de datos en el servidor. El ticket debe pegar la sesión exacta de `nslookup`, incluido el encabezado del servidor. El análisis futuro depende de saber qué servidor respondió.

## Cómo funciona en la práctica

Ejecute la secuencia en anillos crecientes desde un escritorio Windows hacia un servidor de sucursal y luego repita la vista de direcciones en Linux para comparar.

```
Windows ring sequence
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Linux address ring
ip address show
ping -c 4 192.168.20.1
```

Los anillos avanzan con éxito hacia afuera hasta que falla un límite. La vista de direcciones verifica el direccionamiento. Las respuestas de la puerta de enlace y de la misma subred verifican la entrega local. El silencio de la dirección remota combinado con `tracert` deteniéndose en un salto nombrado localiza el enrutamiento. El fallo por nombre después del éxito por dirección aísla el DNS, confirmado por el encabezado del servidor en `nslookup`. El eco filtrado por el firewall sigue siendo la explicación alternativa para el silencio remoto, por lo que la prueba final es la conexión real del servicio por dirección o por nombre en el navegador. El orden de comandos convierte cuatro herramientas en un único árbol de decisión.

| Comando | Capa o servicio probado | Éxito decisivo | Lectura errónea clásica |
| --- | --- | --- | --- |
| ipconfig o ip address | Asignación de direcciones | Dirección, máscara y puerta de enlace válidas | Aceptar 169.254 como normal |
| ping puerta de enlace | Enlace local y primer salto | Respuestas en milisegundos | Tomar el éxito local como prueba de internet |
| ping por dirección | Alcanzabilidad IP | Respuestas de extremo a extremo | Confundir eco filtrado con equipo caído |
| tracert | Saltos de ruta enrutada | Lista de saltos hasta el destino | Tomar asteriscos por un router muerto |
| nslookup | Datos del servidor DNS | Respuesta con encabezado del servidor | Asumir que la caché equivale al servidor |

## Errores comunes

- Hacer ping a un nombre primero y culpar al DNS cuando la asociación nunca funcionó.
- Tratar el silencio de ICMP filtrado como prueba de que el servidor está caído.
- Ignorar qué adaptador y ruta predeterminada utilizó realmente el host.
- Leer un salto de `tracert` como toda la verdad del enrutamiento.
- Vaciar cachés como solución sin consultar directamente al servidor.

## Enfoque del examen

- Los comandos de dirección establecen el alcance antes de las pruebas de alcanzabilidad.
- Hacer ping en anillos localiza cortes entre éxitos.
- `tracert` revela saltos y puntos aproximados de corte.
- `nslookup` omite la caché y nombra al servidor que responde.
- Los firewalls filtran ICMP mientras los servicios aún pueden pasar.

## Resumen

- La secuencia supera a la cantidad de herramientas en el diagnóstico.
- Los fallos en el anillo local permanecen locales en la interpretación.
- El silencio remoto necesita una prueba de servicio real junto a las pruebas de eco.
- La evidencia DNS debe nombrar el servidor y el tipo de registro.
- Pegue salidas de comandos acotadas en los tickets.
