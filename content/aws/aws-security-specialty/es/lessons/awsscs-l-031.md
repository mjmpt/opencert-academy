---
id: awsscs-l-031
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: es
title: Aplicar cifrado en reposo en todos los servicios de almacenamiento de AWS
summary: Seleccione controles de cifrado de almacenamiento para datos nuevos, datos existentes, instantáneas y vías de recuperación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/bucket-encryption.html
  title: Setting default server-side encryption behavior for Amazon S3 buckets
  checked: '2026-12-13'
  expect:
  - Amazon S3 encrypts an object before saving it to disk
  - Amazon S3 will enable encryption by default
- url: https://docs.aws.amazon.com/ebs/latest/userguide/encryption-by-default.html
  title: Enable Amazon EBS encryption by default
  checked: '2026-12-13'
  expect:
  - Encryption by default has no effect on existing EBS volumes or snapshots
  - Region-specific setting
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
  title: Encrypting Amazon RDS resources
  checked: '2026-12-13'
  expect:
  - Data that is encrypted at rest includes the underlying storage
  - Amazon RDS uses an AWS Key Management Service key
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
Un equipo de análisis sanitario está cerrando un hallazgo de auditoría sobre cargas de objetos sin cifrar, instantáneas de bases de datos y volúmenes de bloques. El auditor también pregunta si habilitar un valor predeterminado cambia los datos existentes. El propietario de la plataforma necesita una implementación gradual para cada servicio que proteja las nuevas escrituras e incluya un plan de migración de los recursos antiguos.
:::

## Lo que necesita saber

### El cifrado es una propiedad del recurso y de una vía de acceso

El cifrado en reposo protege los datos almacenados y los medios que los alojan. Los servicios de almacenamiento de AWS se integran con AWS Key Management Service (AWS KMS) para crear claves y realizar operaciones criptográficas. El cifrado no determina quién puede leer un objeto o consultar una base de datos. Siguen siendo necesarios los permisos de identidad, las políticas de recursos, los controles de red y la autorización de las aplicaciones.

Empiece por identificar el tipo exacto de recurso y su ciclo de vida. Un bucket tiene un valor predeterminado para las futuras escrituras de objetos. Una configuración de cuenta de EBS se aplica a los nuevos volúmenes y copias de instantáneas en una Región. El cifrado de RDS se selecciona al crear una instancia de base de datos cifrada. Estos controles tienen distintos efectos en los recursos existentes. Un plan de auditoría debe enumerar el recurso, su estado de cifrado actual, la clave prevista, el propietario y la acción de conversión o sustitución.

### Objetos de Amazon S3

Amazon S3 aplica de forma predeterminada el cifrado del servidor a los nuevos objetos con SSE-S3. El cifrado predeterminado del bucket permite seleccionar SSE-S3 o las opciones basadas en AWS KMS. Use SSE-KMS cuando la organización necesite controlar la política de claves de KMS, las concesiones o la rotación de claves. SSE-KMS crea una dependencia del permiso para usar la clave, además del permiso para acceder al objeto. Es posible que un usuario que pueda leer un objeto, pero no usar su clave de KMS, no pueda recuperar el texto sin formato.

El valor predeterminado de un bucket se aplica a las nuevas cargas de objetos. No vuelve a escribir los objetos que ya están almacenados. Si una auditoría exige que todos los objetos históricos usen una clave seleccionada, haga un inventario y migre esos objetos mediante una operación explícita. Valide que los roles de replicación, análisis, copia de seguridad y restauración puedan usar la clave de destino. Las claves de bucket de S3 pueden reducir el tráfico de solicitudes de S3 a KMS en cargas de trabajo SSE-KMS, pero no sustituyen la necesidad de establecer políticas de acceso correctas.

### Volúmenes e instantáneas de Amazon EBS

El cifrado predeterminado de EBS se configura por cuenta y Región. Una vez habilitado para una Región, se cifran los nuevos volúmenes y las copias de instantáneas, incluidos los volúmenes creados al iniciar una instancia y las copias hechas a partir de instantáneas sin cifrar. La configuración no modifica los volúmenes ni las instantáneas existentes. Tampoco se puede desactivar para volúmenes o instantáneas individuales de esa Región mientras esté habilitado el valor predeterminado a nivel de cuenta.

