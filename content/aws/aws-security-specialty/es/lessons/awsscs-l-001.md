---
exam: aws-security-specialty
lang: es
id: awsscs-l-001
title: Construya una cobertura de monitoreo en toda una organización de AWS
summary: Traduzca los riesgos de las cargas de trabajo en cobertura por cuenta y región, y luego use hallazgos centralizados
  y señales de estado para detectar brechas.
---

## Escenario

Una empresa regional de software para el sector salud tiene una cuenta de administración, una cuenta de herramientas de seguridad y cuentas de producción separadas para dos equipos de producto. Una auditoría detecta que un equipo habilitó una nueva región sin notificar a seguridad, mientras que otro equipo recibe alertas de GuardDuty únicamente en su propia cuenta. El responsable de seguridad necesita un diseño de cobertura que acompañe el crecimiento de las cuentas y permita detectar brechas antes de un incidente.

## Lo que necesita saber

### Comience por las preguntas sobre las cargas de trabajo y las amenazas

El diseño del monitoreo comienza con la pregunta de qué cambio o comportamiento sería relevante para el responsable de la carga de trabajo. Para un servicio expuesto a Internet, las señales útiles pueden incluir actividad de API sospechosa, comportamiento de red inesperado, cambios en la exposición pública y el estado del servicio. Para una cuenta de procesamiento de datos, el acceso a buckets sensibles y el uso inusual de credenciales pueden tener mayor prioridad. Las habilidades de la tarea 1.1 de SCS-C03 requieren analizar los requisitos de monitoreo de las cargas de trabajo, diseñar su monitoreo, agregar eventos y crear métricas, alertas y paneles.

Convierta cada preocupación en una señal y asígnele un responsable. Una señal sin responsable se convierte en una cola sin leer. Un responsable sin una respuesta definida no puede decidir si debe contener, investigar o cerrar un evento. Documente para cada alerta la fuente, el retraso de entrega previsto, los criterios de gravedad, el destino, el horario de respuesta y la retención de evidencia. Distinga una alerta de estado operativo de un hallazgo de seguridad. Ambos pueden ser relevantes, pero los equipos y las acciones pueden diferir.

### Cobertura de cuentas y regiones

AWS Organizations ofrece una forma de aplicar ciertos controles de monitoreo más allá de una sola cuenta. Un registro de seguimiento de la organización puede registrar la actividad de la cuenta de administración y de las cuentas miembro. AWS documenta que los registros de seguimiento de la organización creados desde la consola son registros de seguimiento de varias regiones para las regiones habilitadas. Un registro de seguimiento de una sola región observa la actividad únicamente en su región de origen. Es necesario prestar atención a las regiones de suscripción opcional, porque las copias del registro de seguimiento y la recopilación de datos dependen de cuáles regiones hayan habilitado las cuentas miembro.

La centralización no demuestra automáticamente que la cobertura sea completa. AWS señala que se pueden crear registros de seguimiento de la organización en cuentas miembro incluso cuando falla la validación de recursos, por ejemplo, debido a una política incorrecta de bucket de S3, a un problema de entrega de CloudWatch Logs o a un problema de permisos de KMS. Por lo tanto, haga un inventario del estado y los destinos de los registros de seguimiento, y monitoree el estado de entrega. Un nombre de registro de seguimiento visible es una evidencia menos sólida que la entrega correcta de eventos al destino central previsto.

Security Hub CSPM puede normalizar hallazgos de servicios de AWS, productos de terceros e integraciones personalizadas al formato AWS Security Finding Format. Con la agregación entre regiones habilitada, los hallazgos nuevos y actualizados de las regiones vinculadas se agregan en una región de agregación especificada. Esto ayuda a los analistas a consultar campos comunes de manera coherente. No reemplaza la verificación de que el detector subyacente esté habilitado en las cuentas y regiones correctas.

### Combine señales en capas en vez de esperar que un solo servicio lo haga todo

GuardDuty detecta posibles problemas de seguridad y emite hallazgos. Security Hub CSPM puede combinar hallazgos de controles y detecciones integradas en un modelo de hallazgos coherente. Las alarmas de CloudWatch evalúan métricas o resultados de consultas y pueden notificar a personas o activar acciones admitidas. Estos servicios cubren partes distintas de un flujo de trabajo de detección. Un hallazgo describe una condición detectada; una alarma de métrica evalúa un valor medido a lo largo del tiempo; un servicio de agregación ayuda a los analistas a ver varias fuentes en conjunto.

Diseñe el monitoreo para obtener evidencias complementarias. Por ejemplo, un hallazgo de GuardDuty sobre actividad inusual de API se puede examinar junto con los eventos de CloudTrail y las métricas de estado de la carga de trabajo. Un hallazgo de control de Security Hub puede revelar un problema de configuración de recursos aunque no haya evidencia de uso indebido activo. Una alarma de CloudWatch puede detectar un problema de disponibilidad del servicio que requiera una revisión de seguridad si coincide con un cambio sospechoso.

