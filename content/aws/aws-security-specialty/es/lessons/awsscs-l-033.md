---
id: awsscs-l-033
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: es
title: Controles del ciclo de vida de secretos para credenciales de aplicaciones
summary: Seleccione un almacén de secretos administrado, limite los permisos de recuperación, rote las credenciales y evite que se divulguen a
  través de los procesos de implementación y registro.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/best-practices.html
  title: AWS Secrets Manager best practices
  checked: '2026-12-13'
  expect:
  - Store credentials and other sensitive information in AWS Secrets Manager
  - Rotate your secrets
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/what-is-a-parameter.html
  title: Parameter Store reference
  checked: '2026-12-13'
  expect:
  - For secrets such as database credentials, API keys, or tokens, we recommend AWS Secrets Manager
  - Only the parameter value is encrypted
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
  title: Rotate AWS Secrets Manager secrets
  checked: '2026-12-13'
  expect:
  - Rotation is the process of periodically updating a secret.
  - Rotation is the process of periodically updating a secret.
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
Un minorista regional recibe una observación de auditoría después de que una contraseña de base de datos aparece en un repositorio de implementación. El equipo de aplicaciones también comparte un mismo inicio de sesión de base de datos entre un trabajo por lotes y dos servicios web. Debe trasladar la credencial a un almacén controlado, limitar las cargas de trabajo que pueden recuperarla y establecer un proceso de rotación que no provoque una interrupción evitable.
:::

## Lo que necesita saber

### Elija el almacenamiento según las necesidades del ciclo de vida

Un secreto es un dato confidencial que concede acceso o permite operaciones criptográficas. Algunos ejemplos son las contraseñas de bases de datos, los tokens de API, las claves privadas y las credenciales de terceros. Un valor no se vuelve seguro por el simple hecho de colocarlo en un archivo de configuración o codificarlo en Base64. Considere que la credencial está comprometida si se confirmó en un repositorio, se pegó en un ticket o se emitió en un registro. Elimine la vía de exposición, rote el valor y evalúe dónde podrían quedar copias anteriores.

AWS Secrets Manager está diseñado para credenciales y otros secretos. Sus funciones del ciclo de vida incluyen versiones administradas, integración de rotación, controles de acceso detallados y replicación. Systems Manager Parameter Store es útil para la configuración centralizada y también admite parámetros cifrados `SecureString`. AWS recomienda Secrets Manager para credenciales que requieren rotación automática, acceso entre cuentas o controles de auditoría detallados. Un `SecureString` sigue siendo apropiado para algunos valores de configuración cifrados, pero no proporciona por sí mismo un flujo de trabajo de rotación.

Decida según el requisito operativo. Un punto de conexión estático o un valor de configuración cifrado que no se rota puede ser adecuado para Parameter Store. Una contraseña de base de datos que debe cambiarse según un calendario debe usar Secrets Manager con un diseño de rotación probado. Esto no significa que un servicio sea universalmente más seguro. Ambos dependen de permisos de IAM y KMS, y un principal autorizado a recuperar texto sin cifrar aún puede divulgarlo.

### Los permisos de recuperación son independientes del almacenamiento

Una carga de trabajo debe recuperar únicamente el secreto que necesita. Asigne a una aplicación un rol de IAM y permita la acción de lectura específica en el ARN del secreto específico. Evite políticas amplias, como el acceso a todos los secretos de una cuenta. Separe las credenciales de producción y las de entornos que no son de producción, y evite usar claves de acceso de larga duración de un administrador humano dentro de un servicio. La identidad que usa la carga de trabajo debe ser de corta duración y obtenerse mediante el mecanismo de rol de AWS compatible.

Una ruta de recuperación correcta depende de más de un permiso. El solicitante necesita permiso para la operación de Secrets Manager. Si el secreto usa una clave de KMS administrada por el cliente, el solicitante también necesita la autorización de KMS aplicable, sujeta a la evaluación de la política de IAM y de la política de clave. Las políticas de recursos pueden admitir el acceso entre cuentas cuando se configuran con los permisos de KMS requeridos. Una denegación en una política de clave o un control de la organización aún puede bloquear el descifrado. Depure la cadena de autorización usando el ARN del secreto, la identidad del solicitante, la región y la clave de KMS en lugar de ampliar el acceso a toda la cuenta.