Para los datos antiguos, planifique una conversión. Un patrón común consiste en crear una copia cifrada de la instantánea y, después, crear un volumen de sustitución a partir de esa copia y adjuntarlo mediante un cambio controlado. Compruebe el comportamiento de conexión de la instancia, la coherencia de la aplicación, los requisitos de retención y los pasos de reversión. Una copia de instantánea cifrada con una clave de KMS diferente es una copia completa, no incremental, así que prevea tiempo y almacenamiento adicionales. Confirme que los operadores y las cargas de trabajo conserven los permisos necesarios para la clave durante toda la migración.

### Bases de datos de Amazon RDS

Una instancia de base de datos de RDS cifrada protege el almacenamiento subyacente, los registros, las copias de seguridad automatizadas, las réplicas de lectura y las instantáneas. Al crear la instancia cifrada, se selecciona una clave de KMS. Si no especifica una clave administrada por el cliente, RDS usa la clave administrada por AWS para el servicio. No se puede activar el cifrado directamente en una instancia de base de datos sin cifrar. Una migración suele usar una copia cifrada de una instantánea o una nueva instancia cifrada y, después, trasladar la aplicación durante una ventana planificada.

La clave forma parte del diseño de disponibilidad de la base de datos. Si RDS pierde acceso a la clave, la instancia puede entrar en un estado de credenciales de cifrado inaccesibles y las operaciones podrían fallar. No programe la eliminación de la clave mientras las instancias dependientes o las instantáneas retenidas aún la necesiten. Mantenga un propietario y un contacto de recuperación documentados para las claves que protegen bases de datos de producción.

### Comparación de los controles

| Servicio | El control predeterminado afecta a | Datos existentes | Dependencia importante |
|---|---|---|---|
| S3 | Nuevas cargas de objetos en el bucket | Los objetos existentes requieren una actualización o copia por separado | Permiso sobre el objeto y permiso para la clave de KMS en SSE-KMS |
| EBS | Nuevos volúmenes y copias de instantáneas en una Región | Los volúmenes y las instantáneas existentes no cambian | Configuración específica de la Región y acceso a KMS durante el uso |
| RDS | Instancia cifrada y artefactos de almacenamiento relacionados | Migrar o restaurar en un recurso cifrado | La instancia debe conservar el acceso a su clave de KMS |

## Cómo funciona en la práctica

Un ingeniero de seguridad recibe un inventario que contiene un bucket de S3, un host de análisis respaldado por EBS y una base de datos de RDS. Primero, el ingeniero separa la prevención de la corrección. Los valores predeterminados del bucket y el cifrado predeterminado de EBS evitan que algunos recursos nuevos queden sin cifrar. No demuestran que los objetos, volúmenes o instantáneas existentes del inventario se hayan convertido. Para una instancia existente sin cifrar de RDS se requiere una migración a un recurso cifrado.

Para S3, el ingeniero revisa la configuración de cifrado predeterminado del bucket y elige SSE-KMS con la clave administrada por el cliente aprobada porque los auditores requieren controlar la política de claves. La solicitud de cambio identifica el rol de la aplicación, el rol de replicación y el rol de restauración. Se prueba cada uno con las acciones mínimas necesarias sobre los objetos y KMS en un bucket que no es de producción. Primero se copia o actualiza un conjunto pequeño de objetos existentes. El equipo comprueba los metadatos de cifrado y confirma que las entidades principales previstas puedan leer los resultados antes de programar el cambio masivo.

Para EBS, el equipo habilita el cifrado predeterminado en la Región de destino y selecciona la clave predeterminada prevista. Comprueba por separado cada volumen conectado y desconectado porque la configuración no modifica los recursos antiguos. Para un volumen de datos antiguo sin cifrar, el equipo crea una instantánea, la copia cifrada con la clave aprobada y crea un volumen de sustitución. Prueba la aplicación con el volumen de sustitución antes de cambiar la conexión en producción. El plan de reversión conserva el volumen original hasta terminar la validación.

