---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: es
title: "Detección de amenazas y gobernanza: GuardDuty, Macie, Inspector, Security Hub CSPM, Config y CloudTrail"
summary: "Asocie cada servicio de seguridad de AWS con la evidencia que produce y verifique un flujo de trabajo desde la detección hasta la revisión con un hallazgo de formación."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief La cola de seguridad tiene varios hallazgos sobre la misma cuenta
Un minorista recibe un hallazgo de detección de amenazas, un hallazgo de vulnerabilidad de imagen y un informe que indica que un bucket de S3 contiene datos sensibles. Auditoría también pregunta quién cambió un security group. El ticket de respuesta debe identificar qué servicio produjo cada señal, quién posee el recurso afectado y cómo verificará el equipo que el problema está resuelto.
:::

## Seleccione la fuente de evidencia a partir de la pregunta

| Pregunta | Servicio | Evidencia |
|---|---|---|
| ¿Hay actividad que requiera investigación de amenazas? | Amazon GuardDuty | Un hallazgo de detección de amenazas con contexto de servicio, recurso y evento |
| ¿Qué carga de trabajo compatible tiene una vulnerabilidad de software o exposición no deseada? | Amazon Inspector | Un hallazgo para una instancia EC2, imagen ECR o función Lambda compatible |
| ¿Dónde podría el entorno de S3 contener datos sensibles? | Amazon Macie | Resultados de descubrimiento o un hallazgo de datos sensibles |
| ¿Cumplía la configuración actual del recurso la regla aprobada? | AWS Config | Historial de configuración y cumplimiento para recursos registrados compatibles |
| ¿Quién realizó una solicitud de API o de cuenta registrada? | AWS CloudTrail | Un evento con identidad, hora y detalles de la API registrada |
| ¿Cómo pueden revisarse los hallazgos y controles de seguridad configurados en un solo lugar? | AWS Security Hub CSPM | Hallazgos centrales y resultados de controles para cuentas y Regiones configuradas |

GuardDuty usa fuentes fundamentales que incluyen eventos de administración de CloudTrail, registros de flujo de VPC asociados a EC2 y registros DNS. Los planes de protección pueden añadir cobertura para otras fuentes relevantes. Determine la habilitación y cobertura para las cuentas y Regiones que el equipo gestiona. Un hallazgo es una señal con contexto para que un analista la revise. No demuestra por sí solo el impacto en el negocio ni identifica la corrección adecuada. Compare la marca de tiempo de un hallazgo con los cambios aprobados, la cuenta afectada y la sesión de rol implicada antes de decidir qué acción requiere el incidente.

Inspector escanea cargas de trabajo compatibles e informa problemas de software o exposición donde haya cobertura. La respuesta ante una imagen vulnerable debe incluir comprobar qué digest está realmente desplegado, reconstruir desde una base actualizada adecuada y verificar el nuevo digest desplegado y el estado del nuevo escaneo. Corregir una etiqueta de imagen en un registro no sustituye las tareas que ya ejecutan capas anteriores. Si existe un problema documentado sin solución práctica disponible, derive el caso por el proceso de revisión de la organización y registre la carga de trabajo afectada por separado del servicio que lo notificó.

Macie puede descubrir datos sensibles en S3 mediante descubrimiento automatizado o trabajos de descubrimiento configurados. Confirme el ámbito de búsqueda y si se aplica muestreo. Use datos sintéticos para formación y compruebe que los hallazgos lleguen a la cola de revisión con control de acceso. Evite incluir datos personales reales en las notas de investigación. Un hallazgo de descubrimiento puede llevar a comprobar qué principales tienen acceso y si los responsables del bucket, clasificación y retención pueden localizar el objeto de forma segura. No determina por sí solo qué grupo de negocio debe ver cada conjunto de datos implicado.

## Recupere un hallazgo de formación desde su cuenta y Región de origen

El [ejemplo de GuardDuty en AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html) recupera detalles de un hallazgo existente. Esta adaptación muestra solo su ID, categoría, gravedad y última actualización. Supone un detector existente y un hallazgo de formación aprobado en un entorno aislado. Sustituya el ID de detector y el ID de hallazgo de ese entorno en la Región correcta. El comando lee el hallazgo y deja su estado intacto.

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

