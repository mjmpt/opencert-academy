---
id: awsscs-l-037
exam: aws-security-specialty
objective_ids:
- awsscs-governance-6.2
lang: es
title: Implementación de líneas base de cuentas con StackSets
summary: Use StackSets compatibles con la organización para implementar líneas base de seguridad aprobadas de manera uniforme a medida que se
  incorporan cuentas y estas cambian de unidad organizativa.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-orgs-associate-stackset-with-org.html
  title: Create CloudFormation StackSets with service-managed permissions
  checked: '2026-12-13'
  expect:
  - StackSet can target your entire organization
  - StackSet can target your entire organization
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: StackSets concepts
  checked: '2026-12-13'
  expect:
  - With service-managed permissions, you can deploy stack instances to accounts managed by AWS Organizations
  - automatic deployments to accounts that you add to your organization in the future
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain6.html
  title: SCS-C03 Domain 6
  checked: '2026-12-13'
  expect:
  - Implement a secure and consistent deployment strategy for cloud resources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: SCS-C03, in use beginning 2025-12-02
---

:::brief Escenario
Una empresa de software sanitario tiene cuentas independientes de producción, desarrollo y seguridad en AWS Organizations. Los auditores descubren que algunas cuentas carecen de un registrador de configuración estándar y de un parámetro de contacto para incidentes. El equipo de plataforma debe implementar una línea base aprobada en las cuentas miembro existentes y garantizar que las cuentas recién creadas también la reciban, sin depender de que un ingeniero recuerde una lista de verificación.
:::

## Lo que necesita saber

### El modelo de StackSet

AWS CloudFormation StackSets amplía las pilas a través de cuentas y regiones. Un StackSet contiene una plantilla y parámetros de implementación. Cada instancia de pila representa ese StackSet implementado en una cuenta y región de destino. Este modelo resulta útil cuando la misma línea base debe administrarse de forma centralizada, mientras los equipos de aplicaciones conservan el control de sus propias pilas.

Para las cuentas de AWS Organizations, los permisos administrados por el servicio permiten que CloudFormation cree y use los roles de servicio necesarios. Se requiere acceso de confianza entre CloudFormation StackSets y Organizations. La organización debe tener habilitadas todas las características; la facturación consolidada por sí sola no es suficiente. Un administrador de la cuenta de administración activa el acceso de confianza. Una vez habilitado, la cuenta de administración y los administradores delegados registrados pueden crear y administrar StackSets administrados por el servicio.

El alcance de los permisos administrados por el servicio está limitado a la organización. Un StackSet puede tener como destino la organización o unidades organizativas (OU) seleccionadas, y un destino de OU principal incluye las OU secundarias. Los filtros de cuenta pueden precisar los destinos. La cuenta de administración no es un destino de implementación para los StackSets administrados por el servicio, aunque pertenezca a la organización. No se pueden seleccionar como destino cuentas ajenas a la organización. Este límite permite incorporar la estructura de la organización al diseño de la implementación.

### Cómo elegir un destino de implementación

Use una OU cuando la pertenencia represente un límite de políticas estable, como las cuentas de producción. Un destino que abarque toda la organización es adecuado para una línea base verdaderamente universal, pero también puede dificultar la administración de excepciones. Si un recurso de seguridad no debe aparecer en una OU de entorno aislado, seleccione las OU adecuadas en lugar de depender de que los operadores excluyan cuentas después de la implementación.

La implementación automática puede agregar instancias de StackSet cuando se incorporan cuentas a una organización o a una OU seleccionada como destino. También puede gestionar cuentas trasladadas entre OU, según la configuración de implementación automática de StackSet. Considérela una automatización del ciclo de vida, no un sustituto de probar la plantilla ni de definir un comportamiento seguro de eliminación. Al eliminar una instancia de pila, se pueden eliminar los recursos administrados por la pila. Revise las políticas de retención y eliminación, y organice los cambios de destino por etapas cuando una línea base administre recursos persistentes.

La administración delegada separa las operaciones rutinarias de StackSet de la cuenta de administración. No es un privilegio limitado a una OU específica: AWS documenta que los administradores delegados pueden implementar en cualquier cuenta de la organización y que la cuenta de administración no puede restringirlos a determinadas OU u operaciones de StackSet. Delegue la administración únicamente a una cuenta de plataforma estrictamente controlada y gobierne a sus operadores con permisos de IAM, revisiones y supervisión.

