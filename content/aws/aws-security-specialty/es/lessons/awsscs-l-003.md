---
id: awsscs-l-003
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.1
lang: es
title: Diseñe alarmas que generen señales de seguridad útiles
summary: Elija alarmas de métricas o registros, gestione deliberadamente los datos faltantes y valide las notificaciones antes de depender de
  una alerta.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Create metrics, alerts, and dashboards to detect anomalous data and events
  - Create and manage automations to perform regular assessments and investigations
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Alarms.html
  title: Using Amazon CloudWatch alarms
  checked: '2026-12-13'
  expect:
  - A metric alarm watches a single CloudWatch metric
  - An alarm invokes actions only when the alarm changes state
  - You can specify how each alarm treats missing data
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms (AWS)
  checked: '2026-12-13'
  expect:
  - CloudWatch doesn't test or validate the actions that you specify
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
Una empresa de logística ve que el panel de CloudWatch se pone gris para la alarma de tasa de errores de una API crítica durante un despliegue. El equipo de guardia supuso que el color gris significaba que todo estaba bien y no advirtió que la métrica había dejado de recibirse. Una segunda alarma permanece en rojo porque usa un ARN de tema de SNS no válido. El responsable de la supervisión debe hacer que los estados sean interpretables y verificar que las acciones de alarma lleguen a una persona responsable real.
:::

## Lo que necesita saber

### Las métricas y los registros responden a preguntas distintas

Una alarma de métricas de CloudWatch supervisa una métrica o el resultado de una expresión de matemática de métricas. Compara los valores con un umbral a lo largo de los períodos de evaluación. Esto es útil cuando una carga de trabajo emite una señal numérica estable, como los errores de solicitudes o la profundidad de una cola. Las dimensiones son importantes: es posible que una métrica con un espacio de nombres, nombre o conjunto de dimensiones incorrectos no contenga los datos que espera la alarma.

Una alarma de registros evalúa los resultados de una consulta programada de CloudWatch Logs Insights. Puede detectar patrones en los datos de registros sin crear antes filtros de métricas. Úsela cuando la condición se exprese de manera natural como una consulta sobre eventos, por ejemplo, un patrón recurrente de rechazos de autenticación. Incluya en el diseño una revisión del costo de la consulta, la programación, la retención de registros y el tiempo de evaluación. Ni las alarmas de métricas ni las de registros entienden el contexto empresarial, a menos que la señal o la consulta lo expresen.

Las alarmas compuestas combinan los estados de otras alarmas mediante una expresión de regla. Pueden reducir el ruido al notificar solo cuando se cumple una combinación de condiciones. Por ejemplo, puede ser necesario que una alarma de infraestructura y una alarma de errores de la aplicación estén ambas en estado de alarma antes de que se envíe una notificación general de incidente. Las alarmas compuestas pueden enviar notificaciones de SNS y crear registros de investigación o incidentes, pero no pueden realizar acciones de EC2 ni de Auto Scaling. Mantenga visibles las alarmas subyacentes para facilitar el diagnóstico.

### Estado y datos faltantes

Una alarma puede estar en `OK`, `ALARM` o `INSUFFICIENT_DATA`. `INSUFFICIENT_DATA` no equivale automáticamente ni al éxito ni al error. Algunos recursos emiten métricas solo bajo ciertas condiciones. AWS da como ejemplo un volumen de EBS sin adjuntar, que quizá no envíe datos de métricas. La interpretación correcta depende del recurso supervisado y de la cadencia esperada de la señal.

Decida cómo deben tratarse los datos faltantes. En una métrica de latido, los datos faltantes pueden indicar que falló la carga de trabajo o la ruta de telemetría. En una métrica que se emite solo cuando hay actividad, la ausencia de puntos de datos puede ser normal. Documente el comportamiento esperado y configure según corresponda el ajuste de datos faltantes de la alarma. Cree también una supervisión independiente para las canalizaciones de telemetría cuando una falla pudiera dejar ciegas alertas importantes.

### Acciones y confiabilidad de las notificaciones

