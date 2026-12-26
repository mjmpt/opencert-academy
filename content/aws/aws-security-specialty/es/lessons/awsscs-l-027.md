---
id: awsscs-l-027
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: es
title: Construir la autorización a partir de capas de políticas y confianza explícita
summary: Trace cómo se combinan las políticas de identidad, recursos, límites, sesiones y organizaciones; después diagnostique un fallo de acceso
  de un rol entre cuentas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - resource-based policies
  - identity-based policies
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic
  checked: 2026-12-13
  expect:
  - explicit deny
  - intersection
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - does not provide permissions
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
Una empresa de medios almacena paquetes de lanzamiento aprobados en una cuenta central de S3. Un rol de compilación en una cuenta de producción independiente debe leer un prefijo, mientras que los desarrolladores no deben obtener el mismo acceso. Una implementación se realiza correctamente en el entorno de pruebas, pero producción recibe `AccessDenied`. El ingeniero de seguridad debe identificar la capa de autorización que falta sin ampliar el acceso al bucket a los roles de todas las cuentas.
:::

## Lo que necesita saber

### Una solicitud se evalúa según varios tipos de políticas

La autenticación establece qué principal realizó una solicitud. A continuación, la autorización evalúa los documentos de políticas aplicables en función de la acción, el recurso, el principal y el contexto de la solicitud. Un principal que asume un rol correctamente aún podría carecer de permiso para llamar a S3. La confianza del rol controla quién puede asumirlo. Los permisos del rol controlan lo que puede hacer una sesión que lo haya asumido. Estos elementos responden preguntas diferentes y deben revisarse por separado.

Las políticas basadas en identidad se asocian a usuarios, grupos o roles. Describen las acciones permitidas en los recursos y pueden incluir condiciones. Las políticas basadas en recursos se asocian a recursos, como un bucket de S3, e indican qué principal puede acceder a ese recurso. Una política de bucket puede autorizar a un principal de otra cuenta, pero el acceso entre cuentas generalmente requiere autorización en ambos lados: la cuenta del recurso confía en el principal o le concede acceso, y la cuenta del principal concede a su identidad permiso para realizar la solicitud.

Un rol de IAM es tanto una identidad como un recurso. Su política de confianza es una política basada en recursos que describe qué principales pueden llamar a `sts:AssumeRole`. Su política de permisos está basada en identidad y describe lo que puede hacer la sesión de rol resultante. Una política de confianza del rol que menciona el rol de compilación no concede por sí misma permiso para leer un objeto. Del mismo modo, un permiso de S3 asociado a un rol no permite asumir ese rol.

### Las concesiones y las restricciones tienen funciones diferentes

Las políticas de identidad y de recursos pueden conceder acceso. Otros tipos de políticas limitan el acceso efectivo máximo. Un límite de permisos establece el máximo de permisos que las políticas de identidad pueden conceder a un usuario o rol. No concede permisos por sí mismo. Una política de sesión puede reducir aún más lo que puede hacer una sesión específica de un rol asumido. Las políticas de control de servicios (SCP) establecen los permisos máximos disponibles para los usuarios y roles de IAM en las cuentas miembro de una organización. Las SCP no conceden acceso. Las políticas de control de recursos (RCP) de AWS Organizations restringen los permisos disponibles para los recursos de una organización.

Para muchas combinaciones de políticas, piense en términos de una intersección: una acción debe estar permitida por cada restricción aplicable y por una política que la conceda. Una denegación explícita prevalece sobre una concesión. Las políticas basadas en identidad y en recursos de una misma cuenta pueden aportar concesiones combinadas, sujetas a denegaciones explícitas y otros tipos de políticas aplicables. Por eso, decir «el rol tiene acceso a S3» es impreciso. Debe inspeccionar todas las políticas que se aplican al principal y a la solicitud específicos.

| Capa de política | Propósito principal | Lo que no hace por sí sola |
|---|---|---|
| Política de confianza del rol | Controla quién puede asumir el rol | Conceder acceso a objetos de S3 |
| Política de identidad | Concede acciones a una identidad | Prevalecer sobre una denegación explícita o un límite máximo |
| Política de bucket | Concede o deniega acceso a los recursos del bucket | Reemplazar la concesión del lado de la cuenta del solicitante para el acceso entre cuentas |
| Límite de permisos | Limita los permisos de las políticas de identidad | Conceder las acciones enumeradas en el límite |
| Política de sesión | Restringe una sesión temporal | Añadir permisos al rol |
| SCP | Establece los permisos máximos de la organización para las cuentas miembro | Conceder una acción a una identidad |

