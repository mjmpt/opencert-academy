---
id: az700-l-core-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: es
title: Diagnosticar y supervisar el estado de la red de Azure
summary: Elige los diagnósticos de Network Watcher, Connection Monitor y network insights según el alcance y la duración del problema de red.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
  title: Azure Network Watcher overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides a suite of tools to monitor, diagnose, view metrics
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
  title: Azure Monitor Network Insights (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - It also provides access to network monitoring capabilities like Connection monitor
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
El equipo de una plataforma minorista recibe informes de que las máquinas virtuales de pago en una región no logran conectarse de forma intermitente a un punto de conexión de pagos. La mesa de ayuda tiene capturas de pantalla de un indicador verde del estado de las máquinas virtuales, pero no cuenta con pruebas sobre la pérdida de paquetes, la selección de rutas ni el componente de red responsable. El responsable de operaciones solicita un diagnóstico repetible y una vista de supervisión que permita detectar el próximo incidente.
:::

## Lo que debes saber

### Distinguir los diagnósticos puntuales de la supervisión continua

Azure Network Watcher proporciona capacidades de diagnóstico y supervisión de redes para recursos de redes virtuales de Azure. Sus herramientas responden preguntas específicas sobre un flujo o una interfaz determinados. Azure Monitor recopila y presenta telemetría operativa, mientras que network insights muestra el estado de los recursos, la conectividad y el contexto del tráfico en Azure Portal. En el examen debes seleccionar la herramienta que corresponda al síntoma, sin tratar todas las hojas de supervisión como si fueran intercambiables.

IP flow verify evalúa la decisión de un NSG para una interfaz y una tupla de paquetes especificadas, incluidos el origen, el destino, el protocolo y los puertos. Puede indicar la regla que produjo la decisión. No puede demostrar que la aplicación de destino esté escuchando ni que un dispositivo de firewall permita el flujo. El diagnóstico Next hop resuelve el destino de ruta que Azure usará para llegar a un destino desde una interfaz de máquina virtual. Úsalo para distinguir una ruta hacia Internet, una puerta de enlace, una NVA o un destino inalcanzable.

Connection troubleshoot prueba la conectividad desde una máquina virtual de Azure hasta un destino. Puede ayudar a identificar un fallo de conectividad en la ruta probada. Connection Monitor proporciona supervisión continua entre puntos de conexión configurados e informa medidas como la pérdida de paquetes y la latencia. Es la mejor opción cuando el requisito es observar una conexión a lo largo del tiempo y detectar degradación, en lugar de ejecutar un único diagnóstico al recibir un ticket.

Packet capture registra el tráfico de red para realizar un análisis más profundo de los protocolos cuando los diagnósticos más sencillos no explican un fallo. Puede generar datos confidenciales, así que limita el alcance, la duración y el acceso a las capturas según el procedimiento de incidentes de la organización. Un registro de flujo proporciona metadatos sobre los flujos de red para su análisis posterior y la detección de tendencias. No es una captura de paquetes y no contiene cargas útiles de aplicaciones.

### Usar network insights para obtener contexto de los recursos

Network insights reúne vistas de recursos de red y de su conectividad o información de tráfico. Una vista de topología puede ayudar a un operador a comprender las relaciones entre recursos y regiones. Es una ayuda operativa, no sustituye la comprobación de las rutas efectivas ni de la directiva de seguridad. Si una visualización sugiere una ruta, confirma la ruta y la directiva en los recursos que realmente reenvían o filtran los paquetes.

El estado de la red, las métricas de los recursos, los resultados de diagnóstico y los registros abarcan distintos horizontes temporales. Una señal de estado puede informar sobre una condición de la plataforma o del recurso. Una métrica puede mostrar un cambio en el rendimiento o el comportamiento de las conexiones. Una herramienta de diagnóstico prueba un flujo especificado. Un registro almacena eventos o metadatos de flujo a lo largo del tiempo. Correlaciona las marcas de tiempo y los identificadores de recursos antes de sacar conclusiones a partir de varias vistas.

Azure Monitor for Networks y Network Watcher se complementan. Network Watcher ofrece diagnósticos de red específicos y supervisión de conexiones. Azure Monitor proporciona análisis y alertas más amplios de métricas y registros. Network insights puede ofrecer visualizaciones a nivel de recurso. Elige la señal más directa para el incidente y luego usa la supervisión centralizada para detectar recurrencias y alertar al equipo responsable.

### Crear una secuencia de diagnóstico útil

Cuando corresponda, comienza con una tupla de cinco elementos precisa: dirección de origen, puerto de origen, dirección de destino, puerto de destino y protocolo. Determina si interviene la resolución de nombres probando la dirección de destino resuelta. Comprueba la ruta efectiva de la interfaz de origen. Si la ruta es correcta, prueba las reglas de seguridad. Si el paquete está permitido y tiene una ruta, inspecciona los registros del firewall o la NVA y luego el agente de escucha de destino. Comprueba también la ruta de retorno.

La calidad de un resultado de diagnóstico depende de sus datos de entrada. IP flow verify solo puede informar sobre una decisión de NSG para la interfaz y la dirección del flujo especificados. Una prueba a una dirección IP no prueba DNS. Un punto de conexión de Connection Monitor que use un nombre de host puede incluir la resolución de nombres, según su configuración y el comportamiento del agente. Registra si el destino era una dirección IP o un nombre de dominio completo para que las comparaciones futuras sean válidas.

## Cómo funciona en la práctica

La máquina virtual de pago 10.70.2.8 se conecta a una API de pagos en 198.51.100.40 por el puerto TCP 443. Primero, el operador confirma que la aplicación resolvió la dirección de punto de conexión esperada. En Network Watcher, el ingeniero ejecuta IP flow verify en la NIC de la máquina virtual con dirección de salida, protocolo TCP, dirección local 10.70.2.8, puerto local 51000, dirección remota 198.51.100.40 y puerto remoto 443. Si la herramienta identifica una denegación del NSG, el equipo revisa la regla indicada y su prioridad antes de cambiar la directiva.

A continuación, el operador usa Next hop para 198.51.100.40. Si indica un dispositivo virtual, el equipo comprueba la ruta y los registros de la NVA. Si indica Internet, el equipo comprueba el diseño de salida previsto y la directiva de tráfico saliente. Si el siguiente salto no es el esperado, inspecciona la tabla de rutas de la subred y las rutas efectivas antes de cambiar el NSG. Una regla de seguridad no puede corregir una ruta incorrecta.

Para observar la conexión de forma continua, el equipo crea una prueba de Connection Monitor desde máquinas virtuales representativas de la aplicación hasta el punto de conexión de pagos. Esta registra la accesibilidad y el rendimiento a lo largo del tiempo. El equipo elige una frecuencia de prueba y un umbral de alerta según su objetivo de servicio y luego dirige las alertas al grupo de guardia. Una prueba puntual exitosa y breve no debe cerrar un incidente si el fallo informado es intermitente.

Un registro de incidente útil incluye el origen de la prueba, el destino, el protocolo, el puerto, el intervalo de tiempo, el resultado de la ruta, el resultado del NSG, el gráfico de supervisión y cualquier referencia a registros de la NVA. Esta evidencia permite que otro ingeniero reproduzca el diagnóstico. También permite distinguir un fallo de la ruta de red de una interrupción del servicio de pagos o de un cambio de DNS.

| Herramienta o vista | Pregunta principal | Evidencia típica |
| --- | --- | --- |
| IP flow verify | ¿Una regla del NSG permitió o denegó este flujo? | Decisión y regla coincidente |
| Next hop | ¿A dónde dirige Azure este destino? | Tipo y dirección del siguiente salto seleccionado |
| Connection troubleshoot | ¿Puede este origen llegar ahora al destino especificado? | Evaluación de conectividad e indicios del problema |
| Connection Monitor | ¿Se mantiene en buen estado la conectividad a lo largo del tiempo? | Accesibilidad, latencia, pérdida de paquetes y vista de la ruta |
| Network insights | ¿Qué contexto de recursos y topología ayuda a explicar el problema? | Vista de recursos, topología y puntos de entrada a diagnósticos |
| Packet capture | ¿Qué paquetes hay en la interfaz seleccionada? | Captura a nivel de protocolo para análisis con alcance limitado |

:::predict La máquina virtual de caja informa fallos intermitentes en TCP 443. IP flow verify permite la tupla de salida especificada y Next hop selecciona el dispositivo virtual esperado. ¿Qué evidencia debería recopilar el equipo a continuación para distinguir un problema transitorio de ruta de una interrupción de la aplicación?
Ejecute Connection Monitor desde máquinas virtuales de caja representativas hacia el punto de conexión de pagos durante un período de observación útil, y correlacione los resultados de conectividad, latencia y pérdida de paquetes con los registros del dispositivo y las marcas de tiempo de la aplicación. La decisión permitida de NSG y la ruta esperada acotan la pregunta pendiente, pero ninguna demuestra que el dispositivo haya reenviado el flujo ni que el servicio de escucha de pagos haya respondido. Un único resultado correcto de Connection troubleshoot tampoco descarta una pérdida intermitente. Mantenga constantes el punto de conexión y el protocolo de prueba, registre si se usa un nombre de host o una dirección, y compare el mismo intervalo en los registros de supervisión y del servicio. Si la supervisión muestra una ruta estable mientras continúan los errores de la aplicación, el responsable de la aplicación puede investigar el servicio de escucha o el estado de sus dependencias. Si la degradación coincide con eventos del dispositivo, el equipo de redes tendrá un problema de ruta concreto que investigar.
:::

:::warning Errores comunes
- Usar IP flow verify para demostrar el estado integral de la aplicación. Informa sobre una decisión de regla de seguridad, no sobre el estado del agente de escucha.
- Ejecutar Next hop cuando el problema es una denegación del NSG. Informa sobre el enrutamiento, no evalúa reglas.
- Usar una única prueba de Connection troubleshoot para un problema intermitente. Configura una supervisión continua para observar repetidamente.
- Tratar una visualización de topología como prueba de la ruta seleccionada. Confirma las rutas efectivas en la interfaz de origen.
- Confundir los registros de flujo con la captura de paquetes. Los registros de flujo son metadatos y no muestran las cargas útiles de las aplicaciones.
- Comparar datos de supervisión de distintos intervalos o destinos. Alinea el punto de conexión, el protocolo y la marca de tiempo antes de correlacionarlos.
:::

:::exam-lens Enfoque del examen
- Asocia IP flow verify con preguntas sobre permitir o denegar tráfico mediante NSG.
- Asocia Next hop con preguntas sobre selección de rutas.
- Distingue las pruebas puntuales de Connection troubleshoot de las pruebas continuas de Connection Monitor.
- Usa network insights para obtener contexto de topología y recursos, y luego verifica directamente la ruta y la directiva.
- Selecciona packet capture cuando necesites evidencia a nivel de protocolo y controla el alcance de la captura.
:::

## Resumen

- Las herramientas de Network Watcher examinan preguntas específicas sobre conectividad y enrutamiento.
- Connection Monitor está diseñado para supervisar continuamente puntos de conexión.
- Network insights proporciona contexto de recursos y topología para los operadores.
- Las métricas, los registros de flujo, los diagnósticos y las capturas de paquetes representan distintos tipos de evidencia.
- Una investigación reproducible registra los puntos de conexión, el protocolo, la hora, la ruta y los hallazgos de seguridad.
