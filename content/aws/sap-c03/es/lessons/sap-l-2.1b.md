---
id: sap-l-2.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.1
lang: es
title: Evaluación de políticas, límites y políticas de control de servicios en profundidad
summary: La denegación explícita siempre gana sobre cualquier permiso. Los límites y las SCP fijan permisos; nunca los conceden. El acceso entre
  cuentas suele necesitar permisos en ambos lados. Las condiciones pueden convertir un permiso coincidente en una denegación. Las barandillas
  necesitan pruebas y rutas de excepción protegidas.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities (AWS)
  checked: 2026-12-10
  expect:
  - permissions boundaries
  - permissions boundary
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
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
Dos incidentes confunden a un equipo de plataforma. Una persona desarrolladora con una política Allow sigue recibiendo AccessDenied en una cuenta de producción, y una persona del equipo de seguridad cambia una política de rol esperando un acceso más amplio sin efecto. Por separado, la dirección teme que una persona administradora de una cuenta de carga pueda desactivar el registro. Usted necesita explicar cómo se combinan políticas de identidad, políticas de recursos, límites, políticas de sesión y políticas de control de servicios, y diseñar barandillas que fijen cuentas sin conceder acceso.
:::

## Lo que necesita saber

### Cómo se evalúa una solicitud

AWS evalúa cada política aplicable para una solicitud. La evaluación parte de una denegación implícita: sin ningún permiso, la solicitud se deniega. Una denegación explícita en cualquier política aplicable gana sobre cada permiso. Dentro de una cuenta, un permiso en una política basada en identidad o en una política basada en recursos que nombra al principal puede satisfacer el requisito de permiso, sujeto a límites. Entre cuentas, en general ambos lados deben permitir: la política de identidad del principal en su cuenta y una política de recursos en la cuenta del recurso, a menos que la política de recursos nombre al principal directamente en su propio contexto de cuenta. Las condiciones acotan sentencias por IP origen, presencia de MFA, ID de organización, Region, hora y etiquetas de recursos.

Los límites se intersectan en lugar de sumarse. Un límite de permisos en una persona usuaria o un rol fija los permisos máximos que las políticas basadas en identidad pueden conceder, incluso cuando la política de identidad permite más. Una política de sesión acota aún más una sesión temporal. Una política de control de servicios adjunta a una raíz de organización, unidad organizativa o cuenta fija los permisos máximos disponibles para principales en esa cuenta, incluido el usuario raíz de la cuenta para la mayoría de servicios, con una política por defecto de acceso completo a AWS que debe sustituirse con cuidado. Ninguna de estas políticas de límite concede nada por sí misma. El AccessDenied del escenario con un permiso presente suele ser un límite, una denegación explícita, un permiso ausente del lado del recurso en una llamada entre cuentas, o una condición evaluada como falsa.

Un patrón trabajado de diagnóstico ayuda a corregir intuiciones. Suponga que una sesión de rol funciona en una cuenta sandbox y falla en producción con la misma política de identidad adjunta. La diferencia casi nunca está en la sentencia de permiso, porque el permiso es idéntico. La diferencia vive en los límites sobre el principal: producción se ubica bajo una unidad organizativa con una SCP de restricción de Region o un límite añadido por el conjunto de permisos de Identity Center, mientras sandbox no. Leer la evaluación desde la raíz de la organización hacia abajo, luego el límite en el principal, luego los permisos de identidad y recursos, luego las condiciones, localiza la capa que deniega en minutos. El mismo orden explica el caso contrario, donde una sesión tiene éxito inesperadamente: una política basada en recursos en la misma cuenta permitió la acción aunque la política de identidad no, lo que es correcto dentro de una cuenta y una fuente común de confusión en diseños entre cuentas, donde en general ambos lados deben permitir. Registrar qué capa produjo cada resultado en el ticket del incidente convierte la depuración de políticas de adivinación en evidencia, y la corrección se aplica entonces solo a la capa que causó la denegación, nunca añadiendo un permiso amplio en otro lugar de la pila.

### Diseñar límites y SCP como barandillas

Un diseño de política de control de servicios parte de lo que nunca debe ocurrir en cuentas de carga: salir de la organización, desactivar el registro obligatorio, eliminar el trail central, desadjuntar la SCP, o crear recursos fuera de Regions aprobadas. Las SCP deniegan esas acciones para ámbitos organizativos mientras las operaciones completas continúan dentro de la barandilla. Pruebe los efectos de una SCP en una unidad organizativa sandbox primero, porque una SCP que deniega una acción necesaria de un servicio crea una interrupción sin anulación local. Las SCP no se aplican en la cuenta de gestión de la organización de la misma manera, por lo que las credenciales de la cuenta de gestión necesitan la protección más estricta.

Los límites de permisos sirven un ámbito distinto: fijan un principal dentro de una cuenta. Las personas administradoras delegadas que crean roles para desarrolladoras reciben un límite que permite solo acciones de carga sobre recursos etiquetados, y la condición iam:PermissionsBoundary fuerza ese límite sobre roles creados. Juntos, las SCP fijan cuentas desde la organización, los límites fijan principales dentro de la cuenta, y las políticas de identidad conceden el trabajo real. Las políticas de recursos en recursos clave como claves KMS, buckets S3 y colas SQS añaden el lado del recurso de las concesiones entre cuentas y pueden exigir condiciones de organización. El examen espera que las personas candidatas superpongan estas capas correctamente en lugar de escribir políticas de permiso cada vez mayores.

### Diagnosticar el acceso denegado sistemáticamente

