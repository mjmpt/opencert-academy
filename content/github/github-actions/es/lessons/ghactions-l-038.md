---
id: ghactions-l-038
exam: github-actions
objective_ids:
- gha-secure-6
lang: es
title: Fije las acciones de terceros a revisiones inmutables
summary: Reduzca el riesgo de la cadena de suministro resolviendo las referencias de acciones a identidades de confirmación revisadas y manteniendo
  un proceso de actualización.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Pin references to actions to a commit SHA in your workflow files
  - verify it is from the action's repository and not a repository fork
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/find-and-customize-actions
  title: Using pre-written building blocks in your workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You must use a commit's full SHA value, and not an abbreviated value
  - SHAs are immutable and therefore more reliable than tags or branches
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Escenario
Un editor de software utiliza acciones comunitarias para empaquetar versiones y cargar artefactos firmados. Una persona encargada del mantenimiento observa que un flujo de trabajo apunta a una etiqueta de versión principal que puede cambiar, mientras que otra acción se referencia mediante su rama predeterminada. La persona responsable de seguridad necesita una política que garantice que el código revisado hoy sea el que se ejecute mañana, sin dejar las dependencias congeladas indefinidamente.
:::

## Lo que necesita saber

### Una referencia determina qué código se ejecuta

Un paso del flujo de trabajo que utiliza `owner/action@ref` solicita a GitHub que ejecute la acción identificada por `ref`. Un nombre de rama como `main` puede cambiar cada vez que su propietario realiza una inserción. Una etiqueta como `v3` también es un nombre que el propietario de un repositorio puede cambiar o eliminar. Un SHA de confirmación completo identifica una confirmación específica de Git y es la referencia inmutable que recomienda GitHub cuando un flujo de trabajo necesita una revisión fija de una acción.

Fijar una referencia reduce un riesgo de la cadena de suministro: un cambio posterior en la etiqueta o rama del repositorio de una acción no cambiará silenciosamente la confirmación seleccionada por el flujo de trabajo. Esto no demuestra que el código seleccionado sea seguro. Revise el código fuente de la acción, verifique que el SHA pertenezca al repositorio previsto y no a una bifurcación, evalúe sus permisos y su comportamiento de red, y considere sus dependencias transitivas. Una acción fijada aún puede contener una vulnerabilidad o código malicioso si esa revisión no era confiable cuando se aprobó.

Las directrices de uso seguro de GitHub también describen los archivos de bloqueo de dependencias como una forma de registrar y verificar las confirmaciones de acciones, incluidas las dependencias transitivas, en los repositorios que adoptan ese mecanismo. Compruebe la compatibilidad actual del producto y la política de la organización antes de elegir entre un archivo de bloqueo y referencias directas a SHA. Un archivo de bloqueo no elimina la necesidad de evaluar la acción y mantener el conjunto de dependencias bloqueadas.

### Etiquetas, ramas y SHA completos

Las etiquetas son más fáciles de leer para las personas y pueden simplificar las actualizaciones, pero una etiqueta es un nombre que puede cambiar. Una referencia de rama es más visiblemente dinámica porque sigue la punta de la rama. Un SHA de confirmación completo proporciona una selección estable, pero no recibe automáticamente las correcciones del proyecto original. El equipo debe revisar deliberadamente las versiones nuevas, comparar los cambios, probar la actualización y sustituir el SHA anterior.

| Forma de referencia | Qué selecciona el flujo de trabajo | Compensación operativa |
|---|---|---|
| `@main` u otra rama | La punta actual de la rama | Sigue los cambios automáticamente, incluidos los inesperados |
| `@v4` u otra etiqueta | La confirmación que la etiqueta nombra actualmente | Es legible, pero puede cambiar y requiere confiar en quien la creó |
| SHA de confirmación completo | Una confirmación específica | Selección estable; las actualizaciones requieren revisión y un cambio en el flujo de trabajo |
| Archivo de bloqueo de dependencias compatible | Las confirmaciones de acciones registradas y posiblemente las dependencias transitivas | Verificación centralizada, sujeta a la compatibilidad actual de la plataforma |

