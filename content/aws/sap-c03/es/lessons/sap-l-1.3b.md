---
id: sap-l-1.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: es
title: 'Ubicación de datos y cargas híbridas: storage gateway, DataSync y operación en el borde'
summary: File Gateway mantiene velocidad local con durabilidad en S3 mediante caché. La programación y limitación de DataSync hacen utilizables
  los enlaces limitados para movimiento masivo. El procesamiento debe moverse hacia los datos, no los datos hacia el procesamiento. La ubicación
  en el borde intercambia elasticidad por latencia y autonomía. El tamaño de caché y el retardo de subida son las métricas de experiencia de usuario
  en diseños de gateway.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/storagegateway/latest/userguide/Welcome.html
  title: AWS Storage Gateway (AWS)
  checked: 2026-12-10
  expect:
  - storage gateway
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/Welcome.html
  title: Amazon FSx for Windows File Server (AWS)
  checked: 2026-12-10
  expect:
  - fsx for windows
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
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
Un archivo multimedia guarda 400 TB de video en instalaciones locales con un equipo local pequeño. Las personas editoras del estudio necesitan acceso rápido a archivos recientes, finanzas quiere el archivo protegido fuera del sitio, y una persona productora quiere procesar material nuevo con transcodificación en la nube. El enlace de red está ocupado durante el día y tranquilo de noche. Usted necesita decisiones de ubicación para datos existentes, datos nuevos y procesamiento que respeten tanto la velocidad de acceso como la capacidad del enlace.
:::

## Lo que necesita saber

### Storage Gateway para acceso local con durabilidad en la nube

AWS Storage Gateway conecta aplicaciones locales con almacenamiento de AWS mediante interfaces estándar de archivo, volumen y cinta. File gateway presenta recursos compartidos NFS o SMB respaldados por Amazon S3, guarda en caché local los archivos leídos con frecuencia y sube datos nuevos de forma asíncrona, lo que encaja en personas editoras que necesitan latencia local con durabilidad en la nube. Volume gateway presenta almacenamiento en bloques respaldado por snapshots en S3, en modo caché para datos de acceso frecuente o en modo almacenado donde la copia principal permanece local y los snapshots la protegen en la nube. Tape Gateway presenta una biblioteca de cintas virtual respaldada por clases de almacenamiento de Amazon S3 Glacier para políticas de retención de archivo que esperan un tratamiento estilo cinta.

El gateway es una decisión de caché y replicación, no capacidad mágica. El tamaño de la caché local determina cuánto dato de trabajo conserva velocidad local. El ancho de banda de subida y la programación determinan con qué rapidez llegan los datos nuevos a S3, y la subida asíncrona significa que la copia en la nube va detrás de la escritura local. Las aplicaciones deben probarse contra el comportamiento de latencia de los fallos de caché. Cuando la carga es un servidor de archivos Windows con necesidades de SMB e integración con Active Directory, Amazon FSx ofrece una ruta de archivos administrada que también se integra con servicios de AWS para copia a S3 y snapshots de FSx. Elegir entre estas opciones por protocolo, integración de identidad y requisito de durabilidad de datos es la habilidad de diseño que evalúa el examen.

### DataSync para movimiento programado y continuo de datos

AWS DataSync mueve datos entre almacenamiento local, Amazon S3, Amazon EFS y Amazon FSx, localmente, por internet o por Direct Connect. Gestiona programación, limitación de ancho de banda, comprobación de integridad y cifrado en tránsito, y puede sincronizar con una programación o de forma continua para conjuntos activos. Para el archivo multimedia, las noches son la ventana de transferencia: DataSync puede mover el material del día a S3 cuando el enlace está tranquilo, limitar para proteger el tráfico diurno y verificar objetos copiados para detectar una transferencia parcial en lugar de descubrirla durante una restauración.

