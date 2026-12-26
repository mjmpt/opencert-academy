---
id: sap-l-2.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: es
title: 'Operaciones de gobernanza: Config, Security Hub, Audit Manager y administración delegada'
summary: Config registra el historial de estado; CloudTrail registra la actividad de API. Security Hub unifica hallazgos y puntúa cuentas frente
  a estándares. La administración delegada mantiene la gobernanza diaria fuera de la cuenta de gestión. La evidencia debe conservarse donde las
  personas administradoras de carga no puedan manipularla. La propiedad de hallazgos y las fechas límite convierten paneles en remediación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
  title: Introduction to AWS Security Hub CSPM (AWS)
  checked: 2026-12-10
  expect:
  - security hub
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty (AWS)
  checked: 2026-12-10
  expect:
  - guardduty
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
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
Un equipo de seguridad recibe hallazgos desde cuatro consolas distintas y aun así no puede responder una pregunta simple de auditoría: qué cuentas guardan datos de tarjetas, si están cifradas, y quién cambió las reglas de red el mes pasado. Cada cuenta de carga ejecuta sus propios scripts. Usted necesita operaciones centrales de gobernanza con un solo rastro de evidencia, comprobaciones continuas de configuración y administración delegada que no exija la cuenta de gestión para el trabajo diario.
:::

## Lo que necesita saber

### AWS Config como registro de configuración

AWS Config registra cambios de configuración para recursos admitidos y los evalúa contra reglas. Una regla puede expresar una línea base como volúmenes cifrados, security groups restringidos, o etiquetas presentes en recursos. Los paquetes de conformidad empaquetan una línea base de reglas y remediaciones que puede desplegarse entre cuentas y Regions. El historial de configuración responde qué cambió, cuándo y por quién a nivel de recurso, complementando CloudTrail, que registra actividad de API. Los agregadores recolectan datos de Config en una cuenta central de seguridad para consultas de toda la organización, así la pregunta de auditoría se vuelve una consulta en lugar de cuarenta visitas a cuentas.

La remediación de Config puede automatizarse con runbooks de SSM Automation activados por evaluaciones no conformes, para casos limitados y probados como activar indicadores de cifrado o retirar ajustes de acceso público. Los límites de automatización importan: una autorremediación que adjunta permisos amplios se vuelve un riesgo nuevo. La gobernanza detectiva empareja por tanto agregación central, propiedad de reglas, runbooks de remediación con mínimo privilegio, y seguimiento de excepciones para no conformidad aceptada. El examen espera que Config se describa como evaluación continua de configuración con historial, no como servicio de registro, y que se distinga de la auditoría de API de CloudTrail.

La agregación de hallazgos crea sus propios riesgos operativos cuando la propiedad es vaga. Las puntuaciones de Security Hub pueden mejorar cosméticamente mientras hallazgos críticos envejecen, si los equipos suprimen o archivan hallazgos sin evidencia de remediación, razón por la cual las reglas de supresión necesitan campos de justificación, caducidad y responsable revisados como excepciones. Los paquetes de conformidad de Config desplegados por StackSets también pueden derivar en significado entre cuentas cuando un equipo central actualiza el paquete mientras equipos de carga fijan versiones viejas, así que la versión del paquete forma parte del registro de evidencia. La cobertura de Inspector merece el mismo escepticismo: las instancias e imágenes de contenedor escaneadas son inventario verificable, y las cargas sin escanear descubiertas en informes estilo CMDB son huecos de gobernanza en lugar de funciones de escáner que alguien deba celebrar. La evidencia de Audit Manager construida desde estas fuentes hereda su calidad, así que un control marcado como satisfecho por una comprobación automática necesita verificación por muestreo de que la comprobación aún evalúa la clase de recurso que la persona auditora muestreará. El patrón operativo profesional trata por tanto la precisión de las herramientas de gobernanza como un sistema mantenido, con informes de cobertura y validación por muestreo junto a las puntuaciones principales que ve la dirección.

### Security Hub, GuardDuty e Inspector como fuentes de hallazgos

AWS Security Hub centraliza hallazgos de servicios como GuardDuty, Inspector, Macie, comprobaciones de seguridad de AWS Config y productos asociados en un esquema común, puntuados frente a estándares de seguridad como CIS AWS Foundations Benchmark y AWS Foundational Security Best Practices. GuardDuty analiza CloudTrail, logs de flujo VPC y logs DNS en busca de patrones de actividad maliciosa sin agentes. Amazon Inspector escanea instancias EC2 e imágenes de contenedor en busca de vulnerabilidades de software y exposición de alcance de red. Amazon Macie descubre datos sensibles en S3. Los estándares de Security Hub producen puntuaciones de conformidad por cuenta y por estándar, que es el panel que la dirección realmente lee.