### Contenido y propiedad de la línea base

Una línea base debe contener recursos cuya propiedad central esté claramente definida. Algunos ejemplos son los roles de IAM estándar para operaciones de seguridad, recopilación de configuración y destinos de registro para toda la organización. Evite incluir recursos específicos de aplicaciones en el mismo StackSet solo por la comodidad de la implementación. Compartir la propiedad del ciclo de vida dificulta comprender los errores y las eliminaciones.

Los StackSets con permisos administrados por el servicio tienen restricciones documentadas para las plantillas. No admiten pilas anidadas ni plantillas que contengan macros o transformaciones. Compruebe estas restricciones antes de adoptar una plantilla existente. Si una plantilla requiere características no admitidas, simplifíquela o divídala, o use otro modelo de implementación cuyas ventajas y desventajas operativas estén claras.

## Cómo funciona en la práctica

La empresa primero clasifica las cuentas en OU y aprueba una plantilla de línea base en el control de código fuente. El equipo de seguridad la prueba en una OU de entornos no productivos. Un administrador de la cuenta de administración de Organizations activa el acceso de confianza mediante CloudFormation StackSets. Luego, el equipo de plataforma crea un StackSet con permisos administrados por el servicio, selecciona solo las OU de producción y desarrollo, y elige las regiones donde se requiere la línea base.

Por ejemplo, la plantilla puede crear un rol de IAM utilizado por la cuenta central de seguridad. La política de confianza debe identificar la entidad principal central aprobada y limitar los permisos del rol a las tareas previstas de lectura o respuesta. La revisión de la plantilla comprueba tanto la configuración de los recursos como el destino de implementación. Una política de confianza incorrecta replicada en todas las cuentas expone a toda la flota, por lo que el proceso de cambios trata la revisión de la plantilla y la revisión de la implementación como controles independientes.

Antes de aprobar la primera implementación, defina un límite de propiedad para cada recurso. StackSets realiza el seguimiento de los recursos mediante instancias de pila, por lo que las ediciones directas de recursos administrados de forma centralizada pueden sobrescribirse o generar desviaciones que deban resolverse en la siguiente actualización. Informe a los equipos de cuentas qué recursos se administran de forma centralizada y proporcione un canal para solicitar cambios. Para las ediciones de emergencia, registre el motivo y luego concilie deliberadamente la plantilla y la instancia de pila. Este acuerdo operativo reduce las sorpresas durante la respuesta a incidentes y facilita las auditorías posteriores.

Una implementación segura se realiza por etapas:

1. Valide la sintaxis de la plantilla y el diseño de seguridad, incluido el alcance de las políticas de IAM y el comportamiento de eliminación de recursos.
2. Implemente en una OU de prueba dedicada e inspeccione el estado de las instancias de pila en cada región de destino.
3. Confirme los recursos resultantes y el acceso central esperado mediante una sesión de prueba con un rol.
4. Amplíe a una OU de producción limitada, supervise los errores y, luego, agregue otras OU cuando el equipo de operaciones acepte el resultado.
5. Habilite la implementación automática solo después de decidir qué ocurrirá cuando las cuentas entren en la OU seleccionada como destino o salgan de ella.

Si una instancia falla, no amplíe de inmediato los permisos ni vuelva a intentarlo en toda la organización. Determine si la causa es un error de plantilla, una elección de región, una restricción de cuenta o un conflicto a nivel de cuenta. Resuelva la causa en la plantilla o en el plan de implementación y, luego, vuelva a intentarlo con un destino limitado. Conserve el registro de la operación de StackSet junto con la solicitud de cambio para que quienes respondan puedan identificar la versión exacta de la plantilla y los pares de cuenta y región afectados.

| Enfoque de implementación | Configuración de permisos | Límite del destino | Ciclo de vida de las cuentas |
|---|---|---|---|
| StackSet administrado por el servicio | Acceso de confianza y roles administrados por AWS | OU de Organizations o cuentas dentro de la organización | Puede implementar automáticamente en cuentas nuevas aptas |
| StackSet autoadministrado | El equipo crea los roles de administración y ejecución | Cuentas donde estén configurados los roles y la relación de confianza | El equipo mantiene la configuración de roles y la selección de destinos |
| Pila manual por cuenta | Credenciales y permisos locales | Cuenta seleccionada individualmente | Las cuentas nuevas requieren una acción independiente |