La ubicación con DataSync se empareja con una regla clara de fuente de verdad. Si las personas editoras siguen escribiendo localmente mientras corre una sincronización, DataSync reconcilia archivos cambiados en la siguiente ejecución, pero las aplicaciones que necesitan consistencia inmediata entre sitios necesitan un diseño de sistema de archivos compartido, no un trabajo de sincronización. La gravedad de datos también importa: una vez que el archivo está en S3, el procesamiento en la nube como transcodificación y etiquetado con AI lee localmente en AWS y evita mover petabytes de vuelta por el enlace para procesarlos. El error caro es mover repetidamente datos grandes por un enlace limitado para un procesamiento que podría ocurrir junto a los datos en la nube.

### Operación en el borde cuando el procesamiento local debe continuar

Algunas cargas pertenecen al borde porque deben funcionar sin la WAN, porque los presupuestos de latencia son físicos o porque los datos se generan más rápido de lo que pueden enviarse. AWS Outposts ubica infraestructura de AWS y servicios administrados en su instalación, operados por AWS, para cargas que necesitan operación local con un plano de control en la nube. AWS Local Zones y Wavelength acercan la presencia de AWS a personas usuarias de borde metropolitano y de operador, lo que es una decisión de ubicación para aplicaciones sensibles a latencia y no una decisión de almacenamiento. Los dispositivos Snow, donde están disponibles, transportan físicamente conjuntos grandes de datos cuando la transferencia por red es impráctica, y la orientación actual de AWS dirige a clientes nuevos hacia DataSync para transferencias en línea y Data Transfer Terminal para transferencia física segura, así que la disponibilidad debe confirmarse antes de que un diseño dependa de un dispositivo.

Los diseños de borde aún necesitan disciplina de nube. Los sistemas locales necesitan parcheo, envío de registros cuando vuelve el enlace, copia local antes de la replicación, e identidad que pueda autenticar a personas operadoras durante una interrupción sin un viaje de ida y vuelta a la nube en cada acción. La capacidad en el borde es finita y se pide por anticipado, a diferencia de la elasticidad en la nube, así que el diseño indica qué se degrada primero cuando la demanda local supera la capacidad local. El examen espera esta honestidad: la ubicación en el borde compra latencia y autonomía al precio de gestión de capacidad y alcance operativo.

## Cómo funciona en la práctica

Coloque los recursos compartidos de edición en File Gateway con una caché dimensionada para los proyectos activos, y programe DataSync para la ventana de transferencia del archivo. El bloque de comandos enumera tareas de DataSync para poder auditar la programación de transferencia.

