---
id: awsscs-l-008
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: es
title: Reparar la entrega de registros de Lambda comprobando el rol y el grupo de registros
summary: Diagnostique el registro de Lambda verificando los permisos del rol de ejecución, el grupo de destino y el momento en que se obtiene
  la evidencia.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Remediate misconfiguration of resources
  - troubleshooting missing logs
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda Event Function logs to CloudWatch Logs
  checked: '2026-12-13'
  expect:
  - logs:CreateLogGroup
  - logs:CreateLogStream
  - logs:PutLogEvents
  - 5 to 10 minutes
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
Un equipo de servicios de pago implementa una función de Lambda para inspeccionar metadatos de transacciones sospechosas. La función devuelve invocaciones correctas, pero el grupo de CloudWatch Logs está vacío durante la revisión de un incidente. El ingeniero de plataforma debe determinar si la función no emite registros, carece de permisos de carga o escribe en otro grupo configurado.
:::

## Lo que necesita saber

### El productor y el destino

Lambda captura automáticamente los registros de invocación y los envía a CloudWatch Logs cuando el rol de ejecución de la función tiene los permisos necesarios. El nombre predeterminado del grupo de registros es `/aws/lambda/<function-name>`. Una función puede configurarse para usar otro grupo de registros, por lo que un grupo predeterminado vacío no es evidencia suficiente de que la entrega haya fallado. Comience por la configuración de la función y el rol de ejecución que está asociado realmente a la versión o al alias implementado.

AWS documenta tres acciones necesarias de CloudWatch Logs para que Lambda cargue registros: `logs:CreateLogGroup`, `logs:CreateLogStream` y `logs:PutLogEvents`. Cada una corresponde a un paso distinto. Un rol podría tener permiso para crear un flujo, pero no para escribir eventos, o podría no poder crear el grupo en el primer uso. Añadir permisos administrativos amplios oculta qué acción falta y amplía innecesariamente la autoridad de la función. Compare la política efectiva del rol con las acciones necesarias y el ámbito de recursos que usa el grupo de registros configurado.

La política administrada `AWSLambdaBasicExecutionRole` es una forma documentada de proporcionar estos permisos. En un entorno estrictamente controlado, la organización puede administrar una política equivalente con privilegios mínimos. El diagnóstico importante no consiste únicamente en comprobar el nombre de la política. Confirme que la función asume el rol de ejecución previsto y que sus permisos efectivos permiten las operaciones de carga para el grupo y los flujos seleccionados.

### Diferenciar la ausencia de registros de la demora en su visibilidad

AWS señala que los registros pueden tardar entre 5 y 10 minutos en aparecer después de una invocación. Registre la hora de la invocación y espere un intervalo adecuado antes de declarar que se han perdido. Compruebe el grupo de registros configurado para la función y, después, consulte ese grupo para el intervalo de tiempo pertinente. Confirme también que la invocación se produjo en la cuenta y la Región previstas. Una métrica de invocación correcta no demuestra que se hayan entregado los eventos de registro, y una consulta vacía en la Región o el grupo equivocados aporta poca información.

Si el grupo de registros existe, pero no tiene flujos ni eventos nuevos, compruebe los permisos del rol y la salida del entorno de ejecución de la función. Si hay eventos en otro grupo, es probable que el problema se deba a una suposición en la búsqueda de supervisión o en el panel. Si solo una función nueva carece de grupo, es posible que falte el permiso para crear el grupo. Si el grupo existe, pero el flujo no aparece o no se actualiza, inspeccione la autorización para crear flujos y escribir eventos.

Las instrucciones de registro personalizadas pueden añadir contexto a la salida capturada por el entorno de ejecución. Procure que los registros de seguridad sean útiles y acotados: incluya identificadores de correlación y categorías de errores, pero no escriba credenciales, datos completos de pago ni cargas útiles confidenciales en un registro operativo general. Reparar el registro no debe provocar un incidente de exposición de datos. Cuando una función registra eventos estructurados, asegúrese de que la consulta y la alerta tengan como objetivo los nombres de campo que emite esa versión.

## Cómo funciona en la práctica

Use una invocación de prueba controlada con un identificador de solicitud inocuo. Primero, lea la configuración de la función e identifique su rol de ejecución y su grupo de registros. Después, inspeccione la política del rol e invoque la función una vez. Tras el intervalo de visibilidad documentado, consulte el grupo identificado para la hora de la prueba.

```bash
aws lambda get-function-configuration --function-name risk-inspector --region us-east-1
aws iam get-role --role-name risk-inspector-execution
aws lambda invoke --cli-binary-format raw-in-base64-out --function-name risk-inspector --payload '{"requestId":"log-check-2026-12-13"}' response.json --region us-east-1
```

El archivo de respuesta describe el resultado de la invocación; no es el registro. El analista usa la configuración devuelta de la función para determinar el grupo de destino y comprueba que el rol de ejecución tenga las tres acciones necesarias de Logs. Importa el rol de ejecución implementado, no un rol con nombre similar asociado a una función de desarrollo.

Una corrección de alcance limitado puede añadir únicamente la acción de registro que falta para los recursos de registros previstos. Si la función usa un grupo de registros personalizado, verifique que su configuración y su política coincidan. Si se selecciona la política administrada básica, compruebe que esté asociada al rol que usa actualmente la función. Evite modificar el rol de un operador humano, porque el productor asume su rol de ejecución durante la invocación.

