---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: es
title: "Cifrar datos en reposo: AWS KMS, políticas de clave y cifrado de almacenamiento"
summary: "Elija una configuración de cifrado administrada por AWS, verifique los permisos de aplicación y clave y ensaye la recuperación de datos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El equipo ve el bucket pero no puede abrir un informe de formación
Un equipo de finanzas cambia el cifrado predeterminado para los informes entrantes a una clave KMS administrada por el cliente aprobada. Su trabajo de conciliación de solo lectura aún puede listar los nombres de los objetos, pero recibe un error de acceso al abrir los nuevos informes. Los objetos de la semana anterior aún se pueden abrir. El ticket exige pruebas del cifrado usado por los objetos nuevos y antiguos, los permisos del trabajo y la capacidad de restaurar una copia en la cuenta de recuperación.
:::

## Defina qué necesita controlar el equipo

Con el cifrado del lado del servidor, el servicio de almacenamiento de AWS cifra y descifra los datos como parte de sus operaciones normales. Amazon S3 cifra las nuevas cargas de forma predeterminada mediante cifrado del lado del servidor con claves administradas por S3, salvo que aplique otra configuración compatible. Si el requisito exige controlar quién puede usar una clave KMS concreta y qué uso se registra, considere una configuración SSE-KMS con una clave administrada por el cliente. Si la aplicación debe cifrar antes de subir, se trata de un diseño distinto del lado del cliente y la aplicación debe asumir sus responsabilidades de gestión de claves y recuperación. Elija la configuración de almacenamiento compatible según el requisito de política y el flujo operativo.

Una política de clave KMS es un control principal sobre quién puede administrar y usar una clave KMS. Las políticas de IAM pueden otorgar acceso cuando la política de clave habilita su uso. Los servicios de AWS pueden usar concesiones (grants) de KMS para operaciones compatibles. Diseñe responsabilidades distintas para los administradores de claves, los administradores de almacenamiento y la identidad de la aplicación. Un lector necesita los recursos y acciones requeridos para su flujo. No necesita un control amplio sobre el ciclo de vida de la clave. Registre el ARN de clave aprobado, la Región y qué cuenta o rol de recuperación debe poder usarla.

| Operación de almacenamiento | Configuración a comprobar | Evidencia |
|---|---|---|
| Recibir nuevos informes de S3 con SSE-KMS | Valor predeterminado del bucket y cualquier ajuste de cifrado en la solicitud | Metadatos reales de cifrado para una nueva carga sintética |
| Leer un objeto SSE-KMS | Acceso al objeto de S3 y permiso de descifrado KMS para la clave usada | Un cliente autorizado abre el objeto correctamente |
| Crear un snapshot EBS cifrado y recuperar un volumen | Ajustes de clave de volumen y snapshot, permisos previstos de recuperación | Un volumen de prueba restaurado y montado en el entorno aprobado |
| Recuperar una copia de seguridad RDS cifrada | Cifrado de snapshot y flujo compatible de cuenta y Región de destino | Una base de datos restaurada y validada con un registro sintético |

## Investigue por separado el permiso de almacenamiento y el permiso de clave

Listar y recuperar objetos de S3 son acciones distintas. Una identidad puede tener permiso para listar un nombre y aun así fallar al leer el objeto. Para un objeto SSE-KMS, compruebe el ARN exacto del objeto y su ARN de clave. Una descarga necesita permiso para recuperar el objeto y permiso para usar `kms:Decrypt` sobre su clave. Subir con SSE-KMS requiere `kms:GenerateDataKey`. Una carga multiparte con SSE-KMS tiene tanto el requisito documentado de clave de datos como el de descifrado. Inspeccione qué principal emite la solicitud y verifique sus políticas y la política de clave KMS para la operación. Empiece con los permisos estrechos que exige el flujo real.

Amazon S3 usa la clave KMS en la Región del bucket. Una configuración que define una clave predeterminada no cambia la clave ya usada para cifrar objetos antiguos. Si el equipo ha copiado o vuelto a cifrar solo un subconjunto, dos documentos del mismo bucket pueden tener distintos metadatos de cifrado o clave. Compare un objeto conocido anterior al cambio con una nueva carga sintética. Si el equipo de recuperación también necesita objetos antiguos, incluya su configuración de cifrado y sus claves en la revisión de acceso.