Las alarmas de CloudWatch pueden invocar acciones como publicar en SNS, iniciar una investigación o crear un elemento de OpsItem o un incidente, según el tipo de alarma. CloudWatch no valida que las acciones configuradas existan ni detecta todos los errores al intentar invocar acciones inexistentes. Guardar la configuración de una alarma no demuestra que la notificación se haya entregado correctamente.

Por lo general, las acciones de alarma se ejecutan cuando la alarma cambia de estado. Las acciones de Auto Scaling son una excepción y pueden seguir invocándose una vez por minuto mientras la alarma permanezca en su nuevo estado. Esta distinción es importante al diagnosticar notificaciones duplicadas o comportamientos repetidos de escalado. Use el historial de alarmas para examinar los cambios de estado y las marcas de tiempo. CloudWatch conserva el historial de alarmas durante 30 días, por lo que debe exportar o capturar evidencia por separado si la política exige una retención más prolongada.

Las alarmas de métricas entre cuentas pueden supervisar métricas de otras cuentas cuando está habilitada la funcionalidad entre cuentas. Algunas combinaciones tienen limitaciones, incluidas las alarmas compuestas entre cuentas. La arquitectura de supervisión central debe tener en cuenta los tipos de alarmas compatibles y el acceso a las métricas, en lugar de suponer que todas las alarmas pueden trasladarse sin cambios a la cuenta de seguridad.

| Tipo de alarma | Entrada evaluada | Cuándo resulta útil | Consideración de diseño |
|---|---|---|---|
| Alarma de métricas | Métrica o resultado de matemática de métricas | Una señal numérica tiene un significado estable | Espacio de nombres, dimensiones, períodos y elección para los datos faltantes correctos |
| Alarma de registros | Resultado de una consulta programada de Logs Insights | Un patrón se expresa con mayor facilidad sobre eventos de registros | Alcance de la consulta, programación, permisos y disponibilidad de registros |
| Alarma compuesta | Estados de otras alarmas | Una combinación puede reducir el ruido | Los estados subyacentes deben seguir siendo diagnosticables; no admite acciones de EC2 |

## Cómo funciona en la práctica

El equipo de logística supervisa el recuento de errores de una API y un latido de telemetría. La alarma de errores avisa al responsable del servicio cuando se supera el umbral definido durante los períodos seleccionados. La alarma de latido trata los datos faltantes como un problema porque se espera que el agente publique continuamente. Esto evita que un recopilador silencioso haga que el panel principal parezca tranquilo.

El equipo configura un destino de notificación y luego lo valida mediante un cambio controlado. Confirma el ARN y la política del tema de SNS, verifica la suscripción y provoca una transición de estado segura mediante una alarma de prueba que no sea de producción o el mecanismo documentado `SetAlarmState`. Un estado forzado es temporal hasta la siguiente comparación de la alarma, por lo que prueba la ruta de notificación, pero no demuestra que la métrica sea correcta. El equipo comprueba por separado que la alarma tenga el espacio de nombres, el nombre de métrica y las dimensiones previstos.

Por ejemplo, la revisión de la definición de la alarma registra estas decisiones:

```text
Señal: Api5xxCount
Fuente: métrica de aplicación del servicio de producción
Dimensiones: Service=shipping-api, Environment=prod
Datos ausentes: se consideran incumplimiento para el latido de telemetría independiente
Acción: tema de SNS a cargo del grupo de plataforma de guardia
Evidencia de prueba: transición de estado, recepción de notificación y confirmación del responsable
```

El equipo evita configurar los datos faltantes como incumplimiento del umbral para todas las métricas. Algunas métricas son dispersas por naturaleza. En esos casos, el responsable compara el período de la alarma con la emisión esperada y decide si debe ignorarse un punto faltante, tratarse como incumplimiento del umbral o tratarse como un valor que no lo incumple. Se documenta el motivo para que los cambios futuros no reduzcan distintos patrones de telemetría a una sola política.

Para reducir las notificaciones repetidas, el equipo crea una alarma compuesta sobre una alarma de estado del servicio y una alarma de anomalía relevante para la seguridad. La alarma compuesta envía una notificación cuando se cumple la combinación documentada. Las alarmas subyacentes permanecen en el panel para que las consulte la persona que responde al incidente. El equipo no usa una alarma compuesta para realizar una acción de EC2 porque ese tipo de acción no es compatible.

