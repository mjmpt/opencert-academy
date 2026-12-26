---
id: ccst-l-5.3b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: es
title: Lectura de la salida de ping y traceroute como evidencia
summary: Interpretar estadísticas de ping, valores de tiempo de vida, asteriscos de traceroute y comportamiento de saltos para localizar fallas
  y distinguir filtrado de falla.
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
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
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
Dos técnicos observan el mismo traceroute. Uno declara muerto el tercer salto porque después aparecen asteriscos. El otro abre con éxito la aplicación de destino una hora más tarde. Ambos se sienten seguros. La lectura de la salida resuelve la discusión: las sondas de traceroute expiraron en routers intermedios que pueden descartar mensajes de diagnóstico mientras reenvían tráfico real hacia adelante. Las estadísticas de ping enseñan la misma lección desde el lado opuesto. Los tiempos de ida y vuelta, los porcentajes de pérdida y los valores de tiempo de vida forman oraciones de evidencia. La credibilidad diagnóstica de nivel inicial proviene de leer esas oraciones con precisión en lugar de reaccionar a líneas dramáticas aisladas.
:::

## Lo que necesita saber

### Anatomía de la salida de ping

Cada línea de respuesta en Windows informa bytes, tiempo y TTL. Bytes es el tamaño de la carga útil de eco, por defecto 32 bytes. Tiempo es la duración de ida y vuelta en milisegundos, con respuestas locales inferiores al milisegundo mostradas a veces como menos de un milisegundo en el texto. TTL es el valor restante de conteo de saltos transportado en el paquete de respuesta. Un valor de TTL cercano a 255 sugiere una misma subred o un origen cercano tras pocos decrementos. Un TTL cercano a 64 sugiere un valor inicial de host de 64 que atravesó varios routers. Las familias iniciales de TTL suelen agruparse alrededor de 64, 128 y 255 por tradición del sistema operativo, por lo que el TTL de respuesta da indicios de distancia y familia del par sin demostrar ninguna de las dos.

La salida de ping en Linux añade números de secuencia por respuesta, identificadores de secuencia ICMP y estadísticas finales que cubren transmitidos, recibidos, porcentaje de pérdida de paquetes y valores mínimo, promedio, máximo y variación tipo jitter en informes modernos de iputils. Pueden aparecer respuestas duplicadas en peculiaridades de medios compartidos cuando se repiten números de secuencia. Los mensajes de expiración de tiempo de vida en la salida de ruta revelan bucles de enrutamiento cuando los mismos saltos se repiten en ciclo. Los recuentos acotados con la opción de conteo mantienen los fragmentos pegados en tickets breves y comparables entre ejecuciones.

El porcentaje de pérdida requiere disciplina muestral. Un 100 por ciento de pérdida en cuatro sondas bajo una política de filtrado es evidencia débil. Una pérdida intermitente del 25 por ciento a lo largo de cien sondas durante una queja de voz es evidencia sólida. Registre recuento, tamaño de carga útil, intervalo, destino y ventana de tiempo junto a cada estadística. Las cargas útiles grandes prueban el comportamiento de fragmentación y el manejo de la unidad máxima de transmisión de la ruta, algo que los valores pequeños predeterminados nunca alcanzan. Hacer ping con tamaños variados pertenece a búsquedas de MTU dirigidas por ingeniería y no a rutinas de primera respuesta.

### Mecánica de traceroute y asteriscos

Traceroute envía sondas con valores crecientes de TTL o límite de saltos. El primer router decrementa el TTL a cero, descarta la sonda y devuelve ICMP tiempo excedido con su dirección. `tracert` en Windows envía por defecto sondas de estilo eco ICMP. `traceroute` en Linux usa por defecto sondas UDP hacia puertos altos y acepta modos de eco ICMP mediante opción. Cada ronda registra hasta tres tiempos de sonda por salto. El destino responde con respuesta de eco o puerto inalcanzable según el tipo de sonda, finalizando el trazado. Las direcciones de salto son interfaces de router que eligieron responder, a menudo la interfaz de entrada que mira hacia quien sondea.

