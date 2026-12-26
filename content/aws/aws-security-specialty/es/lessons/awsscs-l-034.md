---
id: awsscs-l-034
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-data-5.3
lang: es
title: Protección de claves criptográficas y valores secretos con KMS
summary: Aplique cifrado de sobre, controles de políticas de claves y acceso auditable a los secretos y al material criptográfico.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/security-encryption.html
  title: Secret encryption and decryption in AWS Secrets Manager
  checked: '2026-12-13'
  expect:
  - Secrets Manager re-encrypts
  - Secrets Manager re-encrypts
- url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/manage_update-encryption-key.html
  title: Change the encryption key for a Secrets Manager secret
  checked: '2026-12-13'
  expect:
  - access the secret from another account
  - access the secret from another account
- url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
  title: Key policies in AWS KMS
  checked: '2026-12-13'
  expect:
  - Key policies are the primary way to control access to KMS keys.
  - Key policies are the primary way to control access to KMS keys.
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
Un equipo de análisis de datos de atención médica almacena tokens de API y credenciales de bases de datos en Secrets Manager. El arquitecto de seguridad recibe el requisito de usar una clave de KMS administrada por el cliente para un subconjunto de secretos, auditar el uso de claves y preservar el acceso durante una migración controlada de claves. El equipo debe comprender qué cifra KMS, qué metadatos siguen visibles y cómo la autorización de claves puede bloquear una lectura de secretos que, de otro modo, sería válida.
:::

## Lo que necesita saber

### El cifrado de sobre protege un valor

Secrets Manager cifra los valores secretos en reposo mediante cifrado de sobre. KMS no cifra directamente el valor secreto completo. Secrets Manager solicita a KMS que genere una clave de datos, usa la clave de datos en texto sin formato para cifrar el valor secreto y luego elimina de la memoria la clave en texto sin formato lo antes posible. La clave de datos cifrada se almacena con los metadatos del secreto. Para devolver texto sin formato a una persona autorizada, Secrets Manager solicita a KMS que descifre esa clave de datos y luego la usa para descifrar el valor secreto.

Este diseño separa el cifrado de los datos en bloque de la protección de claves. KMS controla el acceso a la clave de datos, mientras que Secrets Manager gestiona el ciclo de vida de las versiones y los valores secretos. Una persona que no pueda satisfacer la autorización de KMS aplicable no podrá obtener mediante el servicio una clave de datos que pueda descifrarse. Esto no hace que el valor secreto sea inocuo después de recuperarlo. La aplicación aún debe proteger el texto sin formato en la memoria, los registros, las trazas y las respuestas.

Secrets Manager admite claves de KMS simétricas para el cifrado de secretos. Un secreto puede usar la clave administrada por AWS `aws/secretsmanager` o una clave administrada por el cliente. La clave administrada por AWS es adecuada para muchos casos. Una clave administrada por el cliente resulta útil cuando el equipo necesita controlar la política de claves, auditar el uso de una clave específica o admitir patrones de acceso como el uso compartido entre cuentas. Elegir una clave administrada por el cliente añade responsabilidades de políticas y de ciclo de vida. Una clave deshabilitada, pendiente de eliminación o inaccesible puede interrumpir la recuperación.

### Los metadatos no son el valor secreto

La clave de datos protege el valor secreto cifrado. Varios atributos siguen visibles, como el nombre y la descripción del secreto, la configuración de rotación, las etiquetas y el ARN de la clave de KMS. Evite incluir una contraseña, un fragmento de token, un identificador de cliente o el nombre de un proyecto confidencial en estos campos. El cifrado en reposo no oculta los metadatos usados para la detección y la administración.

Aplique el mismo cuidado a los ARN y nombres de secretos en las políticas, los registros, las implementaciones y las solicitudes de soporte. Procure que las descripciones sean útiles para identificar a los responsables sin incluir detalles confidenciales. Revise las etiquetas porque su audiencia puede ser más amplia que la audiencia autorizada para ver el valor secreto.

### La autorización de KMS tiene su propia capa de políticas

Cada clave de KMS tiene una política de claves. La política de claves es fundamental para controlar el uso de esa clave. Las políticas de IAM también pueden conceder permisos, pero su efecto depende de la política de claves y del contexto general de evaluación de políticas. Las concesiones pueden delegar operaciones criptográficas seleccionadas. Para un secreto cifrado con una clave administrada por el cliente, compruebe tanto el acceso de la persona a Secrets Manager como su autorización de KMS. No responda a una denegación de acceso agregando `kms:*` o concediendo acceso amplio a los secretos antes de determinar qué capa de políticas rechazó la solicitud.

