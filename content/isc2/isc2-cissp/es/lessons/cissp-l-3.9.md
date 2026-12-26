---
id: cissp-l-3.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.9
lang: es
title: Diseñar controles de seguridad de sitios e instalaciones
summary: Controles para armarios de cableado, salas de servidores, almacenamiento de soportes y de evidencias, áreas restringidas, suministros
  y energía, climatización y entorno, y prevención, detección y extinción de incendios.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/physical_access_control
  title: Physical access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - physical access
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - security and privacy controls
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
Durante una auditoría anual, el auditor recorre la sede central de una empresa mediana y escribe tres hallazgos antes de la comida. El armario de cableado de la segunda planta está abierto con una cuña y se usa para guardar productos de limpieza. La sala de servidores se refrigera con un único equipo de climatización de oficina que falló dos veces el verano pasado. Y en la oficina de seguridad, la llave de la caja de evidencias cuelga de un gancho al lado, sin ningún registro de quién la ha abierto. El CISO debe responder a cada hallazgo con un diseño, un responsable y una fecha. Cada hallazgo es un fallo de un control de instalaciones concreto, y cada uno tiene una respuesta estándar.
:::

## Lo que necesita saber
### Armarios de cableado e instalaciones de distribución

Los armarios de cableado, los distribuidores intermedios y los distribuidores principales albergan conmutadores, paneles de parcheo y cableado de plantas enteras. Cualquiera con acceso puede interceptar el tráfico, conectar un dispositivo no autorizado o simplemente desconectar cables. Controles: puerta cerrada con control por tarjeta o llave, registro de accesos, una cámara en la puerta, ningún uso compartido como almacén y monitorización ambiental de la temperatura. La NIST SP 800-53 lo trata dentro del control de acceso físico y de la protección de las líneas de distribución y transmisión del sistema.

### Salas de servidores y centros de datos

- **Acceso**: tarjeta más un segundo factor, como un PIN o la biometría, con acceso limitado al personal nombrado.
- **Vestíbulos de control de acceso** (esclusas): dos puertas que no pueden estar abiertas a la vez, de modo que solo pasa una persona por autenticación. Evitan el **tailgating** y el **piggybacking** (entrada a rebufo).
- **Monitorización**: cámaras en las entradas y los pasillos, alarmas de puerta sostenida abierta y registros revisados con regularidad.
- **Construcción**: sin ventanas exteriores, con muros que van de suelo real a techo real, para que nadie pueda pasar por encima a través de un falso techo.
- **Cableado**: suelos elevados o bandejas aéreas, etiquetados y protegidos.

### Almacenamiento de soportes y de evidencias

El **almacenamiento de soportes** para cintas y discos de copia de seguridad necesita cajas fuertes o bóvedas cerradas y resistentes al fuego, un registro de accesos y la temperatura y humedad adecuadas al tipo de soporte. Las copias fuera de la sede necesitan la misma protección durante el transporte.

El **almacenamiento de evidencias** debe conservar la **cadena de custodia**: quién recogió cada elemento, cuándo, dónde se guardó y cada vez que se movió. Los controles son una sala o un armario cerrado con muy pocas personas con llave, una entrada de registro por cada elemento que entra y sale, bolsas y precintos con evidencia de manipulación, y separación del almacenamiento general. En el hallazgo de la auditoría, la llave al lado de la caja rompe la cadena de custodia, porque cualquiera podría haberla abierto.

### Áreas restringidas y de trabajo

Divide el edificio en zonas según su sensibilidad. Los visitantes se registran, reciben una tarjeta y van acompañados. Las tarjetas del personal abren solo las zonas que necesitan. Una política de escritorio limpio evita que queden papeles y soportes extraíbles sobre las mesas fuera del horario de trabajo. Las pantallas visibles al público usan filtros de privacidad.

### Suministros y energía

Conoce los nombres de los problemas de energía:

| Evento | Duración corta | Duración larga |
|---|---|---|
| Pérdida de energía | Fallo | Apagón |
| Tensión baja | Caída de tensión (sag) | Bajada de tensión (brownout) |
| Tensión alta | Pico (spike) | Sobretensión (surge) |

Controles: doble alimentación desde subestaciones separadas cuando sea posible, un **sistema de alimentación ininterrumpida (SAI o UPS)** para cubrir cortes breves y limpiar la energía, un **generador** con contratos de combustible para cortes largos, protección contra sobretensiones y pruebas periódicas con carga. El SAI se dimensiona para aguantar hasta que arranque el generador, no para varias horas.

### Climatización y entorno

Los equipos electrónicos necesitan temperatura y humedad controladas. El aire demasiado seco favorece las descargas estáticas; el aire demasiado húmedo provoca condensación y corrosión. Las directrices del sector, como las recomendaciones de ASHRAE para centros de datos, se usan habitualmente para fijar los rangos. Otros controles:

- Disposición de **pasillo caliente y pasillo frío** para que las tomas de aire de los equipos den al aire frío.
- **Presión positiva** en la sala, de modo que el aire sale cuando se abren las puertas y el polvo o el humo se quedan fuera.
- Unidades de refrigeración redundantes (N+1), para que un fallo no sobrecaliente la sala.
- **Detección de agua** bajo los suelos elevados y cerca de las unidades de refrigeración; sin tuberías de agua sobre los equipos.
- Anclajes sísmicos para los racks en zonas de terremotos.

### Prevención, detección y extinción de incendios

El fuego necesita calor, combustible y oxígeno, además de la reacción en cadena química. La extinción elimina uno de estos elementos.

**Prevención**: sin almacenamiento de materiales combustibles en las salas de equipos, buen orden y limpieza, gestión de cables y formación.

**Detección**: los detectores de humo **iónicos** reaccionan deprisa a los incendios con llama rápida; los **fotoeléctricos** reaccionan a los incendios lentos con humo; los detectores de calor reaccionan a una temperatura o a una velocidad de subida; los detectores de llama ven la luz infrarroja o ultravioleta. Los sistemas de detección muy temprana de humo muestrean el aire de forma continua en los centros de datos.

**Clases de fuego** (convenio de EE. UU.): A, combustibles ordinarios como papel y madera; B, líquidos y gases inflamables; C, equipos eléctricos con tensión; D, metales combustibles; K, aceites y grasas de cocina.

**Tipos de rociadores de agua**:

| Tipo | Cómo funciona | Uso adecuado |
|---|---|---|
| Tubería húmeda | Las tuberías siempre están llenas; cada cabezal se abre con el calor | Oficinas; es el más rápido, pero las fugas y los accidentes causan daños por agua |
| Tubería seca | Las tuberías contienen aire; el agua entra cuando se abre un cabezal | Zonas sin calefacción donde las tuberías podrían helarse |
| Preacción | Tuberías secas; el agua entra solo después de que se active un sistema de detección, y además debe abrirse un cabezal | Centros de datos y salas de informática; hacen falta dos eventos antes de que fluya el agua |
| Diluvio (deluge) | Todos los cabezales se abren a la vez | Zonas de alto riesgo, no salas de informática |

La **extinción por gas** con agentes limpios o gases inertes apaga el fuego sin daños por agua, lo que encaja en las salas de equipos. El halón ya no se produce porque daña la capa de ozono; los sistemas modernos de agentes limpios y de gas inerte lo sustituyeron. Las salas protegidas con gas necesitan alarmas y tiempo de evacuación antes de la descarga, porque algunos sistemas reducen el nivel de oxígeno.

## Cómo funciona en la práctica

### Responder a los tres hallazgos de la auditoría

