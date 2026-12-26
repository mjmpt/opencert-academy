---
id: awsscs-l-014
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: es
title: Responda al uso sospechoso de credenciales de AWS
summary: Investigue una clave de acceso expuesta o una sesión de rol, contenga su acceso y compruebe a qué recursos accedió.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/guardduty/latest/ug/compromised-creds.html
  title: Remediating potentially compromised AWS credentials
  checked: '2026-12-13'
  expect:
  - Identify the potentially compromised IAM entity and the API call used
  - This type of key is a long term customer-managed credential
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_revoke-sessions.html
  title: Revoke IAM role temporary security credentials
  checked: '2026-12-13'
  expect:
  - Revoke active sessions
  - all users with current sessions created by assuming the role are denied access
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
Un analista de seguridad en la nube recibe un hallazgo de GuardDuty que indica que se usó una clave de API desde una red desconocida para crear recursos de cómputo. La clave pertenece a un rol de automatización que usa una canalización de implementación, por lo que deshabilitar el acceso sin comprobar las dependencias podría detener las versiones. El equipo de respuesta a incidentes debe identificar el tipo de credencial, detener el uso no autorizado y determinar qué recursos y datos podrían haberse visto afectados.
:::

## Lo que necesita saber

### Identifique la credencial y la entidad principal

Comience con los detalles del hallazgo. Registre el ID de la clave de acceso, la entidad de IAM, la operación de API, la hora del evento, la dirección de origen, la región y los recursos afectados. AWS distingue las claves de acceso de larga duración administradas por el cliente, que suelen comenzar con `AKIA`, de las credenciales temporales generadas por AWS Security Token Service, que suelen comenzar con `ASIA`. Una clave temporal no se puede administrar de forma independiente en la consola de IAM. Si provino de un rol asumido, use la información `sessionIssuer` de CloudTrail y el contexto de sesión asociado para rastrear el rol y la sesión que la generaron.

No considere el prefijo de la clave como el alcance completo de la investigación. Confirme la entidad principal y el origen de la credencial mediante CloudTrail, la carga de trabajo o el proveedor de identidad que solicitó las credenciales y el propietario de la automatización. Una llamada de API inesperada podría ser una implementación legítima o una sesión comprometida. Pida al propietario que verifique la operación, la hora y el origen. Si el evento no se puede validar con prontitud, contenga el acceso mientras continúa la investigación. Una clave legítima puede utilizarse indebidamente después de copiarse de un registro de compilación, repositorio, host o equipo de desarrollador.

### Detenga el acceso futuro e invalide las sesiones activas

En el caso de una clave de acceso de usuario de IAM de larga duración, desactive de inmediato la clave expuesta y luego reemplácela mediante el proceso aprobado de rotación de credenciales si la aplicación todavía necesita acceso programático. Busque consumidores en la configuración de implementación y los almacenes de secretos antes de eliminar la clave. La desactivación es una medida de contención, no el fin de la respuesta. Verifique que las nuevas solicitudes que la utilicen fallen e identifique otras credenciales que podrían haberse expuesto junto con ella.

Una sesión de rol requiere un tratamiento distinto. AWS IAM ofrece una acción para revocar sesiones que adjunta una política de denegación insertada al rol. La política bloquea las sesiones de rol creadas antes de la hora seleccionada. Esto puede detener las credenciales activas antes de su vencimiento natural, pero afecta a todos los usuarios que tengan sesiones vigentes para ese rol. El efecto es deliberadamente amplio. Evalúe las dependencias de producción e identifique al propietario del rol, pero no permita que las preocupaciones sobre la continuidad del servicio mantengan activa una sesión confirmada de un atacante sin una decisión explícita sobre el riesgo.

Las sesiones de conjuntos de permisos de IAM Identity Center tienen su propio flujo de revocación. Un rol creado por IAM Identity Center no se puede editar como un rol ordinario de IAM. Siga el procedimiento de Identity Center para eliminar las sesiones activas y el acceso. Deshabilitar a un usuario por sí solo no siempre basta para terminar las credenciales que ya se emitieron. Es importante seguir la secuencia de bloquear la autorización, eliminar las sesiones y deshabilitar el acceso. Siga el procedimiento actual específico del servicio en lugar de aplicar una política de rol genérica a un rol administrado.

Verifique la contención mediante una prueba controlada y revise los eventos posteriores de CloudTrail. Una caché local de AWS CLI puede presentar credenciales obsoletas a un operador, pero eso no demuestra que una credencial deshabilitada siga siendo válida en el servidor. Nunca copie un secreto sospechoso en un ticket para probarlo.

### Determine el alcance de la actividad de la credencial