### La rotación cambia ambos lados de una credencial

La rotación es una actualización coordinada: el almacén de secretos recibe un valor nuevo y la base de datos o el servicio de destino acepta ese valor. Una función de rotación realiza las operaciones específicas del servicio. Para las credenciales de bases de datos, un flujo de trabajo puede crear una credencial pendiente, probarla y luego marcarla como actual una vez que la base de datos la acepta. Las operaciones exactas dependen del motor de base de datos y de la estrategia de rotación. No dé por sentado que habilitar un calendario garantiza por sí solo un resultado seguro.

Antes de habilitar la rotación, confirme la conectividad de red entre la función de rotación y la base de datos, el permiso para leer y actualizar el secreto y el permiso para actualizar la credencial de destino. Compruebe que la aplicación recupere los valores actuales en lugar de almacenar en caché un valor obsoleto indefinidamente. Si un cliente almacena secretos en caché, establezca un intervalo de actualización acotado y decida cómo debe reaccionar ante un error de autenticación. Pruebe todo el proceso en un entorno que no sea de producción, incluidos la reversión y las alertas. La rotación puede revelar defectos de la aplicación que las credenciales estáticas habían ocultado.

### Reduzca la exposición secundaria

Los valores secretos pueden filtrarse a través de historiales de comandos, argumentos de procesos, registros de depuración, informes de fallos, resultados de compilación y paquetes de soporte. Evite pasar credenciales literales en la línea de comandos. Use una API segura de recuperación durante la ejecución, mantenga el valor en memoria solo el tiempo necesario y asegúrese de que la aplicación nunca registre objetos de solicitud que lo contengan. No incluya valores secretos en nombres de recursos, etiquetas, descripciones ni nombres de parámetros. Parameter Store cifra únicamente el valor `SecureString`; los metadatos siguen siendo visibles para los principales con acceso a estos.

Para el trabajo local, use una credencial de desarrollo separada con acceso limitado a los datos. No copie secretos de producción a un entorno de desarrollo. Los análisis de repositorios pueden encontrar exposiciones, pero no pueden borrar las copias existentes, así que rote los valores expuestos y siga el proceso de respuesta a incidentes.

### Compare las opciones de almacenamiento administrado

| Necesidad | Secrets Manager | Parameter Store |
|---|---|---|
| Credencial con rotación programada | Integración de rotación diseñada específicamente para este fin | `SecureString` cifra un valor, pero no proporciona rotación automática |
| Configuración centralizada que no sea secreta | Puede almacenar valores secretos, aunque quizá no sea necesario | `String` o `StringList` es adecuado para la configuración habitual |
| Valor cifrado con KMS | Valor secreto cifrado mediante cifrado de sobre respaldado por KMS | Valor `SecureString` cifrado mediante KMS |
| Diseño de acceso | IAM, políticas de recursos y autorización de KMS | Acceso a parámetros mediante IAM y, para `SecureString`, autorización de KMS |
| Confidencialidad de los metadatos | Los nombres, las descripciones, las etiquetas y la configuración de rotación no son secretos | Los nombres de los parámetros y las descripciones no están cifrados |

## Cómo funciona en la práctica

El minorista crea un secreto por cada límite de aplicación, como `prod/orders/database`. La carga de trabajo se ejecuta con un rol de IAM limitado a ese secreto. Un rol de operaciones independiente puede configurar la rotación, mientras que el rol de la aplicación no puede cambiar el secreto ni su calendario. Primero, el equipo prueba la recuperación y la rotación con una base de datos de pruebas. Luego implementa el cambio para recuperar el valor durante la ejecución, confirma que las conexiones a la base de datos funcionen correctamente y programa la rotación de producción para un periodo de baja actividad observado.