| Necesidad | Señal o servicio útil | Pregunta sobre la cobertura |
|---|---|---|
| Registrar la actividad de API en todas las cuentas | Registro de seguimiento de CloudTrail de la organización | ¿Se incluyen las regiones habilitadas y las de suscripción opcional, y la entrega funciona correctamente? |
| Detectar comportamientos sospechosos | Hallazgos de GuardDuty | ¿Está habilitada la protección para las cuentas y regiones previstas? |
| Normalizar la postura de seguridad y las detecciones | Security Hub CSPM | ¿Están configuradas las regiones vinculadas y las integraciones de productos? |
| Supervisar mediciones de cargas de trabajo o servicios | Métricas y alarmas de CloudWatch | ¿Tiene cada alarma dimensiones válidas, un comportamiento definido para los datos faltantes y un responsable? |

## Cómo funciona en la práctica

Suponga que la empresa añade una cuenta de producción y habilita una región para implementar un servicio para un nuevo cliente. El ingeniero de seguridad primero actualiza el inventario de cobertura. El inventario registra el responsable de la cuenta, la clasificación de los datos, las regiones habilitadas, los detectores requeridos, los destinos de eventos y el responsable de respuesta. Después, el ingeniero valida el registro de seguimiento de la organización y la agregación de hallazgos desde la cuenta central de seguridad.

Use una lista de verificación vinculada a evidencias observables en lugar de depender de una configuración de la consola que recuerde de memoria:

```text
Account: 444455556666
Region: eu-central-1
Trail expected: OrgSecurityTrail
Trail status: logging enabled, latest delivery checked
Detectors expected: GuardDuty, Security Hub CSPM
Aggregation destination: security account, approved home Region
Alert owner: cloud-security on-call
```

Para un registro de seguimiento de la organización, un administrador o administrador delegado debe tener los permisos necesarios. Revise los detalles del registro de seguimiento o `get-trail-status` en las cuentas miembro al validar errores de entrega. Confirme que la política del bucket central de S3 permita la entrega y que cualquier clave de KMS seleccionada otorgue los permisos de uso requeridos. Si el registro de seguimiento envía datos a CloudWatch Logs, verifique también su rol y la configuración del destino. El objetivo es probar la ruta completa, no solo la página de configuración del registro de seguimiento.

Para los hallazgos de seguridad, genere una señal de prueba segura en una cuenta de prueba dedicada cuando el servicio ofrezca una muestra o un mecanismo de prueba adecuado. Confirme que el evento aparezca en el origen, llegue a la capa de agregación o enrutamiento y genere la notificación prevista. Registre las marcas de tiempo y los identificadores de los hallazgos para que los responsables de respuesta puedan correlacionar los registros. No genere actividad disruptiva en producción para demostrar que una ruta de monitoreo funciona.

Al incorporar una cuenta nueva, compare el inventario de cuentas y regiones con los servicios que están realmente habilitados. Una evaluación automatizada breve puede informar sobre detectores faltantes, administración delegada ausente o una configuración de destino obsoleta. Envíe el resultado de la evaluación al responsable de la plataforma. Esto coincide con el énfasis del objetivo del examen en las evaluaciones e investigaciones periódicas, incluidos los controles administrados mediante servicios como AWS Config y Systems Manager.

## Errores comunes

- **Tratar un registro de seguimiento de varias regiones como prueba de cobertura en todas las regiones.** Revise las regiones habilitadas y las de suscripción opcional para cada cuenta miembro.
- **Suponer que la creación del registro de seguimiento garantiza una entrega correcta.** Revise el estado de validación y entrega, las políticas de destino y los permisos de cifrado.
- **Centralizar los hallazgos y dejar los detectores deshabilitados.** Valide la inscripción de detectores por cuenta y región.
- **Usar un panel como único canal de alertas.** Defina procedimientos de notificación, asignación de responsables y respuesta para las condiciones importantes.
- **Confundir hallazgos con métricas.** Un hallazgo de seguridad y un umbral de métrica tienen comportamientos distintos en cuanto a su origen y evaluación.

## Enfoque del examen

- Traduzca los riesgos de las cargas de trabajo en requisitos de monitoreo y fuentes de señales específicos.
- Elija la recopilación a nivel de organización cuando se requiera cobertura de todas las cuentas.
- Identifique las verificaciones de regiones y destinos que pueden crear puntos ciegos en el monitoreo.
- Use hallazgos normalizados para agregar el análisis, sin perder el contexto de origen.
- Incluya la asignación de responsables y la validación en el diseño de alertas.

## Resumen

- El monitoreo comienza con los riesgos de las cargas de trabajo, los responsables y las expectativas de respuesta.
- Los registros de seguimiento de la organización pueden cubrir las cuentas miembro, pero la habilitación de regiones y el estado de entrega siguen siendo importantes.
- Security Hub CSPM normaliza los hallazgos integrados y puede agregar regiones vinculadas.
- La cobertura de detectores y la entrega de eventos deben validarse por separado.
- Los eventos de prueba seguros y los inventarios de cobertura permiten detectar brechas antes de que ocurran incidentes.
