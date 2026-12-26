---
id: awsscs-l-004
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.2
lang: es
title: Centralice la actividad de la organización con CloudTrail
summary: Diseñe un trail de organización y un destino de S3 protegido que proporcionen a los investigadores una cobertura coherente de las cuentas
  y las regiones.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS)'
  checked: '2026-12-13'
  expect:
  - Design and implement logging solutions
  - Configure logging for AWS services and applications
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/creating-trail-organization.html
  title: Creating a trail for an organization (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - organization trail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/create-s3-bucket-policy-for-cloudtrail.html
  title: Amazon S3 bucket policy for CloudTrail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - add an aws:SourceArn condition key
  - CloudTrail must have the required permissions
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
Un proveedor regional de software para el sector sanitario tiene una cuenta de administración y 14 cuentas de cargas de trabajo en AWS Organizations. Durante una auditoría, los investigadores descubren que dos cuentas no tienen un historial de API retenido porque cada equipo configuró los trails de forma diferente. El responsable de seguridad necesita registros de actividad coherentes en una cuenta propiedad del equipo de seguridad, además de una forma de identificar los errores de entrega y preservar las pruebas.
:::

## Lo que necesita saber

### Elija la fuente de eventos adecuada

El registro de AWS no se activa con un solo interruptor. CloudTrail registra la actividad de la cuenta mediante eventos de API. Los eventos de administración describen operaciones del plano de control, como crear un rol de IAM o cambiar un grupo de seguridad. Los eventos de datos describen operaciones en recursos compatibles, como la actividad de S3 a nivel de objeto o las invocaciones de funciones de Lambda. Los eventos de datos se configuran por separado y pueden generar un gran volumen, por lo que debe limitar su alcance a los recursos relevantes para la investigación. Un trail que captura eventos de administración no le indica automáticamente quién leyó un objeto confidencial.

El historial de eventos de CloudTrail es útil para revisar eventos de administración recientes en una cuenta individual, pero no sustituye un diseño duradero de registro de la organización. Un trail entrega archivos de eventos a los destinos seleccionados. CloudTrail Lake proporciona un almacén de datos de eventos consultable para el análisis. Amazon S3 admite el almacenamiento a largo plazo y la integración con herramientas de análisis como Athena. CloudWatch Logs admite búsquedas operativas, métricas y alertas. Estos servicios resuelven problemas relacionados, pero diferentes. Decida qué registro se necesita, con qué rapidez debe poder buscarlo un analista y durante cuánto tiempo debe conservarse.

### Cobertura de la organización y las regiones

Un trail de organización puede registrar eventos de la cuenta de administración y de las cuentas miembro. Para crearlo, se requiere la cuenta de administración de Organizations o un administrador delegado con los permisos necesarios. Los trails de organización creados en la consola de AWS son multirregionales y cubren las regiones habilitadas. Es posible diseñar un trail de una sola región mediante la CLI, pero solo captura esa región principal. También importa el comportamiento de las regiones de suscripción opcional. Confirme las regiones y particiones habilitadas en lugar de suponer que un trail central detectará automáticamente todas las cargas de trabajo futuras.

CloudTrail crea una copia del trail de organización en las cuentas miembro. Los miembros pueden inspeccionar los detalles y el estado, pero no pueden desactivar ni cambiar el trail de organización. Esta división ayuda a impedir que un administrador de cargas de trabajo desactive la recopilación central sin que nadie lo advierta. Las nuevas cuentas miembro reciben la integración del trail de organización. Cuando una cuenta se retira, sus objetos anteriores permanecen en el bucket de destino, de modo que la organización puede preservar las pruebas históricas conforme a su política de retención.

### Proteja la entrega y las pruebas

El bucket de destino debe permitir que CloudTrail escriba en las rutas de objetos previstas. Un bucket dedicado reduce la ambigüedad de las políticas. La política del bucket debe restringir el principal de servicio de CloudTrail al trail previsto mediante `aws:SourceArn`. Para la entrega de la organización, permita la estructura de rutas de cuentas de la organización y mantenga el prefijo coherente con la configuración del trail. Evite concesiones amplias de lectura pública o entre cuentas. Separe los permisos de escritura del servicio de los permisos de lectura de los investigadores.

El estado de la entrega forma parte de la solución de registro. Puede existir un trail mientras una política del bucket, una política de clave de KMS, un tema de SNS o un rol de CloudWatch Logs impide la entrega. Inspeccione el estado del trail y los errores de validación después de crearlo y después de modificar los destinos. AWS documenta que un destino mal configurado puede provocar intentos de reenvío durante 30 días. Trate los errores de entrega como un incidente en la cuenta de supervisión, no como una advertencia meramente estética de la consola.

La validación de integridad de archivos de registro de CloudTrail añade archivos de resumen que permiten a un investigador detectar si los archivos de registro entregados se modificaron o eliminaron. Al habilitar esta función se entregan archivos de resumen, pero no se ejecuta la validación. El equipo debe ejecutar la validación con la CLI de AWS o una implementación adecuada y conservar los resultados. La validación de integridad refuerza el manejo de las pruebas, pero no demuestra que todas las fuentes de eventos pertinentes estuvieran habilitadas. La cobertura y la integridad son controles distintos.

| Necesidad | Elemento de diseño adecuado | Lo que no garantiza |
|---|---|---|
| Actividad de API en toda la organización | Trail de organización, normalmente multirregional | Los eventos de datos no se seleccionan automáticamente para todos los recursos |
| Archivo de eventos duradero | Destino de S3 con acceso y retención controlados | Los analistas no obtienen automáticamente consultas interactivas rápidas |
| Búsquedas operativas y alertas | Integración con CloudWatch Logs | No sustituye el archivo de S3 ni define la cobertura de eventos |
| Detección de alteraciones en las pruebas | Validación de integridad de archivos de registro de CloudTrail | Habilitarla no ejecuta la validación ni demuestra que las fuentes estén completas |

## Cómo funciona en la práctica

Para el proveedor, el equipo de seguridad crea el trail desde su cuenta de administrador delegado después de confirmar que la delegación y los permisos de IAM están configurados. Selecciona un trail de organización multirregional, eventos de administración y selectores de eventos de datos para el pequeño conjunto de buckets de S3 y funciones confidenciales. La cuenta de archivo de registros independiente es propietaria del bucket de destino. El equipo de seguridad revisa tanto la configuración del trail como las políticas de destino antes de habilitarlo.

A continuación, el operador comprueba el estado del trail en la consola o mediante la CLI. Un comando representativo para consultar el estado es:

```bash
aws cloudtrail get-trail-status \\
  --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-security
```

El estado devuelto incluye campos de entrega y de errores. El equipo comprueba esos campos después de cambiar una política de bucket o de KMS y dirige los errores a una alerta. El comando solo comprueba el estado del trail. No confirma que estén presentes todos los selectores de eventos deseados, por lo que el equipo también revisa la configuración del trail y prueba un evento inocuo desde una cuenta miembro.

Para el destino de S3, los revisores inspeccionan la política para comprobar el principal de servicio de CloudTrail, la ruta de objetos correcta y una condición de ARN de origen que coincida con el trail de organización. Verifican los permisos de cifrado por separado. No resuelven un error de acceso denegado abriendo el bucket a todos los principales. En cambio, identifican qué capa de políticas rechazó la entrega, modifican esa capa de forma limitada y confirman que llega un nuevo objeto de registro.

La cuenta de archivo habilita la validación de integridad en el trail. CloudTrail escribe archivos de resumen junto al archivo de eventos, en una carpeta independiente. Durante una investigación, un analista valida los archivos en la ubicación donde CloudTrail los entregó. Si los registros se copian a otra ubicación, el analista utiliza un método de validación compatible con esa ubicación. El expediente del caso incluye el identificador del trail, el alcance de cuentas y regiones, los selectores de eventos, el estado de entrega, el resultado de la validación y cualquier brecha conocida.

El equipo también prueba el comportamiento del ciclo de vida de las cuentas. Crea una cuenta de prueba controlada en la organización, realiza un cambio de API no confidencial y confirma que el evento aparece en la ruta de cuenta prevista. Comprueba una región habilitada y una región de suscripción opcional solo si esta última forma parte del alcance de prueba aprobado. Cuando una unidad de negocio solicita una cuenta nueva, el trail de organización debe cubrirla sin necesidad de una pila de registro independiente propiedad de cada equipo. El equipo de seguridad sigue confirmando que los selectores de eventos de datos cubran los recursos que requieren auditoría a nivel de objeto.

Para el análisis, el proveedor envía eventos seleccionados a CloudWatch Logs para búsquedas operativas a corto plazo y conserva el archivo de S3 para investigaciones de mayor duración. Cuando corresponde, los analistas utilizan CloudWatch Logs Insights para consultas específicas y Athena para los registros archivados. El resultado de una consulta no es la fuente de verdad sobre la cobertura de eventos. Antes de declarar que no hubo actividad sospechosa, un investigador comprueba el intervalo de tiempo del trail, el alcance de cuentas y regiones, la categoría del evento y el estado de entrega. «No hay eventos coincidentes» solo es significativo si la fuente necesaria estaba registrando y entregando eventos durante ese intervalo.

:::predict Dos de 14 cuentas de cargas de trabajo no tienen historial de API conservado, aunque los equipos dicen que configuraron los rastros de distintas maneras. ¿Qué diseño de evidencia para toda la organización debe adoptar la persona responsable de seguridad?
Use un rastro de organización que registre los eventos de administración necesarios en las cuentas miembro y Regiones, y que entregue los datos a un destino bajo responsabilidad del equipo de seguridad. Verifique de forma centralizada el estado de entrega y la llegada de los objetos; luego conserve la evidencia según la política aprobada y supervise los fallos, en vez de depender de la configuración local de rastros de cada equipo.
:::
```oca-lab
{
  "id": "awsscs-004-org-trail-gap",
  "type": "branch",
  "title": "Diseñar el rastro de auditoría para una organización en crecimiento",
  "start": "coverage",
  "nodes": {
    "coverage": {
      "prompt": "Cada equipo de cargas de trabajo mantiene su propio rastro. La auditoría necesita registros coherentes de eventos de administración de las cuentas miembro actuales y futuras en todas las Regiones habilitadas. ¿Qué diseño debe proponer la persona responsable?",
      "choices": [
        {
          "label": "Mantenga los rastros separados y pida una captura de pantalla a cada equipo una vez al año.",
          "verdict": "avoid",
          "outcome": "Las cuentas nuevas pueden funcionar durante meses sin los registros necesarios.",
          "explain": "Una revisión anual de la configuración no puede llenar las brechas del historial de eventos conservado."
        },
        {
          "label": "Use un rastro de organización multirregional con un destino bajo responsabilidad del equipo de seguridad.",
          "verdict": "best",
          "outcome": "El equipo de seguridad puede administrar de forma centralizada la cobertura necesaria.",
          "explain": "Un rastro de organización cubre las cuentas miembro sin pedir a cada equipo de cargas de trabajo que vuelva a crear la misma configuración.",
          "next": "delivery"
        }
      ]
    },
    "delivery": {
      "prompt": "El rastro registra los cambios en las políticas de los buckets. La auditoría también necesita evidencia de lecturas de objetos en un bucket S3 confidencial. ¿Qué debe agregar la persona responsable?",
      "choices": [
        {
          "label": "Seleccione los eventos de datos de objetos S3 para el bucket y las operaciones de lectura requeridos; luego verifique la entrega con una lectura de prueba aprobada.",
          "verdict": "best",
          "outcome": "La persona revisora puede comprobar la lectura de un objeto junto con la actividad de administración.",
          "explain": "Los cambios en las políticas de buckets y las lecturas de objetos son categorías de eventos distintas. Un selector específico limita la recopilación al alcance solicitado."
        },
        {
          "label": "Conserve solo los eventos de administración y amplíe su período de retención.",
          "verdict": "avoid",
          "outcome": "La política de conservación almacena el historial durante más tiempo, pero sigue omitiendo las lecturas de objetos.",
          "explain": "La retención determina cuánto tiempo se guardan los eventos seleccionados. No puede agregar un tipo de evento que nunca se seleccionó."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que un trail abarca automáticamente toda la organización.** Compruebe si es un trail de organización y si incluye las regiones previstas.
- **Tratar los eventos de administración como un historial de acceso a objetos.** Seleccione eventos de datos para los recursos en los que sean importantes las operaciones a nivel de objeto.
- **Ignorar el estado de entrega después de la configuración.** Puede existir un recurso de trail mientras su destino rechaza escrituras.
- **Resolver la entrega ampliando el acceso al bucket.** Corrija el principal, la ruta del recurso, el permiso de cifrado o la condición de ARN de origen específicos.
- **Habilitar la validación de integridad y suponer que los archivos ya se comprobaron.** Programe o realice la validación y conserve sus resultados.
- **Usar una consulta sin resultados como prueba de que no hubo actividad.** Establezca la cobertura de las fuentes de eventos y la entrega correcta durante el intervalo de tiempo.
:::

:::exam-lens Enfoque del examen
- Distinga los eventos de administración de los eventos de datos de recursos y seleccione la cobertura necesaria.
- Elija la recopilación de organización y multirregional cuando se requiera cobertura centralizada de cuentas.
- Identifique la política del bucket de destino y los permisos de cifrado como dependencias de la entrega.
- Explique por qué la validación de integridad de CloudTrail requiere una acción de validación independiente.
- Combine el almacenamiento duradero en S3 con una vía adecuada de búsqueda o análisis.
:::

## Resumen

- Un trail de organización puede centralizar eventos de las cuentas de administración y miembro.
- El alcance multirregional y el estado de las regiones de suscripción opcional afectan a la cobertura.
- Es necesario seleccionar deliberadamente los eventos de datos de los recursos que requieren auditorías detalladas.
- S3, CloudWatch Logs y CloudTrail Lake satisfacen distintas necesidades de almacenamiento y análisis.
- El estado de entrega, la política del bucket y los permisos de cifrado deben comprobarse de forma continua.
- La validación de integridad detecta cambios en los archivos entregados solo cuando se ejecuta la validación.
