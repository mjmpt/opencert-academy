---
id: awsscs-l-026
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: es
title: Autenticar cargas de trabajo sin claves de AWS de larga duración
summary: Seleccione credenciales de rol, federación OIDC o asunción de roles entre cuentas para identidades de máquinas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_switch-role-ec2.html
  title: Use an IAM role to grant permissions to applications running on Amazon EC2 instances
  checked: '2026-12-13'
  expect:
  - use an IAM role to manage temporary credentials
  - role credentials are temporary and updated automatically
  - instance profile
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_oidc.html
  title: OIDC federation
  checked: '2026-12-13'
  expect:
  - do not store AWS credentials long-term
  - JSON Web Token (JWT)
  - map to an IAM role
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp.html
  title: Temporary security credentials in IAM
  checked: '2026-12-13'
  expect:
  - generated dynamically
  - limited lifetime
  - AWS Security Token Service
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
Una empresa de software ejecuta un procesador de documentos en Amazon EC2, implementa infraestructura desde un sistema de CI alojado y opera un servicio de generación de informes en una cuenta de AWS separada. Una antigua clave de implementación se copió en una variable de compilación y permaneció activa después de que el proyecto cambiara de equipo. El equipo de seguridad necesita que cada carga de trabajo demuestre su identidad sin almacenar claves de acceso de IAM reutilizables en el código ni en los archivos de imagen.
:::

## Lo que necesita saber

### Las identidades de las cargas de trabajo deben usar roles

Un rol de IAM es una identidad con permisos que un principal de confianza puede asumir. A diferencia de un usuario de IAM con una clave de acceso de larga duración, un rol proporciona credenciales temporales mediante AWS STS o un mecanismo de credenciales integrado en el servicio. Las credenciales temporales contienen un ID de clave de acceso, una clave de acceso secreta y un token de sesión, y tienen una fecha de vencimiento. Los proveedores de credenciales de AWS SDK pueden obtener y renovar las credenciales compatibles para muchos entornos de cómputo sin que el código de la aplicación incorpore las claves.

En Amazon EC2, asocie un rol mediante un perfil de instancia. Esto hace que el rol esté disponible a través de los metadatos de la instancia, donde las credenciales son temporales y se actualizan antes de su vencimiento. Las aplicaciones deben usar un AWS SDK o un proveedor de credenciales compatible que renueve las credenciales, en lugar de copiarlas en un archivo. Los procesos de una instancia comparten su rol, por lo que debe usar un rol distinto a nivel de servicio o un límite de implementación cuando las cargas de trabajo necesiten permisos diferentes. Un proceso no confiable con acceso a las credenciales de la instancia puede usar ese rol.

### Use OIDC para las cargas de trabajo externas compatibles

La federación OpenID Connect (OIDC) permite que una carga de trabajo externa presente un token web JSON (JWT) de un proveedor de identidad configurado. AWS valida el token conforme a la relación de confianza configurada y devuelve credenciales temporales para un rol. Esto resulta útil para flujos de trabajo de CI/CD, scripts automatizados y otros entornos compatibles en los que el proveedor de identidad de la carga de trabajo puede emitir el token esperado. La canalización no necesita almacenar un secreto permanente de AWS como variable del repositorio o de la organización.

La política de confianza del rol es fundamental. Debe confiar en el proveedor OIDC previsto y restringir las afirmaciones que identifican la carga de trabajo, como el repositorio, la audiencia, la rama o el entorno esperados, cuando esas afirmaciones estén disponibles y sean adecuadas para el proveedor. Una política de confianza que acepte cualquier token de un proveedor amplio puede permitir que otra carga de trabajo obtenga el rol. La política de permisos del rol limita las acciones que puede realizar la carga de trabajo. La política de confianza determina quién puede asumir el rol. La política de permisos determina qué puede hacer la sesión resultante.