Algunas organizaciones aplican una política que exige que las acciones usen SHA de confirmación completos. Esta política también puede abarcar acciones de GitHub y de repositorios internos. Antes de habilitarla, haga un inventario de las referencias de los flujos de trabajo, establezca un proceso de actualización y comprenda las excepciones para archivos de bloqueo descritas en la página de políticas vigente. La aplicación de la política solo resulta útil cuando los equipos pueden identificar y corregir las referencias rechazadas.

### La revisión de la cadena de suministro va más allá de fijar referencias

Revise el repositorio de la acción, las notas de la versión, el código fuente, los permisos y el comportamiento relacionado con las entradas y los secretos. Las insignias de Marketplace o la popularidad son indicios, no pruebas de seguridad. Una acción puede acceder a los valores disponibles para el trabajo, así que no incluya secretos en trabajos que no los necesiten y use permisos de token con privilegios mínimos. Si una acción de terceros recibe contenido de una solicitud de incorporación de cambios no confiable, inspeccione cómo lo gestiona y si puede escribir en el repositorio o publicar artefactos.

Use una fuente confiable para obtener el SHA completo. Confirme que la confirmación esté en el repositorio ascendente previsto. Una bifurcación puede tener un nombre parecido y un hash de confirmación válido, pero contener código diferente. Registre la versión ascendente o la versión publicada asociada al SHA en un comentario o inventario de dependencias para que, más adelante, las personas encargadas del mantenimiento puedan identificar la actualización prevista. No confíe en el comentario como mecanismo de aplicación de la política; el SHA es la identidad del código seleccionado.

### Política de actualización y respuesta ante emergencias

Fijar referencias implica una obligación de mantenimiento. Programe revisiones periódicas de los avisos de seguridad y las versiones publicadas por el proyecto original. Cuando se necesite actualizar una acción, inspeccione las diferencias con respecto a la confirmación actual, confirme que el nuevo SHA procede del repositorio original, ejecute el flujo de trabajo en un contexto controlado e integre la referencia fijada y revisada. Ante una vulnerabilidad urgente, deshabilite o elimine la integración afectada si todavía no hay una revisión segura disponible. Evite cambiar a una rama que avance con el tiempo como solución rápida, porque eso elimina la selección estable y aumenta la incertidumbre.

## Cómo funciona en la práctica

Durante la auditoría del editor, las personas encargadas del mantenimiento hacen un inventario de cada entrada `uses:` en los archivos de flujo de trabajo y en los flujos de trabajo reutilizables. Registran por separado las acciones locales porque esas referencias apuntan al interior del repositorio. Para cada referencia de terceros, verifican el propietario, el repositorio, la revisión seleccionada y los permisos del trabajo. Después sustituyen las referencias que pueden cambiar por SHA completos obtenidos del repositorio ascendente de la acción y conservan cerca una etiqueta de versión para quienes mantienen el código.

```yaml
steps:
  - name: Check out source
    uses: actions/checkout@FULL_40_CHARACTER_COMMIT_SHA # upstream release vX.Y.Z
  - name: Package release
    uses: publisher/package-action@FULL_40_CHARACTER_COMMIT_SHA # upstream release vA.B.C
```

Los marcadores de posición anteriores indican que el equipo debe insertar valores de confirmación completos y verificados; no son referencias válidas para un flujo de trabajo. No copie un SHA de un ejemplo no relacionado, una bifurcación o un fragmento de resultados de búsqueda. En un cambio real, compare la confirmación seleccionada con la versión publicada del repositorio ascendente y revise las diferencias del código fuente desde la confirmación aprobada anteriormente.

A continuación, el equipo agrega una comprobación de solicitud de incorporación de cambios que rechaza las referencias de acciones que no cumplen la política aprobada. Si la organización utiliza el requisito nativo de GitHub para fijar SHA completos, los administradores configuran y prueban esa política en el ámbito del repositorio o de la organización. Las personas encargadas del mantenimiento documentan cómo actualizar las referencias fijadas y quién revisa los cambios de dependencias de emergencia. Cuando sea posible, el despliegue comienza con un inventario de solo informe y pasa después a la aplicación de la política, una vez resueltas las excepciones conocidas.