Elabore una cronología desde el primer uso sospechoso y continúe hasta que se aplique la contención. Busque en CloudTrail la actividad de la clave de acceso, la entidad principal de la sesión y la dirección de origen relacionada. Inspeccione tanto las acciones correctas como las denegadas. Enumere los recursos creados o modificados, las políticas cambiadas, los usuarios o claves nuevos, las actualizaciones de confianza de roles, las instantáneas, el acceso a objetos y los cambios de configuración que correspondan al período observado. Cuando los eventos de datos estén habilitados, inclúyalos para los recursos pertinentes, como S3. Los eventos de administración por sí solos no describen todas las acciones sobre objetos.

Siga la cadena de autorización. Determine cómo se asumió el rol, qué política de confianza lo permitió y si quien lo invocó podía asumir otros roles. Revise las políticas administradas e insertadas, los límites de permisos, las políticas de recursos y los controles de la organización. Preserve las pruebas antes de restringir los permisos.

### Restablezca la confianza y reduzca la posibilidad de recurrencia

Después de contener el acceso, identifique la vía de exposición. Elimine el secreto de su origen, revóquelo o rótelo, inspeccione los artefactos de compilación y los registros, y corrija el proceso que permitió su divulgación. Si se asumió una sesión de rol mediante una identidad de carga de trabajo, revise la política de confianza y el entorno de ejecución de la carga de trabajo. Rotar un secreto sin corregir su origen puede exponer su reemplazo por el mismo canal.

Restablezca solo el acceso que necesite un propietario o una carga de trabajo verificados. Valide la política del rol y quien lo invoca, tenga en cuenta los recursos creados durante el incidente y supervise si se repite alguna actividad sospechosa de API. Guarde los detalles de la entidad principal en el registro del caso, nunca los valores secretos.

| Situación de la credencial | Control inmediato | Alcance y contrapartida |
|---|---|---|
| Clave de acceso de larga duración de un usuario de IAM | Desactive la clave identificada y rótela si es necesario | Identifique los consumidores de la aplicación antes de eliminar la credencial |
| Sesión de rol ordinario de IAM | Revoque las sesiones anteriores del rol | Se deniegan ampliamente las sesiones vigentes de ese rol |
| Sesión de conjunto de permisos de Identity Center | Revoque mediante IAM Identity Center | El rol administrado requiere el flujo de sesiones específico del servicio |
| Origen desconocido de la credencial | Rastree la clave de acceso y quien emitió la sesión en CloudTrail | No suponga que deshabilitar un usuario finaliza todas las sesiones emitidas |

## Cómo funciona en la práctica

El analista abre el hallazgo y registra una clave de acceso que comienza con `ASIA`, la llamada de API `RunInstances`, su marca de tiempo y la dirección de origen. CloudTrail muestra que quien emitió la sesión es el rol `BuildRelease`. El gerente de versiones confirma que no hubo ninguna implementación en ese momento. El responsable de seguridad clasifica el uso como no autorizado y pide al propietario de la canalización que pause las nuevas implementaciones mientras se aplica la contención.

El operador comprueba si `BuildRelease` es un rol ordinario de IAM o uno aprovisionado mediante IAM Identity Center. Es un rol ordinario. El equipo elige Revocar sesiones activas para ese rol, sabiendo que la acción afecta a todas las sesiones vigentes creadas al asumirlo. La canalización está en pausa, por lo que esta interrupción amplia es aceptable. El operador registra la hora de la acción y confirma que la política está presente. Se deniega una solicitud controlada desde una sesión antigua; una solicitud que usa una sesión recién emitida se evalúa según la política actual del rol.

A continuación, el equipo de respuesta consulta el historial de eventos alrededor de la llamada sospechosa. Encuentra dos instancias y un grupo de seguridad modificado en una región inesperada. Inspecciona las llamadas de API posteriores y determina que la sesión no accedió al bucket de artefactos de versiones. El equipo aísla las nuevas instancias, conserva el grupo de seguridad modificado y los registros pertinentes, y comprueba si el rol podía cambiar su propia relación de confianza. Elimina los recursos no autorizados solo después de conservar las pruebas y confirmar que ninguna dependencia de producción los necesita.

Después, se revisa el origen de la canalización de versiones. Un artefacto de compilación contenía una salida de depuración con credenciales. El equipo elimina el artefacto, modifica la canalización para evitar exponer material de credenciales, rota cualquier clave de larga duración encontrada en el mismo artefacto y añade una comprobación para impedir que se publique una salida que contenga secretos. Antes de reanudar la implementación, el propietario prueba una sesión de rol nueva con las acciones necesarias y confirma que las acciones administrativas no relacionadas sigan denegadas.

Una consulta concisa de eventos debe usar la identidad de la credencial y el intervalo de tiempo, en lugar de limitarse a la IP sospechosa. Por ejemplo, una nota de investigación puede identificar la entidad principal, los nombres de eventos de API, los ID de recursos y las regiones relacionadas, y guardar las definiciones de consulta en el sistema de pruebas aprobado. Evite eliminaciones automatizadas y amplias hasta que el equipo haya revisado las dependencias y los requisitos de conservación de pruebas.

