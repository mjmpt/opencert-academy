---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: es
title: "Planificar una migración: el AWS CAF y las estrategias de migración"
summary: "Los beneficios de mudarse a AWS, las seis perspectivas del AWS CAF, las siete estrategias comunes de migración y los servicios que mueven servidores, bases de datos y grandes volúmenes de datos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plan de salida del centro de datos en 18 meses
Un hospital migra sistemas clínicos por fases. El equipo valida dependencias, selecciona una estrategia R por aplicación y prepara a las personas afectadas por el cambio.
:::

## Escenario

Un grupo hospitalario tiene 220 servidores en un centro de datos antiguo cuyo contrato termina dentro de 18 meses. Algunas aplicaciones son paquetes de proveedores con licencias anuales. Otras son aplicaciones Java propias sobre Linux. Un clúster de VMware ejecuta unas 60 máquinas virtuales pequeñas. Algunos sistemas no han tenido inicios de sesión desde hace años. El director de sistemas (CIO) pide un plan de migración que cubra personas, presupuesto y riesgo, no solo servidores, y quiere que cada aplicación quede clasificada en un grupo claro antes de que el comité directivo se reúna el próximo mes.

## Lo que necesita saber
### Por qué migrar

El examen pide que entienda los beneficios de mudarse a AWS, no solo la mecánica. AWS enumera beneficios de adoptar la nube, como menor riesgo para el negocio, mejor desempeño ambiental, social y de gobernanza (ESG), más ingresos y mayor eficiencia operativa. En el caso del hospital, el fin del contrato del centro de datos es el detonante, pero el caso de negocio es entregar más rápido nuevos servicios para pacientes, tener menos caídas y dedicar menos tiempo del personal al hardware.

### El AWS Cloud Adoption Framework (AWS CAF)

El **AWS CAF** organiza la guía de AWS para una transformación en la nube en **seis perspectivas**. Cada perspectiva agrupa capacidades y tiene sus propios interesados. Una migración que solo planifica el lado técnico suele estancarse por presupuesto, habilidades o gobernanza.

| Perspectiva | Interesados | Preocupación de ejemplo |
|---|---|---|
| **Negocio** | Director general, director financiero, dueños de negocio | Gasto en la nube vinculado a resultados de negocio |
| **Personas** | RRHH, jefes de equipo, personal | Formación, roles nuevos, cultura y gestión del cambio |
| **Gobernanza** | CIO, gestores de programas, responsables de riesgo | Cartera, presupuesto, seguimiento de beneficios, riesgo y cumplimiento |
| **Plataforma** | Arquitectos, ingenieros | Zona de aterrizaje (landing zone), red, entornos, patrones |
| **Seguridad** | CISO, equipo de seguridad | Identidad, detección, protección de datos, respuesta a incidentes |
| **Operaciones** | Equipos de operaciones y soporte | Monitoreo, gestión de incidentes, parches, capacidad |

Negocio, personas y gobernanza son las capacidades de negocio. Plataforma, seguridad y operaciones son las capacidades técnicas. El CAF también describe dominios de transformación (tecnología, procesos, organización y producto) y un conjunto de fases: visualizar, alinear, lanzar y escalar.

### Las siete estrategias de migración

AWS Prescriptive Guidance enumera siete estrategias comunes de migración, a menudo llamadas las 7 R. Elige una por aplicación después de evaluar su valor, su costo y su riesgo.

| Estrategia | Qué pasa | Esfuerzo típico |
|---|---|---|
| **Rehospedar** (lift and shift) | Mover el servidor tal como está a Amazon EC2 | Bajo; el camino más rápido |
| **Reubicar** | Mover un entorno VMware completo a VMware Cloud on AWS sin cambios en las VM | Bajo |
| **Replataformar** (lift and reshape) | Hacer cambios pequeños para usar un servicio administrado, como una base de datos en Amazon RDS | Medio |
| **Refactorizar** (re-architect) | Rediseñar la aplicación para usar funciones nativas de la nube, como sin servidor o contenedores | Alto; la mayor parte del beneficio llega a largo plazo |
| **Recomprar** (drop and shop) | Reemplazar la aplicación por un producto SaaS | Medio; la licencia y los datos se mueven |
| **Retener** (revisit) | Mantenerla donde está por ahora, a menudo por una dependencia o una inversión reciente | Ninguno por ahora |
| **Retirar** | Apagarla porque nadie la necesita | El más bajo; ahorra dinero de inmediato |

### Servicios que mueven cargas de trabajo y datos

- **AWS Transform MGN** (antes AWS Application Migration Service) realiza una replicación continua a nivel de bloque de los servidores de origen hacia AWS. Lanza instancias de prueba, las comprueba y después hace el cambio final (cutover). Es el servicio principal para rehospedar. El material de estudio antiguo usa el nombre anterior.
- **AWS Database Migration Service (AWS DMS)** mueve bases de datos con un tiempo fuera de servicio mínimo, entre motores iguales o distintos. El origen permanece en línea durante la mudanza.
- **AWS DataSync** copia datos de archivos por red desde almacenamiento local hacia servicios de almacenamiento de AWS, como Amazon S3 y Amazon EFS.

