---
id: awsscs-l-017
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: es
title: Opere las reglas de borde con registro y cambios controlados
summary: Use los registros, las métricas y las acciones de reglas por etapas de AWS WAF para solucionar problemas de seguridad en el borde sin
  perder evidencias ni disponibilidad.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/logging.html
  title: Logging AWS WAF protection pack traffic
  checked: '2026-12-13'
  expect:
  - detailed information about traffic that is analyzed by your web ACL
  - CloudWatch Logs log group
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
  title: Testing and tuning your AWS WAF protections
  checked: '2026-12-13'
  expect:
  - test and tune it in a staging or testing environment
  - count mode with your production traffic
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - propagation time can be from a few seconds to a number of minutes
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
Un servicio de programación de citas médicas trasladó su API pública detrás de CloudFront y asoció una ACL web de AWS WAF. Después de habilitar un grupo de reglas administradas, algunos clientes móviles reciben respuestas 403 de forma intermitente, mientras que el origen informa respuestas correctas para muchas otras llamadas. El ingeniero de seguridad de guardia necesita evidencias que vinculen la decisión en el borde con una regla, una solicitud y la versión afectada antes de cambiar la aplicación de reglas.
:::

## Lo que necesita saber

### Evidencias de los registros de WAF

El registro de AWS WAF puede proporcionar información detallada sobre el tráfico analizado por una ACL web. Los registros incluyen cuándo WAF recibió una solicitud, los detalles de la solicitud y las reglas que coincidieron. Los destinos incluyen un grupo de registros de Amazon CloudWatch Logs, un bucket de Amazon S3 o un flujo de entrega de Amazon Data Firehose. Elija el destino según cómo busque, conserve y reenvíe los datos de seguridad el equipo. Una canalización de análisis centralizada puede favorecer un flujo o un bucket, mientras que las consultas operativas inmediatas pueden favorecer CloudWatch Logs.

El registro y el muestreo de solicitudes son rutas de recopilación independientes. La configuración de registro de WAF afecta a los registros de WAF, y la redacción de campos para el registro no controla automáticamente el muestreo de solicitudes ni la recopilación de Security Lake. La configuración de protección de datos rige las exclusiones o el enmascaramiento en los mecanismos de recopilación pertinentes. Antes de habilitar la recopilación, identifique los campos sensibles de las solicitudes, la política de acceso, la retención y las copias posteriores. Un destino de registros con permisos amplios puede exponer tokens, datos personales o identificadores de sesión aunque la aplicación esté protegida por otros medios.

### Diagnosticar una solicitud bloqueada

Comience con una marca de tiempo visible para el cliente, el nombre de host, la ruta, el método y un identificador de solicitud, si está disponible. Correlacione esas evidencias con los registros de WAF y CloudFront y, después, inspeccione la regla que terminó la evaluación y el grupo de reglas coincidente. Compare la solicitud con una solicitud correcta conocida de la misma versión del cliente. Busque diferencias en los encabezados, la estructura del cuerpo, la codificación o el tamaño de la solicitud. Una respuesta 403 por sí sola no permite determinar si la generó WAF, el origen u otra capa.

Las métricas y las solicitudes de muestra ayudan a identificar tendencias, pero no sustituyen a los registros completos. El muestreo ofrece una vista de las solicitudes evaluadas. Los registros permiten investigaciones detalladas cuando están habilitados y se entregan. Si un equipo habilita el registro después de un incidente, la configuración posterior no reconstruye las solicitudes anteriores. Establezca una referencia antes de cambiar la aplicación de reglas y conserve el intervalo de tiempo necesario para responder a incidentes.

### Ajustar e implementar una corrección

AWS recomienda validar los cambios en un entorno de ensayo o pruebas y, después, usar el modo de recuento con tráfico de producción antes de habilitarlos. El modo de recuento sirve para estimar el impacto, pero no demuestra que todos los flujos de trabajo de los usuarios sean seguros. Ejecute flujos de trabajo representativos y compare las coincidencias contabilizadas con el comportamiento de la aplicación. Si un grupo de reglas administradas marca una solicitud legítima, investigue la regla exacta y el componente de la solicitud. Elija una exclusión limitada o una condición de reducción del alcance y, después, repita la validación.