### Las condiciones hacen que la autorización dependa del contexto

Las condiciones permiten que una política haga depender una concesión de los atributos de la solicitud. Entre los patrones comunes se incluyen limitar el acceso a un prefijo de recurso específico, exigir una condición de transporte o comparar las etiquetas del principal y del recurso para el control de acceso basado en atributos (ABAC). Las etiquetas pueden ayudar a ampliar un diseño basado en roles cuando la propiedad de los recursos cambia con frecuencia, pero los permisos para escribir etiquetas son sensibles desde el punto de vista de la seguridad. Si un operador puede cambiar una etiqueta de confianza, podría influir en qué recursos considera aptos una condición.

Use el conjunto más limitado de acciones, recursos y condiciones que permita realizar la tarea. Evite los comodines amplios cuando se admitan permisos a nivel de recurso. Algunas acciones requieren `Resource: "*"`; documente por qué es necesario y restrinja la solicitud con condiciones o roles separados cuando sea posible. No copie una política de otra acción de servicio sin comprobar la compatibilidad de esa acción con los recursos y las condiciones.

## Cómo funciona en la práctica

Suponga que la cuenta `111122223333` es propietaria del rol de compilación y la cuenta `444455556666` es propietaria del bucket. El bucket tiene un prefijo de lanzamiento. La confianza del rol permite que el rol de compilación especificado lo asuma, mientras que los permisos del rol y la política del bucket permiten únicamente leer objetos de ese prefijo. Una declaración abreviada del bucket podría ser así:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadReleaseObjects",
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ReleaseBuild"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::central-artifacts/releases/*"
  }]
}
```

La política de identidad del rol también debe permitir `s3:GetObject` en el mismo ARN de objeto. La política de confianza del rol debe permitir que el principal de origen previsto asuma `ReleaseBuild`. La SCP de la cuenta y cualquier límite de permisos asociado no deben excluir S3. Si el bucket utiliza una política de endpoint para las solicitudes que pasan por un endpoint de VPC, esa política constituye otra posible restricción para esa ruta de tráfico.

Investigue la solicitud fallida siguiendo un orden fijo. Primero, registre el ARN del solicitante, la acción exacta, el ARN del objeto y el contexto de la solicitud a partir del error y del evento de CloudTrail. Confirme que la aplicación asumió el rol esperado y no un rol de desarrollador ni credenciales caducadas. A continuación, revise la política de confianza si falló la asunción. Si la asunción se realizó correctamente, compare la política de identidad del rol y la política del bucket con el ARN exacto del objeto. Después, inspeccione los límites, los parámetros de la política de sesión, las SCP, las RCP y la política del endpoint, según corresponda. Una prueba con comodines no es un diagnóstico y corre el riesgo de ocultar la declaración que realmente falta.

El simulador de políticas de IAM puede probar muchos efectos de las políticas de identidad y algunas condiciones seleccionadas. Es útil para aislar una acción y un recurso candidatos, pero no modela todos los contextos de solicitudes reales ni todos los comportamientos de políticas de recursos. Úselo como una fuente de evidencia y luego verifique el principal real, las políticas y el recurso en la cuenta afectada. IAM Access Analyzer puede identificar accesos externos y validar hallazgos de políticas. Sus hallazgos ayudan a localizar concesiones no deseadas; no demuestran que todas las solicitudes previstas vayan a realizarse correctamente.

Para una revisión de privilegio mínimo, anote la combinación de acceso antes de redactar la política: principal, acción, recurso y condiciones necesarias. En esta carga de trabajo, corresponde al rol de compilación asumido, `s3:GetObject`, el patrón de ARN de los objetos de lanzamiento y cualquier contexto requerido por la empresa. No incluya `s3:ListBucket`, a menos que la compilación realmente enumere claves. Si es necesario enumerarlas, conceda ese permiso por separado en el ARN del bucket y restrinja el prefijo con la condición adecuada. Los ARN de objetos y de buckets tienen formatos de recurso diferentes.

:::predict Verificación de evidencia: La política de identidad del rol de compilación de producción permite lecturas de S3, pero el bucket central rechaza el acceso y su política menciona otro rol. ¿Qué capa de autorización requiere atención?
Revise toda la ruta de autorización entre cuentas. La persona que realiza la solicitud necesita una política de identidad que la permita, y la política de recursos del bucket debe autorizar el rol o principal de producción previsto. Después, compruebe los límites, las políticas de sesión y los controles de la organización para detectar restricciones explícitas. Mantenga el alcance del prefijo en vez de ampliar el acceso a todos los roles.
:::

```oca-lab
{
  "id": "awsscs-027-cross-account-policy",
  "type": "branch",
  "title": "Revisar el acceso entre cuentas a S3",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un rol de compilación de producción tiene permiso de identidad para un prefijo de S3, pero la política del bucket solo menciona el rol de pruebas. ¿Qué debe corregirse?",
      "choices": [
        {
          "label": "Autorizar el rol de producción previsto en la política del bucket y mantener la restricción del prefijo.",
          "verdict": "best",
          "outcome": "La política de recursos ahora menciona a quien llama desde producción sin ampliar el alcance de los datos.",
          "explain": "El acceso entre cuentas requiere las capas de autorización pertinentes de quien solicita y del recurso.",
          "next": "second"
        },
        {
          "label": "Añadir otra vez el permiso para el mismo prefijo a la política de identidad de producción.",
          "verdict": "avoid",
          "outcome": "La política del bucket aún solo menciona el entorno de pruebas.",
          "explain": "Duplicar un permiso de identidad no aporta la autorización que falta en la cuenta del recurso."
        }
      ]
    },
    "second": {
      "prompt": "La solicitud actualizada sigue denegada y el rol tiene un límite de permisos. ¿Qué evidencia debe inspeccionar el ingeniero?",
      "choices": [
        {
          "label": "Revisar el límite y cualquier control de sesión, de organización o de denegación explícita respecto de la acción solicitada.",
          "verdict": "best",
          "outcome": "El ingeniero puede identificar una capa de política restrictiva antes de cambiar los permisos.",
          "explain": "Un permiso de identidad no anula las restricciones explícitas ni un límite que excluya la acción."
        },
        {
          "label": "Quitar la restricción del prefijo de la política del bucket e intentarlo de nuevo.",
          "verdict": "avoid",
          "outcome": "La concesión al recurso se amplía sin explicar la denegación.",
          "explain": "Cambiar el alcance del recurso no permite determinar si el límite u otra política restringe esta solicitud."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Confundir autenticación con autorización.** Asumir un rol correctamente demuestra que la relación de confianza funcionó. No demuestra que el rol pueda leer el objeto solicitado.
- **Tratar un límite como una concesión de permisos.** Un límite puede restringir los permisos de identidad de un rol, pero otra política aplicable debe conceder la acción solicitada.
- **Suponer que las SCP conceden acceso.** Una concesión en una SCP solo mantiene disponible una acción dentro del máximo de la organización. La identidad aún necesita que se le conceda el permiso.
- **Usar una política de confianza del rol como concesión de S3.** La confianza controla `AssumeRole`; las políticas de permisos del bucket y del rol rigen las solicitudes de objetos.
- **Probar únicamente la ruta de la consola.** La consola puede realizar llamadas de API adicionales. Reproduzca la acción de API y el recurso que fallan, en lugar de considerar que el éxito en la consola es una prueba.
- **Usar un comodín amplio para eliminar una denegación.** Determine si la discrepancia corresponde al principal, la acción, el ARN del recurso, una condición o una restricción; luego corrija solo esa capa.
:::

:::exam-lens Enfoque del examen
- Distinga la confianza del rol de los permisos concedidos a una sesión de rol.
- Identifique cuándo el acceso entre cuentas requiere autorización tanto en el lado del recurso como en el de la identidad.
- Distinga una concesión de un límite de permisos, una política de sesión, una SCP o una RCP.
- Aplique la precedencia de las denegaciones explícitas y comprenda los casos de unión frente a intersección.
- Use el simulador de políticas de IAM y Access Analyzer como herramientas de diagnóstico y luego verifique el contexto real de las políticas.
:::

## Resumen

- IAM evalúa una solicitud según su principal, acción, recurso y contexto.
- Las políticas de confianza indican quién puede asumir un rol; las políticas de permisos indican lo que puede hacer la sesión.
- El acceso entre cuentas suele requerir autorización tanto en la cuenta del principal como en la del recurso.
- Los límites, las políticas de sesión, las SCP y las RCP restringen el acceso y no sirven como concesiones.
- La denegación explícita prevalece, y las capas de políticas deben inspeccionarse para la solicitud fallida exacta.
- Use herramientas de simulación y análisis para centrar la investigación y luego confirme la ruta de políticas activa.
