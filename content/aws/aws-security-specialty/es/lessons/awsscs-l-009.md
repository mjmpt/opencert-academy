---
id: awsscs-l-009
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: es
title: Diagnostique las brechas en las alarmas de CloudWatch y la falsa confianza
summary: Rastree una alerta desde la entrada de métricas o registros hasta el estado de la alarma y la configuración de acciones.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Analyze the functionality, permissions, and configuration of resources
  - Create metrics, alerts, and dashboards
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Alarms.html
  title: Using Amazon CloudWatch alarms
  checked: '2026-12-13'
  expect:
  - A metric alarm watches a single CloudWatch metric
  - A log alarm monitors the results of a CloudWatch Logs Insights query
  - CloudWatch doesn’t test or validate the actions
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
Un centro de operaciones de seguridad no recibe ninguna notificación cuando los fallos de autenticación aumentan bruscamente en una aplicación. El panel de CloudWatch muestra un gráfico, pero quienes responden a incidentes no pueden determinar si la alarma evaluó los datos previstos, pasó al estado ALARM o no pudo invocar su acción. El propietario del servicio necesita una secuencia de diagnóstico que mantenga clara la diferencia entre la detección y la notificación.
:::

## Lo que necesita saber

### Siga la cadena de alertas

Una alarma de CloudWatch es una cadena de dependencias. Una alarma de métricas evalúa una métrica o una expresión de operaciones matemáticas con métricas frente a un umbral durante períodos de evaluación. Una alarma de registros evalúa los resultados de una consulta programada de CloudWatch Logs Insights. Una alarma compuesta evalúa los estados de otras alarmas. Después, la alarma puede invocar acciones configuradas, como publicar en un tema de SNS o crear una investigación o un incidente. Un gráfico del panel no demuestra que toda esta cadena funcione.

Si falta una notificación, inspeccione primero el estado y el historial de la alarma. Si nunca pasó a ALARM, solucione los problemas de la entrada, las dimensiones, la consulta, el umbral, el período o el tratamiento de los datos faltantes. Si pasó a ALARM pero no llegó ninguna notificación, inspeccione la acción configurada y el destino. CloudWatch no valida que las acciones configuradas existan, y AWS advierte que no detecta ciertos errores resultantes de las acciones de SNS o EC2. Por lo tanto, una alarma puede evaluarse correctamente mientras su ruta posterior no funciona.

Una alarma de métricas identifica una métrica o expresión específica. Las dimensiones forman parte de la identidad de la métrica. Una métrica personalizada con el espacio de nombres y el nombre correctos, pero sin las dimensiones necesarias, podría no representar la carga de trabajo prevista. En el caso de una alarma de registros, la consulta programada de Logs Insights debe devolver el resultado agregado esperado. Confirme la selección del grupo de registros, el intervalo de tiempo, las suposiciones de análisis sintáctico y los campos devueltos por la consulta antes de cambiar el umbral de la alarma. De lo contrario, la respuesta podría ocultar un defecto de ingesta o de consulta al facilitar que se supere el umbral.

### Interprete cuidadosamente los estados de alarma

`OK` significa que los datos evaluados no superan el umbral según la regla configurada. `ALARM` significa que se infringe la regla. `INSUFFICIENT_DATA` significa que la alarma no tiene datos suficientes para evaluarse según la configuración; esto puede ocurrir cuando un recurso no emite métricas en determinadas condiciones o cuando faltan datos de métricas. AWS documenta que algunos recursos no emiten datos de métricas en estados específicos y que cada alarma puede especificar cómo se tratan los datos faltantes. No suponga que todo estado `INSUFFICIENT_DATA` indica un ataque o un fallo del servicio de alarmas.

Las alarmas compuestas pueden reducir el ruido al requerir una combinación de estados de las alarmas subyacentes. Este filtrado también crea una dependencia: una alarma compuesta que permanece en OK puede reflejar una condición falsa en una de las alarmas secundarias. Rastree cada alarma secundaria y verifique su estado, entrada e historial de evaluación. Las alarmas compuestas pueden enviar notificaciones y crear ciertos registros operativos, pero no pueden realizar acciones de EC2 ni de Auto Scaling. Seleccione acciones que correspondan al tipo de alarma y a la respuesta prevista.

Las acciones de alarma se ejecutan cuando cambia el estado, con una excepción documentada para las acciones de Auto Scaling. Una prueba que establece manualmente el estado de una alarma es temporal hasta la siguiente comparación. No confunda una notificación de prueba o un cambio de estado con una prueba de que la consulta de métricas o registros subyacente sea correcta. Mantenga controladas las pruebas de producción y registre qué etapa ejercitó cada prueba.

