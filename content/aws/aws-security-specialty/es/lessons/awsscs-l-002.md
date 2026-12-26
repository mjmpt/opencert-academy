---
id: awsscs-l-002
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: es
title: Enrute los hallazgos de seguridad a flujos de trabajo prácticos
summary: Use reglas y destinos de EventBridge para enviar los hallazgos de GuardDuty a los responsables, preservando el contexto útil y la retención.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Aggregate security and monitoring events
  - Create metrics, alerts, and dashboards to detect anomalous data and events
- url: https://docs.aws.amazon.com/guardduty/latest/ug/guardduty_findings_eventbridge.html
  title: Processing GuardDuty findings with Amazon EventBridge
  checked: '2026-12-13'
  expect:
  - GuardDuty automatically publishes (sends) findings as events to Amazon EventBridge
  - create an EventBridge rule and a target for GuardDuty
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-bus.html
  title: Amazon EventBridge event bus (AWS)
  checked: '2026-12-13'
  expect:
  - EventBridge then evaluates the event against each rule defined for that event bus
  - EventBridge then sends the event to the targets specified for that rule.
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
El equipo de seguridad de una plataforma de pagos recibe hallazgos de GuardDuty en las consolas de varias cuentas, pero el ingeniero de guardia solo ve resúmenes por correo electrónico sin enlaces al recurso afectado. Durante una respuesta, los analistas descubren que un hallazgo suprimido automáticamente nunca llegó al flujo de notificaciones. El equipo debe enrutar de forma centralizada los eventos seleccionados, conservar los datos de investigación y definir qué implica la supresión para el flujo de trabajo.
:::

## Lo que necesita saber

### EventBridge es una capa de enrutamiento

GuardDuty publica automáticamente los hallazgos como eventos en Amazon EventBridge. EventBridge evalúa los eventos entrantes con respecto a las reglas de un bus de eventos. Una regla coincidente envía un evento a uno o varios destinos configurados. Entre los destinos pueden estar servicios como Amazon SNS, Lambda y Kinesis. El patrón de la regla selecciona los campos pertinentes, mientras que el destino determina lo que sucede a continuación.

Esta separación es importante desde el punto de vista operativo. Un detector puede generar un hallazgo mientras una regla defectuosa o demasiado restrictiva impide que llegue al responsable. A la inversa, una regla demasiado amplia puede provocar fatiga por alertas. Trate la detección, la coincidencia, los permisos del destino y la respuesta humana como puntos de control distintos. Una coincidencia correcta de la regla no demuestra que el destino haya aceptado el evento ni que la persona adecuada haya actuado.

Los hallazgos de GuardDuty usan un evento de EventBridge con un `source` de `aws.guardduty` y un `detail-type` de `GuardDuty Finding`. El evento incluye la cuenta, la Región, el identificador del evento y los detalles del hallazgo. Por lo general, es más claro hacer coincidir campos externos estables y valores específicos de los detalles que intentar codificar todos los posibles subtipos de amenazas en una sola regla. Mantenga el contexto del evento original disponible para los investigadores, aunque se acorte el mensaje de notificación.

### Hallazgos, agregación y supresión

GuardDuty crea un evento de EventBridge para cada hallazgo con un ID de hallazgo único. Las apariciones posteriores del mismo tipo de hallazgo se pueden agregar. Los hallazgos únicos nuevos se envían casi en tiempo real. Las apariciones posteriores se agrupan según la frecuencia de notificación, que un administrador puede establecer en 15 minutos, una hora o el valor predeterminado de seis horas. Esto afecta a las notificaciones repetidas, no al comportamiento inicial ante un hallazgo nuevo.

Los hallazgos de GuardDuty se almacenan durante 90 días. Si las investigaciones o las necesidades de cumplimiento requieren una retención más prolongada, envíe los eventos de hallazgos a una plataforma de almacenamiento como Amazon S3. Alinee la decisión de retención con los controles de acceso, la política del ciclo de vida y los requisitos de evidencias de incidentes. Una bandeja de entrada de notificaciones no es un archivo de evidencias.

Los hallazgos archivados manualmente y los hallazgos suprimidos por reglas de supresión se comportan de manera distinta en cuanto a su entrega a EventBridge. La documentación de GuardDuty indica que los hallazgos archivados automáticamente mediante reglas de supresión no se envían a EventBridge, incluidas las apariciones posteriores a la supresión. Por lo tanto, una regla de supresión puede retirar un evento de un flujo de trabajo posterior. Use la supresión solo cuando ese resultado sea intencional y esté documentado. Si los equipos necesitan el registro para analizar tendencias, valide si otra exportación o vista compatible satisface esa necesidad.

### Seleccione un destino según las necesidades de respuesta

SNS puede distribuir una notificación a varios suscriptores. Lambda puede enriquecer un evento o crear un ticket mediante una integración controlada. Kinesis puede alimentar el procesamiento posterior. Cada componente adicional introduce permisos, comportamiento de reintento, responsabilidades operativas y modos de fallo. Elija la ruta más sencilla que satisfaga los requisitos de respuesta y auditoría.