Los cambios en las ACL web y los recursos relacionados pueden tardar de segundos a minutos en propagarse, con diferencias temporales entre ubicaciones. Durante una implementación, conserve la configuración anterior que se sabe que funciona e indique el criterio para activar la reversión. Si el comportamiento varía según la ubicación geográfica o persiste después de un cambio, tenga en cuenta la propagación y el comportamiento de la caché, pero use registros e identificadores de solicitud en lugar de suponer que cualquiera de ellos es la causa. Una reversión es otra actualización de configuración y también requiere verificación.

### Proteger la ruta de registro

Los registros deben facilitar la investigación sin convertirse en otra fuente de exposición de datos. Restrinja los permisos de escritura al servicio de entrega y los permisos de lectura a los roles de analista aprobados. Aplique una retención acorde con la respuesta a incidentes y la política de la organización. Evite incluir registros sin procesar en tickets o chats cuando contengan valores sensibles. Cuando se aplique la redacción o la protección de datos, verifique el comportamiento en la ruta de recopilación real. Revise también el acceso a las exportaciones y los sistemas de análisis, porque los datos pueden salir del destino original.

| Fuente de evidencia | Usos | Limitación que debe tener en cuenta |
|---|---|---|
| Registros de WAF | Detalles de solicitudes y reglas coincidentes cuando el registro está habilitado | No reconstruyen eventos anteriores al inicio del registro |
| Muestreo de solicitudes | Vista rápida de solicitudes evaluadas seleccionadas | El muestreo no es un historial completo de eventos |
| Registros de CloudFront | Contexto de solicitudes del visor y la distribución | Por sí solos no explican la evaluación de reglas de WAF |
| Registros de la aplicación | Resultado del controlador y errores a nivel de aplicación | Es posible que no incluyan solicitudes bloqueadas antes de llegar al origen |

## Cómo funciona en la práctica

El ingeniero de guardia inicia el incidente con tres ejemplos: una solicitud fallida y dos solicitudes correctas de la misma versión móvil. Normaliza las marcas de tiempo a UTC y registra el nombre de host de la distribución, la ruta, el método y los identificadores de solicitud. En el destino de registro de WAF localiza los registros correspondientes e identifica una regla administrada que terminó la evaluación. Las solicitudes fallidas incluyen un orden de encabezados y un patrón de valores que la regla trata de manera diferente. Los registros de la aplicación no muestran ninguna solicitud correspondiente, lo que concuerda con que la decisión en el borde se produjera antes del procesamiento en el origen.

El ingeniero comprueba si la regla está en modo de recuento o de bloqueo y confirma que la ACL está asociada a la distribución prevista. Compara el mismo tráfico en el entorno de ensayo y, tras una revisión, añade una exclusión limitada para la regla identificada y la ruta específica de la API. No excluye todo el grupo administrado. Con la regla ajustada en modo de recuento, el equipo vuelve a ejecutar flujos de trabajo sintéticos aprobados y supervisa los recuentos en producción durante un período representativo de tráfico.

Después de que las evidencias demuestran que el falso positivo está contenido, el equipo habilita la acción prevista durante una ventana de cambios. Supervisa los registros de WAF, las respuestas de CloudFront, las tasas de errores de la aplicación y los informes de clientes. Mantiene lista para la reversión la definición anterior de la ACL y tiene en cuenta el retraso de propagación. El registro del incidente incluye la regla coincidente, muestras de solicitudes sin valores sensibles, la revisión de la configuración y la hora en que se confirmó el comportamiento en el borde.

Para las operaciones recurrentes, cree una alarma basada en una métrica significativa, como un aumento inesperado de solicitudes bloqueadas, y acompáñela de un runbook que indique cómo consultar los registros y encontrar las rutas afectadas. Un aumento repentino puede deberse a un ataque, un defecto en una versión del cliente o el despliegue de una regla. Antes de ampliar las condiciones de permiso, la respuesta debe clasificar esas causas. Los umbrales de alerta deben reflejar el tráfico normal del servicio y un objetivo de respuesta acordado.

