---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: es
title: "Almacenamiento optimizado en costes: clases S3, reglas Lifecycle y volúmenes EBS dimensionados"
summary: "Estime el ahorro de almacenamiento según el patrón de acceso, la retención y el tiempo necesario para restaurar una muestra."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief El material antiguo cuesta, pero los editores todavía lo necesitan
Una empresa audiovisual guarda en un mismo bucket de S3 los vídeos recientes de edición y los originales a largo plazo. El coste de almacenamiento aumenta, aunque pocos objetos de más de seis meses se consultan. Los editores necesitan acceso inmediato al material de los dos últimos meses. Los proyectos antiguos pueden esperar a una restauración de archivo si el plazo queda documentado. La misma cuenta tiene volúmenes EBS aprovisionados para bases de datos cuyas necesidades han cambiado. El equipo debe comparar el coste total y probar una restauración antes de mover el archivo.
:::

## Agrupar objetos según las lecturas previstas y el plazo de restauración

| Patrón de acceso | Clase de almacenamiento S3 que se debe evaluar | Aspecto de coste o plazo |
|---|---|---|
| Ediciones frecuentes y trabajo imprevisible en proyectos nuevos | S3 Standard | Acceso inmediato sin cargo de recuperación por GB |
| Patrones de acceso que cambian tras la publicación | S3 Intelligent-Tiering | Los objetos aptos tienen cargos de supervisión y automatización; los niveles de archivo opcionales tardan en restaurarse |
| Proyectos antiguos que necesitan acceso inmediato para lecturas ocasionales | S3 Standard-IA | Recuperación por GB y cargos por duración mínima o tamaño mínimo del objeto |
| Conjunto de datos reconstruible que casi no se consulta | S3 One Zone-IA | Menor coste de almacenamiento, con el límite de una sola AZ |
| Objeto de archivo que necesita recuperación inmediata ocasional | S3 Glacier Instant Retrieval | Duración mínima, tamaño mínimo facturable y cargos de recuperación |
| Material original que puede esperar a restaurarse | S3 Glacier Flexible Retrieval o S3 Glacier Deep Archive | Tenga en cuenta el plazo de restauración, las opciones de recuperación y la duración mínima |

Pregunte al responsable jurídico o de registros qué objetos deben conservarse y durante cuánto tiempo. Pregunte a los editores cuánto pueden esperar para recuperar el material más antiguo. Las respuestas definen qué se puede trasladar, caducar o restaurar. Calcule el coste por grupos de objetos en vez de aplicar un precio único a todo el bucket. Separe los bytes almacenados, la cantidad de objetos, las solicitudes de ingesta y transición, el volumen recuperado, la duración mínima y las versiones no actuales retenidas. Un precio de almacenamiento bajo por GB todavía puede producir un coste total mayor si los objetos son pequeños, se consultan con frecuencia o se eliminan antes de la duración mínima.

Por ejemplo, dos políticas pueden reducir de forma parecida la factura mensual del material antiguo. Si se almacena en S3 Glacier Flexible Retrieval, la restauración debe completarse antes de que el editor pueda leer el original. Si necesita abrir un archivo antiguo de inmediato varias veces por semana, un nivel de acceso instantáneo puede ofrecer un mejor resultado operativo. Use los accesos registrados en el periodo anterior e incluya en la comparación un mes de restauraciones especialmente intenso. En un ensayo aislado, mida el tiempo para ingerir, buscar, restaurar y abrir el vídeo.

## Adaptar una regla Lifecycle a un prefijo apto

AWS ofrece [ejemplos de configuración de Lifecycle](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html) para trasladar objetos y abortar cargas multiparte incompletas. Este JSON ilustrativo adapta esos ejemplos a un prefijo de entrenamiento y expresa dos acciones independientes. Úselo como material de revisión. Las edades son valores de entrenamiento y, antes de modificar un bucket existente, se debe revisar toda su configuración.

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

La antigüedad de las transiciones se calcula desde la creación del objeto. En el día 180, un objeto apto que pasó a Standard-IA el día 60 ha permanecido allí unos 120 días. Compruebe las transiciones permitidas y los cargos por eliminación anticipada de las clases elegidas, incluidas las reglas que podrían eliminar el objeto actual antes del plazo de retención. La acción de aborto elimina las partes de cargas incompletas después de la antigüedad indicada y deja intactos los vídeos completados. Revise la duración de las cargas activas antes de elegir siete días. La documentación de AWS también indica que esta acción no puede usar un filtro basado en etiquetas.

