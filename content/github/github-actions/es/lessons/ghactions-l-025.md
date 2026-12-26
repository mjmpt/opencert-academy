---
id: ghactions-l-025
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-6
lang: es
title: Publicar una acción con un contrato de versión estable
summary: Elija etiquetas de versión que comuniquen la compatibilidad y mantenga referencias que los usuarios puedan adoptar de forma segura.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/using-immutable-releases-and-tags-to-manage-your-actions-releases
  title: Using immutable releases and tags to manage your action's releases
  checked: '2026-12-13'
  expect:
  - If your release contains breaking changes for existing workflows
  - If your release contains new backwards-compatible functionality
- url: https://docs.github.com/en/actions/how-tos/create-and-publish-actions/release-and-maintain-actions
  title: Releasing and maintaining actions
  checked: '2026-12-13'
  expect:
  - We recommend creating releases using semantically versioned tags
  - Tagged releases can be published directly to GitHub Marketplace and consumed by workflows across GitHub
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
El equipo de una plataforma de nóminas mantiene una acción que carga archivos de compilación firmados. Varios repositorios la invocan mediante `uses: acme/build-upload@v2`. Un cambio propuesto cambia el nombre de una entrada y modifica la estructura de los artefactos, mientras que otro cambio solo corrige una condición de reintento. La persona responsable de la publicación necesita referencias que permitan a los consumidores elegir deliberadamente cómo actualizarse y que hagan visibles los cambios incompatibles.
:::

## Lo que necesita saber

### Una etiqueta es una interfaz para los consumidores

Una referencia de acción suele especificar un repositorio y una referencia de Git. Por ejemplo, `acme/build-upload@v2` solicita a GitHub que use la referencia llamada `v2`. Esa referencia forma parte de la interfaz pública de la acción. Los consumidores pueden copiarla en muchos archivos de flujo de trabajo, por lo que cambiarla modifica el código que reciben esos flujos sin cambiar su origen. Una estrategia de publicación debe tener en cuenta tanto los cambios de código como el comportamiento de las referencias.

Las etiquetas de versión semántica describen la intención de compatibilidad. Una versión principal indica que quizá haya que editar las invocaciones existentes. Una versión secundaria indica que se añadió una funcionalidad que debería seguir siendo compatible. Una versión de parche indica una corrección compatible. La etiqueta por sí sola no demuestra que el código sea seguro ni que la etiqueta no pueda cambiar. Elija la clase de versión según su efecto en los flujos de trabajo existentes.

### Etiquetas específicas de una publicación y alias móviles

GitHub documenta dos patrones cuando están habilitadas las publicaciones inmutables. Una etiqueta específica de una publicación, como `v1.4.2`, identifica la confirmación de publicación y debería permanecer fija. Un alias de versión principal, como `v1`, puede cambiar para apuntar a una publicación compatible más reciente, de modo que los consumidores reciban mejoras compatibles sin cambiar la referencia del flujo de trabajo. Un alias de versión secundaria, como `v1.4`, puede cambiar para apuntar a publicaciones de parche compatibles dentro de esa línea secundaria. La política exacta depende de si el repositorio habilita las publicaciones inmutables y de cómo sus responsables mantienen las etiquetas.

Estas referencias atienden necesidades distintas. Un SHA de confirmación completo proporciona al flujo de trabajo una identidad de código fija, útil cuando un repositorio revisa cada actualización de dependencias. Una etiqueta de versión específica de una publicación es más fácil de reconocer. Una etiqueta móvil de versión principal reduce el trabajo rutinario de actualización, pero una ejecución futura puede usar código más reciente aunque el texto del flujo de trabajo sea idéntico. Una organización puede exigir una fijación más estricta que la que ofrecen los alias de quien mantiene la acción.

Quien crea la acción no debe dar a entender que un alias modificable es inmutable. Las notas de publicación deben identificar la publicación, la clase de compatibilidad, las entradas o salidas modificadas y los pasos de migración. Los consumidores deben saber si la referencia que eligieron cambia. Con la fijación mediante SHA completo, quienes invocan la acción usan una confirmación de publicación y los responsables pueden publicar de manera independiente.

### La compatibilidad con versiones anteriores se define desde el punto de vista de quienes invocan la acción

Evalúe la compatibilidad desde la perspectiva de quien crea el flujo de trabajo. Añadir una entrada opcional con un valor predeterminado seguro puede preservar las invocaciones existentes. Eliminar una entrada, cambiar su significado, cambiar una salida obligatoria o requerir un permiso nuevo puede interrumpirlas. Un cambio en la implementación interna de una acción también podría afectar a los consumidores si modifica los archivos de salida, el comportamiento de salida, el acceso a la red o el software necesario en el ejecutor.

No considere que todos los cambios de código son parches. Una edición de una sola línea que cambia el destino de implementación predeterminado puede tener un gran efecto operativo. En cambio, una refactorización interna considerable puede ser compatible si el contrato documentado y el comportamiento observable siguen estables. Pruebe los ejemplos existentes y los flujos de trabajo representativos que invocan la acción. Documente las restricciones conocidas de la plataforma y cómo puede migrar un consumidor.

