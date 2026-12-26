---
id: sap-l-2.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: es
title: 'Diseño de arquitecturas para cumplir requisitos de cumplimiento: registro, residencia y evidencia'
summary: Los trails centrales sobreviven al compromiso de una cuenta de carga. Prevención, detección y evidencia son tres capas separadas. La
  residencia incluye cada copia de los datos, no solo la principal. Los eventos de datos se limitan a almacenes sensibles para controlar coste.
  La retención debe cubrir la ventana de auditoría o la evidencia desaparece.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/what_is_cloudtrail.html
  title: What is AWS CloudTrail (AWS)
  checked: 2026-12-10
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
  title: Blocking public access to Amazon S3 storage (AWS)
  checked: 2026-12-10
  expect:
  - block public access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
Una empresa de pagos debe probar a su regulador que las personas administradoras se autentican con MFA, que la actividad de API se registra durante un año en Region, que los datos de tarjetas nunca salen de Regions aprobadas, y que la exposición pública del almacenamiento es imposible por política. Las personas auditoras muestrearán cuentas sin aviso. Usted necesita una arquitectura donde los controles de cumplimiento sean preventivos, detectivos y probatorios a la vez.
:::

## Lo que necesita saber

### Registro que sobrevive al compromiso de cuenta

AWS CloudTrail registra llamadas a API de AWS como eventos de gestión por defecto en un trail, y opcionalmente eventos de datos para servicios como S3 y Lambda con mayor volumen y coste. Un trail de organización creado desde la cuenta de gestión o una persona administradora delegada registra cada cuenta miembro en un bucket S3 central en la cuenta de archivo de registros, donde las personas administradoras de carga no pueden detener el registro ni borrar el historial. La validación de integridad de archivos de registro usa archivos de resumen para que la manipulación sea detectable. CloudTrail Lake y la entrega a CloudWatch Logs o EventBridge admiten consulta y alertas, como alertas de uso del raíz y de inicio en consola sin MFA.

El diseño de registro de cumplimiento especifica alcance, retención y protección juntos. Los eventos de gestión cubren el plano de control que la persona auditora muestrea. Los eventos de datos se activan selectivamente para almacenes sensibles cuyo acceso a objetos debe probarse. La retención en S3 usa reglas de ciclo de vida hacia clases de archivo tras el periodo caliente, con Object Lock donde la regulación exige inmutabilidad durante un periodo. Las SCP deniegan cloudtrail:StopLogging y la eliminación del trail fuera del rol de seguridad. Un trail que una persona administradora de carga puede apagar en la cuenta que supervisa falla el requisito de evidencia sin importar lo que registre mientras funciona.

La retención de evidencia interactúa con procesos de incidente y legales en formas que un número simple de retención oculta. Una retención de registros de un año satisface un mínimo regulador, pero una investigación abierta en el mes trece sobre actividad del mes once necesita registros que las reglas de ciclo de vida pueden haber movido a clases de archivo con latencia de recuperación, lo que debe planificarse en runbooks de investigación. Los modos de retención de Object Lock difieren en si incluso el raíz de la cuenta puede acortar la retención, así que la elección del modo es una decisión legal de arquitectura registrada con asesoría jurídica en lugar de un valor por defecto. La eliminación tras expirar la retención también debe alcanzar copias derivadas como almacenes de datos de eventos de CloudTrail Lake, exportaciones de resultados de consulta de Athena y copias ingeridas en un SIEM, o la organización retiene registros regulados más allá de la política en su nivel analítico. La entrega regional de eventos de servicios globales añade otra sutileza, porque un trail configurado para una Region propia puede perder eventos que la persona auditora muestrea en otro contexto a menos que el ámbito del trail de organización se diseñe y pruebe. Estos bordes son donde las respuestas de cumplimiento se separan de las respuestas de lista de comprobación.

### Cumplimiento preventivo mediante SCP, endpoints y política de cifrado

Los controles preventivos vuelven difíciles de crear estados no conformes. Las SCP restringen Regions, deniegan rutas de creación de almacenamiento sin cifrar donde las condiciones lo admiten, y exigen condiciones aprobadas como aws:PrincipalOrgID en políticas sensibles de recursos. S3 Block Public Access a nivel de cuenta elimina la exposición pública como estado alcanzable. Las políticas de VPC endpoints y las políticas de bucket S3 con aws:SourceVpce y condiciones de organización evitan rutas de exfiltración que eluden el perímetro de red. Las políticas y grants de KMS limitan principales de descifrado por clase de datos. Estos controles componen el límite de cumplimiento que una persona auditora puede inspeccionar como política, no como respuestas de entrevista.

La residencia de datos es una decisión de ubicación y replicación. Las SCP de restricción de Region mantienen recursos en Regions aprobadas, los buckets S3 y las claves KMS son constructos regionales que deben replicarse deliberadamente, y las copias de seguridad, registros y réplicas cuentan cada uno como ubicaciones de datos por gobernar. Una copia de seguridad entre Regions hacia una Region no aprobada puede fallar la residencia aunque el principal sea conforme. Los servicios globales complican el cuadro porque algunos informan una Region propia y guardan metadatos globalmente, lo que el diseño debe reconocer ante el regulador en lugar de ocultar. Las respuestas de residencia nombran cada copia: principal, réplica, copia de seguridad, archivo de registros y artefacto de soporte.

### Controles detectivos y evidencia de auditoría