Una persona revisora debería poder responder cuatro preguntas a partir del registro del cambio: qué repositorio ascendente proporcionó el código, qué confirmación exacta se ejecuta, qué cambió desde la revisión aprobada anterior y qué prueba cubre la ruta del flujo de trabajo. Esto crea una decisión de dependencia trazable sin tratar un hash como si fuera una revisión de seguridad.

### Diagnóstico práctico: una fijación estable aún necesita una vía de mantenimiento

Un SHA completo de commit mantiene el workflow apuntando a una revisión de action; no elimina la responsabilidad del equipo de revisar actualizaciones. En el inventario de quien publica, distingue actions externas de locales y registra cada repository upstream, commit exacto y release asociado. Si un aviso de seguridad afecta a la revisión fijada, compara la actualización candidata con la actual y confirma que el nuevo SHA pertenece al upstream previsto, no a un fork de nombre parecido.

No resuelvas una fijación obsoleta sustituyéndola por una rama móvil. Eso recupera el movimiento automático, pero también elimina la selección estable que pretendía ofrecer la política. Prueba la actualización revisada en un workflow controlado y conserva la etiqueta release como contexto legible. El comentario no impone nada; el SHA identifica el código seleccionado.

:::predict Evidencia: la action de un SHA completo revisado tiene una corrección de seguridad upstream, pero el equipo aún no ha revisado el nuevo release. ¿Debe reemplazar el SHA por @main para obtener la corrección de inmediato?
No. Una referencia de rama sigue el extremo móvil y elimina la selección estable sin revisar el código. Revisa el cambio upstream, verifica el nuevo SHA completo en el repository esperado, pruébalo en un contexto controlado y actualiza la fijación mediante el proceso de dependencias del equipo.
:::

:::warning Errores comunes
- **Usar una etiqueta principal como si fuera inmutable.** Las etiquetas son rótulos prácticos, pero quien posee la acción puede cambiarlas. Fije un SHA completo cuando la política exija una selección estable del código.
- **Copiar un hash abreviado.** Las directrices de GitHub exigen el valor SHA completo. Confirme la identidad completa de la confirmación en el repositorio ascendente.
- **Fijar por error una bifurcación.** Verifique el propietario del repositorio y el código fuente antes de aprobar la confirmación.
- **Suponer que una referencia fijada garantiza la seguridad.** Revise la revisión seleccionada, los permisos, las entradas y el manejo de secretos.
- **No actualizar nunca una acción fijada.** La referencia fijada no recibe automáticamente las correcciones del proyecto original. Revise las versiones y los avisos según un calendario definido.
- **Aplicar la política de fijación antes de inventariar los flujos de trabajo.** Primero identifique todas las dependencias y las excepciones aprobadas; después, pruebe el impacto de la política antes de aplicarla.
:::

:::exam-lens Enfoque del examen
- Explique por qué una rama o etiqueta puede resolver a un código distinto más adelante.
- Seleccione un SHA de confirmación completo cuando se requiera una selección estable del código de una acción.
- Identifique la verificación del repositorio ascendente como parte de la revisión de la referencia fijada.
- Reconozca la compensación de mantenimiento: las revisiones estables requieren actualizaciones de seguridad deliberadas.
:::

## Resumen

- Las referencias de acciones pueden apuntar a ramas que cambian, etiquetas que cambian o confirmaciones fijas.
- Un SHA de confirmación completo es el mecanismo de referencia inmutable de GitHub para una revisión de una acción.
- Verifique que el SHA pertenezca al repositorio ascendente previsto y revise el código seleccionado.
- Fijar referencias limita los cambios silenciosos, pero no demuestra que el código sea seguro.
- Mantenga un proceso periódico para evaluar y probar las confirmaciones actualizadas de las acciones.