Después del despliegue, el responsable de la supervisión revisa el historial de alarmas, las transiciones de estado y la evidencia de entrega. Si una alarma permanece en `INSUFFICIENT_DATA`, la investigación comprueba las condiciones de publicación de métricas del recurso, las dimensiones, el acceso a la cuenta y la Región. Si permanece en `ALARM` sin notificación, el equipo comprueba la acción configurada, los permisos del tema, el estado de la suscripción y el historial. Son rutas de falla distintas y no deben reducirse a una afirmación vaga de que CloudWatch no funciona.

### Revisión de alarmas: distinguir el estado de la entrega

El panel gris no le indica a quien responde que la API se recuperó. Inspeccione el motivo del estado de la alarma, los períodos de evaluación, el umbral y el tratamiento de los datos faltantes; luego confirme que la métrica esperada siga llegando durante la implementación. Si la métrica dejó de llegar, la alarma podría estar en estado de datos insuficientes y no en estado normal. Para la alarma que permanece roja, valide el ARN del tema SNS configurado frente al tema previsto y compruebe que la acción de la alarma tenga permiso para publicar en él. El estado correcto de una alarma y la entrega de una notificación son comprobaciones de aceptación distintas. Use una ventana de prueba controlada con la persona de respuesta presente, registre el cambio de estado y el resultado de entrega, y restablezca la configuración de producción aprobada al terminar la prueba. Asigne el destino de notificación a una persona responsable que pueda mantenerlo. Así se evita interpretar un color como prueba de que la detección o la respuesta funcionan.

:::predict Una alarma de API crítica se pone gris durante una implementación y otra permanece roja porque su ARN del tema SNS no es válido. ¿Qué debe comprobar primero la persona responsable de la supervisión?
Considere el gris como datos insuficientes o faltantes hasta comprobar la configuración de la alarma y el flujo de métricas, no como señal de buen estado. Por separado, valide el ARN exacto del tema SNS, los permisos y la entrega mediante una prueba controlada de la acción de alarma; después, documente el estado de evaluación y la recepción por parte de quien responde.
:::

:::warning Errores comunes
- **Interpretar `INSUFFICIENT_DATA` como un estado saludable.** Determine si debería haberse emitido la métrica y, cuando corresponda, genere alarmas ante la falta de telemetría.
- **Suponer que se validó la acción de la alarma.** Confirme que el destino exista y realice una prueba segura de notificación integral.
- **Usar una alarma de métricas para un patrón de eventos sin una métrica.** Considere una alarma de registros o un flujo de resultados del servicio cuando se ajusten mejor a la señal.
- **Permitir que una alarma compuesta oculte los estados de sus componentes.** Mantenga visibles las alarmas subyacentes para facilitar el diagnóstico.
- **Aplicar una sola política de datos faltantes a todas las métricas.** Adapte el comportamiento a la cadencia esperada de la señal.
- **Confundir la prueba del estado de la alarma con la validación de la métrica.** Un estado forzado prueba la entrega de la acción, no la definición de la métrica.
:::

:::exam-lens Enfoque del examen
- Seleccione alarmas de métricas, registros o compuestas según la señal y la decisión prevista.
- Interprete `INSUFFICIENT_DATA` en relación con la publicación esperada de métricas.
- Verifique los destinos de las acciones y distinga la evaluación de alarmas de la entrega de notificaciones.
- Use condiciones compuestas para reducir el ruido y conservar los detalles necesarios para el diagnóstico.
- Tenga en cuenta las limitaciones entre cuentas y las de tipos de acciones en diseños centralizados.
:::

## Resumen

- Las alarmas de métricas evalúan valores de métricas, mientras que las alarmas de registros evalúan resultados de consultas programadas.
- Las alarmas compuestas combinan estados de alarmas y pueden reducir el ruido de las notificaciones.
- El tratamiento de datos faltantes debe ajustarse al patrón de publicación esperado de la señal.
- CloudWatch no valida las acciones configuradas, así que pruebe la entrega real.
- El historial de alarmas ayuda a diagnosticar transiciones de estado, pero su retención es limitada.