### Comportamiento de las publicaciones inmutables

Cuando las publicaciones inmutables están habilitadas, el flujo de trabajo que documenta GitHub distingue una etiqueta específica de una publicación de las etiquetas que pueden actualizarse más adelante. Quien mantiene la acción puede crear la publicación inmutable como una instantánea deliberada y luego administrar los alias principales y secundarios a medida que evoluciona la línea compatible. Si no se usa una publicación inmutable, el proceso de actualización de etiquetas de Git es distinto. Confirme la configuración del repositorio antes de seguir un procedimiento que fuerce la actualización de alias. Nunca dé por sentado que eliminar y volver a crear una etiqueta es una forma inocua de reparar una publicación.

Si un alias apunta a la confirmación compatible más reciente, manténgalo alineado con la publicación. Un alias principal debería apuntar a la versión secundaria o de parche relacionada más reciente. Un alias secundario debería apuntar a la versión de parche más reciente de su línea. Automatice esto solo después de las pruebas y la revisión. Restrinja quién puede mover etiquetas y conserve el registro de la publicación. Esto ayuda a quienes responden a incidentes a identificar el código que ejecutó un flujo de trabajo.

### Compare estrategias de referencia comunes

| Referencia | Qué obtiene quien la invoca | Compromiso operativo |
|---|---|---|
| SHA de confirmación completo | Una identidad de confirmación fija | Las actualizaciones requieren un cambio explícito de quien invoca la acción |
| Etiqueta de publicación como `v2.3.1` | Un identificador de publicación legible | Solo es segura si las etiquetas de publicación se mantienen como instantáneas fijas |
| Alias principal como `v2` | La publicación compatible más reciente de esa línea principal | Actualizaciones cómodas, pero el código puede cambiar sin editar el flujo de trabajo |
| Rama como `main` | La confirmación que la rama señala en ese momento | Iteración rápida y poca previsibilidad de publicación para quienes invocan la acción en producción |

La organización puede exigir un formato de referencia mediante una política. Quien publica debe proporcionar a los consumidores información suficiente para cumplirla. Un repositorio que fija acciones por SHA puede usar un proceso revisado de actualización de dependencias. Un proyecto pequeño puede elegir un alias principal y supervisar las notas de publicación. La decisión sobre el riesgo depende del contexto operativo del consumidor, no solo de la cadena de versión.

## Cómo funciona en la práctica

El equipo de nóminas separa el cambio incompatible del nombre de entrada de la corrección del error de reintento. Prueba ambos cambios con un flujo de trabajo de prueba y un consumidor de preparación. El cambio de nombre se convierte en una nueva versión principal porque los flujos existentes proporcionan la entrada antigua. La corrección del reintento se convierte en una versión de parche de la línea compatible. Las notas de publicación explican los nombres de entrada anterior y nuevo, y muestran la migración.

El repositorio de la acción usa una rama de publicación para la validación. Un flujo de trabajo ejecuta pruebas para la confirmación propuesta; después, la persona responsable de la publicación revisa los resultados y crea una etiqueta específica de publicación. Tras publicar, actualiza el alias principal mantenido para que apunte a la nueva publicación compatible. Los comandos exactos dependen de la configuración de publicación del repositorio, así que la persona responsable comprueba la configuración de publicaciones inmutables antes de mover cualquier etiqueta.

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@v2
    with:
      destination: payroll-staging
```

Esta referencia es legible, pero quien la invoca acepta la política de actualizaciones compatibles de la persona responsable de `v2`. Si la empresa exige entradas inmutables, una revisión de actualización de dependencias registra la confirmación seleccionada. Ese flujo de trabajo podría verse así:

```yaml
steps:
  - name: Upload payroll artifacts
    uses: acme/build-upload@0123456789abcdef0123456789abcdef01234567
    with:
      destination: payroll-staging