Una instrucción ilustrativa de política para el rol de la aplicación es deliberadamente limitada. Sustituya la cuenta, la región y el ARN de ejemplo por los identificadores reales del recurso. La política concede solo acceso de lectura; no permite crear ni eliminar secretos, ni configurar la rotación.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["secretsmanager:GetSecretValue"],
    "Resource": "arn:aws:secretsmanager:us-east-1:111122223333:secret:prod/orders/database-AbCdEf"
  }]
}
```

También pueden ser relevantes la clave de cifrado del secreto y su política de recursos, especialmente si se usa una clave administrada por el cliente o acceso entre cuentas. Pruebe con el rol real de la aplicación. No pruebe únicamente con una identidad de administrador, porque sus permisos amplios pueden ocultar permisos faltantes de la carga de trabajo. Use CloudTrail y los registros del servicio para confirmar que el principal esperado accedió al secreto, y asegúrese de que los registros de la aplicación solo indiquen una señal de éxito o error, sin incluir el valor devuelto.

Planifique la rotación con comprobaciones medibles. Registre su estado sin copiar la credencial en un ticket. Verifique que la función pueda conectarse a la base de datos y tenga los permisos de rol necesarios. Pruebe una conexión nueva autenticada, el reinicio de la aplicación, la actualización de la caché y la respuesta a una credencial rechazada. Una conexión abierta antigua no demuestra que las conexiones nuevas puedan autenticarse.

Después de la implementación, supervise los fallos de rotación y los errores de autenticación. Envíe las alertas a un responsable que pueda distinguir una rotación fallida de una interrupción de la aplicación. Si la rotación falla antes de que el destino acepte el valor nuevo, mantenga el servicio y analice la etapa que falló. Si el destino cambió, pero el almacén de secretos no avanzó a la versión esperada, siga el procedimiento de recuperación documentado para esa estrategia de rotación. Nunca resuelva un incidente de rotación imprimiendo el valor en la transcripción compartida de una terminal.

:::predict Se guardó una contraseña de base de datos en un repositorio de despliegue y tres cargas de trabajo la comparten. ¿Qué debería hacer primero el responsable del incidente?
Trata la credencial como expuesta, rótala en la base de datos, guarda el nuevo valor en el almacén de secretos aprobado y migra las cargas de trabajo a accesos diferenciados con privilegios mínimos.
:::

:::warning Errores comunes
- **Tratar el almacenamiento cifrado como rotación automática.** `SecureString` protege un valor en reposo, pero un proceso independiente debe cambiar la credencial de destino y el valor almacenado.
- **Conceder acceso de lectura a toda la cuenta.** Limite el rol al secreto que necesita y luego agregue permisos de KMS solo cuando la clave seleccionada los requiera.
- **Rotar sin probar los consumidores.** Valide las conexiones nuevas, las cachés, los grupos de conexiones y el comportamiento de reinicio antes de programar la rotación de producción.
- **Incluir credenciales en argumentos de comandos.** El historial del shell, la inspección de procesos y los registros de automatización pueden exponer valores literales.
- **Creer que los metadatos del secreto son confidenciales.** Mantenga los nombres y las descripciones libres de contraseñas, tokens y datos confidenciales de clientes.
- **Suponer que una recuperación correcta implica un manejo seguro.** Revise los registros, las trazas y los informes de errores de la aplicación para evitar que se filtren los valores recuperados.
:::

:::exam-lens Enfoque del examen
- Elija Secrets Manager cuando las credenciales necesiten rotación administrada u otros controles del ciclo de vida de secretos.
- Distinga el almacenamiento de secretos de los permisos de IAM y KMS necesarios para recuperar texto sin cifrar.
- Diseñe el acceso de la carga de trabajo en torno a un rol y un recurso secreto con permisos limitados.
- Identifique los metadatos y las vías de línea de comandos y registro que pueden revelar valores confidenciales.
- Considere la rotación como un cambio coordinado en el almacén, el sistema de destino y los consumidores de la aplicación.
:::

## Resumen

- Secrets Manager está diseñado para credenciales y necesidades del ciclo de vida, como la rotación.
- Parameter Store `SecureString` cifra su valor, pero no rota por sí solo una credencial.
- La recuperación depende de los permisos de servicio del principal y de la autorización de KMS aplicable.
- La rotación debe funcionar tanto para el almacén de credenciales como para la base de datos o el servicio de destino.
- Los nombres, los registros, los historiales de comandos y los artefactos copiados pueden exponer información incluso cuando el valor está cifrado en reposo.
