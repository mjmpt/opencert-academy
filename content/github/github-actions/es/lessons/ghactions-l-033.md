---
id: ghactions-l-033
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-1
lang: es
title: Controle las implementaciones en producción con entornos
summary: Use reglas de entorno para exigir una revisión independiente y limitar qué trabajos del flujo de trabajo pueden llegar a producción.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments
  title: Deployments and environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require specific conditions to pass
  - users who initiate a deployment cannot approve
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/deployment-environments
  title: Deployment environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require approval for a job to proceed
  - limit access to secrets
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
Una empresa de software implementa su portal de clientes mediante GitHub Actions. Un ingeniero de versiones fusionó un cambio y el flujo de trabajo está listo para publicarlo, pero el responsable del servicio debe inspeccionar las notas de la versión y confirmar primero la ventana de mantenimiento. El equipo también quiere que las credenciales de producción no estén disponibles para los trabajos de compilación y prueba.
:::

## Lo que necesita saber

### El entorno como límite de implementación

Un entorno de GitHub Actions representa un destino como `production`, `staging` o `development`. Un trabajo opta por ese destino mediante la propiedad `environment`. El entorno es útil porque sus reglas de protección y sus variables o secretos con alcance de entorno se aplican a los trabajos que lo especifican. Un trabajo que no haga referencia a `production` no queda sujeto a controles solo porque otro trabajo del mismo flujo de trabajo use ese entorno.

Considere el límite del trabajo como parte del diseño de seguridad. Mantenga los trabajos de compilación y prueba separados del trabajo de implementación. Otorgue al trabajo de compilación solo los permisos que necesita y, después, coloque la referencia al entorno en el trabajo que realiza la implementación. Así, los revisores ven claramente una implementación pendiente y los trabajos no relacionados no necesitan credenciales de producción.

### Aprobación y disponibilidad de secretos

Un entorno puede exigir uno o más revisores designados. GitHub permite hasta seis revisores, ya sean usuarios o equipos, y basta con una aprobación para que el trabajo continúe. Si está habilitada la opción de impedir la autoaprobación en el entorno, la persona que inició la implementación no puede aprobar esa ejecución, aunque figure como revisora. Esta opción es importante cuando la persona que inicia una versión no debe otorgar también su autorización independiente.

Los secretos del entorno solo están disponibles para un trabajo después de que se superen sus reglas de protección y el trabajo se envíe a un ejecutor. Esta secuencia reduce la exposición a trabajos que aún no se han aprobado. No hace que un trabajo de implementación aprobado sea inocuo: una vez habilitados, sus pasos pueden usar los secretos y el acceso al ejecutor que tengan a su disposición. Revise el código del flujo de trabajo y las dependencias de las acciones antes de aprobar.

### Otras reglas de protección

Los entornos pueden usar un temporizador de espera, políticas para ramas o etiquetas de implementación y reglas de protección personalizadas basadas en aplicaciones de GitHub. Las políticas de ramas pueden limitar las referencias elegibles, mientras que los revisores aportan una decisión humana. Un temporizador de espera retrasa un trabajo durante un intervalo configurado. Estos controles resuelven problemas distintos y se pueden combinar. Un temporizador no inspecciona una versión y una lista de ramas permitidas no demuestra que el artefacto propuesto sea seguro.

La protección del entorno se evalúa para los trabajos que hacen referencia a ese entorno. Por lo tanto, los flujos de trabajo deben evitar usar un entorno de producción solo para acceder a sus secretos desde trabajos no relacionados. Haga explícito el trabajo de producción, limite sus permisos y transfiera únicamente el artefacto necesario desde los trabajos anteriores.

### Conozca las limitaciones del plan

La disponibilidad de las funciones depende de la visibilidad del repositorio y del plan de GitHub. GitHub documenta la compatibilidad con entornos para repositorios públicos en todos los planes actuales. Algunos controles de protección y funciones de entorno para repositorios privados requieren planes de pago específicos. Compruebe el plan del repositorio antes de depender de una regla de aprobación. No suponga que una declaración YAML del flujo de trabajo crea por sí sola una política de revisión. El entorno debe existir y sus reglas deben configurarse en los ajustes del repositorio o mediante la API compatible.

Un entorno es útil cuando la aprobación de la implementación y las credenciales de implementación deben estar vinculadas. Un trabajo declara el entorno que pretende usar, y el entorno puede incluir reglas de protección y secretos con alcance de entorno. El trabajo no debe realizar cambios en producción en un trabajo anterior que no tenga el mismo control. Separe las responsabilidades de compilación e implementación: los resultados de la compilación se pueden transferir, mientras que el trabajo de implementación espera la aprobación necesaria y luego obtiene solo las credenciales de implementación que necesita. Revise quién puede aprobar, qué ramas o etiquetas pueden implementar y si un período de espera se ajusta al proceso de cambios. Estos controles solo son eficaces cuando el modelo de permisos del flujo de trabajo y la visibilidad del repositorio los admiten. Pruebe el proceso completo con un entorno que no sea de producción antes de depender de él durante un incidente. Documente también el comportamiento esperado si se rechaza una aprobación o vence el plazo, para que los operadores sepan si deben cancelar, revisar o volver a enviar la ejecución.

## Cómo funciona en la práctica

El flujo de trabajo de versiones puede compilar y probar primero y, luego, implementar el paquete probado en un trabajo aparte. El trabajo de implementación especifica el entorno. La lista concreta de revisores, la configuración para impedir la autoaprobación y la política de ramas se configuran para el entorno `production` en los ajustes del repositorio.

