---
id: awsscs-l-032
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.2
lang: es
title: Administre las claves de KMS que protegen los datos almacenados
summary: Separe la administración de claves del uso criptográfico y mantenga el acceso mediante la rotación y la recuperación.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policy-default.html
  title: Default key policy
  checked: '2026-12-13'
  expect:
  - If you don't provide one, AWS KMS creates one for you.
  - key administrators have permissions to manage the KMS key
  - key users to use the KMS key
- url: https://docs.aws.amazon.com/kms/latest/developerguide/iam-policies.html
  title: Using IAM policies with AWS KMS
  checked: '2026-12-13'
  expect:
  - the key policy for the KMS key must give the account permission to use IAM policies
  - IAM groups are not valid principals in a key policy
- url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
  title: Rotate AWS KMS keys
  checked: '2026-12-13'
  expect:
  - enabling automatic key rotation
  - change your applications or aliases to use the new KMS keys
- url: https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html
  title: Delete an AWS KMS key
  checked: '2026-12-13'
  expect:
  - data becomes unrecoverable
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
Una empresa financiera está migrando las exportaciones de S3 y las copias de seguridad de bases de datos a claves de KMS administradas por el cliente. Durante la revisión, el equipo de seguridad descubre que un ingeniero puede modificar las políticas de claves y descifrar todos los conjuntos de datos. El equipo necesita separar las responsabilidades operativas y establecer un ciclo de vida seguro para las claves que protegen las copias de seguridad retenidas.
:::

## Lo que necesita saber

### La política de claves es el punto de partida

Cada clave de KMS tiene una política de claves. Las políticas de IAM son opcionales, pero no conceden acceso automáticamente a una clave. La política de claves debe nombrar a las entidades principales que pueden usar la clave o permitir que la cuenta delegue el acceso mediante políticas de IAM. Si un equipo agrega una política de permiso de IAM, pero la política de claves no permite esa delegación, es posible que el permiso no tenga efecto. Una denegación explícita aún puede bloquear el acceso.

Una política de claves de KMS es una política de recursos asociada a la clave. Define quién puede administrar la clave y quién puede usarla. La declaración de la entidad principal de la cuenta de AWS suele permitir la delegación de políticas de IAM y ayuda a mantener la capacidad de administrar la clave. Esto no significa que todas las identidades de la cuenta puedan realizar automáticamente operaciones criptográficas. La identidad aún necesita un permiso aplicable, y otros controles de políticas pueden restringir la solicitud.

### Separe la administración del uso

Los administradores de claves necesitan gestionar el estado de las claves, las etiquetas, los alias y las políticas. Los usuarios de claves necesitan las operaciones criptográficas que requiere su carga de trabajo. Son tareas diferentes. Una persona que puede cambiar la política de claves puede concederse permisos de uso; por eso, la administración sigue siendo un privilegio de gran impacto, aunque el administrador no pueda invocar directamente la operación de descifrado según la política actual.

Para las aplicaciones, prefiera los roles de IAM con credenciales temporales. Un rol puede representar una carga de trabajo de servicio o una vía de acceso para el personal federado. Los grupos de IAM no son entidades principales válidas en una política de claves de KMS. Cuando el acceso deba depender de la pertenencia a un grupo, habilite la delegación de políticas de IAM en la política de claves y asocie la política de identidad al grupo. En el caso de los servicios integrados de AWS, compruebe si el servicio necesita permisos de concesión para asociar recursos persistentes. Una concesión es un mecanismo independiente que puede otorgar a un servicio un uso limitado de la clave sin modificar la política de claves para cada recurso.

### La rotación cambia el material de la clave, no el diseño del acceso

La rotación automática crea nuevo material criptográfico para las claves administradas por el cliente que cumplen los requisitos, y conserva la clave lógica de KMS. El texto cifrado existente sigue pudiéndose descifrar porque KMS conserva el material anterior para el descifrado. La rotación no corrige permisos excesivamente amplios en las políticas, no elimina el acceso de entidades principales antiguas ni vuelve a cifrar todos los objetos de datos con una clave de KMS diferente. Si el requisito es cambiar la identidad de la clave o su límite de propiedad, cree una clave nueva y actualice las aplicaciones o los alias; después, siga los procedimientos de migración o de nuevo cifrado específicos del servicio.

Planifique la rotación junto con el servicio que utiliza la clave. Algunos servicios almacenan un identificador de clave en el recurso, mientras que las aplicaciones pueden resolver una clave mediante un alias. Confirme qué identificador está configurado, si el servicio admite el modo de rotación y cómo se restaurarán las copias de seguridad antiguas. Mantenga disponibles las claves antiguas mientras el texto cifrado retenido dependa de ellas.

