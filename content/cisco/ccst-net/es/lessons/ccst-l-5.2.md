---
id: ccst-l-5.2
exam: ccst-net
lang: es
title: "Captura de paquetes con Wireshark"
summary: "Realizar una captura de paquetes con Wireshark, aplicar filtros de captura y de visualización, y guardar capturas en un archivo para su análisis."
---

## Escenario

Una sesión de escritorio remoto se entrecorta durante exactamente diez segundos cada hora. Las pérdidas de ping parecen aleatorias y cada reinicio parece ayudar hasta el siguiente ciclo. El personal de red sospecha retransmisiones y reinicios de conexión que los resúmenes ordinarios de ping ocultan. La evidencia decisiva vive un nivel más abajo, en las tramas reales. Wireshark registra el tráfico en vivo de una interfaz elegida, decodifica protocolos y guarda la sesión para su inspección. La habilidad de nivel inicial significa iniciar la captura correcta, reproducir la falla, detenerla limpiamente, guardar el archivo y anotar el host de captura, la interfaz, los filtros y la ventana de tiempo para que la evidencia siga siendo interpretable.

## Lo que necesita saber

### Filtros de captura frente a filtros de visualización

Un filtro de captura decide qué paquetes se registran en absoluto. Utiliza la sintaxis de Berkeley Packet Filter en las opciones de captura de Wireshark y se aplica antes del almacenamiento, reduciendo el tamaño del archivo y el ruido. Algunos ejemplos incluyen filtros por dirección de host como `host 192.168.20.25`, filtros por puerto como `port 443` y formas compuestas unidas por operadores `and` u `or`. Un filtro de captura demasiado amplio inunda una interfaz ocupada con tramas irrelevantes. Un filtro demasiado estrecho puede excluir por completo la conversación que falla. Elija según la falla: el host y el puerto del servicio suelen bastar.

Un filtro de visualización decide qué paquetes ya capturados se muestran después del hecho. Utiliza la sintaxis de visualización de Wireshark como `ip.addr`, `tcp.port`, `http.request`, `dns.flags.response` y operadores de comparación. Los filtros de visualización son reversibles y seguros para experimentar durante el análisis. Los filtros de captura son irreversibles una vez que una clase de paquete nunca se registró. Registre ambos textos de filtro en el ticket. Cuando la falla desaparece durante la captura, los filtros y la hora de inicio de la interfaz explican si la prueba llegó a cubrir la ruta afectada.

El modo promiscuo y la ubicación de captura determinan la integridad. Un puerto de switch normalmente entrega solo el tráfico destinado al host conectado más las difusiones. Capturar en un host de punto final muestra claramente las conversaciones de ese host. Capturar en un tap de red o en un puerto espejo del switch muestra los flujos elegidos de forma más amplia. La captura inalámbrica necesita soporte de modo monitor para tramas de gestión. Indique con honestidad el punto de captura en las notas. La ausencia de una clase de paquete en una captura de punto final demuestra poco sobre otros segmentos.

### Ejecución de una sesión de captura disciplinada

Seleccione la interfaz correcta en la pantalla de bienvenida o en las opciones de captura. El gráfico de interfaz muestra tasas de paquetes en vivo que ayudan a confirmar que el adaptador elegido transporta el tráfico de interés. Ingrese un filtro de captura cuando se conozca la clase de falla. Inicie la captura. Reproduzca la falla usando la acción original del usuario, idealmente con un asistente cronometrando el evento. Detenga la captura con prontitud después del éxito o del fallo. Las capturas largas en interfaces ocupadas crecen rápidamente y las normas de privacidad restringen la retención, por lo que ganan los archivos cortos y dirigidos.

Los paneles de lista de paquetes, detalles de paquetes y bytes de paquetes decodifican cada trama por capa de protocolo. La columna de protocolos en la lista de paquetes muestra los protocolos apilados para cada trama, como Ethernet, IP, TCP y TLS. Las estadísticas de conversaciones y puntos finales resumen hosts y flujos. Follow TCP stream reconstruye una conversación seleccionada para inspeccionar su contenido dentro de los límites de la política. Las vistas de objetos exportados recuperan archivos transferidos en protocolos en texto claro. Ninguna de esas vistas importa hasta que la captura realmente contenga la ventana de la falla.

La calidad de la reproducción decide el valor probatorio. Anote las horas de inicio y fin según el reloj de pared, el nombre del host, la interfaz, la dirección IP, el texto del filtro, el punto de captura y la acción exacta del usuario con marcas de tiempo. Sincronice los relojes antes de discutir sobre el orden entre dos capturas. Guarde con un nombre descriptivo que incluya fecha, hora y referencia de la falla. Almacene el archivo en la ubicación de evidencia aprobada, nunca en unidades personales no gestionadas. Las capturas de paquetes contienen datos de carga útil y credenciales en protocolos en texto claro, por lo que el manejo sigue la política de privacidad.