Los controles detectivos prueban que los controles preventivos funcionan. Las reglas de AWS Config evalúan continuamente ajustes de cifrado, acceso público y registro, Security Hub puntúa cuentas frente a estándares que el regulador reconoce, y GuardDuty, Macie e Inspector añaden evidencia de amenazas, datos y vulnerabilidades. Las evaluaciones de Audit Manager ensamblan evidencia de controles desde estas fuentes automáticas más evidencia manual revisada, organizada por control del marco. El muestreo se vuelve una consulta sobre evidencia retenida en lugar de una carrera, siempre que los periodos de retención cubran la ventana de auditoría y las cuentas de evidencia sean resistentes a manipulación.

El tratamiento de excepciones forma parte del diseño de cumplimiento. Un control que falla sin ruta de exención fomenta atajos silenciosos. Registre excepciones con responsable, caducidad y control compensador en el sistema de gobernanza, y permita que Config registre el estado no conforme abiertamente mientras la excepción está activa. La evidencia de incidentes se une al mismo trail: CloudTrail captura acciones de respuesta, y la reconstrucción de la línea de tiempo depende de registros centralizados que sobreviven a la cuenta comprometida. La respuesta profesional de cumplimiento empareja por tanto cada requisito con un mecanismo preventivo, un mecanismo detectivo y una ubicación de evidencia, e indica la retención de cada uno.

## Cómo funciona en la práctica

Cree el trail de organización en la cuenta de archivo de registros, bloquee el acceso público, y restrinja Regions y rutas de exfiltración por endpoint. El bloque de comandos crea un trail Multi Region con entrega en forma de validación de integridad.

```bash
aws cloudtrail create-trail --name org-trail --s3-bucket-name audit-log-archive-111122223333 --is-multi-region-trail --enable-log-file-validation --include-global-service-events --region us-east-1
```

Paso 1: entregue un trail de organización desde la cuenta delegada de archivo de registros a su bucket S3 con validación de archivos de registro, retención Object Lock durante el periodo regulador, y transición de ciclo de vida a almacenamiento de archivo tras la ventana caliente.

Paso 2: aplique S3 Block Public Access a nivel de cuenta en cada cuenta de carga mediante la línea base de cuenta, y deniegue cambios públicos de ACL y políticas con SCP donde no se aprueben excepciones.

Paso 3: restrinja cuentas de carga a Regions aprobadas con una SCP sobre aws:RequestedRegion, enrute tráfico a S3 y DynamoDB por gateway endpoints con políticas de endpoint limitadas a la organización, y exija condiciones de organización en políticas sensibles de buckets y claves.

Paso 4: active paquetes de conformidad de Config y estándares de Security Hub en una cuenta delegada de seguridad, construya la evaluación de Audit Manager para el marco, y ejecute una extracción de evidencia de muestra para una cuenta antes de que llegue la persona auditora.

### Comparación

| Requisito | Mecanismo preventivo | Mecanismo detectivo y de evidencia |
| --- | --- | --- |
| Registrar toda la actividad de API inmutablemente | La SCP deniega manipular el trail, archivo delegado | Trail de organización con validación y Object Lock |
| Sin exposición pública de almacenamiento | Block Public Access de cuenta y denegaciones SCP | Reglas de Config para ajustes de acceso público |
| Los datos permanecen en Regions aprobadas | SCP de restricción de Region y copias conscientes de residencia | Evaluación Config de Regions de recursos |
| Sin rutas de exfiltración que eludan | Políticas de endpoint y bucket por organización | Eventos de datos de CloudTrail en almacenes sensibles |
| Muestreo de auditoría sin carrera | Retención alineada con la ventana de auditoría | Evaluaciones de Audit Manager desde evidencia automática |

:::predict La persona auditora solicita pruebas de que un bucket de almacenamiento permaneció privado durante todo el trimestre. La configuración actual cumple los requisitos, pero una cuenta no conserva el historial de configuración. ¿Qué brecha de evidencia persiste?
El estado actual solo demuestra la configuración presente. Sin historial conservado, no permite establecer el estado del bucket en fechas anteriores seleccionadas para la muestra. Habilita y conserva el registro de AWS Config para los tipos de recursos pertinentes, centraliza ese historial y preserva en el archivo de registros la evidencia de CloudTrail sobre cambios de API. Usa un control preventivo, como una SCP o Block Public Access, para reducir la posibilidad de exposición pública, y una regla de detección para informar de desviaciones. Valida también el periodo de conservación y los controles de acceso del propio almacén de evidencia. Así, la persona auditora puede comparar los estados de configuración muestreados con los eventos de cambio y demostrar la prevención y la detección a lo largo del tiempo.
:::

:::warning Errores comunes
- Registrar en un bucket en la misma cuenta de carga que una persona administradora bajo investigación puede alterar.
- Contar la Region del recurso principal para residencia y olvidar copias de seguridad, réplicas y copias de registros.
- Activar reglas detectivas sin ninguna SCP preventiva, así estados no conformes se crean libremente y se hallan después.
- Activar eventos de datos para cada almacén con alto coste en lugar de limitarlos a datos sensibles.
- Permitir que excepciones vivan en hilos de chat sin responsable, caducidad ni visibilidad de Config.
:::

:::exam-lens Enfoque del examen
- Registre centralmente bajo administración delegada con validación de integridad y retención inmutable.
- Evite estados no conformes con SCP, Block Public Access y políticas de endpoint.
- Gobierne cada copia de datos para residencia, incluidas copias de seguridad y registros.
- Pruebe controles con evidencia de Config, Security Hub y Audit Manager.
- Trate excepciones como exenciones registradas y caducables con controles compensadores.
:::

## Resumen

- Los trails centrales sobreviven al compromiso de una cuenta de carga.
- Prevención, detección y evidencia son tres capas separadas.
- La residencia incluye cada copia de los datos, no solo la principal.
- Los eventos de datos se limitan a almacenes sensibles para controlar coste.
- La retención debe cubrir la ventana de auditoría o la evidencia desaparece.