```text
Hallazgo 1: armario de cableado abierto, usado como almacén
  Solución: retirar el almacenamiento, instalar lector de tarjeta y alarma de puerta, cámara
            en la puerta, revisión trimestral de accesos. Responsable: instalaciones + equipo
            de red. Plazo: 30 días.

Hallazgo 2: sala de servidores refrigerada por un único equipo de oficina
  Solución: dos unidades de refrigeración de precisión (N+1), sensores de temperatura y
            humedad con alertas al NOC, contención de pasillos caliente y frío.
            Responsable: instalaciones. Plazo: 90 días.

Hallazgo 3: llave de la caja de evidencias junto a la caja, sin registro
  Solución: llave en una caja fuerte custodiada por dos responsables nombrados, registro de
            evidencias para cada acceso, bolsas con evidencia de manipulación, revisión por
            el área legal. Responsable: oficina de seguridad. Plazo: 7 días.
```

### Elegir la protección contra incendios para la nueva sala de servidores

El equipo de instalaciones propone extender a la sala de servidores el sistema de tubería húmeda de la oficina. El CISO se opone: un cabezal dañado o un golpe accidental inundaría los racks. El diseño acordado es una detección muy temprana de humo, un sistema de gas de agente limpio para la sala y un sistema de rociadores de preacción como respaldo del código de edificación, de modo que el agua fluya solo cuando se producen a la vez la detección y el calor.

:::predict Evidencia: el armario de cableado está abierto, la refrigeración ha fallado dos veces y la llave de la sala de evidencias está sin registrar junto al casillero. ¿Qué acción correctiva debe programarse primero?
Asegure de inmediato el armario de cableado abierto: restrinja y registre el acceso, y retire los materiales almacenados que no correspondan. Al mismo tiempo, asigne responsables para las fallas repetidas de refrigeración y la llave de la sala de evidencias sin registrar, con conmutación por error supervisada y custodia controlada de la llave. Cada solicitud de trabajo debe indicar por separado el modo de falla, la evidencia de verificación, la persona responsable y la fecha límite.
:::

:::warning Errores comunes
- **Tratar los armarios de cableado como almacenes.** Transportan el tráfico de plantas enteras y necesitan el mismo cuidado que las pequeñas salas de servidores.
- **Confiar solo en el acceso por tarjeta.** Sin vestíbulo ni monitorización, una sola tarjeta permite entrar a varias personas.
- **Dimensionar un SAI para horas.** El SAI da el paso hasta el generador; el generador cubre los cortes largos.
- **Usar tubería húmeda en las salas de informática por defecto.** La preacción reduce los daños accidentales por agua.
- **Olvidar a las personas en las salas protegidas con gas.** La descarga necesita un aviso y tiempo de evacuación.
- **Romper la cadena de custodia con un control débil de llaves.** Un solo acceso sin registro puede inutilizar una evidencia.
:::

:::exam-lens Enfoque del examen
- Elija controles para armarios de cableado, salas de servidores, y almacenamiento de soportes y de evidencias.
- Nombre los problemas de energía según su duración y elija SAI, generador o protección contra sobretensiones.
- Explique las necesidades de climatización: temperatura, humedad, presión positiva, redundancia.
- Relacione las clases de fuego, los tipos de detector y los sistemas de extinción con cada situación.
- Prefiera los rociadores de preacción y los sistemas de agente limpio para las salas de informática.
:::

## Resumen

- Los armarios de cableado y las salas de servidores necesitan acceso limitado y registrado, y monitorización.
- Los vestíbulos evitan el tailgating; los muros de altura completa evitan la entrada por encima de los falsos techos.
- El almacenamiento de evidencias protege la cadena de custodia con registros, precintos y pocas personas con llave.
- El fallo y el apagón son pérdidas de energía; la bajada de tensión y la caída de tensión son tensión baja; el pico y la sobretensión son tensión alta.
- Mantenga la temperatura y la humedad en rango, con refrigeración redundante y presión positiva.
- Los rociadores de preacción necesitan dos eventos antes de que fluya el agua; los sistemas de gas evitan los daños por agua.