### Guardado, reapertura y lectura del archivo

Guarde las capturas en formato pcapng de forma predeterminada durante el trabajo interactivo, ya que conserva metadatos de interfaz y comentarios, o use pcap cuando las herramientas requieran el contenedor más antiguo. File y luego Save As registra la sesión para reabrirla más tarde sin una interfaz en vivo. Las opciones de búfer circular rotan los archivos de captura para observaciones largas con límites de tamaño. Las condiciones de parada por tiempo transcurrido o recuento de paquetes se adaptan a pruebas desatendidas. El archivo guardado es el entregable. Una captura de pantalla de paquetes detenidos sin el archivo subyacente no puede ser refiltrada por el siguiente analista.

Después de reabrir, los filtros de visualización encuentran retransmisiones, reinicios, confirmaciones duplicadas, respuestas DNS y tiempos de negociación. Los indicadores `tcp.analysis` marcan visualmente retransmisiones y actualizaciones de ventana. Expert information agrega los problemas de protocolo por gravedad. Las columnas de delta de tiempo exponen pausas entre solicitud y respuesta. Comparar una captura con falla frente a una captura de línea base saludable del mismo host elimina especulaciones sobre el ruido normal de fondo. Las líneas base saludables valen oro en el trabajo de soporte y son económicas de recopilar en períodos tranquilos.

tcpdump ofrece la misma disciplina desde la línea de comandos en Linux y sistemas similares. Una captura filtrada desde terminal escrita en un archivo, inspeccionada luego en Wireshark, se adapta a servidores sin interfaces gráficas. Las opciones de comando seleccionan interfaz, recuento, límites de tamaño de paquete y archivo de salida. Las normas de privacidad y permisos se aplican de forma idéntica. Ya sea gráfico o textual, el método es un solo método: interfaz correcta, filtro correcto, falla reproducida, detención limpia, archivo guardado y contexto documentado.

## Cómo funciona en la práctica

Capture la apertura fallida del recurso compartido desde un host Windows. Filtre en tiempo de captura hacia el host del servidor, reproduzca la acción de apertura, detenga y guarde la sesión.

```
Wireshark capture filter
host 192.168.20.25

Display filters used after saving
dns
tcp.port == 445
tcp.analysis.retransmission

Linux terminal capture equivalent
tcpdump -i eth0 -w share-test.pcap host 192.168.20.25
```

El filtro de host limita el registro a la conversación del servidor de archivos, manteniendo el archivo utilizable. Luego los filtros de visualización aíslan las búsquedas de nombres, el tráfico del servicio compartido en el puerto 445 y las retransmisiones dentro de un mismo conjunto de evidencia guardado. El equivalente de tcpdump produce un archivo que Wireshark puede abrir en cualquier lugar. Las notas de captura registran la interfaz, la hora de inicio, la acción del usuario y el nombre del archivo. Un analista posterior puede reabrir, refiltrar y verificar cada afirmación en lugar de confiar en un resumen verbal.

| Tipo de filtro o captura | Cuándo se aplica | Estilo de sintaxis | Riesgo |
| --- | --- | --- | --- |
| Filtro de captura | Antes de registrar | Formas BPF como host y port | Demasiado estrecho excluye la falla |
| Filtro de visualización | Después de la captura, en pantalla | Campos y operadores de Wireshark | Ninguno, totalmente reversible |
| Captura de punto final | En el host afectado | Ve flujos del host más difusiones | Pierde tráfico de otros segmentos |
| Captura en espejo o tap | SPAN de switch o tap de hardware | Ve flujos elegidos de forma amplia | Configurar el puerto requiere ayuda de ingeniería |

## Errores comunes

- Iniciar la captura después de que la falla ya ocurrió.
- Filtrar de forma tan estrecha que se excluye la conversación del host con fallas.
- Guardar solo una captura de pantalla en lugar del archivo de captura.
- Grabar durante horas en una interfaz ocupada sin rotación ni detenciones.
- Compartir archivos de captura fuera del manejo de evidencia aprobado.

## Enfoque del examen

- Los filtros de captura estilo BPF deciden el registro. Los filtros de visualización deciden lo que se ve.
- Seleccione la interfaz que transporta el tráfico de la falla.
- Reproduzca la acción original durante la ventana de captura.
- Guarde el archivo con el contexto documentado.
- tcpdump produce archivos portátiles para analizarlos luego en Wireshark.

## Resumen

- La calidad de la evidencia se define antes de que comience el análisis.
- La reproducibilidad supera al volumen de paquetes.
- El formato de archivo conserva metadatos para su reapertura.
- Las líneas base convierten las anomalías en desviaciones demostrables.
- El manejo de privacidad se aplica a cada captura.