Una solicitud denegada produce evidencia. CloudTrail registra el evento, el principal, la acción y a menudo el contexto del motivo. La simulación de políticas de IAM y Access Analyzer explican qué política contribuyó. El orden de diagnóstico es fijo: compruebe si hay una denegación explícita en algún lugar, luego compruebe cada límite en la ruta desde la SCP a nivel de organización mediante el límite en el principal hasta la política de sesión, luego compruebe si hay un permiso en el lado de identidad y, para llamadas entre cuentas, en el lado del recurso, luego evalúe condiciones como MFA, IP origen y organización. Saltar a añadir una política de administradora es el movimiento erróneo clásico, porque un permiso no puede anular una denegación explícita ni un límite.

El diseño de SCP también interactúa con la incorporación de servicios. Los servicios y funciones nuevos pueden ser denegados por una SCP estilo lista de permisos hasta probarlos. Las SCP de restricción de Region usando aws:RequestedRegion son una barandilla común, emparejadas con excepciones para servicios globales que informan una Region propia. Denegar iam:CreatePolicyVersion y las acciones de abandono de la organización protege la propia barandilla. Cada barandilla necesita una persona responsable, una cuenta de pruebas y una ruta de emergencia documentada, porque una barandilla sin un proceso controlado de excepciones se vuelve un cuello de botella en incidentes. Los diseños profesionales indican juntos el límite, la concesión y la ruta de evidencia.

## Cómo funciona en la práctica

Escriba la barandilla como una SCP que deniega abandonar la organización y manipular el registro central, y luego pruebe su efecto por simulación. El bloque de comandos simula un principal limitado por un límite.

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::1111222233334444:user/boundary-test \
  --action-names organizations:LeaveOrganization,cloudtrail:StopLogging \
  --resource-arns '*'
```

Paso 1: mapee la ruta de evaluación para la persona desarrolladora confundida: SCP de organización, UO de cuenta, política de identidad, límite y política de recursos. Registre qué capa denegó, porque la corrección pertenece solo a esa capa.

Paso 2: redacte SCP que denieguen abandonar la organización, desadjuntar SCP, manipular el CloudTrail central y Regions no aprobadas para UO de carga. Adjúntelas a una UO sandbox y ejecute cargas representativas antes de adjuntarlas en producción.

Paso 3: fije límites de permisos para personas administradoras delegadas y para rutas de creación de roles vinculados a servicios, con la condición iam:PermissionsBoundary en las políticas de creación de roles.

Paso 4: retire el permiso amplio añadido durante el incidente, conserve el permiso preciso, y añada una revisión de Access Analyzer y una alerta de CloudTrail sobre cambios en barandillas para que la siguiente denegación se diagnostique desde evidencia en minutos.

### Comparación

| Capa de política | Se adjunta a | Concede o fija |
| --- | --- | --- |
| Política basada en identidad | Usuario, grupo o rol | Concede los permisos reales para el trabajo |
| Política basada en recursos | Bucket, cola, clave u otro recurso | Concede a principales nombrados, habilita acceso entre cuentas |
| Límite de permisos | Usuario o rol | Fija las concesiones basadas en identidad para ese principal |
| Política de control de servicios | Organización, UO o cuenta | Fija todos los principales en el ámbito de la cuenta |
| Política de sesión | Una sesión temporal | Acota esa sesión por debajo del máximo del rol |

:::predict Un rol de implementación puede escribir en un bucket de artefactos, pero su política de confianza acepta sesiones de toda una organización externa. ¿Qué debería cambiar primero la revisión?
Restringe la política de confianza a la identidad de la carga de trabajo prevista y a un contexto verificable, como el repositorio y la rama de implementación aprobados. Después, prueba la sesión resultante del rol antes del despliegue. La política de permisos ya limita la acción de destino, pero no determina qué carga de trabajo externa puede asumir el rol. Revisa ambos lados por separado: la política de confianza determina quién puede acceder, mientras que la política de permisos determina qué puede hacer la sesión. Mantén el rol con duración breve, registra su asunción y uso en CloudTrail, y asigna una persona responsable de los cambios en cualquiera de las políticas. Si el sistema externo no puede proporcionar las afirmaciones requeridas, documenta la excepción y usa una vía de integración independiente y restringida, en vez de ampliar todos los roles de implementación.
:::

:::warning Errores comunes
- Añadir una política Allow para corregir una denegación causada por una denegación explícita o un límite, lo que no puede ayudar.
- Tratar una SCP o un límite como concesión y preguntarse por qué nadie puede actuar.
- Adjuntar una SCP que deniega todo a producción sin una prueba en sandbox, creando una interrupción.
- Olvidar el permiso del lado del recurso para acceso entre cuentas a un bucket o clave.
- Permitir que personas administradoras de carga modifiquen las barandillas que las constriñen.
:::

:::exam-lens Enfoque del examen
- Recorra la evaluación en orden: denegación implícita, denegación explícita, límites, luego permisos y condiciones.
- Use SCP para fijar cuentas y límites para fijar principales; políticas de identidad para conceder.
- Exija que ambos lados permitan en la mayoría de llamadas entre cuentas.
- Pruebe SCP en una UO sandbox antes de producción y proteja las acciones de la barandilla.
- Diagnostique denegaciones desde evidencia de CloudTrail y simulación, capa por capa.
:::

## Resumen

- La denegación explícita siempre gana sobre cualquier permiso.
- Los límites y las SCP fijan permisos; nunca los conceden.
- El acceso entre cuentas suele necesitar permisos en ambos lados.
- Las condiciones pueden convertir un permiso coincidente en una denegación.
- Las barandillas necesitan pruebas y rutas de excepción protegidas.