Después de corregir la política, vuelva a invocar la función y busque el nuevo identificador de solicitud. Confirme la marca de tiempo del evento, el grupo y el flujo. Si el grupo está poblado, pero la alerta de seguridad sigue sin activarse, pase a revisar la consulta de la alerta, el filtro de métricas o la configuración de la alarma. La entrega del productor y la detección posterior son etapas distintas. Una carga correcta de registros no demuestra que una consulta reconozca el evento ni que una acción de alarma sea válida.

### Comparación de diagnóstico

| Observación | Comprobación | Interpretación |
|---|---|---|
| No hay grupo predeterminado y se configuró un destino personalizado | Configuración de registro de la función | Es posible que la búsqueda use el grupo equivocado |
| Una función nueva no tiene grupo después de la invocación | Permiso `CreateLogGroup` y rol efectivo | Es posible que se haya bloqueado la creación inicial del destino |
| El grupo existe, pero no aparece ningún flujo de eventos | `CreateLogStream` y hora de invocación | Problema de creación del flujo o de sincronización |
| El flujo existe, pero no se escribe ningún evento | `PutLogEvents` y salida del entorno de ejecución | Problema de permisos de escritura o del comportamiento del productor |
| Los registros aparecen después de varios minutos | Intervalo de tiempo de la consulta y demora de ingesta | Retraso de visibilidad, no necesariamente pérdida |

### Usar una comparación controlada

Cuando la función tiene varias versiones o alias publicados, compare la configuración de registro y el rol de ejecución de la versión que realmente recibió tráfico. A veces los equipos reparan el rol asociado a `$LATEST` mientras que producción invoca una versión numerada con otra configuración de rol. Compruebe juntos el destino de la invocación, la versión de la función y el ARN del rol. Una prueba con el nombre de función sin calificador puede usar una configuración distinta de la de una asignación de origen de eventos o una integración de API que use un alias.

Para mantener un registro conciso de la evidencia, capture el nombre y la versión de la función, la Región, la marca de tiempo de la invocación, el ARN del rol de ejecución, el grupo de registros configurado y el identificador de solicitud de prueba. Oculte las cargas útiles y las credenciales. Si se actualizó el rol, registre el cambio de política y realice la prueba solo después de que la nueva configuración esté activa. Luego, confirme que el evento coincidente aparece en el flujo de destino. Así se evita afirmar una recuperación basándose en registros de otra implementación o en una invocación manual que no siguió la ruta de producción.

### Revisión de registros: seguir por separado al productor y al destino

El estado de invocación correcta confirma que el controlador terminó, no que un registro haya llegado al grupo que se está revisando. Inspeccione la Región configurada para la función y el nombre del grupo de registros, y verifique si la función crea o utiliza otro grupo. Compruebe que el rol de ejecución tenga las acciones necesarias de CloudWatch Logs y el alcance de recursos adecuado; después, inspeccione los errores recientes que indiquen escrituras denegadas. Otorgar permisos amplios no es el primer paso de diagnóstico. Compare una invocación controlada que emita una marca distintiva y no confidencial con el grupo y la hora esperados. Si la marca aparece en otro lugar, corrija la suposición o configuración del destino; si no aparece ningún registro y hay un error de permisos, realice el cambio mínimo aprobado en el rol y vuelva a probar. No escriba secretos ni datos de transacciones en la salida de diagnóstico. Centre la revisión en determinar si el productor emitió el registro, si el rol pudo entregarlo y si la persona revisora consultó el destino correcto.

:::predict Las invocaciones de Lambda se completan correctamente, pero el grupo de CloudWatch Logs esperado está vacío durante la revisión. ¿Qué debe comparar la persona ingeniera de plataforma antes de cambiar los permisos?
Compruebe si la función emite datos a la salida estándar o mediante la biblioteca de registro; inspeccione el grupo de registros y la Región configurados, y compare los permisos de registro del rol de ejecución con los errores recientes de entrega. Confirme cuál es el grupo esperado y realice una invocación nueva antes de concluir que la causa es la falta de permisos.
:::

:::warning Errores comunes
- **Inspeccionar solo el grupo predeterminado.** Lea el destino configurado para la función, ya que puede cambiarse.
- **Conceder de inmediato acceso amplio a Logs.** Identifique qué acción necesaria falta y limite el alcance de la corrección.
- **Comprobar el rol del desarrollador.** Lambda usa su rol de ejecución, así que inspeccione el rol asociado a la función implementada.
- **Buscar inmediatamente después de la invocación.** Tenga en cuenta el intervalo de visibilidad documentado de 5 a 10 minutos.
- **Confundir el éxito de la invocación con el del registro.** La ejecución del entorno de ejecución y la entrega a CloudWatch cuentan con evidencias distintas.
- **Registrar datos de entrada confidenciales para demostrar la entrega.** Use un marcador de correlación inocuo y mantenga los datos de las cargas útiles fuera de los registros de diagnóstico.
:::

:::exam-lens Enfoque del examen
- Identifique el rol de ejecución de Lambda y el grupo de registros de CloudWatch configurado.
- Recuerde los tres permisos de carga: crear el grupo, crear el flujo y escribir eventos de registro.
- Diferencie los fallos de autorización del rol de un grupo, una Región o un intervalo de tiempo equivocados.
- Tenga en cuenta la demora documentada antes de que aparezcan los registros.
- Verifique la entrega con un evento de prueba nuevo y no confidencial.
:::

## Resumen

- El registro de Lambda depende de los permisos asociados al rol de ejecución de la función.
- El destino predeterminado es `/aws/lambda/<function-name>`, pero se puede configurar otro grupo.
- La creación del grupo, la creación del flujo y la escritura de eventos requieren acciones de Logs distintas.
- Confirme la nueva evidencia después de una invocación de prueba segura antes de cerrar el problema.