```yaml
name: Release
on:
  push:
    tags: ['v*']
permissions:
  contents: read
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: ./build.sh
      - uses: actions/upload-artifact@v4
        with:
          name: release-package
          path: dist/package.tar.gz
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    permissions:
      contents: read
      deployments: write
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: release-package
      - run: ./deploy.sh dist/package.tar.gz
```

Este ejemplo ilustra dónde colocar el límite, no una canalización de producción completa. El entorno se configura fuera de este YAML. Un administrador crea `production`, añade los revisores obligatorios, habilita la opción de impedir la autoaprobación si se requiere una aprobación independiente y limita las referencias de implementación a etiquetas de versiones aprobadas o ramas protegidas. Antes de aprobar, el revisor debe inspeccionar la ejecución, la confirmación, la identidad del artefacto y el registro del cambio.

Una vez que termina el trabajo de compilación, el trabajo de implementación permanece en espera hasta que se superen las reglas del entorno. El revisor puede aprobarlo o rechazarlo desde la ejecución del flujo de trabajo. El rechazo hace que falle el trabajo en espera. Tras la aprobación, se inicia el trabajo y este puede acceder a los secretos del entorno. Registre la referencia aprobada y confirme que el artefacto descargado provenga de la ejecución de compilación esperada. Evite volver a compilar otro artefacto después de la aprobación, ya que eso debilitaría la relación entre la revisión y los bytes implementados.

Un diseño operativo útil asigna responsabilidades separadas. Los trabajos de compilación producen artefactos inmutables y publican resultados de pruebas. Un trabajo de implementación consume ese artefacto y realiza únicamente tareas de implementación. El revisor comprueba que la etiqueta apunte a la confirmación prevista, que las comprobaciones hayan pasado y que el cambio esté dentro de la ventana aprobada. El ingeniero de versiones supervisa la implementación y valida el estado del servicio. Estos pasos hacen que la aprobación sea significativa y no un clic rutinario.

### Compare los controles de protección

| Control | Qué comprueba o retrasa | Uso habitual | Límite |
|---|---|---|---|
| Revisor obligatorio | Una persona o un equipo aprueba un trabajo en espera | Autorización independiente de versiones | La aprobación es una decisión humana, no un análisis automatizado de artefactos |
| Impedir la autoaprobación | Bloquea al usuario que inició la ejecución para que no la apruebe | Separación entre quien inicia la versión y quien la aprueba | No impide que otro usuario autorizado apruebe un cambio defectuoso |
| Política de ramas o etiquetas | Compara la referencia del flujo de trabajo con los patrones permitidos | Restringir los orígenes de las implementaciones en producción | No revisa el contenido del código ni la calidad de las pruebas |
| Temporizador de espera | Retiene el trabajo durante un intervalo configurado | Ventanas de cambio o demoras de observación | No valida por sí solo que todo esté listo |
| Secreto de entorno | Pone las credenciales a disposición de los trabajos que hacen referencia al entorno después de superar las reglas | Limitar las credenciales de implementación a las tareas de implementación | Un trabajo autorizado aún puede usar indebidamente esas credenciales |

:::predict Evidencia: el job build pasó, pero deploy espera en `production`; los ajustes indican una persona revisora obligatoria y la etiqueta está permitida. ¿Qué evidencia debe inspeccionar quien revisa antes de aprobar?
Respuesta: inspecciona el commit, los checks, la identidad del artifact y el registro de cambio de la ejecución; después aprueba o rechaza según el proceso configurado. Una etiqueta coincidente no demuestra que el artifact sea el release previsto.
:::

:::warning Errores habituales
- **Colocar el entorno en todos los trabajos.** Esto genera implementaciones pendientes innecesarias y puede ampliar el acceso a secretos. Colóquelo en el trabajo que realmente implementa.
- **Suponer que YAML crea una política de aprobación.** Solo hace referencia a un entorno. Configure los revisores y las políticas en los ajustes del entorno y confirme que el plan del repositorio los admita.
- **Permitir que quien inicia la ejecución apruebe por costumbre.** Habilite la opción de impedir la autoaprobación cuando se requiera una aprobación independiente y pruebe la configuración con una ejecución representativa.
- **Tratar una política de ramas como una revisión de código.** Restringe las referencias, pero no evalúa la confirmación. Mantenga las comprobaciones de estado y los requisitos de revisión en los controles de ramas del repositorio.
- **Volver a compilar después de la aprobación.** Apruebe e implemente el mismo artefacto que superó las comprobaciones. Conserve la identidad del artefacto y la ejecución del flujo de trabajo en el registro de versiones.
- **Dar secretos de producción a los trabajos de compilación.** Mantenga las credenciales de implementación en el entorno y haga que el trabajo que usa las credenciales sea pequeño y explícito.
:::

:::exam-lens Enfoque del examen
- Identifique qué trabajo está sujeto a controles por hacer referencia a un entorno.
- Explique cuándo quedan disponibles para ese trabajo los secretos del entorno.
- Distinga entre revisores humanos, restricciones de ramas y temporizadores de espera.
- Reconozca por qué impedir la autoaprobación favorece una aprobación independiente.
- Compruebe el plan y la visibilidad del repositorio antes de depender de una función de protección.
:::

## Resumen

- Un entorno proporciona un límite de implementación con nombre, reglas y configuración con alcance definido.
- Un trabajo debe hacer referencia al entorno para quedar sujeto a sus protecciones.
- Los revisores obligatorios pueden mantener un trabajo de implementación en espera hasta que lo apruebe una persona autorizada.
- Impedir la autoaprobación puede evitar que quien inicia la ejecución apruebe su propia implementación.
- Los secretos del entorno solo están disponibles después de que se superen las reglas obligatorias y el trabajo llegue a un ejecutor.
- Use las políticas de ramas, los revisores y los temporizadores para sus fines específicos, y verifique la disponibilidad de las funciones según el plan del repositorio.