:::predict Los clientes móviles reciben respuestas 403 intermitentes después de activar un grupo de reglas administrado, mientras que algunas solicitudes al origen funcionan. ¿Qué pruebas debe reunir la persona de guardia antes de cambiar la regla?
Correlacione la hora y la ruta de una solicitud fallida entre los registros de WAF, CloudFront y la aplicación; después, examine en WAF la regla que terminó la evaluación y su acción. Compare solicitudes de clientes afectados con las que funcionan y anote el despliegue, los encabezados y la forma de la solicitud, sin recopilar datos personales innecesarios. Si las pruebas indican un falso positivo, aplique una excepción o restricción de alcance específica y pruébela en modo de conteo antes de hacerla cumplir. Mantenga el grupo de reglas activado para el resto del tráfico, registre el cambio y confirme el flujo móvil y las señales de seguridad después del despliegue.
:::

```oca-lab
{
  "id": "awsscs-017-waf-branch",
  "type": "branch",
  "title": "Rastrear denegaciones intermitentes en el perímetro",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Los clientes móviles informan respuestas 403 intermitentes después de un cambio en un grupo de reglas administrado. ¿Qué debe inspeccionar primero la persona responsable?",
      "choices": [
        {
          "label": "Correlacionar una solicitud fallida con las pruebas de WAF, CloudFront y la aplicación.",
          "verdict": "best",
          "outcome": "Se puede identificar la capa que rechazó la solicitud y la regla que terminó la evaluación.",
          "explain": "El código de estado por sí solo no identifica qué capa rechazó la solicitud.",
          "next": "second"
        },
        {
          "label": "Desactivar toda la ACL web basándose en el informe de respuestas 403.",
          "verdict": "avoid",
          "outcome": "Se eliminan todas las protecciones perimetrales sin identificar la condición coincidente.",
          "explain": "Usar pruebas de la solicitud para aislar la regla y el tráfico afectado."
        }
      ]
    },
    "second": {
      "prompt": "Los registros muestran que una regla coincide por error con la forma de una solicitud móvil. ¿Cuál es el ajuste controlado?",
      "choices": [
        {
          "label": "Sustituir el grupo de reglas administrado por una ACL vacía.",
          "verdict": "avoid",
          "outcome": "El cambio elimina protecciones ajenas al problema y no se dirige a la causa.",
          "explain": "Limitar el cambio al falso positivo demostrado por las pruebas."
        },
        {
          "label": "Añadir una excepción específica, probarla en modo de conteo y validar el flujo móvil.",
          "verdict": "best",
          "outcome": "Se corrige el falso positivo y las demás protecciones siguen activas.",
          "explain": "Un cambio acotado puede revisarse antes de aplicarlo y comprobarse después del despliegue."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar una respuesta 403 como diagnóstico.** Correlacione las evidencias de WAF, CloudFront y la aplicación para localizar la capa que rechaza la solicitud.
- **Tratar las muestras como un historial completo.** Habilite y proteja un destino de registro adecuado para las investigaciones que requieran registros detallados.
- **Cambiar un grupo de reglas amplio para corregir un punto de conexión.** Diríjase a la coincidencia específica y repita las pruebas en rutas no relacionadas.
- **Olvidar la exposición de datos en los registros.** Restrinja el acceso, la retención, las exportaciones y los campos sensibles en todos los destinos.
- **Suponer que la reversión es instantánea.** Observe las ubicaciones de borde afectadas después de que se propague la configuración de reversión.
- **Generar alertas sin una ruta de respuesta.** Acompañe las métricas de consultas de registros, responsables y un runbook práctico.
:::

:::exam-lens Enfoque del examen
- Seleccione el registro de WAF cuando los investigadores necesiten detalles de solicitudes y reglas coincidentes.
- Distinga el registro de la configuración del muestreo y la recopilación de Security Lake.
- Rastree una solicitud bloqueada desde el visor, pasando por WAF, hasta el origen.
- Aplique el modo de recuento, excepciones limitadas y validación representativa para solucionar falsos positivos.
- Incluya la propagación, la reversión y los datos sensibles de los registros en la planificación de cambios.
:::

## Resumen

- Los registros de WAF pueden registrar detalles de solicitudes y reglas coincidentes en los destinos compatibles.
- El muestreo, el registro y la recopilación de Security Lake tienen controles distintos.
- Correlacione las evidencias del borde y del origen antes de cambiar una regla.
- Prepare los cambios por etapas, evalúe la producción en modo de recuento y, después, habilite la aplicación de reglas de forma deliberada.
- Proteja los registros y verifique el comportamiento después de la propagación de la configuración.