No considere un JWT como una credencial de AWS ni como prueba de que cualquier rol de AWS sea adecuado. AWS evalúa el proveedor configurado y las condiciones de confianza del rol. El token debe tener el emisor, la audiencia y las afirmaciones de sujeto pertinentes esperados. Una implementación debe solicitar el token solo para un trabajo protegido, y el rol debe permitir únicamente los recursos y las operaciones de API necesarios para ese trabajo. Use un rol separado para distintas canalizaciones o entornos cuando sus permisos o límites de confianza sean diferentes.

### Elija la ruta de credenciales adecuada

Elija la estrategia de autenticación según la ubicación de la carga de trabajo y el control de identidad. EC2 puede usar un rol de instancia. Un sistema de compilación alojado compatible puede usar OIDC. Las cargas de trabajo entre cuentas pueden asumir un rol de destino de confianza cuando el principal de origen puede llamar a STS. Los desarrolladores pueden obtener credenciales temporales de rol mediante un perfil local aprobado.

Las claves de IAM de larga duración son difíciles de inventariar y rotar, y pueden filtrarse a través de imágenes, registros o resultados de compilación. Si una integración heredada aún no puede usar la federación, almacene su secreto en un sistema de secretos aprobado, restrinja y supervise el acceso, rótelo y haga seguimiento hasta eliminarlo.

Las credenciales temporales vencen, pero no suponga que el vencimiento es el único control de respuesta a incidentes. AWS evalúa los permisos para cada solicitud, por lo que cambiar los permisos del rol puede restringir las credenciales ya emitidas. Registre los nombres de sesión del rol y el contexto de identidad de la carga de trabajo para que las investigaciones puedan distinguir los trabajos de implementación de los servicios.

### Separe la autenticación de la autorización de las cargas de trabajo

La autenticación demuestra qué carga de trabajo realizó una solicitud. La autorización proviene de los permisos del rol y de las políticas de recursos y de la organización aplicables. La asunción exitosa del rol confirma la confianza, pero no demuestra que S3 o una política de clave de KMS permita el acceso solicitado.

Para el acceso entre cuentas, la política de confianza del rol de destino debe permitir el principal de origen, y el principal de origen necesita permiso para llamar a `sts:AssumeRole` para ese rol. Ambas cuentas participan en el diseño de confianza. Algunos acuerdos con terceros también usan un ID externo para abordar el problema del delegado confundido, pero este no reemplaza un principal validado ni permisos de alcance restringido.

| Ubicación de la carga de trabajo | Ruta de identidad preferida | Gestión de credenciales |
|---|---|---|
| Aplicación de Amazon EC2 | Perfil de instancia con un rol de IAM | El SDK obtiene y renueva credenciales temporales |
| Sistema de CI/CD alojado compatible con OIDC | Proveedor OIDC y política de confianza del rol de alcance restringido | El trabajo intercambia un token de identidad por credenciales temporales |
| Carga de trabajo en otra cuenta de AWS | Rol de la cuenta de destino asumido por un rol de origen autorizado | Sesión de STS limitada por la confianza y los permisos |
| Sistema heredado sin compatibilidad con federación | Secreto administrado como control transitorio | Limite, supervise, rote y planifique su eliminación |

## Cómo funciona en la práctica

Para el procesador de documentos, cree un rol que confíe en el servicio EC2 y asígnele solo las acciones de objeto necesarias en el prefijo del bucket de la aplicación. Asocie el rol a la instancia mediante un perfil de instancia. Configure la aplicación para usar la cadena normal de proveedores de credenciales del SDK. No configure `AWS_ACCESS_KEY_ID` ni `AWS_SECRET_ACCESS_KEY` en la imagen. Durante una implementación, confirme que el proceso pueda leer los objetos necesarios y que no pueda enumerar buckets no relacionados ni escribir en prefijos protegidos.

Para un flujo de trabajo de CI, cree o valide un proveedor OIDC de IAM para el emisor de CI. Cree un rol de implementación cuya política de confianza especifique ese proveedor y condicione la audiencia y el sujeto permitidos al repositorio y al contexto de implementación previstos. El trabajo de CI solicita un token de identidad, llama a STS para intercambiarlo por credenciales temporales y ejecuta sus comandos de implementación con ese rol. Mantenga separados los roles de producción y de prueba si las identidades o los privilegios de los trabajos son diferentes. Revise la política de confianza generada y pruebe tanto un trabajo permitido como un trabajo de un repositorio o una rama no autorizados.