## Cómo funciona en la práctica

Para una alerta de fallos de autenticación, comience con un intervalo de tiempo conocido y un evento de prueba inocuo. Confirme que el registro de origen llegó al grupo de registros previsto. Ejecute directamente la consulta de Logs Insights y compruebe que devuelve el recuento que debe evaluar la alarma. Después, inspeccione el historial de estado de la alarma y el destino de acción configurado.

```text
Entrada: eventos de autenticación de la aplicación
Consulta: contar los fallos coincidentes por ventana de evaluación
Alarma: comparación del umbral durante períodos configurados
Acción: tema de SNS o flujo de incidentes aprobado
```

Para una alarma de métricas, inspeccione el espacio de nombres, el nombre de la métrica, las dimensiones, la estadística, el umbral y los períodos de evaluación. Para una alarma de registros, inspeccione la consulta, la programación, los grupos seleccionados y el resultado agregado. Para una alarma compuesta, rastree la expresión de la regla y cada alarma a la que hace referencia. No ajuste las tres capas a la vez. Corrija un defecto identificado, vuelva a ejecutar la prueba y registre si la alarma cambia de estado y si el destino de la acción recibe la notificación.

Una tabla de investigación práctica en el registro del incidente puede incluir la marca de tiempo, la evidencia del productor, el resultado de la entrada de la alarma, el estado de la alarma y el resultado de la acción. Si el evento de registro nunca llegó, corrija el registro del productor antes de modificar la alarma. Si el resultado de la consulta es cero aunque el evento esté presente, inspeccione el análisis sintáctico y los filtros. Si la alarma pasa a ALARM pero el suscriptor de SNS no recibe nada, valide el ARN del tema, la política del tema, las suscripciones y cualquier estado de entrega pertinente. Si la acción de la alarma no es válida, repare ese destino y pruébelo por separado.

Por último, verifique la ruta de recuperación. Una alarma que pasa a ALARM una vez, pero no vuelve a OK, puede tener una entrada obsoleta, un comportamiento relacionado con los datos faltantes o un umbral inadecuado para el patrón operativo. El objetivo es solucionar los problemas de toda la solución de supervisión de seguridad, no limitarse a hacer que aparezca un mosaico de color en el panel. Conserve evidencia suficiente para mostrar qué etapa se probó y qué cambió.

### Comparación de diagnósticos

| Etapa de la alarma | Evidencia que se debe inspeccionar | Fallo habitual |
|---|---|---|
| Productor e ingesta | Evento de registro o métrica en la cuenta, la región y el intervalo de tiempo previstos | Faltan datos de origen o el ámbito es incorrecto |
| Entrada de la alarma | Dimensiones de la métrica o resultado de Logs Insights | Identidad de métrica, consulta o filtro incorrectos |
| Evaluación | Estado e historial de la alarma | Umbral, períodos o comportamiento de datos faltantes |
| Regla compuesta | Estados de las alarmas secundarias y expresión de la regla | Una dependencia nunca alcanza el estado requerido |
| Acción | Destino configurado y evidencia de entrega | Destino de SNS o de incidentes no válido o no autorizado |

### Revisión de diagnóstico: mantener el límite entre detección y respuesta

Empieza por la métrica exacta, el espacio de nombres, las dimensiones y el intervalo de tiempo que aparecen en el panel. Confirma que la alarma evalúe la misma serie y no un gráfico parecido, y revisa el historial de estados alrededor del aumento. Si no hubo una transición a ALARM, investiga el umbral, los períodos de evaluación, la estadística y la configuración de datos faltantes antes de modificar el destino de notificación. Si la alarma sí pasó a ALARM, revisa su configuración e historial de acciones, verifica el ARN del tema de SNS y los permisos para publicar, y comprueba si la entrega llegó al suscriptor. Confirmar la entrega de una notificación tampoco demuestra que la persona de respuesta la haya visto o confirmado, así que incluye una prueba de recepción por parte del personal de guardia en el ejercicio de respuesta. Mantén alineadas las marcas de tiempo del evento y de la alarma, ya que la publicación tardía de métricas puede cambiar la evaluación. Usa una señal de prueba controlada y una persona de respuesta identificada para validar toda la cadena sin generar una alarma de producción sin límites. Documenta dónde se interrumpió la cadena, aplica una corrección acotada y repite la misma comprobación de evidencias.