```bash
aws datasync list-tasks --region us-east-1
aws datasync describe-task --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Paso 1: clasifique los datos por patrón de acceso. Las ediciones activas permanecen locales mediante la caché del file gateway. Los proyectos completados pasan a S3 mediante ejecuciones programadas de DataSync. Los másteres fríos transicionan mediante reglas de ciclo de vida de S3 a clases de almacenamiento de acceso poco frecuente tras la ventana de retención.

Paso 2: dimensione la caché del gateway desde el conjunto de trabajo medido, no desde el tamaño total del archivo. Alarme sobre tasas de fallo de caché y retardo de subida, porque las personas editoras experimentan esos dos números como velocidad de aplicación.

Paso 3: ejecute la transcodificación en AWS junto a la copia en S3. Envíe de vuelta por el enlace solo derivados terminados, lo que protege el ancho de banda diurno y evita pagar coste de transferencia por datos intermedios.

Paso 4: pruebe los comportamientos ante fallos. Desconecte la WAN durante una sesión de edición y confirme que la edición local continúa. Restaure una carpeta de proyecto eliminada desde la copia en S3 y cronometre la operación. Confirme qué opera el equipo durante una interrupción y qué espera a la recuperación del enlace.

### Comparación

| Patrón | Úselo cuando | Límite clave por planificar |
| --- | --- | --- |
| Caché de File Gateway | Acceso local a archivos con durabilidad en S3 detrás | El tamaño de caché y el retardo de subida moldean la experiencia de usuario |
| Volume Gateway | La semántica de almacenamiento en bloques debe permanecer local | La protección con snapshots a la nube es asíncrona |
| DataSync programado | El movimiento masivo encaja en una ventana tranquila | Sin consistencia inmediata entre sitios |
| Procesamiento en la nube junto a S3 | Los datos grandes cruzarían el enlace repetidamente en caso contrario | El egress y el tráfico de retorno de derivados aún cuestan |
| Outposts o ubicación en el borde | La operación local debe sobrevivir a la pérdida WAN | Capacidad local finita pedida por anticipado |

### Revisión resuelta: coordinar el calendario de traslado con el conjunto de trabajo de edición

El archivo de 400 TB no tiene un único patrón de acceso. Los editores vuelven a abrir repetidamente un conjunto activo relativamente pequeño, mientras que los proyectos terminados necesitan protección externa duradera y el metraje nuevo requiere transcodificación intensiva en cómputo. Mide el conjunto de trabajo activo y los fallos de caché actuales antes de dimensionar la caché de File Gateway. Elegir el tamaño de la caché según el archivo completo sería un desperdicio, pero una caché demasiado pequeña haría esperar a los editores mientras se recuperan archivos. Programa el traslado masivo con DataSync para la ventana nocturna de baja actividad y revisa la finalización de la tarea y los errores de transferencia antes de marcar como completada la copia. Mantén la copia de S3 y su política de ciclo de vida como ruta de archivo duradera, y procesa el metraje nuevo junto a esa copia en AWS para que los archivos multimedia intermedios no crucen el enlace ocupado durante el día. Devuelve al estudio solo los derivados aprobados e incluye esa salida de datos en la estimación. Durante la validación, desconecta la WAN en un ensayo controlado y observa qué archivos en caché siguen disponibles. Luego restaura desde la copia en la nube un proyecto terminado que se haya eliminado. El ticket solo se cumple cuando hay evidencia del acceso local, la protección externa y el rendimiento de procesamiento.

:::predict Los editores del estudio informan fallos de caché en proyectos actuales mientras el enlace diurno está saturado, y el área de finanzas exige una copia externa del archivo de 400 TB. ¿Qué plan de ubicación y transferencia corresponde?
Mantén el conjunto de trabajo activo medido en una caché de File Gateway con el tamaño adecuado, programa el traslado masivo con DataSync a S3 durante la ventana nocturna de baja actividad y transcodifica junto a la copia de S3 en AWS. Verifica el comportamiento de los fallos de caché y el retraso de carga, la finalización de las tareas, la evidencia de restauración y el costo de devolver los derivados terminados.
:::

:::warning Errores comunes
- Suponer que un file gateway hace síncrona la copia en la nube, cuando las subidas y el comportamiento de caché son asíncronos.
- Programar transferencias masivas en horario laboral por un enlace ocupado sin limitación.
- Mover datos sin procesar a la nube para procesarlos y luego devolver intermedios, en lugar de procesar junto a los datos.
- Diseñar operación en el borde sin comportamiento local de autenticación, parcheo ni registro para periodos de interrupción.
- Pedir dispositivos de transferencia física sin confirmar la disponibilidad actual para clientes nuevos.
:::

:::exam-lens Enfoque del examen
- Asigne el tipo de gateway a las necesidades de protocolo y durabilidad, y dimensione cachés desde el conjunto de trabajo.
- Use programaciones y limitación de DataSync para respetar enlaces limitados y verificar transferencias.
- Coloque el procesamiento junto a la copia de datos más grande para evitar movimiento repetido por la WAN.
- Indique explícitamente capacidad en el borde, orden de degradación y comportamiento ante interrupciones.
- Confirme la disponibilidad actual antes de depender de dispositivos de transferencia física.
:::

## Resumen

- File Gateway mantiene velocidad local con durabilidad en S3 mediante caché.
- La programación y limitación de DataSync hacen utilizables los enlaces limitados para movimiento masivo.
- El procesamiento debe moverse hacia los datos, no los datos hacia el procesamiento.
- La ubicación en el borde intercambia elasticidad por latencia y autonomía.
- El tamaño de caché y el retardo de subida son las métricas de experiencia de usuario en diseños de gateway.