Para una notificación dirigida a personas, incluya contexto suficiente para clasificar el hallazgo: cuenta, Región, gravedad, tipo de hallazgo, identificador del recurso y un enlace o referencia al registro de origen. Evite incluir secretos o datos personales innecesarios en el correo electrónico. Para la remediación automatizada, exija un patrón de evento restrictivo, una acción acotada y un plan de recuperación. Las acciones de gran impacto suelen requerir revisión humana, a menos que la organización haya aprobado explícitamente esa automatización.

| Opción de diseño | Adecuado para | Verifique antes de confiar en ello |
|---|---|---|
| EventBridge a SNS | Notificar a un grupo de respuesta o a un punto de conexión suscrito | Política del tema, confirmación de la suscripción y responsable de los destinatarios |
| EventBridge a Lambda | Enriquecer, eliminar duplicados o abrir un ticket | Rol de ejecución, errores, idempotencia y retención del evento de origen |
| EventBridge a un flujo o flujo de trabajo de almacenamiento | Análisis a largo plazo o procesamiento posterior | Supervisión de entrega, particionamiento, retención y controles de acceso |
| Solo la consola de GuardDuty | Equipo pequeño que realiza revisiones directas | Frecuencia de revisión, visibilidad de las cuentas y cobertura de escalamiento |

## Cómo funciona en la práctica

La plataforma de pagos quiere recibir notificaciones sobre hallazgos de GuardDuty de gravedad alta en cuentas de producción. La cuenta de seguridad es propietaria de la regla receptora y del tema de SNS. Primero, el equipo verifica que esté configurado el flujo de eventos pertinente entre el administrador de GuardDuty y las cuentas miembro. A continuación, crea un patrón de evento limitado a los eventos de hallazgos de GuardDuty y al umbral de gravedad previsto. El valor numérico exacto de gravedad se elige según la política de respuesta documentada de la organización, en lugar de copiarlo a ciegas en todos los entornos.