Para RDS, el propietario crea una copia cifrada de la instantánea o una nueva base de datos cifrada con la clave seleccionada, la restaura en un entorno de prueba y valida el comportamiento de la aplicación y la recuperación de copias de seguridad. El registro del cambio contempla la replicación, los puntos de conexión, los secretos de conexión y una vía de retorno. Tras el cambio, el equipo verifica el estado de cifrado de la instancia y las instantáneas. También confirma que la clave siga habilitada y autorizada para la vía de acceso del servicio RDS.

El paquete de evidencias incluye la configuración anterior y posterior, los identificadores de recursos y claves, los registros de migración y el resultado de una restauración de muestra. Una declaración de política por sí sola no demuestra que se hayan convertido todos los datos almacenados. Del mismo modo, un valor predeterminado del servicio no demuestra que se haya vuelto a crear un recurso heredado. Limite los hallazgos a los recursos inspeccionados realmente.

### Secuencia de decisión

Use esta secuencia durante una revisión de diseño:

1. Identifique el servicio y determine si los datos son nuevos o ya están almacenados.
2. Seleccione el modelo de propiedad de la clave según las necesidades de auditoría, acceso entre cuentas y operación.
3. Establezca el control de escrituras futuras del servicio, si está disponible.
4. Identifique los recursos existentes que requieren una copia, restauración o sustitución.
5. Pruebe los roles de lectura, escritura, copia de seguridad y recuperación con la clave.
6. Registre las evidencias y conserve los materiales de reversión hasta que se acepte la migración.

:::predict El inventario de auditoría muestra volúmenes de EBS antiguos sin cifrar, mientras que el cifrado predeterminado solo está habilitado en la Región de destino. ¿Qué hallazgo sigue abierto?
Los volúmenes y las instantáneas existentes permanecen sin cambios. Programa copias cifradas y volúmenes de reemplazo, y luego verifica la ruta de recuperación protegida.
:::

:::warning Errores comunes
- **Tratar un valor predeterminado como retroactivo.** Los valores predeterminados de S3 y EBS rigen las acciones futuras. Haga un inventario y convierta los datos heredados por separado.
- **Comprobar solo el recurso principal.** Las copias de seguridad, instantáneas y réplicas de RDS tienen implicaciones de cifrado y deben incluirse en la planificación de recuperación.
- **Usar una clave administrada por el cliente sin probar los roles del servicio.** Los datos pueden dejar de estar disponibles si las entidades principales necesarias no pueden usar la clave.
- **Suponer que el valor predeterminado de la cuenta cubre todas las Regiones.** El cifrado predeterminado de EBS se configura de forma independiente en cada Región.
- **Ignorar el costo de la migración y el tiempo de inactividad.** Las copias de instantáneas, los volúmenes de sustitución y las restauraciones de bases de datos requieren tiempo, capacidad y un cambio de producción probado.
:::

:::exam-lens Enfoque del examen
- Asocie el control de cifrado con S3, EBS o RDS y distinga los recursos nuevos de los datos existentes.
- Reconozca cuándo SSE-KMS proporciona control de la política de claves y crea una dependencia de permisos para la clave.
- Explique qué artefactos de RDS protege el cifrado de instancias.
- Elija una vía de conversión o migración cuando un recurso existente no esté cifrado.
:::

## Resumen

- El cifrado de almacenamiento protege los datos persistidos, pero no sustituye los controles de autorización.
- El cifrado predeterminado de S3 y el cifrado predeterminado de EBS afectan principalmente a las nuevas escrituras o los nuevos recursos.
- Los valores predeterminados de EBS son específicos de cada Región y no modifican los volúmenes ni las instantáneas existentes.
- El cifrado de RDS cubre el almacenamiento, los registros, las copias de seguridad, las réplicas y las instantáneas asociadas a una instancia cifrada.
- Los datos existentes sin cifrar requieren un plan deliberado de copia, restauración o sustitución.
- Mantenga disponible el acceso a KMS durante todo el ciclo de vida de los datos y los artefactos de recuperación.