## Cómo funciona en la práctica


```text
Secuencia de migración hospitalaria en 4 oleadas:
- Oleada 1 (Retirar): validar dependencias, retención y aprobación de responsables para los 18 candidatos; retirar las cargas aprobadas
- Oleada 2 (Rehost + Relocate): AWS Transform MGN para 92 servidores Java; trasladar las 60 máquinas virtuales VMware solo si se confirma un destino de reubicación compatible
- Oleada 3 (Replatform + Repurchase): AWS DMS -> Amazon RDS para 24 bases PostgreSQL + correo y RR. HH. SaaS
- Oleada 4 (Refactor + Retain): modernizar la API de reservas después de la salida; conservar 6 sistemas de laboratorio vinculados a hardware
```


El líder de la migración hace un ejercicio de descubrimiento y ordena los 220 servidores en una hoja de cartera.

### Cambio final de un servidor rehospedado

Para cada servidor Java, el equipo instala el agente de replicación. AWS Transform MGN copia los discos de forma continua a un área de preparación en la cuenta de destino. El equipo lanza una instancia de prueba, revisa la aplicación y programa el cambio final en una ventana de cambios. En el cambio final, la replicación se pone al día, el equipo lanza la instancia definitiva, actualiza el DNS y mantiene el servidor de origen apagado pero intacto durante un periodo de reversión.

### Cubrir el lado de las personas

Usando la perspectiva de Personas, RRHH y los jefes de equipo planifican la formación del personal de operaciones antes de la oleada 2. La perspectiva de Gobernanza fija un presupuesto por oleada y un beneficio que seguir, como las horas ahorradas en parcheo. La perspectiva de Seguridad define la estructura de cuentas y los registros antes de que se mueva el primer servidor. Esto es lo que quería decir el CIO con "no solo servidores".

:::predict Prevé antes de comprobar: un clúster VMware de 60 máquinas virtuales se traslada a VMware Cloud on AWS sin cambiar el SO ni las aplicaciones. Un servidor MySQL autogestionado pasa a Amazon RDS sin cambiar código. ¿Qué estrategias R corresponden?
VMware Cloud on AWS corresponde a **Relocate**; pasar MySQL a Amazon RDS sin cambiar código corresponde a **Replatform**.
:::

:::warning Trampas de estrategia de migración
Rehost cambia ubicación con pocos cambios; relocate mueve máquinas compatibles; replatform adopta una plataforma administrada; refactor modifica la arquitectura. Retire o retenga solo con aprobación y evidencia.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-1.3
Diferencia las siete estrategias R y relaciona AWS CAF con negocio, personas, gobernanza, plataforma, seguridad y operaciones.
:::

## Errores comunes

- **Rehospedar todo por defecto.** Rehospedar es rápido, pero algunas aplicaciones conviene retirarlas o reemplazarlas, lo que ahorra más dinero.
- **Confundir reubicar con rehospedar.** Reubicar mueve un entorno VMware completo a VMware Cloud on AWS sin tocar las VM. Rehospedar mueve servidores individuales a EC2.
- **Planificar solo las perspectivas técnicas.** Omitir la formación o no tener un responsable del presupuesto detiene las migraciones tan a menudo como los problemas técnicos.
- **Mezclar los servicios de migración.** La replicación de servidores es AWS Transform MGN. Las bases de datos son AWS DMS. Los datos de archivos por red son AWS DataSync.
- **Olvidar retener.** Mantener una aplicación en las instalaciones propias por ahora es una decisión válida y documentada.

## Enfoque del examen

- Nombrar las seis perspectivas del AWS CAF y distinguir las de negocio de las técnicas.
- Relacionar una descripción corta con una de las siete estrategias de migración.
- Reconocer los beneficios de adoptar la nube que enumera AWS, como menor riesgo para el negocio y mejor eficiencia operativa.
- Elegir el servicio correcto para mover servidores, bases de datos o datos de archivos.
- Saber que la perspectiva de Personas cubre formación, roles y gestión del cambio.

## Resumen

- El AWS CAF agrupa la guía de adopción en seis perspectivas: negocio, personas, gobernanza, plataforma, seguridad y operaciones.
- Las siete estrategias son rehospedar, reubicar, replataformar, refactorizar, recomprar, retener y retirar.
- Cada aplicación recibe su propia estrategia después de evaluar valor, esfuerzo y riesgo.
- AWS Transform MGN rehospeda servidores con replicación continua a nivel de bloque; AWS DMS mueve bases de datos con poco tiempo fuera de servicio.
- Un plan de migración cubre personas, presupuesto y gobernanza además de los servidores.