El flujo de hallazgos necesita diseño de clasificación. Una cuenta central de seguridad recibe hallazgos desde administración delegada, enruta elementos de alta gravedad a equipos dueños mediante EventBridge, y sigue el estado de remediación en el sistema de tickets. Las acciones personalizadas y las reglas de automatización pueden enriquecer o suprimir falsos positivos conocidos con justificación documentada. Las puntuaciones sin propiedad decaen en ruido, así que cada fallo de estándar necesita una persona responsable de cuenta y una fecha límite. Esta capa operativa es lo que convierte servicios detectivos en gobernanza: la evidencia es central, la propiedad es local, y el progreso se mide por movimiento de la puntuación del estándar más que solo por conteos de hallazgos.

### Evidencia de auditoría y administración delegada

AWS Audit Manager recolecta evidencia para auditorías frente a marcos que ofrece o evaluaciones personalizadas que usted define. Las evaluaciones extraen evidencia de reglas de Config, controles de Security Hub y cargas manuales de evidencia, y la organizan por control para una persona auditora. La administración delegada asigna la administración de un servicio para la organización a una cuenta miembro, como la cuenta de seguridad para Security Hub y GuardDuty, la cuenta de archivo de registros para trails de organización de CloudTrail, y una cuenta de red para reglas compartidas de Route 53 Resolver. El trabajo diario de gobernanza corre entonces desde cuentas miembro con roles limitados en lugar del raíz de la cuenta de gestión.

El diseño de evidencia empieza antes de la auditoría. Los periodos de retención para logs de CloudTrail en S3 con Object Lock, la retención del historial de Config, y la retención del historial de hallazgos determinan qué puede probarse meses después. La evidencia entre cuentas necesita que la cuenta de archivo de registros reciba copias inmutables que las personas administradoras de carga no puedan alterar, lo que es un problema de diseño de SCP y políticas de bucket tanto como de elección de herramienta. La pregunta de auditoría del escenario se responde uniendo tres fuentes: Config para el historial de estado de recursos, CloudTrail para quién hizo qué, y estándares de Security Hub para el estado de controles. Ninguna de las tres sola responde la pregunta completa.

## Cómo funciona en la práctica

Centralice la agregación de Config y la administración delegada de Security Hub en la cuenta de seguridad, y luego mida un estándar. El bloque de comandos crea una vista de evaluación de reglas de Config de la organización mediante la forma de CLI para listar reglas en la cuenta de auditoría.

```bash
aws configservice describe-rules --region us-east-1
aws securityhub get-findings --max-results 20 --region us-east-1
```

Paso 1: designe la cuenta de seguridad como administradora delegada para Security Hub, GuardDuty e Inspector. Active los estándares elegidos como AWS Foundational Security Best Practices y CIS AWS, y confirme que los hallazgos se agregan desde cuentas de carga.

Paso 2: despliegue paquetes de conformidad de Config para líneas base de cifrado, acceso público y etiquetado mediante StackSets desde la cuenta de seguridad. Agregue resultados centralmente y asigne a cada cuenta fallida una persona responsable y una fecha de remediación.

Paso 3: enrute hallazgos de alta gravedad mediante EventBridge al sistema de tickets con contexto de cuenta, recurso y estándar. Añada automatización solo para remediaciones seguras probadas, cada una ejecutándose bajo un rol limitado de SSM Automation.

Paso 4: construya la vista de evidencia de auditoría en Audit Manager desde controles de Config y Security Hub para la siguiente evaluación, con retención en el trail del archivo de registros fijada para cubrir la ventana de auditoría y Object Lock aplicado a buckets de evidencia.

### Comparación

| Servicio | Responde qué pregunta | Patrón central de propiedad |
| --- | --- | --- |
| AWS Config | Cuál es el estado del recurso y cómo cambió | Agregación en la cuenta de seguridad |
| CloudTrail | Quién llamó qué API y cuándo | Trail de organización a S3 de archivo de registros |
| Security Hub | Cómo puntúan las cuentas frente a estándares | Cuenta de seguridad como administradora delegada |
| GuardDuty e Inspector | Si algo es malicioso o vulnerable | Los hallazgos fluyen a Security Hub |
| Audit Manager | Si podemos probar controles a una persona auditora | Evaluaciones construidas desde evidencia automática |