Se puede revisar un patrón de evento representativo como JSON:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": {
    "severity": { "numeric": [">=", 7] }
  }
}
```

El equipo prueba la regla con una muestra segura o una cuenta de prueba dedicada. Comprueba la coincidencia de la regla, la invocación del destino, la política del tema de SNS y la confirmación de los suscriptores. Luego verifica que el mensaje incluya la cuenta y la Región de origen. Si un destino de Lambda crea tickets, el controlador usa el ID del hallazgo como clave de idempotencia para que las entregas repetidas no creen numerosos tickets duplicados.

El propietario de la regla también define qué sucede si falla la entrega. Los permisos del destino de EventBridge deben permitir la invocación, y los errores del destino deben contar con una vía observable. Los fallos en la entrega de alertas también deben generar una señal operativa. Revise las métricas de la regla y la configuración del destino después de hacer cambios. Incluya en el manual de operaciones un identificador de hallazgo de prueba y el resultado esperado, pero no suponga que un evento de muestra prueba todos los detalles de las integraciones posteriores.

En cuanto a la retención, el equipo de seguridad decide si exporta el evento completo del hallazgo a un bucket de S3 con acceso controlado y un ciclo de vida documentado. De ese modo, los analistas pueden buscar los datos retenidos independientemente del período más breve de retención de hallazgos de GuardDuty. La ruta de exportación debe registrar los fallos y conservar suficientes metadatos para correlacionar el registro archivado con el hallazgo activo.

Por último, el equipo revisa las reglas de supresión con los propietarios de los servicios. Una regla puede ser razonable para un recurso de prueba conocido como benigno, pero debe tener un alcance reducido y revisarse periódicamente. Si cambia el riesgo, elimine o revise la supresión. El registro de diseño debe indicar si la supresión impide intencionalmente las notificaciones de EventBridge, para que los responsables no confundan el silencio con la ausencia de actividad.

### Revisión del enrutamiento: verificar el evento que desapareció

Use un identificador de hallazgo como clave de seguimiento. Compare su cuenta y Región de origen, tipo de hallazgo y gravedad con el patrón de la regla de EventBridge; después, compruebe si coincidió y qué destino se invocó. Que un destino haya recibido otro hallazgo no demuestra que este evento haya seguido la misma ruta. Revise la supresión como una decisión deliberada de enrutamiento: determine si el evento se oculta solo de una notificación o también se elimina de una cola de respuesta, y documente quién puede suprimirlo y cómo se audita esa acción. La persona analista necesita un enlace al recurso afectado y suficiente contexto de origen para comenzar la clasificación. Tras ajustar la regla, reproduzca o genere un evento representativo seguro y confirme tanto el registro central como la notificación prevista para la guardia. No amplíe todas las reglas para reenviar todos los hallazgos sin considerar el volumen y la responsabilidad; el enrutamiento selectivo debe conservar señales útiles y permitir investigar los registros suprimidos.

:::predict Llegan varios hallazgos de GuardDuty a las consolas de las cuentas, pero un hallazgo suprimido nunca inicia una notificación. ¿Qué debe verificar la persona responsable de la respuesta antes de cambiar la supresión?
Siga el hallazgo por la regla de enrutamiento y el destino, y confirme si la supresión lo excluye deliberadamente del flujo de trabajo posterior. Defina de forma explícita el significado de la supresión, conserve el hallazgo para investigarlo cuando sea necesario y pruebe un evento representativo seleccionado a través de la ruta central de notificación, manteniendo el enlace al recurso afectado.
:::
```oca-lab
{
  "id": "awsscs-002-finding-route-suppression",
  "type": "branch",
  "title": "Siga el hallazgo suprimido por el enrutamiento central",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "Un hallazgo de GuardDuty suprimido automáticamente no notificó a la persona ingeniera de guardia. ¿Qué debe inspeccionar primero quien responde?",
      "choices": [
        {
          "label": "Siga el ID del hallazgo por el patrón de EventBridge, la decisión de supresión y el registro de invocación del destino.",
          "verdict": "best",
          "outcome": "El equipo podrá determinar si el evento fue excluido, no coincidió con la regla o falló durante la entrega.",
          "explain": "Una notificación ausente puede deberse a varios puntos del flujo. Seguir un hallazgo y sus registros de eventos permite distinguirlos antes de cambiar una regla.",
          "next": "semantics"
        },
        {
          "label": "Desactive todas las reglas de supresión y reenvíe todos los hallazgos al mismo destino de correo electrónico.",
          "verdict": "avoid",
          "outcome": "El volumen de notificaciones puede aumentar mientras sigue sin identificarse el fallo de enrutamiento original.",
          "explain": "Eliminar la supresión de forma generalizada no revela en qué punto salió del flujo este hallazgo y puede saturar al equipo de respuesta. Primero siga el evento seleccionado."
        }
      ]
    },
    "semantics": {
      "prompt": "La regla suprime deliberadamente por correo electrónico un hallazgo de prioridad baja. ¿Qué debe confirmar la persona responsable de seguridad?",
      "choices": [
        {
          "label": "Confirme que el hallazgo siga disponible para investigarlo cuando sea necesario y documente exactamente qué acción posterior omite la supresión.",
          "verdict": "best",
          "outcome": "Las personas analistas pueden distinguir entre el filtrado de notificaciones y la pérdida del registro de investigación subyacente.",
          "explain": "La supresión necesita un significado explícito dentro del flujo de trabajo y un rastro de auditoría. Una ruta de notificación silenciosa no debe borrar sin aviso evidencia que el equipo necesita. "
        },
        {
          "label": "Considere que la supresión demuestra que el hallazgo es inofensivo y elimine su registro.",
          "verdict": "avoid",
          "outcome": "El equipo pierde la posibilidad de revisar más adelante el hallazgo y el recurso afectado.",
          "explain": "La supresión es una decisión de enrutamiento, no un veredicto sobre la amenaza. Conserve los registros según los requisitos de respuesta y retención."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Crear una regla sin un destino.** Un patrón por sí solo no notifica ni procesa nada.
- **Suponer que la regla detecta todos los hallazgos posibles.** Las reglas de supresión pueden impedir que los hallazgos archivados automáticamente lleguen a EventBridge.
- **Tratar una notificación como evidencia duradera.** Planifique una retención explícita para los hallazgos necesarios más allá del período de retención del servicio.
- **Usar un patrón amplio para cambios automatizados.** Restrinja la coincidencia y limite los permisos antes de habilitar la remediación.
- **Ignorar la frecuencia de los eventos repetidos.** Comprenda la agregación antes de interpretar los períodos de silencio como incidentes resueltos.
- **Probar solo el detector.** Compruebe la coincidencia de la regla, los permisos del destino, la entrega a los suscriptores y la transferencia al responsable.
:::

:::exam-lens Enfoque del examen
- Diferencie la producción de eventos del enrutamiento de EventBridge y el procesamiento del destino.
- Seleccione un patrón de evento que capture los hallazgos de seguridad requeridos.
- Reconozca el efecto de entrega de las reglas de supresión de GuardDuty.
- Elija destinos según las necesidades de notificación, automatización y retención.
- Compruebe la frecuencia de agregación y la visibilidad de los fallos posteriores.
:::

## Resumen

- GuardDuty envía los hallazgos a EventBridge, donde las reglas enrutan los eventos coincidentes a los destinos.
- Un detector operativo no garantiza una notificación o respuesta correctas.
- La supresión puede impedir que los hallazgos entren en los flujos de trabajo posteriores de EventBridge.
- Use almacenamiento explícito cuando necesite una retención más prolongada.
- Pruebe toda la ruta, incluidos los permisos del destino y la responsabilidad humana.