:::predict Los fallos de autenticación aumentan bruscamente y el panel muestra un gráfico, pero nadie del equipo de respuesta recibió un aviso. ¿Qué secuencia permite demostrar si falló la detección o la notificación?
Primero revisa la métrica y las dimensiones de la alarma, el umbral, la ventana de evaluación, el historial de estados y el tratamiento de datos faltantes. Si pasó a ALARM, verifica la acción configurada, el ARN del tema, el permiso para publicar y el registro de entrega mediante una prueba controlada. Un gráfico por sí solo no demuestra que se haya evaluado la alarma ni que se haya enviado una notificación.
:::
```oca-lab
{
  "id": "awsscs-009-alarm-to-notification",
  "type": "branch",
  "title": "Determina dónde se interrumpió la cadena de alertas de autenticación",
  "start": "evaluate",
  "nodes": {
    "evaluate": {
      "prompt": "Los fallos de autenticación aumentan bruscamente y el panel muestra la métrica, pero el equipo de respuesta no recibe avisos. ¿Cuál es la primera distinción que debe comprobarse?",
      "choices": [
        {
          "label": "Sustituye de inmediato el tema de SNS porque toda alerta silenciosa tiene que deberse a un fallo de notificación.",
          "verdict": "avoid",
          "outcome": "No se investiga una posible discrepancia en la métrica o en la evaluación, y quizá el destino no sea la causa.",
          "explain": "Primero determina si la alarma pasó a ALARM. Si no lo hizo, investiga la serie evaluada y su configuración antes de revisar la ruta de acciones."
        },
        {
          "label": "Revisa las dimensiones exactas de la métrica de la alarma y el historial de estados para determinar si pasó a ALARM.",
          "verdict": "best",
          "outcome": "La siguiente comprobación se elige según si la detección evaluó la serie prevista y cambió de estado.",
          "explain": "Un gráfico no demuestra que se haya evaluado la alarma. La métrica, las dimensiones, el umbral y el historial de estados permiten establecer si hubo detección.",
          "next": "notify"
        }
      ]
    },
    "notify": {
      "prompt": "El historial de la alarma confirma una transición a ALARM, pero nadie del equipo de respuesta recibió el mensaje. ¿Qué debe verificar la persona responsable?",
      "choices": [
        {
          "label": "Reduce aún más el umbral de la alarma y espera otro aumento de fallos de autenticación.",
          "verdict": "avoid",
          "outcome": "Cambiar el umbral de detección no aporta pruebas sobre el fallo de la acción de notificación.",
          "explain": "La alarma ya pasó a ALARM. Revisa la acción configurada y los registros de entrega, y luego haz una prueba con una persona de respuesta presente."
        },
        {
          "label": "Comprueba el ARN del tema configurado, la autorización para publicar, el historial de acciones y la entrega al suscriptor mediante una prueba controlada.",
          "verdict": "best",
          "outcome": "La persona responsable puede determinar si falló la acción, el permiso del tema o la entrega final.",
          "explain": "Una vez confirmada la detección, sigue la cadena de notificación y verifica la recepción. Un gráfico válido o el estado de la alarma por sí solos no demuestran que el aviso se haya entregado."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Tratar un gráfico del panel como una prueba de la alarma.** Compruebe por separado la entrada y el historial de estado de la alarma.
- **Reducir el umbral antes de validar la consulta.** Confirme que el evento se haya ingerido y que la consulta devuelva el recuento previsto.
- **Interpretar `INSUFFICIENT_DATA` como una señal de ataque.** Compruebe si el recurso supervisado emite datos en ese estado y revise el tratamiento de los datos faltantes.
- **Suponer que CloudWatch validó una acción de SNS.** Verifique que el destino exista y pueda recibir la acción.
- **Ignorar las alarmas secundarias de una alarma compuesta.** Rastree todas las condiciones de la regla compuesta.
- **Usar un cambio manual de estado como prueba integral.** Prueba un estado temporal, no la ruta del productor ni de la consulta.
:::

:::exam-lens Enfoque del examen
- Diferencie las entradas de las alarmas de métricas, registros y compuestas.
- Rastree los fallos desde los datos del productor hasta la evaluación de la alarma y la entrega de la acción.
- Interprete `INSUFFICIENT_DATA` teniendo en cuenta los datos faltantes y el comportamiento del recurso.
- Valide las dimensiones, los resultados de las consultas, el historial de estado y los destinos de acción configurados.
- Reconozca que las alarmas compuestas pueden reducir el ruido, pero dependen de que las alarmas secundarias sean correctas.
:::

## Resumen

- Que un gráfico funcione no demuestra que funcione una acción de alarma.
- Las dimensiones de las métricas y los resultados de las consultas de Logs Insights determinan qué evalúa la alarma.
- El historial de estado permite distinguir los problemas de entrada y evaluación de los problemas de entrega de acciones.
- CloudWatch no valida que se pueda usar cada destino de acción configurado.
- La verificación integral debe probar cada etapa con un evento controlado.