:::predict Un panel de migración muestra que disminuye el retraso de replicación, pero el equipo de aplicaciones no ha validado las escrituras durante el cambio ni confirmado el tiempo de reversión. ¿Está listo el cambio?
No. La disminución del retraso es una señal de preparación, no una prueba de que la aplicación pueda cambiar de punto de conexión con seguridad. Confirma que el estado de replicación está dentro del umbral acordado, pausa o controla las escrituras según lo requiera el método de migración, valida datos representativos y el comportamiento de la aplicación, y ensaya el cambio de punto de conexión y la reversión dentro de la ventana de cambio. Registra quién es responsable de la decisión de continuar o detenerse y qué métrica activa la reversión. Mantén disponible la ruta de datos original hasta que la nueva ruta supere la validación. La migración solo está lista cuando se demuestran la corrección de los datos, la conectividad de la aplicación y una ruta de recuperación cronometrada dentro de la ventana acordada.
:::

```oca-lab
{
  "id": "sap-c03-governance-cutover-evidence",
  "type": "branch",
  "title": "Condiciona el cambio a la evidencia y conserva una decisión auditable",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El retraso de replicación ya está por debajo del límite acordado. El ticket de migración no incluye resultados de escritura en el destino y el tiempo estimado de reversión supera la ventana restante. ¿Qué debe hacer el responsable del cambio?",
      "choices": [
        {
          "label": "Detén el cambio, valida escrituras representativas y ensaya una reversión cronometrada con una persona responsable designada para decidir si continuar o detenerse.",
          "verdict": "best",
          "outcome": "El cambio sigue bloqueado hasta que se demuestren el comportamiento de los datos y una ruta de recuperación práctica.",
          "explain": "Registra el umbral de retraso aceptado, la validación de escrituras, la duración de la reversión, la persona responsable de la decisión y el desencadenante de la reversión. Mantén disponible la ruta original hasta que el destino supere las comprobaciones acordadas.",
          "next": "second"
        },
        {
          "label": "Aprueba el cambio porque la disminución del retraso demuestra que el destino está listo.",
          "verdict": "avoid",
          "outcome": "El equipo desviaría el tráfico sin demostrar que las escrituras son correctas ni que existe una ruta de recuperación cronometrada.",
          "explain": "El retraso es una señal. No demuestra que funcionen escrituras representativas en el destino ni que la reversión quepa en la ventana de cambio. Detén el cambio hasta que se superen los controles de validación y reversión."
        }
      ]
    },
    "second": {
      "prompt": "Después del ensayo, la persona responsable del control aprueba el cambio. ¿Cómo debería conservar el equipo la evidencia para poder revisar la decisión más adelante?",
      "choices": [
        {
          "label": "Guarda una captura de pantalla en el chat del equipo de cargas de trabajo y cierra el ticket de cambio después de mover el tráfico.",
          "verdict": "avoid",
          "outcome": "La evidencia carece de un registro de control duradero y puede modificarse o perderse junto con el chat.",
          "explain": "Una captura de pantalla temporal no constituye un registro conservado y revisable del control y la decisión. Vincula los resultados medidos y la aprobación de la persona responsable con el registro del cambio y el almacén de evidencia protegido."
        },
        {
          "label": "Almacena los resultados de validación, la medición del retraso, la aprobación y la evidencia de reversión en el archivo central, sin acceso de escritura para workload-admin.",
          "verdict": "best",
          "outcome": "El registro de revisión vincula el resultado operativo con una aprobación atribuible y permanece protegido frente al equipo de cargas de trabajo.",
          "explain": "La evidencia de gobernanza necesita una persona responsable y un periodo de conservación en una ubicación que los administradores de cargas de trabajo no puedan modificar. La recopilación delegada central y un archivo protegido permiten tomar muestras para auditorías posteriores."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Visitar cuarenta cuentas a mano para responder una pregunta de auditoría sobre cifrado y cambios.
- Recolectar hallazgos sin responsable, fecha límite ni ruta de tickets, así las puntuaciones nunca se mueven.
- Autorremediar con permisos amplios que crean una nueva ruta de escalada.
- Permitir que personas administradoras de carga alteren el bucket de evidencia que prueba su conformidad.
- Tratar Config como un log de API, lo que pierde el detalle de quién y cuándo que aporta CloudTrail.
:::

:::exam-lens Enfoque del examen
- Agregue centralmente el historial de Config y evalúe líneas base con paquetes de conformidad.
- Centralice hallazgos en Security Hub bajo administración delegada y puntúe estándares.
- Enrute hallazgos a equipos dueños con seguimiento de remediación.
- Construya evidencia de auditoría desde fuentes automáticas con retención inmutable.
- Use administradoras delegadas para que la gobernanza corra sin la cuenta de gestión.
:::

## Resumen

- Config registra el historial de estado; CloudTrail registra la actividad de API.
- Security Hub unifica hallazgos y puntúa cuentas frente a estándares.
- La administración delegada mantiene la gobernanza diaria fuera de la cuenta de gestión.
- La evidencia debe conservarse donde las personas administradoras de carga no puedan manipularla.
- La propiedad de hallazgos y las fechas límite convierten paneles en remediación.