Registre el servicio de origen, el ID del hallazgo, la cuenta propietaria, la Región y la marca de tiempo. Compárelos con la copia del sistema central si esa integración está habilitada. Verifique que el flujo de revisión cree un incidente para el hallazgo esperado y registre una actualización en el mismo incidente si vuelve a recibirlo. Un evento repetido puede ser un estado posterior de un hallazgo existente. Deduplique con los identificadores de origen según corresponda y conserve suficiente contexto para distinguir eventos distintos que afecten al mismo recurso.

Pruebe cómo recibe un responsable el ticket. Por ejemplo, un hallazgo de ECR sigue al responsable de despliegue de la aplicación, mientras que un hallazgo de clasificación de datos sigue al propietario de los datos y al equipo de seguridad en la nube. Un hallazgo grave compartido debe llegar con rapidez al flujo de incidentes acordado. Anote qué evidencia debe capturar el responsable al resolverlo, como un nuevo identificador de despliegue y un nuevo escaneo válido o una política de acceso corregida y la verificación desde el cliente previsto. Asignar un ticket y demostrar la recuperación son pasos distintos.

## Compare cambios, estado actual y expectativas de política

Use CloudTrail para identificar la actividad registrada que modificó un security group y verificar la identidad y la hora. Use AWS Config para la configuración registrada del recurso compatible antes o después de un cambio y para el cumplimiento frente a la regla esperada. Inspeccione los ajustes de registro y entrega. Algunas operaciones a nivel de objeto requieren recopilación de eventos de datos, así que verifique la cobertura pertinente antes de suponer que el rastro debe contener un acceso a datos concreto. Si un evento no aparece, use los ajustes de registro y el estado de entrega para evaluar qué evidencia está disponible.

Security Hub CSPM evalúa estándares de seguridad configurados y puede agregar hallazgos de servicios compatibles y cuentas y Regiones habilitadas. La revisión central simplifica la asignación de responsables, pero el servicio de detección original sigue siendo útil para ver detalles. Antes de informar cobertura en toda la organización, compare las cuentas miembro y Regiones con el inventario previsto y evalúe los casos en que el servicio de origen estuvo deshabilitado o sin configurar. Muestree un hallazgo sintético en cada segmento importante de cobertura y verifique la propagación a través de la integración configurada. Verifique también la ausencia de datos personales sensibles en notificaciones y títulos de incidentes.

:::exam-lens Elija un servicio según la evidencia necesaria
Use GuardDuty para detección de amenazas, Inspector para hallazgos de cargas de trabajo compatibles, Macie para datos sensibles en S3, Config para configuración registrada y CloudTrail para actividad registrada. Use Security Hub CSPM para revisar controles configurados y hallazgos agregados. Verifique qué cuenta, Región y plan de protección produjeron la evidencia.
:::

## Entregue un hallazgo con evidencia y propiedad

Quien responde debe registrar el ARN del hallazgo, la Región del detector, la cuenta de origen, el tipo, el recurso y la ventana del evento. Mantenga los identificadores en bruto de la carga de trabajo en el registro restringido del incidente. Use un hallazgo de prueba aprobado para el ensayo. Asigne un responsable para preservar la telemetría y un propietario de aplicación para verificar el comportamiento esperado de la carga de trabajo. Pueden comparar la ventana del hallazgo con el calendario de despliegues y decidir si la actividad del recurso era esperada.

Suponga que un cambio programado de security group ocurrió en una carga de trabajo adyacente durante la misma hora. Recupere el evento de API relevante desde CloudTrail y compare su ID de recurso y marca de tiempo con el recurso de GuardDuty. Después consulte el historial de AWS Config para ver el estado del security group en ese momento. Esto determina si los cambios afectaron a la misma carga de trabajo. Si no puede establecerse el vínculo, mantenga la observación de baja confianza en la cronología y evite cerrar el caso solo con esa evidencia.

Revise el cierre tanto en la cola del equipo de seguridad como en la cuenta afectada. Un ticket completado debe incluir el estado de corrección, evidencia de una comprobación de seguimiento y un responsable explícito para investigar cualquier alerta restante.