### La eliminación es una decisión de retención de datos

La eliminación de una clave de KMS es irreversible una vez que termina el período de espera. Los datos cifrados con esa clave no se pueden descifrar cuando desaparece su material criptográfico. Antes de programar la eliminación, identifique todos los recursos, instantáneas, copias de seguridad, exportaciones y archivos que puedan depender de la clave. Incluya las copias en otras cuentas o regiones, así como los registros que deban conservarse por requisitos legales o empresariales. Deshabilitar una clave es una forma reversible de probar el impacto, pero aun así puede interrumpir las aplicaciones y las operaciones de recuperación.

Asigne a las solicitudes de eliminación un responsable documentado y un revisor independiente. Una vía de acceso de emergencia debe restablecer el acceso a la administración de claves sin conceder a los operadores habituales un acceso permanente y amplio. Conserve, junto con la solicitud de cambio, las pruebas de la búsqueda de dependencias y de la prueba de recuperación. Una clave que parece no utilizarse según las métricas actuales aún puede proteger una copia de seguridad que rara vez se restaura.

### Compare los mecanismos de políticas

| Mecanismo | Qué controla | Uso habitual |
|---|---|---|
| Política de claves | Acceso al recurso de clave de KMS | Definir administradores, usuarios de claves o delegación de la cuenta |
| Política de IAM | Permisos asociados a una identidad | Asignar permisos de uso a roles o grupos cuando la política de claves permite la delegación |
| Concesión | Permisos específicos de la clave delegados a una entidad principal | Permitir que un servicio integrado de AWS use una clave para un recurso |
| Política de punto de enlace de VPC | Solicitudes realizadas a través de un punto de enlace de KMS específico | Restringir qué entidades principales o claves se pueden usar a través de esa ruta de red |

## Cómo funciona en la práctica

La empresa financiera crea una clave administrada por el cliente para una clase de datos de producción. El rol de la plataforma de seguridad administra la política de claves y la configuración de rotación. El rol de la carga de trabajo de exportación recibe solo las operaciones de clave de datos y de descifrado que necesita para su integración con S3. Un rol de recuperación independiente puede restaurar copias de seguridad durante un incidente. El equipo no incluye usuarios de IAM humanos identificados por nombre en la política de claves ni concede a la aplicación acciones para actualizar políticas.

El revisor examina la política en dos etapas. Primero, confirma que la organización conserva una vía controlada para administrar la clave y que la delegación de IAM es intencional. Después, verifica que cada usuario de la clave corresponda a un servicio o una tarea operativa. Para una integración con S3, el rol necesita permisos de S3 además del permiso de KMS. Si la integración usa concesiones, las acciones relacionadas con las concesiones se limitan a solicitudes de recursos de AWS. El revisor confirma que ninguna carga de trabajo ajena pueda usar la misma clave solo por compartir un rol amplio.

A continuación, el equipo prueba la recuperación. Se restaura una copia de seguridad controlada en una cuenta que no es de producción mediante el rol de recuperación previsto y la ruta de acceso a la clave. La prueba registra el identificador del objeto o de la instantánea, el rol utilizado y el resultado. Una simulación de políticas o una revisión estática no sustituye una restauración a nivel de servicio, ya que el servicio podría necesitar tanto sus propios permisos como una concesión de KMS.

Al planificar una clave nueva, el equipo registra las expectativas de rotación y las dependencias de retención. Si la rotación del material de la clave existente cumple la política, habilita la configuración de rotación admitida y comprueba su estado. Si el objetivo es establecer un nuevo límite para la clave, el equipo crea una clave de destino, permite que el rol de migración use las claves de origen y de destino según sea necesario, y copia o restaura los datos mediante el servicio. Actualiza la configuración de los recursos solo después de verificar la nueva copia.

Antes de eliminar una clave, el responsable de los datos busca referencias en el inventario, los catálogos de copias de seguridad y la configuración de la infraestructura. Comprueba si se espera que las copias de seguridad retenidas sigan pudiéndose recuperar. El equipo puede deshabilitar la clave durante un período de observación controlado, pero solo si cuenta con una vía de cancelación probada y supervisión. Si algún dato de producción o retenido deja de estar disponible, el responsable vuelve a habilitar la clave y resuelve la dependencia. La programación de la eliminación solo se aprueba después de cerrar el registro de dependencias y la obligación de restauración.

### Lista de verificación para la revisión