Los asteriscos significan que no llegó respuesta dentro del tiempo de espera para esa ronda de sondas. Las causas incluyen filtrado o limitación de tasa ICMP en un router, rutas de retorno asimétricas cuyas respuestas mueren en otro lugar, túneles que ocultan saltos interiores, anycast y balanceo de carga que reparten sondas entre rutas paralelas, y falla genuina de reenvío. Los asteriscos en saltos intermedios seguidos de saltos que responden más allá demuestran que el reenvío continúa después del salto silencioso para esas sondas. El silencio que comienza en un salto y persiste hasta el final localiza un corte cerca de ese límite, sujeto a un filtrado en el lado de destino que puede imitar el patrón.

Los núcleos MPLS y de proveedores a menudo ocultan saltos interiores porque los routers del núcleo reenvían tráfico conmutado por etiquetas sin exponer comportamiento ICMP salto a salto a las sondas de clientes. El trazado entonces salta del borde del cliente al borde lejano en un paso aparente. Las rutas paralelas con balanceo de carga pueden intercalar direcciones distintas en el mismo número de salto entre rondas de sondas. Las técnicas de traceroute estilo Paris mantienen constantes los identificadores de flujo para sostener las sondas en una sola ruta. La interpretación de nivel inicial anota la variabilidad de ruta en lugar de confiar en un único trazado mezclado.

### Localización de fallas y respeto por los filtros

Combine anillos con trazados. El fallo del ping a la puerta de enlace más la muerte del trazado en el salto uno señala el acceso local. El fallo del ping remoto con el trazado respondiendo hasta un salto de borde de proveedor señala la ruta más allá de ese borde o un filtrado en el lado lejano. El destino respondiendo en el trazado mientras falla el ping por nombre señala al DNS tras el éxito del enrutamiento. El fallo de la aplicación con finalización completa del trazado señala puertos, servicios, certificados o identidad después de que la alcanzabilidad IP basta para eco y mensajes de salto. Cada combinación reduce la lista de responsables a límites de dispositivos nombrados.

La doctrina de firewall exige humildad. El eco ICMP suele recibir baja prioridad o política de descarte en los bordes porque los escaneos abusan de él. Los mensajes de tiempo excedido pueden limitarse en tasa para proteger los planos de control. Un trazado a través de un núcleo silencioso hacia un destino que responde es clima normal de internet. A la inversa, un trazado perfecto hacia un host con un puerto de aplicación cerrado demuestra enrutamiento mientras el servicio sigue roto. El éxito de la capa de eco y el éxito de la aplicación son afirmaciones separadas que requieren pruebas separadas, idealmente una conexión real al puerto real.

La redacción del ticket debe citar la evidencia en oraciones. El trazado llegó al borde del proveedor en el salto 6 y luego silencio hasta agotar espera. Las respuestas de eco de la puerta de enlace promediaron 2 ms sin pérdida en 50 sondas. El nombre de destino se resolvió a la dirección esperada desde el resolvedor de la oficina. El puerto de la aplicación permaneció sin respuesta desde dos hosts de prueba. Tales oraciones permiten que el siguiente ingeniero actúe sin repetir toda la mañana. Las afirmaciones dramáticas de una sola línea desperdician visitas. Los resúmenes medidos ganan confianza entre organizaciones.

## Cómo funciona en la práctica

Ejecute anillos de ping acotados y un trazado de Windows hacia un servidor remoto. Lea los indicios de TTL y el comportamiento de los saltos línea por línea.

```
Pruebas limitadas en Windows
ping -n 20 192.168.20.1
ping -n 20 10.30.5.25
tracert -d 10.30.5.25

Pruebas limitadas en Linux
ping -c 20 192.168.20.1
traceroute 10.30.5.25
```

Las muestras de veinte sondas ofrecen un contexto de pérdida que cuatro sondas no pueden dar. Los valores de TTL de la puerta de enlace cercanos a la familia inicial sugieren origen local. Las respuestas remotas llegan con valores de TTL decrementados que demuestran rutas de retorno enrutadas. Los saltos del trazado enumeran routers que responden hasta el destino o un límite silencioso. Los asteriscos antes de un destino que responde se registran como comportamiento de salto filtrado en lugar de muerte. La oración del ticket nombra el último salto que respondió, los tamaños de muestra y la prueba de aplicación que sigue.