:::predict CloudTrail muestra que un origen desconocido creó recursos de cómputo con una sesión de rol de una canalización, mientras que los despliegues programados aún dependen de ese rol. ¿Cuál es la primera decisión segura?
Trate la sesión como posiblemente no autorizada, identifique el tipo de credencial subyacente y la sesión del rol, y coordine de inmediato una decisión de contención con la persona responsable de la canalización. No dé por hecho que solo interviene la clave IAM de larga duración. Para credenciales temporales de rol, revoque las sesiones activas pertinentes mediante el mecanismo compatible. Para una clave de acceso persistente, desactive esa clave concreta después de confirmar las dependencias y una ruta de despliegue alternativa. Preserve los detalles del evento, enumere los recursos creados por la sesión y verifique que haya cesado la nueva actividad no autorizada antes de reanudar los despliegues habituales.
:::

```oca-lab
{
  "id": "awsscs-014-credential-branch",
  "type": "branch",
  "title": "Contener una sesión de rol de canalización",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "CloudTrail vincula la creación de recursos desconocidos con una sesión de rol de canalización. Los despliegues aún dependen de ese rol. ¿Qué deben determinar quienes responden antes de elegir la contención?",
      "choices": [
        {
          "label": "Identificar el tipo de credencial, la sesión, las acciones afectadas y a la persona responsable de la canalización.",
          "verdict": "best",
          "outcome": "El equipo puede elegir una respuesta dirigida y preservar el contexto de los despliegues.",
          "explain": "El tipo de credencial determina qué acción compatible de revocación o desactivación corresponde.",
          "next": "second"
        },
        {
          "label": "Desactivar de inmediato todas las identidades de despliegue de la cuenta.",
          "verdict": "avoid",
          "outcome": "Podrían detenerse despliegues ajenos sin demostrar que se contuvo la actividad.",
          "explain": "Una interrupción general oculta la identidad principal específica y sus dependencias."
        }
      ]
    },
    "second": {
      "prompt": "Se confirmó que la sesión del rol no estaba autorizada. ¿Qué debe hacer a continuación quien dirige el incidente?",
      "choices": [
        {
          "label": "Revocar las sesiones activas pertinentes, inventariar los recursos creados y verificar que cese la actividad.",
          "verdict": "best",
          "outcome": "La respuesta se dirige a la sesión y comprueba si continúa el impacto.",
          "explain": "Revocar la sesión y reunir pruebas posteriores atiende las credenciales temporales activas."
        },
        {
          "label": "Suponer que desactivar la clave del usuario IAM termina todas las sesiones de rol.",
          "verdict": "avoid",
          "outcome": "Las credenciales temporales de rol y sus sesiones requieren un tratamiento específico.",
          "explain": "La sesión de rol observada podría no corresponder a la misma credencial que una clave de usuario de larga duración."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar una clave temporal `ASIA` como una clave de usuario de IAM.** Rastree su sesión de rol y revoque las sesiones activas pertinentes.
- **Deshabilitar la identidad humana o de carga de trabajo, pero dejar activas las sesiones emitidas.** Aplique el procedimiento de revocación de sesiones correspondiente al tipo de identidad.
- **Revocar un rol compartido sin evaluar el impacto.** La acción puede denegar las sesiones vigentes de todos los usuarios de ese rol; coordine la decisión o registre una decisión de emergencia.
- **Rotar un secreto antes de identificar a sus consumidores y la vía de exposición.** Contenga primero el acceso y luego corrija todos los orígenes que podrían revelar el reemplazo.
- **Buscar solo en los eventos de administración.** Habilite y revise los eventos de datos pertinentes cuando el alcance incluya el acceso a nivel de objeto.
- **Eliminar recursos sospechosos antes de conservar registros.** Retenga el historial de eventos y la configuración de los recursos necesarios para determinar el alcance del incidente.
:::

:::exam-lens Enfoque del examen
- Distinga las claves de IAM de larga duración de las credenciales temporales de STS y rastree las sesiones de rol.
- Elija una acción de contención de credenciales que corresponda al tipo de entidad principal.
- Reconozca el amplio efecto de revocar las sesiones activas de un rol compartido.
- Use CloudTrail y el contexto de los recursos para evaluar la actividad y determinar el alcance de los recursos afectados.
- Rote los secretos expuestos solo después de corregir el proceso que los filtró.
:::

## Resumen

- El ID de clave, la entidad principal, la API, la hora y el origen de un hallazgo orientan los primeros pasos de la investigación.
- Las claves de larga duración y las credenciales temporales de rol requieren acciones de contención distintas.
- Revoque las sesiones activas de rol cuando las credenciales temporales vigentes puedan estar comprometidas.
- Busque la actividad resultante en las cuentas, regiones, recursos y tipos de eventos pertinentes.
- Corrija la vía de exposición antes de restablecer el acceso normal.