Para cada clave, registre su propósito, la cuenta propietaria, la región, el rol de administrador, los roles de usuario, los servicios integrados, la configuración de rotación, el procedimiento de recuperación y el responsable de la eliminación. Revise los cambios en las políticas de claves como cambios en los privilegios de identidad. Mantenga la administración de claves y el acceso a los datos en roles separados cuando el modelo operativo lo permita. Vuelva a comprobar los permisos después de una migración de cargas de trabajo, ya que las concesiones de claves obsoletas pueden mantener el acceso por más tiempo del previsto.

:::predict La revisión financiera detecta que un ingeniero puede editar una política de clave de KMS y descifrar todas las copias de seguridad retenidas. ¿Qué control debería priorizar el responsable?
Separa la administración de políticas del uso de claves, limita ambos permisos a roles y conjuntos de datos aprobados, y conserva una ruta de recuperación probada para acceder a las copias de seguridad.
:::

```oca-lab
{
  "id": "awsscs-032-kms-duty-branch",
  "type": "branch",
  "title": "Separar las responsabilidades de las claves",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "La empresa financiera descubre que un ingeniero puede cambiar la política de clave y descifrar todos los conjuntos de copias de seguridad. ¿Qué debería recomendar la revisión de acceso?",
      "choices": [
        {
          "label": "Separa los cambios a la política de clave del uso aprobado de las copias de seguridad.",
          "verdict": "best",
          "outcome": "Ningún rol habitual debe controlar tanto la delegación como el acceso al texto sin cifrar.",
          "explain": "Separa las responsabilidades y limita el uso de la clave al rol de copia de seguridad y a la clave necesaria.",
          "next": "rollout"
        },
        {
          "label": "Conserva el rol combinado y registra cada uso en una solicitud de cambio.",
          "verdict": "avoid",
          "outcome": "La ruta de acceso amplia sigue disponible entre revisiones.",
          "explain": "Una solicitud de cambio no reduce la autoridad permanente sobre las políticas y el descifrado."
        }
      ]
    },
    "rollout": {
      "prompt": "Se debe restaurar una copia de seguridad retenida durante una prueba de recuperación programada. ¿Qué debería verificar primero el responsable?",
      "choices": [
        {
          "label": "Concede permiso para descifrar a todo el equipo financiero durante la prueba.",
          "verdict": "avoid",
          "outcome": "La prueba amplía el acceso más allá de la carga de trabajo de recuperación.",
          "explain": "Usa el rol de restauración designado y conserva los límites de acceso."
        },
        {
          "label": "Confirma que el rol de restauración pueda usar la clave y que el responsable de la política pueda revisar los cambios.",
          "verdict": "best",
          "outcome": "El acceso de recuperación se prueba con una administración de claves y responsabilidades claramente asignadas.",
          "explain": "El flujo de restauración necesita un uso autorizado de la clave sin combinar responsabilidades."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Suponer que basta con un permiso de IAM.** Confirme que la política de claves permite la delegación de IAM o nombra directamente a la entidad principal.
- **Tratar a los administradores y a los usuarios como si tuvieran el mismo rol.** Los administradores de políticas pueden delegar el uso, por lo que los cambios en las políticas deben controlarse estrictamente.
- **Incluir un grupo de IAM en la política de claves.** Use una entidad principal de rol válida o la delegación de IAM con una política asociada al grupo.
- **Equiparar la rotación con el nuevo cifrado mediante una clave nueva.** La rotación del material y la migración a una clave de KMS nueva resuelven requisitos diferentes.
- **Eliminar una clave tras comprobar solo los recursos activos.** Las instantáneas y las copias de seguridad retenidas aún podrían necesitarla durante años.
:::

:::exam-lens Enfoque del examen
- Determine si un fallo de acceso se debe a la política de claves, la política de identidad, una concesión o la política del punto de enlace.
- Distinga los permisos de administración de claves de los permisos de uso criptográfico.
- Elija la delegación de IAM o una entidad principal de rol cuando la pertenencia al equipo cambie con frecuencia.
- Explique por qué la rotación no elimina la necesidad de conservar el material de la clave para el texto cifrado antiguo.
- Evalúe la eliminación de claves considerando las dependencias de las copias de seguridad y la recuperación.
:::

## Resumen

- Cada clave de KMS tiene una política de claves, y los permisos de IAM dependen de lo que permita esa política.
- Los administradores de claves pueden cambiar el acceso y deben considerarse operadores privilegiados.
- Los usuarios de claves necesitan permisos criptográficos limitados y cualquier concesión específica del servicio.
- La rotación del material es diferente de trasladar los datos a una clave de KMS nueva.
- El texto cifrado retenido sigue dependiendo de su clave, incluidas las copias de seguridad y los archivos.
- Verifique la recuperación y las dependencias antes de deshabilitar una clave o programar su eliminación.