:::predict A varias cuentas miembro existentes les faltan el grabador de configuración aprobado y el parámetro de contacto para incidentes. ¿Qué método de despliegue cubre las cuentas actuales y futuras?
Usa un StackSet dirigido a las unidades organizativas aprobadas para las cuentas miembro existentes y configura el despliegue automático para las cuentas nuevas. Después, verifica el estado de las instancias y la presencia de los recursos.
:::

```oca-lab
{
  "id": "awsscs-037-stackset-branch",
  "type": "branch",
  "title": "Desplegar la configuración base de la cuenta",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "A las cuentas de producción existentes les falta el grabador aprobado. ¿Qué destino de StackSets debería revisar el equipo de plataforma antes del despliegue?",
      "choices": [
        {
          "label": "Dirige el despliegue a las unidades organizativas de producción aprobadas y valida la cobertura de las cuentas.",
          "verdict": "best",
          "outcome": "La configuración base se limita a las cuentas de carga de trabajo previstas.",
          "explain": "La selección por unidad organizativa deja explícito el conjunto de cuentas del despliegue.",
          "next": "newaccounts"
        },
        {
          "label": "Dirige el despliegue a todas las unidades organizativas sin comprobar las exclusiones.",
          "verdict": "avoid",
          "outcome": "Se podrían crear recursos en cuentas no previstas.",
          "explain": "Confirma cómo se tratarán las cuentas de administración y las especializadas antes de ampliar el alcance."
        }
      ]
    },
    "newaccounts": {
      "prompt": "Las cuentas miembro actuales muestran la configuración base. ¿Cómo debería cubrir el equipo las cuentas futuras?",
      "choices": [
        {
          "label": "Habilita el despliegue automático admitido y verifica las nuevas instancias de StackSet.",
          "verdict": "best",
          "outcome": "Las cuentas nuevas dentro del alcance reciben el flujo aprobado de configuración base.",
          "explain": "El despliegue automático cubre la creación de cuentas posterior al despliegue inicial."
        },
        {
          "label": "Confía en que los responsables de las cuentas recuerden la lista de comprobación manual.",
          "verdict": "avoid",
          "outcome": "La cobertura depende de un paso informal.",
          "explain": "Un proceso de despliegue repetible aporta evidencia más sólida."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Seleccionar toda la organización como destino por costumbre.** Primero determine qué OU deben tener el recurso y si se excluye deliberadamente la cuenta de administración.
- **Suponer que los administradores delegados están limitados a las OU.** AWS les concede amplias capacidades de implementación en la organización; proteja debidamente la cuenta delegada.
- **Olvidar los requisitos previos del acceso de confianza.** Verifique que Organizations esté en modo de todas las características y active el acceso desde una cuenta de administración autorizada.
- **Tratar la implementación automática como inocua.** Los traslados y las eliminaciones de cuentas pueden cambiar las instancias de pila. Defina la retención de recursos y el comportamiento de eliminación antes de habilitarla.
- **Reutilizar características de plantilla no admitidas.** Los StackSets administrados por el servicio no admiten pilas anidadas, macros ni transformaciones. Pruebe pronto el flujo real de la plantilla.
- **Mezclar la propiedad central con la de las aplicaciones.** Mantenga separados los recursos de la línea base para que una actualización de StackSet no administre accidentalmente cargas de trabajo que pertenecen a otro equipo.
:::

:::exam-lens Enfoque del examen
- Seleccione permisos administrados por el servicio para implementar de forma centralizada en cuentas administradas por AWS Organizations.
- Distinga la selección de destinos por organización y OU de la implementación entre organizaciones.
- Reconozca el alcance del acceso de confianza y de los administradores delegados.
- Tenga en cuenta la implementación automática cuando se agregan cuentas a las OU seleccionadas como destino o se trasladan dentro de ellas.
- Identifique las restricciones de las características de plantilla antes de elegir StackSets.
:::

## Resumen

- StackSets crea y administra instancias de pila en varias cuentas y regiones a partir de una definición central.
- Los permisos administrados por el servicio se basan en el acceso de confianza con AWS Organizations.
- La selección de destinos por OU puede expresar límites de seguridad, mientras que los administradores delegados conservan un amplio alcance de implementación en la organización.
- La implementación automática admite cuentas nuevas, pero requiere planificar deliberadamente el ciclo de vida y las eliminaciones.
- Pruebe las plantillas y el alcance de implementación por separado antes de ampliar una línea base.