Una política de claves debe preservar la administración segura de claves y, a la vez, limitar el uso criptográfico. Cuando el modelo operativo lo permita, separe a los administradores de claves de las entidades principales de las aplicaciones. Por lo general, una aplicación necesita usar una clave mediante la ruta de servicio integrada, no administrar la política de claves, programar la eliminación ni cambiar los alias. Aplique condiciones que limiten el uso al servicio previsto y al contexto de cifrado solo cuando la integración las admita y se hayan verificado en la documentación vigente. Las condiciones incorrectas pueden denegar llamadas legítimas del servicio.

AWS CloudTrail puede registrar la actividad de la API de KMS, incluidas las solicitudes que Secrets Manager realiza en nombre de una persona. Estos registros ayudan a correlacionar la lectura de un secreto con el uso de claves. Supervise tanto el acceso a los secretos en el servicio como los eventos pertinentes de KMS. Correlaciónelos con la persona que hizo la solicitud, el ARN del secreto, la hora y el contexto de la solicitud, sin registrar el valor.

### Los cambios de claves requieren un plan de transición

Cambiar la clave de KMS de un secreto no consiste solo en editar una etiqueta. Secrets Manager vuelve a cifrar las versiones actual, pendiente y anterior con la nueva clave cuando puede descifrar el material existente. También conserva las versiones existentes bajo la clave anterior. Si la operación no puede descifrar con la clave anterior, es posible que las versiones no se vuelvan a cifrar. Mantenga utilizable la clave anterior hasta verificar la migración y considerar las versiones retenidas y las rutas de recuperación.

Si el objetivo es que la versión actual del secreto solo pueda descifrarse con la nueva clave, AWS documenta la creación de una nueva versión del secreto con la nueva clave. Esto tiene una consecuencia para el ciclo de vida: los consumidores deben recuperar correctamente la versión actual prevista y la reversión requiere un plan explícito. Antes de cambiar las claves, verifique los permisos para ambas claves, inspeccione el estado de las claves, prepare la política y pruebe la recuperación con la identidad real de la carga de trabajo. No programe la eliminación de la clave anterior como una tarea de limpieza rutinaria hasta que se hayan revisado los requisitos de retención, replicación y recuperación.

### Compare las opciones de claves

| Opción | Control y uso operativo | Consideración principal |
|---|---|---|
| Clave `aws/secretsmanager` administrada por AWS | AWS administra la política de claves y el ciclo de vida para la integración del servicio | Control limitado del cliente sobre la política de claves |
| Clave de KMS administrada por el cliente | El cliente controla la política de claves y puede definir patrones de administración y auditoría específicos para cada clave | Una configuración incorrecta o el estado de la clave pueden bloquear el descifrado del secreto |
| Incrustar directamente un blob cifrado en la configuración de la aplicación | La aplicación se encarga del manejo del texto cifrado y de la integración con las claves | Duplica el trabajo de ciclo de vida y control de acceso que ya ofrecen los servicios administrados |

## Cómo funciona en la práctica

El equipo de análisis de datos primero inventaría qué secretos necesitan una clave administrada por el cliente y por qué. Asigna un grupo de administradores de claves e identifica los roles de aplicación que necesitan valores secretos específicos. Para cada rol de aplicación, el equipo valida el permiso de lectura de Secrets Manager y la ruta de uso de la clave de KMS. Mantiene la administración de claves separada de la recuperación rutinaria. Un secreto de prueba valida el flujo completo antes de la migración a producción.

La interacción del servicio se puede representar de la siguiente manera:

```text
Rol de aplicación
  -> Secrets Manager GetSecretValue para un secreto
  -> Secrets Manager solicita a KMS descifrar la clave de datos cifrada
  -> Secrets Manager descifra el valor del secreto y lo devuelve
  -> La aplicación usa el valor sin registrarlo ni devolverlo
```

Durante la migración, el equipo concede al servicio y a la carga de trabajo prevista el acceso necesario a la nueva clave de KMS administrada por el cliente. Cambia la clave de cifrado del secreto mediante el flujo de trabajo admitido de Secrets Manager y luego recupera el secreto con el rol de la aplicación. Comprueba el comportamiento de las versiones actual y anterior pertinente para su plan de reversión. Los operadores inspeccionan CloudTrail para verificar los eventos esperados de KMS y Secrets Manager, pero no copian texto sin formato en el ticket del cambio. Si la recuperación falla, comprueban la clave asociada al secreto, el estado de la clave, la política de claves, la política de identidad y cualquier denegación a nivel de organización antes de cambiar los permisos.

Para el acceso entre cuentas, el propietario coordina una política de recursos en el secreto y una política de claves de una clave de KMS administrada por el cliente que permita a la entidad principal externa prevista y el uso del servicio. La cuenta receptora también necesita los permisos de identidad adecuados. El equipo prueba el acceso con el rol específico de la otra cuenta. No da por sentado que compartir únicamente el ARN del secreto concede acceso, ni usa la clave administrada por AWS cuando la política de claves requerida para el acceso entre cuentas no se puede configurar para ese caso de uso.