S3 aplica un tamaño mínimo predeterminado a las configuraciones nuevas o modificadas de transiciones Lifecycle. Por defecto, los objetos de menos de 128 KB no se trasladan. Algunas configuraciones antiguas pueden tener otro valor predeterminado y un filtro de tamaño explícito puede cambiar el comportamiento según las reglas documentadas. Cuente por separado los objetos pequeños. Un millón de archivos auxiliares diminutos puede ahorrar mucho menos que el mismo número de vídeos grandes. Si el bucket tiene versionado, examine por separado los datos actuales y no actuales. Defina la retención de versiones no actuales según la política del negocio y compruebe que queda una versión recuperable después del cambio.

La [referencia AWS CLI get-bucket-lifecycle-configuration](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) describe la operación de solo lectura para inspeccionar la configuración instalada. Use un perfil de pruebas configurado y un bucket de entrenamiento existente.

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

Confirme que el prefijo objetivo excluye el material activo y que las reglas de retención cubren los datos que el equipo quiere conservar. Cuando la transición sea apta, inspeccione la clase de almacenamiento de un objeto de muestra en el bucket de entrenamiento. Una configuración válida demuestra que existe la regla, pero no que ya se haya procesado el objeto previsto. Antes de comparar una factura posterior, registre en el ticket los días esperados y los cambios observados.

## Dimensionar almacenamiento de bloques y archivos a partir del uso medido

Para un volumen EBS candidato, recopile los valores máximos y habituales de IOPS, rendimiento y latencia, además de los límites de la instancia a la que está conectado. Antes de reducir el rendimiento provisionado de io2, compruebe si gp3 satisface los requisitos medidos. Un cambio de tipo de volumen puede alterar la latencia; confirme la carga en un entorno de pruebas. Elastic Volumes puede cambiar el tipo, la capacidad o el rendimiento de volúmenes aptos sin sustituir la instancia cuando se cumplen las condiciones compatibles. No permite reducir un volumen EBS en el sitio. Si hay espacio aprovisionado sin usar, planifique una migración a un volumen menor o evalúe un tipo adaptable compatible con las especificaciones actuales.

Contabilice las copias de seguridad por separado del almacenamiento activo. Las instantáneas EBS estándar son incrementales. Una instantánea archivada se convierte en una instantánea completa en el nivel de archivo y debe restaurarse al nivel estándar antes del uso normal. Compare una instantánea antigua que rara vez se restaura con las instantáneas incrementales que se conservarían de otro modo, teniendo en cuenta el periodo mínimo aplicable al archivo. Pruebe una restauración representativa para medir la espera y cree un volumen temporal a partir de la instantánea restaurada. Mantenga abierta la política de recuperación hasta que un operador pueda encontrar la instantánea correcta y verificar sus datos.

:::exam-lens Elegir el menor coste que satisfaga el acceso
Incluya cargos por solicitudes y recuperación, duración mínima y plazos de restauración. Aplique una regla Lifecycle a un conjunto de datos apto y verifique las transiciones y las versiones retenidas. Dimensione el rendimiento de EBS activo y pruebe por separado la recuperación desde las copias de seguridad.
:::

## Medir el ahorro real con el patrón de acceso

Durante el primer mes de revisión, elija una cohorte representativa y registre la cantidad y el tamaño originales de los objetos, los objetos trasladados, las solicitudes y los bytes recuperados. Mantenga comparables los periodos anterior y nuevo normalizando los resultados por bytes retenidos y solicitudes atendidas. Revise los cargos de transición y recuperación en la factura antes de considerar que la reducción del precio de almacenamiento es el resultado final.

Si hay versionado, muestree por separado las versiones antiguas y actuales. Un filtro que coincide con una clave actual puede dejar que se acumulen versiones no actuales si no hay una acción que las gestione. Conserve las fechas en que pasaron a ser no actuales para que los revisores puedan predecir cuándo serán aptas. Acuerde con el propietario de los datos cuánto tiempo se pueden conservar antes de cambiar la caducidad. Si las pruebas de recuperación no cumplen el plazo, mantenga la cohorte urgente en un nivel adecuado y vuelva a calcular el modelo para los demás objetos.