```

El SHA de ejemplo es ilustrativo y debe sustituirse por una confirmación de publicación verificada. El equipo registra la URL de publicación y la confirmación en su revisión de dependencias. No copia un SHA sin verificar de un comentario en una incidencia. Para una versión principal, el trabajo de migración actualiza la entrada cuyo nombre cambió y ejecuta las pruebas del repositorio que invoca la acción antes de fusionar.

La lista de comprobación de publicación abarca la revisión del contrato, las pruebas en los entornos de ejecución admitidos, las notas de publicación, la creación de publicaciones inmutables cuando esté habilitada y las actualizaciones de alias. La persona responsable comprueba que la etiqueta resuelva a la confirmación prevista después de publicar. Si el alias se actualizó demasiado pronto, quienes invocan la acción podrían ejecutar código antes de que la publicación documentada esté lista. Si no se actualizó, quienes usan el alias no recibirán la publicación compatible prevista.

Para una corrección de seguridad, documente el rango de publicaciones afectadas y la publicación corregida. Los consumidores que fijaron un SHA necesitan una actualización explícita. Los consumidores que usan un alias móvil quizá reciban la corrección en una ejecución posterior, pero aun así deberían revisar las notas de publicación y confirmar que el nuevo comportamiento sea adecuado. Una etiqueta modificable no sustituye la comunicación de incidentes.

:::predict Evidencia: los consumidores referencian `@v2` y una release propuesta cambia una entrada obligatoria de forma incompatible con los llamadores existentes. ¿Qué acción de release preserva el contrato de versión?
Respuesta: mantén la referencia `v2` en una release compatible, publica el contrato incompatible bajo una nueva referencia major tras revisarlo y comunica el cambio; los consumidores que necesiten una revisión exacta pueden fijar un SHA completo de commit revisado.
:::

```oca-lab
{
  "id": "ghactions-l-025-release-contract",
  "type": "branch",
  "title": "Mantener una release incompatible de action tras un contrato nuevo",
  "prompt": "Usa la evidencia sintética del consumidor y la etiqueta de release para preservar la compatibilidad.",
  "start": "breaking",
  "nodes": {
    "breaking": {
      "prompt": "Varios repositorios usan `@v2`. La release propuesta cambia una entrada obligatoria y rompe esos llamadores. ¿Cómo debe gestionar el cambio quien publica?",
      "choices": [
        {
          "label": "Mantén el alias `v2` en una release compatible y publica el contrato incompatible bajo una nueva referencia major después de revisarlo.",
          "verdict": "best",
          "outcome": "Los llamadores existentes conservan el contrato esperado y los nuevos adoptantes pueden elegir la interfaz cambiada.",
          "explain": "Una etiqueta forma parte de la interfaz del consumidor; un cambio incompatible de entrada necesita un límite de versión deliberado.",
          "next": "pin"
        },
        {
          "label": "Mueve `v2` a la implementación incompatible sin actualizar los llamadores ni las notas de release.",
          "verdict": "avoid",
          "outcome": "Los workflows existentes pueden fallar sin cambiar el llamador ni ofrecer una ruta clara de migración.",
          "explain": "Un alias móvil no debe cambiar el contrato silenciosamente."
        }
      ]
    },
    "pin": {
      "prompt": "Un consumidor regulado exige que la revisión exacta de la action permanezca estable hasta una actualización aprobada. ¿Qué referencia debe usar el workflow?",
      "choices": [
        {
          "label": "Usa `@main` porque siempre proporciona la implementación más reciente.",
          "verdict": "avoid",
          "outcome": "El source de la action puede cambiar sin editar el workflow llamador.",
          "explain": "Una referencia de rama no identifica una revisión fija."
        },
        {
          "label": "Usa un SHA completo de commit revisado del repository de action previsto y actualízalo mediante el proceso habitual de revisión de dependencias.",
          "verdict": "best",
          "outcome": "El workflow solicita una revisión exacta del source y los cambios futuros siguen siendo deliberados.",
          "explain": "Verifica el origen del SHA y mantén las actualizaciones revisadas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Llamar parche a un cambio incompatible.** Los flujos de trabajo existentes pueden fallar cuando cambia el contrato de entradas o salidas. Clasifique el cambio desde el punto de vista de quienes invocan la acción y proporcione una ruta de migración.
- **Suponer que una etiqueta con aspecto de versión no puede cambiar.** Una etiqueta semántica por sí sola no garantiza la inmutabilidad. Compruebe la configuración de publicación y los controles de etiquetas del repositorio.
- **Actualizar un alias antes de validar la publicación.** Quienes invocan la acción pueden ejecutar código que no se ha revisado. Supedite el cambio de la etiqueta a una validación satisfactoria y a la aprobación de la publicación.
- **Usar `main` en producción sin motivo.** La rama puede cambiar entre ejecuciones. Prefiera una referencia de publicación revisada o una confirmación fijada que se ajuste a la política local.
- **Publicar notas sin especificar los cambios exactos del contrato.** Los consumidores no pueden evaluar el impacto de la actualización. Enumere las entradas, salidas, permisos y acciones de migración modificados.
- **Tratar un SHA como prueba de confianza.** Un SHA identifica código, pero no demuestra que sea seguro. Revise la procedencia y el código fuente antes de adoptarlo.
:::

:::exam-lens Temas del examen
- Clasificar un cambio como principal, secundario o de parche según la compatibilidad con quienes ya invocan el flujo de trabajo.
- Explicar en qué se diferencian las etiquetas específicas de una publicación de los alias principales y secundarios mantenidos.
- Elegir una referencia de confirmación fija cuando la reproducibilidad o una política lo exija.
- Describir los controles de publicación que evitan cambios accidentales de etiquetas.
:::

## Resumen

- El versionado de acciones comunica las expectativas de compatibilidad a quienes consumen flujos de trabajo.
- Una etiqueta específica de una publicación puede identificar una instantánea fija, mientras que un alias puede cambiar intencionadamente.
- La elección entre versión principal, secundaria y de parche depende del efecto en quienes invocan la acción.
- Pruebe y revise antes de publicar o mover una etiqueta mantenida.
- Los consumidores eligen entre alias legibles y referencias de confirmación fijas según la política y el riesgo.