El registro del cambio captura los identificadores de claves, la revisión de la política, la transición de versiones, los resultados de las pruebas y la persona responsable de la reversión, pero no incluye ningún valor secreto. Mantenga disponible la clave anterior según los requisitos de retención y recuperación. Eliminarla o deshabilitarla puede hacer que los datos cifrados dejen de estar disponibles.

:::predict El equipo de atención médica debe migrar secretos seleccionados a una clave KMS administrada por el cliente y mantener la disponibilidad del servicio. ¿Qué debe validar antes del cambio?
Confirma la política de la clave de destino y el acceso del rol de Secrets Manager, y luego prueba la recuperación y la rotación de secretos representativos antes de cambiar las referencias de producción.
:::

```oca-lab
{
  "id": "awsscs-034-secret-key-branch",
  "type": "branch",
  "title": "Mover secretos a una clave administrada",
  "start": "access",
  "nodes": {
    "access": {
      "prompt": "Algunos valores de Secrets Manager deben pasar a una clave KMS administrada por el cliente. ¿Qué debe comprobar el equipo antes de cambiar las referencias de producción?",
      "choices": [
        {
          "label": "Prueba la política de la clave de destino y la recuperación del secreto por parte del rol de la carga de trabajo.",
          "verdict": "best",
          "outcome": "La aplicación tiene una ruta de recuperación autorizada y verificada.",
          "explain": "El acceso al secreto depende tanto de los permisos del servicio como de la autorización de la clave.",
          "next": "cutover"
        },
        {
          "label": "Cambia la configuración de clave y da por hecho que se conserva el acceso del rol actual.",
          "verdict": "avoid",
          "outcome": "La recuperación en producción podría fallar después del cambio.",
          "explain": "La nueva clave tiene sus propios requisitos de autorización."
        }
      ]
    },
    "cutover": {
      "prompt": "La prueba piloto recupera correctamente su secreto. ¿Cuál es la siguiente validación segura antes de ampliar el despliegue?",
      "choices": [
        {
          "label": "Prueba el flujo de rotación y confirma que la aplicación lea el valor rotado.",
          "verdict": "best",
          "outcome": "El equipo valida tanto la recuperación como el ciclo de vida de las credenciales.",
          "explain": "Una lectura inicial correcta no demuestra que la rotación funcione."
        },
        {
          "label": "Deshabilita de inmediato la clave anterior para todos los secretos.",
          "verdict": "avoid",
          "outcome": "Las dependencias que aún no se migraron podrían perder el acceso.",
          "explain": "Conserva la ruta de reversión documentada hasta completar la evidencia de migración."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Decir que KMS cifra directamente todo el valor de Secrets Manager.** KMS protege la clave de datos; Secrets Manager usa esa clave de datos para el cifrado de sobre.
- **Suponer que el valor cifrado oculta todos los detalles.** Los nombres, las descripciones, las etiquetas, la configuración de rotación y los identificadores de claves pueden seguir visibles.
- **Comprobar solo la política de identidad de IAM.** La política de claves de KMS y los controles de la organización también pueden impedir la operación.
- **Quitar inmediatamente la clave anterior después de reasociar el secreto.** Las versiones existentes, la reversión y el material retenido aún pueden depender de ella.
- **Conceder derechos de administración de claves a una aplicación.** Separe el uso criptográfico rutinario de la administración de políticas y del ciclo de vida.
- **Tratar un evento de CloudTrail como prueba de manejo seguro.** Audite el acceso y, por separado, evite que el texto sin formato termine en los registros o resultados de la aplicación.
:::

:::exam-lens Enfoque del examen
- Explique cómo el cifrado de sobre usa KMS y una clave de datos para un valor de Secrets Manager.
- Distinga los valores secretos cifrados de los metadatos visibles de los secretos.
- Siga el flujo de autorización entre los permisos de Secrets Manager y los controles de la política de claves de KMS.
- Elija una clave administrada por el cliente cuando se requiera control de políticas o acceso entre cuentas admitido.
- Planifique un cambio de clave teniendo en cuenta las versiones, las pruebas de acceso, la reversión y el ciclo de vida de la clave anterior.
:::

## Resumen

- Secrets Manager usa KMS para proteger una clave de datos y cifra el valor secreto mediante cifrado de sobre.
- Los nombres de secretos y otros metadatos no se cifran como valores secretos.
- Las claves administradas por el cliente ofrecen control de políticas y requieren una administración cuidadosa.
- La recuperación de secretos puede fallar aunque la persona que hace la solicitud pueda invocar Secrets Manager, si falta el acceso a KMS.
- Mantenga disponibles las claves anteriores hasta resolver las necesidades de acceso a versiones, reversión y retención.
