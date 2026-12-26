---
id: ccst-l-5.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: es
title: Comandos de diagnóstico e interpretación de resultados
summary: Ejecutar ping, ipconfig o ip, tracert o traceroute y nslookup e interpretar resultados, incluida la influencia del firewall sobre ICMP.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
  title: tracert (Windows Commands)
  checked: 2026-12-09
  expect:
  - tracert
  - Internet Control Message Protocol (ICMP) Echo Request
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Un ticket dice que la intranet está caída desde una oficina. El navegador muestra un error de nombre, un colega insiste en que ayer el servidor respondía bien al ping y nadie registró qué dirección recibió el ping. Cuatro comandos pequeños terminan la confusión en minutos cuando se ejecutan en secuencia. ipconfig o ip revela el direccionamiento local. ping prueba la alcanzabilidad por eco en anillos crecientes. tracert revela los saltos enrutados. nslookup interroga directamente al DNS. La política del firewall está detrás de cada silencio, porque el eco ICMP puede filtrarse mientras los servicios reales pasan. La disciplina de interpretación decide si el resultado de un comando informa o induce a error.
:::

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
Secuencia de pruebas en Windows
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Secuencia de comprobación de direcciones en Linux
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

### Rastrear una falla de DNS en una oficina

Empiece por identificar la estación exacta, el adaptador afectado y el nombre indicado en el ticket. Un comando de direcciones puede mostrar si la estación tiene una dirección, un prefijo, una puerta de enlace predeterminada y un servidor DNS en la interfaz en uso. Si hay varios adaptadores activos, registre cada uno por separado y revise la selección de ruta. Una dirección correcta en un adaptador de base que no se usa no explica el tráfico que sale por Wi-Fi o por una VPN. Corregir una dirección basándose en la salida del adaptador equivocado puede provocar una segunda falla.

La respuesta de la puerta de enlace acota el problema: el direccionamiento local y una parte de la ruta local funcionan. No demuestra que se pueda acceder al servidor de resolución ni que este devuelva el registro correcto. La respuesta inesperada de `nslookup` es una pista más directa. Registre el encabezado del servidor y la respuesta, compare el servidor de resolución configurado con otro aprobado y conocido como válido, y luego revise las respuestas en caché y las anulaciones locales. Vaciar la caché puede servir como prueba controlada, pero no es una solución duradera si el servidor sigue devolviendo datos incorrectos. No edite los archivos hosts ni la configuración DNS hasta identificar el origen de la discrepancia.

Una vez corregida la resolución de nombres, pruebe el servicio real con el nombre y el puerto previstos. Que ping funcione no sustituye una conexión de aplicación, porque el tráfico de eco y el servicio usan protocolos y políticas distintos. Si la dirección funciona, pero el nombre no, continúe la investigación con DNS. Si el nombre resuelve a la dirección correcta, pero la aplicación sigue fallando, registre el resultado del servicio y derive el ticket al responsable del siguiente límite. Esta secuencia proporciona a cada equipo evidencia concreta, en lugar de una afirmación general de que la red no funciona.

:::predict Una oficina informa que `files.example.test` falla en un navegador. `ipconfig /all` muestra una dirección y una puerta de enlace, la puerta de enlace responde y `nslookup` contra el servidor de resolución configurado devuelve una dirección inesperada. ¿Qué debe verificar a continuación el técnico?
Compare la respuesta del servidor de resolución configurado con la de un servidor autorizado o conocido como válido y aprobado, registre el servidor que respondió y el resultado exacto, y revise la caché de resolución del host y las anulaciones del archivo hosts antes de cambiar la configuración. Que la puerta de enlace responda confirma el acceso IP local, no que los datos DNS sean correctos. Pruebe el servicio real solo después de entender el resultado del nombre.
:::

```oca-lab
{
  "id": "ccst-net-dns-diagnostic-sequence",
  "type": "branch",
  "title": "Resolver la falla del nombre antes de probar el servicio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La estación de la oficina llega a su puerta de enlace, pero `nslookup` para `files.example.test` devuelve una dirección inesperada del servidor de resolución configurado. ¿Qué debe revisar el técnico antes de editar el host?",
      "choices": [
        {
          "label": "Vacíe la caché y cambie de inmediato la dirección de la estación.",
          "verdict": "avoid",
          "outcome": "El cambio puede ocultar el síntoma por poco tiempo y dejar intacta la respuesta incorrecta del servidor de resolución.",
          "explain": "Vaciar la caché es una prueba controlada, no un diagnóstico. Confirme los datos del servidor de resolución, la caché y el archivo hosts antes de modificar la configuración de direcciones o nombres."
        },
        {
          "label": "Compare el servidor de resolución configurado con una respuesta aprobada y conocida como válida, y revise la caché local o las anulaciones del archivo hosts.",
          "verdict": "best",
          "outcome": "El técnico puede determinar si el resultado inesperado proviene de los datos DNS o de una anulación local antes de cambiar la configuración.",
          "explain": "Que la puerta de enlace sea accesible no demuestra que DNS funcione correctamente. Registre el servidor que respondió y el resultado, y luego compare el registro y las capas locales de resolución antes de aplicar un cambio.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Ahora el nombre resuelve a la dirección aprobada, pero el navegador aún no puede abrir el sitio. ¿Qué comprobación permite aislar mejor la capa restante?",
      "choices": [
        {
          "label": "Pruebe la conexión al servicio real con el nombre y el puerto previstos, y registre el error y la hora.",
          "verdict": "best",
          "outcome": "El técnico puede entregar un resultado de la capa del servicio después de confirmar la resolución del nombre.",
          "explain": "Una vez resuelto el nombre a la dirección aprobada, la siguiente evidencia debe probar la ruta de la aplicación, en vez de repetir la comprobación del nombre o del eco."
        },
        {
          "label": "Repita ping hasta que el servidor responda al eco.",
          "verdict": "avoid",
          "outcome": "El equipo aún no sabe si el servicio de aplicación acepta la conexión requerida.",
          "explain": "ICMP echo es independiente del servicio web. Pruebe el servicio real con el nombre y el puerto previstos, y registre el resultado de la aplicación y la hora."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Hacer ping a un nombre primero y culpar al DNS cuando la asociación nunca funcionó.
- Tratar el silencio de ICMP filtrado como prueba de que el servidor está caído.
- Ignorar qué adaptador y ruta predeterminada utilizó realmente el host.
- Leer un salto de `tracert` como toda la verdad del enrutamiento.
- Vaciar cachés como solución sin consultar directamente al servidor.
:::

:::exam-lens Enfoque del examen
- Los comandos de dirección establecen el alcance antes de las pruebas de alcanzabilidad.
- Hacer ping en anillos localiza cortes entre éxitos.
- `tracert` revela saltos y puntos aproximados de corte.
- `nslookup` omite la caché y nombra al servidor que responde.
- Los firewalls filtran ICMP mientras los servicios aún pueden pasar.
:::

## Resumen

- La secuencia supera a la cantidad de herramientas en el diagnóstico.
- Los fallos en el anillo local permanecen locales en la interpretación.
- El silencio remoto necesita una prueba de servicio real junto a las pruebas de eco.
- La evidencia DNS debe nombrar el servidor y el tipo de registro.
- Pegue salidas de comandos acotadas en los tickets.