Para el servicio de generación de informes de otra cuenta, permita que su rol de ejecución asuma un rol de destino en la cuenta de datos. El rol de origen necesita permiso para solicitar ese rol específico. La política de confianza del rol de destino identifica la cuenta o el rol de origen y las condiciones necesarias. La política de permisos del rol de destino otorga únicamente el acceso de lectura a los datos necesarios para los informes. Pruebe también las políticas de recursos y de claves de la cuenta de datos. Un `AssumeRole` exitoso no elude una política de recursos restrictiva ni una política de clave de KMS.

Al diagnosticar un fallo, separe la obtención del token, la asunción del rol, la renovación de credenciales y la autorización del servicio. Un token OIDC vencido o rechazado apunta a un problema con el emisor, la audiencia, el sujeto o la configuración del trabajo. Una respuesta de acceso denegado de STS apunta a la confianza o a los permisos de origen. Si las credenciales funcionan al principio y fallan más tarde, es posible que la aplicación las haya almacenado en caché en lugar de usar un proveedor que las renueve. Un acceso denegado a nivel de servicio después de asumir el rol requiere revisar las políticas de identidad, las políticas de recursos, los límites de permisos y los controles de la organización.

:::predict Verificación de evidencia: Un ejecutor de compilaciones guarda actualmente una clave de acceso IAM en su configuración y la carga de trabajo admite federación OIDC. ¿Qué mecanismo de credenciales debe reemplazar la clave guardada?
Configure la carga de trabajo para obtener credenciales temporales de rol mediante la relación de confianza OIDC compatible. Restrinja la confianza del rol a las declaraciones de identidad esperadas y conceda solo las acciones de compilación necesarias. Valide la emisión de credenciales y los permisos; luego revoque y elimine la clave de larga duración de la configuración del ejecutor.
:::

:::warning Errores comunes
- **Incorporar una clave de acceso de IAM en una imagen de contenedor.** Use un rol o un flujo OIDC para que la carga de trabajo obtenga credenciales temporales en tiempo de ejecución.
- **Otorgar al rol de EC2 permisos para todos los procesos de un host compartido.** Separe las cargas de trabajo o use roles a nivel de servicio cuando estén disponibles.
- **Confiar en un emisor OIDC sin condiciones para las afirmaciones.** Restrinja qué identidad de carga de trabajo puede intercambiar su token por el rol.
- **Suponer que la política de confianza del rol otorga permisos de servicio.** La confianza controla la asunción; las políticas de permisos controlan las acciones.
- **Almacenar en caché las credenciales temporales después de su vencimiento.** Use un proveedor compatible que las renueve y gestione los errores de renovación.
- **Suponer que asumir un rol garantiza el acceso a un recurso.** Revise también las políticas de recursos, las políticas de claves de KMS y los controles de la organización.
:::

:::exam-lens Enfoque del examen
- Reemplace las claves de larga duración incorporadas por roles de carga de trabajo y credenciales temporales.
- Asocie las aplicaciones de EC2 con un perfil de instancia y la entrega de credenciales basada en roles.
- Use la federación OIDC para la automatización externa compatible sin secretos de AWS almacenados.
- Evalúe tanto la autoridad del solicitante para asumir un rol como la política de confianza del rol de destino.
- Solucione los fallos de autenticación por separado de los fallos de autorización.
:::

## Resumen

- Prefiera credenciales temporales de rol para las personas y cargas de trabajo que acceden a AWS.
- Las aplicaciones de EC2 pueden recibir credenciales de rol mediante un perfil de instancia y los metadatos.
- OIDC permite que una carga de trabajo externa compatible intercambie un JWT por credenciales de rol.
- Las condiciones de confianza identifican quién puede asumir un rol; las políticas de permisos limitan las acciones de la sesión.
- El acceso entre cuentas y a recursos debe satisfacer los controles de ambos lados de la solicitud.