| Característica de salida | Qué demuestra | Qué no demuestra | Redacción segura en el ticket |
| --- | --- | --- | --- |
| Valor TTL de respuesta | Retorno enrutado con saltos restantes | Familia exacta de dispositivo por sí sola | TTL 117 en respuestas sugiere retorno enrutado |
| Porcentaje de pérdida | Tasa de fallo de eco en la muestra | Tasa de fallo de la aplicación | 20 sondas, 0 respuestas en la ventana horaria |
| Salto con asteriscos y luego respuestas | Silencio de diagnóstico en ese salto | Muerte del reenvío en ese salto | Salto silencioso, la ruta continuó más allá |
| Silencio de trazado hasta el final | Corte o filtrado más allá del último salto | Identidad de un único router culpable | El último salto que respondió fue el número 6 |
| Finalización completa del trazado | Existe ruta IP al destino | Puerto de servicio abierto | Enrutamiento demostrado, prueba de servicio aparte |

### Interpretar un salto intermedio sin respuesta

Los asteriscos indican que no hubo respuestas a las sondas, no que se haya observado directamente que el router dejó de reenviar el tráfico de los usuarios. Si responde un salto posterior, esas sondas atravesaron el punto silencioso y llegaron lo bastante lejos como para alcanzar ese dispositivo. Por lo tanto, no hay fundamento para concluir que el salto está inactivo. La respuesta de retorno puede seguir otra ruta, y un proveedor también puede suprimir mensajes de diagnóstico mientras reenvía el tráfico normal. El resultado exacto del rastreo aporta evidencia sobre las sondas y sus respuestas, pero no es un mapa completo de la ruta de cada paquete.

Compare el resultado con un rastreo acotado desde una ubicación conocida como válida o en otro momento, si el ticket apunta a un cambio. Especifique claramente el destino, el modo de sondeo y el intervalo. Si el destino responde y el servicio real funciona, los asteriscos intermedios pueden deberse a una política normal. Si fallan tanto el destino como el servicio después de un límite constante, derive el origen, el destino, el protocolo y la hora pertinentes al equipo responsable de esa ruta. No señale un router específico como causa a menos que los registros o una prueba controlada respalden esa conclusión.

Las estadísticas de ping también requieren contexto sobre la muestra. Cuatro sondas con una interrupción dan una perspectiva aproximada; no demuestran una pérdida persistente. Si se informa de un problema en una sesión de voz o interactiva, ejecute una prueba acotada durante un intervalo útil y registre la cantidad de paquetes, el destino, la hora y la pérdida. Distinga entre la accesibilidad de eco, el comportamiento de las sondas de ruta y la disponibilidad de la aplicación. Así, el siguiente técnico puede probar la capa que aún genera dudas en vez de repetir un rastreo llamativo, pero ambiguo.

:::predict Un rastreo desde la oficina muestra respuestas hasta el salto 4, tres asteriscos en el salto 5 y una respuesta del salto 6; los usuarios aún pueden abrir el servicio de destino. ¿Qué demuestra el rastreo?
Demuestra que las sondas llegaron a un salto que respondió después del salto silencioso, así que no está demostrado que el salto 5 haya dejado de reenviar tráfico. El router puede filtrar o limitar la velocidad de las respuestas time-exceeded, o las sondas pueden seguir rutas distintas. Registre el patrón de saltos y verifique por separado el servicio real antes de atribuir una falla.
:::

:::warning Errores comunes
- Declarar muerto un salto intermedio con asteriscos cuando saltos posteriores responden.
- Citar la pérdida de tres sondas como una tasa medida de interrupción.
- Tratar el TTL de respuesta como un contador preciso de saltos sin conocer el valor inicial.
- Afirmar la salud de la aplicación solo a partir del éxito del eco.
- Culpar a un router de proveedor por el silencio final sin pruebas desde el lado lejano.
:::

:::exam-lens Enfoque del examen
- Las respuestas de ping incluyen tamaño, tiempo y TTL por eco.
- Las estadísticas necesitan contexto de recuento y ventana temporal.
- Traceroute incrementa el TTL para exponer saltos.
- Los asteriscos significan sondas sin respuesta, no muerte comprobada.
- Los núcleos MPLS y los filtros ocultan legítimamente respuestas de diagnóstico.
:::

## Resumen

- Combine anillos, trazados y pruebas de servicio como un único argumento.
- El último salto que responde es la unidad de localización.
- La prueba de eco y la prueba de aplicación permanecen separadas.
- El tamaño de muestra convierte impresiones en tasas.
- Las oraciones con evidencia reemplazan afirmaciones dramáticas.