## Inspeccione los ajustes de cifrado con el ejemplo del fabricante

El [ejemplo get-bucket-encryption de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples) lee la configuración de cifrado del lado del servidor de un bucket. Esta adaptación restringe la salida a los ajustes de cifrado y al indicador de clave de bucket. Sustituya el bucket y la Región ilustrativos por los valores de su entorno aislado. El llamador de prueba debe tener permiso para leer la configuración de cifrado.

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

La siguiente salida simulada proyecta un valor predeterminado de bucket SSE-KMS. El ARN identifica una clave KMS ilustrativa, sin material secreto de clave. Los metadatos de objeto de S3 son una comprobación distinta. Para un objeto de prueba, use la operación autorizada de metadatos de objeto de S3 o la vista de propiedades del objeto para verificar el cifrado y la clave usados por ese objeto almacenado.

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

Cuando un proceso de transferencia deba volver a cifrar datos existentes, use un flujo compatible de copia o recifrado y evalúe versiones de objeto, tamaño, metadatos y retención antes de cambiar. Verifique la nueva versión y conserve cualquier versión exigida por la política de recuperación o retención. Repita la prueba con objetos sintéticos y el rol lector previsto. Separe la validación de quién puede leer los datos de prueba almacenados de la validación de la configuración de cifrado.

## Demuestre las rutas de recuperación y rotación

La rotación de claves cambia el material de una clave KMS compatible mientras conserva la clave lógica. AWS KMS retiene el material de clave necesario para descifrar datos cifrados con versiones anteriores de esa clave. Cambiar un alias para que apunte a otra clave es una operación distinta. Los objetos antiguos ya asociados con la clave previa siguen necesitando esa clave. Registre qué ID de clave siguen requiriendo los objetos o snapshots retenidos antes de cualquier eliminación o cambio de política. Si una clave antigua deja de poder usarse, una copia de seguridad puede existir sin que el rol de recuperación aprobado pueda leerla.

Para una restauración entre cuentas, verifique si el servicio de almacenamiento necesita que el snapshot u objeto de origen se comparta, copie o vuelva a cifrar con una clave de destino y qué necesita el receptor en ambas claves. Use el procedimiento del fabricante para el servicio de almacenamiento y tipo de clave concretos. El equipo de recuperación debe demostrar el acceso restaurando una muestra sintética aislada con su propia sesión prevista de corta duración. Confirme que puede montar un volumen de prueba o consultar la fila esperada mientras un rol distinto queda fuera de la concesión. Conserve el tiempo de espera de la aplicación y las marcas de tiempo de recuperación junto con el resultado.

:::exam-lens Siga los datos requeridos por sus políticas de almacenamiento y clave
Compruebe qué clave se aplica a cada objeto almacenado, quién puede usarla y qué procedimiento de recuperación compatible corresponde. Los valores predeterminados del bucket rigen las operaciones nuevas según sus reglas documentadas. La rotación y el cambio de la clave seleccionada tienen efectos distintos sobre el texto cifrado existente.
:::

## Verifique el cifrado en la copia de destino

En el ensayo de recuperación, elija un objeto de formación cifrado bajo la clave principal y sígalo hasta el bucket de destino. Registre el rol de recuperación aprobado, el ARN de clave esperado y la versión del objeto. Un ajuste a nivel de bucket demuestra cómo se cifrarán de forma predeterminada las nuevas cargas aceptadas. Inspeccione los metadatos del objeto seleccionado por separado para determinar cómo se cifró esa versión. Luego léalo con el rol destinado a la recuperación.

Pruebe un segundo rol que carezca de acceso a los datos. Una lectura exitosa realizada por un administrador de despliegue no demuestra que el rol de recuperación tenga todos los permisos requeridos. Una lectura denegada a un rol no relacionado respalda la separación de funciones. Guarde estos resultados con el entorno y la hora de la prueba. El siguiente cambio de política de clave o bucket podrá comprobarse frente a la misma evidencia de recuperación.
