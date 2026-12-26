---
id: ghf-l-029
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.4
lang: es
title: Proteja la visibilidad del repositorio y las ramas importantes
summary: Evalúe los efectos de los cambios en la visibilidad del repositorio y combine los requisitos de revisión con la protección de ramas o
  los conjuntos de reglas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - Public repositories are accessible to everyone
  - Private repositories are only accessible
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/managing-repository-settings/setting-repository-visibility
  title: Setting repository visibility
  checked: '2026-12-13'
  expect:
  - public forks
  - automatically unpublished
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets
  title: About rulesets
  checked: '2026-12-13'
  expect:
  - all applicable rules are enforced
  - most restrictive version
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches
  title: About protected branches
  checked: '2026-12-13'
  expect:
  - passing status checks
  - linear commit history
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
Un equipo de software sanitario descubre que un repositorio que contiene un antiguo archivo de prueba es público, aunque estaba previsto que dicho archivo fuera de uso interno. El repositorio también permite inserciones directas en su rama predeterminada, por lo que los revisores no pueden confiar en las comprobaciones de las solicitudes de incorporación de cambios. El equipo debe corregir el acceso y establecer un proceso de revisión sin suponer que una sola configuración resuelve ambos problemas.
:::

## Lo que necesita saber

### La visibilidad controla quién puede ver el repositorio

La visibilidad del repositorio establece quién puede acceder a él. Los repositorios públicos están disponibles para todas las personas en Internet. Los repositorios privados están limitados al propietario, a las personas a quienes se les concedió acceso explícitamente y a ciertos miembros de la organización. La visibilidad interna está disponible para los repositorios propiedad de una cuenta empresarial en GitHub Enterprise Cloud y permite que el repositorio esté disponible dentro de la empresa conforme a sus reglas.

Los cambios de visibilidad requieren un análisis de impacto. Hacer público un repositorio privado expone su contenido y su historial a cualquier persona que pueda visitar GitHub. Las personas pueden bifurcarlo, y el historial y los registros de Actions se vuelven públicos. Los conjuntos de reglas de inserción se deshabilitan cuando un repositorio pasa de privado o interno a público. Los cambios de visibilidad borran las estrellas y las personas que siguen el repositorio. Estos efectos pueden repercutir en el historial operativo y los controles, incluso si los archivos de origen son aptos para su publicación.

Cambiar un repositorio público a privado no hace privados sus bifurcaciones públicas existentes. GitHub separa esas bifurcaciones y las convierte en una red nueva. Según el plan, algunas funciones podrían dejar de estar disponibles y un sitio de GitHub Pages publicado podría dejar de publicarse. Si el sitio tiene asociado un dominio personalizado, conviene revisar el DNS antes de cambiar la visibilidad para evitar el riesgo de apropiación del dominio. Por eso, una solicitud de cambio debe identificar los servicios conectados, las bifurcaciones, los registros, la configuración de seguridad y la titularidad del dominio.

La visibilidad no sustituye la gestión de secretos. Si se confirmó una credencial en un repositorio público, cambiar el repositorio a privado no invalida la credencial ni elimina las copias que ya se obtuvieron. Revoque o rote los secretos expuestos mediante el sistema que los emitió y, después, evalúe el historial del repositorio y las obligaciones de respuesta a incidentes. El control de visibilidad de GitHub cambia quién puede acceder al repositorio actual; no puede revertir accesos anteriores.

### Las protecciones de ramas definen las condiciones de inserción y combinación

Las reglas de protección de ramas pueden exigir una solicitud de incorporación de cambios, revisiones, comprobaciones de estado, revisión por parte de propietarios de código, resolución de conversaciones, confirmaciones firmadas, historial lineal o implementaciones exitosas. También pueden restringir las inserciones, las inserciones forzadas y la eliminación. Los requisitos seleccionados deben responder a los riesgos del equipo. Un pequeño repositorio de documentación puede necesitar un proceso de revisión distinto al de una rama de lanzamiento de un servicio regulado.

La protección de ramas clásica utiliza una regla coincidente y solo se aplica una regla de protección de ramas a la vez. Los patrones pueden apuntar a una rama con nombre o a un grupo de nombres de rama. Ese comportamiento de una sola regla puede dificultar la comprensión de las excepciones y los patrones superpuestos. Durante una revisión, examine el patrón coincidente y verifique a qué ramas apunta realmente. Una regla para `release/*` no protege automáticamente `main`, a menos que su patrón también coincida.

Los conjuntos de reglas proporcionan una colección de reglas con nombre y pueden apuntar a un repositorio o, en los planes compatibles, a varios repositorios de una organización. Se pueden aplicar varios conjuntos de reglas a una rama. Los conjuntos de reglas y las reglas de protección de ramas pueden funcionar en conjunto. Los requisitos aplicables se agregan y, cuando una misma regla tiene configuraciones diferentes, se aplica la versión más restrictiva. Los conjuntos de reglas también tienen estados de aplicación, como activo o deshabilitado, por lo que no es necesario eliminar un conjunto existente para detener temporalmente su aplicación.

Esta agregación resulta útil para establecer bases comunes en toda la organización con requisitos específicos para cada repositorio. También significa que los revisores deben examinar el conjunto completo de reglas aplicables. Examinar una sola regla de forma aislada puede pasar por alto otra que añada una cantidad de revisiones o una comprobación de estado. Los conjuntos de reglas activos son visibles para las personas con acceso de lectura, lo que ayuda a desarrolladores y auditores a entender los controles aplicados a una rama.

### La visibilidad y los controles de ramas resuelven problemas distintos

La visibilidad del repositorio determina quién puede acceder a él. Los controles de ramas determinan qué cambios pueden incorporarse a las ramas protegidas. Un repositorio privado aún puede aceptar inserciones directas no seguras de una persona con permiso de escritura. Un repositorio público puede tener controles de revisión estrictos, pero su código fuente sigue siendo público. Elija cada control de forma independiente y, después, compruebe cómo interactúan con los planes, las bifurcaciones, Actions, Pages y las políticas de la organización.

## Cómo funciona en la práctica

En el caso del repositorio sanitario, el propietario primero determina si el archivo de prueba contiene datos regulados, secretos o cualquier otro elemento que deba eliminarse. El equipo conserva las pruebas conforme a su proceso de incidentes, rota las credenciales expuestas si es necesario y revisa las bifurcaciones o los artefactos publicados. Solo después de tomar una decisión sobre la respuesta al incidente, el propietario cambia la visibilidad. También comprueba la configuración de Pages y del dominio personalizado, y confirma la lista de acceso deseada después del cambio.

A continuación, un administrador protege la rama predeterminada. La ruta de configuración es **Settings** del repositorio y, después, **Branches** en **Code, planning, and automation**. Una regla de protección de ramas puede exigir solicitudes de incorporación de cambios, una revisión y comprobaciones de estado de CI satisfactorias. Los nombres de las comprobaciones deben corresponder a trabajos obligatorios estables. Si el equipo tiene varios repositorios con la misma base común, un conjunto de reglas de la organización puede aplicar los requisitos comunes, mientras que un control a nivel del repositorio añade un requisito para una ruta de código confidencial.

```text
Target: main
Require pull request before merging: yes
Required approvals: 2
Require status checks: test, security-scan
Require conversation resolution: yes
Allow force pushes: no
Allow deletions: no

Review before save:
- Do the required check names exist on pull requests?
- Can the right reviewers satisfy the approval rule?
- Do any active rulesets add stricter requirements?
```

Los valores anteriores son un ejemplo de política, no valores predeterminados universales. El equipo debe verificar qué admite su plan y probar la regla con una solicitud de incorporación de cambios de bajo riesgo. Debe verificar que aparezcan las comprobaciones esperadas, que la ausencia de una comprobación impida la combinación y que se pueda combinar un cambio conforme. En el caso de un conjunto de reglas, examine el objetivo, el estado de aplicación, los actores que pueden omitir las reglas y los conjuntos de reglas superpuestos. En el caso de la protección de ramas, confirme el patrón de rama coincidente y cuál es la única regla que se aplica.

| Control | Propósito principal | Qué revisar antes de cambiarlo |
|---|---|---|
| Visibilidad pública, privada o interna | Definir quién puede acceder al contenido del repositorio | Bifurcaciones, Pages, dominio personalizado, registros de Actions, disponibilidad de funciones y exposición de datos |
| Regla de protección de ramas | Exigir condiciones para las inserciones o combinaciones en las ramas coincidentes | Coincidencia del patrón, comprobaciones de estado, requisitos de revisión, comportamiento de omisión y compatibilidad del plan |
| Conjunto de reglas del repositorio | Aplicar un conjunto de reglas con nombre a los objetivos del repositorio | Selección del objetivo, estado de aplicación, lista de omisión y otras reglas aplicables |
| Conjunto de reglas de la organización | Aplicar una base común en los repositorios seleccionados | Selección de repositorios e interacciones con las reglas a nivel del repositorio |

:::predict Evidencia: un repository público contiene un fixture de prueba interno y permite pushes directos a `main`; su propietario confirmó que el fixture no debería ser público. ¿Qué dos controles separados debe abordar el equipo y qué no se puede reparar cambiando solo la visibilidad?
Respuesta: sigue el proceso de incidente por el fixture expuesto y cambia la visibilidad del repository tras revisar el impacto; después protege `main` con pull requests y checks obligatorios. La visibilidad no revoca credenciales commiteadas ni borra copias ya obtenidas.
:::

```oca-lab
{
  "id": "ghf-l-029-repository-boundary",
  "type": "branch",
  "title": "Corregir la exposición del repository y los controles de revisión",
  "prompt": "Usa la evidencia sintética del repository para separar el control de audiencia del control de cambios de rama.",
  "start": "exposure",
  "nodes": {
    "exposure": {
      "prompt": "El repository público contiene un fixture de prueba interno. Su propietario confirma que no estaba destinado a ser público. ¿Qué debe ocurrir antes y durante la corrección de visibilidad?",
      "choices": [
        {
          "label": "Cambia el repository a privado de inmediato y cierra el incidente porque el fixture ya no aparece en la página principal.",
          "verdict": "avoid",
          "outcome": "Puede que sigan sin revisarse los forks, datos copiados, credenciales y servicios conectados.",
          "explain": "Los cambios de visibilidad requieren analizar el impacto y no revierten el acceso anterior."
        },
        {
          "label": "Conserva evidencia según el proceso de incidente, evalúa la exposición del fixture y del historial, y después pide a una persona propietaria cambiar la visibilidad y revisar forks, logs, Pages y credenciales afectadas.",
          "verdict": "best",
          "outcome": "El equipo trata la exposición previa y la audiencia actual como partes separadas del incidente.",
          "explain": "Un cambio de visibilidad limita el acceso futuro al repository, pero no puede deshacer accesos anteriores ni revocar credenciales.",
          "next": "branch-control"
        }
      ]
    },
    "branch-control": {
      "prompt": "Después de responder a la exposición, `main` aún admite pushes directos y el equipo quiere validación CI antes de integrar cambios. ¿Qué control corresponde a este segundo problema?",
      "choices": [
        {
          "label": "Añade una regla de protección de rama o un ruleset aplicable que requiera pull requests, revisión y checks CI estables; después prueba cambios bloqueados y conformes.",
          "verdict": "best",
          "outcome": "La rama predeterminada obtiene una ruta explícita de revisión y validación.",
          "explain": "Los controles de rama gobiernan los cambios que entran en la rama; la visibilidad del repository gobierna quién accede al contenido."
        },
        {
          "label": "Deja abierta la rama y haz privado el repository porque la visibilidad privada evita pushes directos inseguros.",
          "verdict": "avoid",
          "outcome": "Quienes tienen permiso de escritura aún pueden publicar sin las condiciones de revisión previstas.",
          "explain": "La visibilidad y la protección de rama resuelven problemas distintos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar la configuración privada como una forma de deshacer una exposición pública.** Rote las credenciales y evalúe por separado las copias, las bifurcaciones, los registros y las obligaciones relacionadas con incidentes.
- **Cambiar la visibilidad sin comprobar Pages o DNS.** Revise el sitio publicado y el dominio personalizado antes de realizar el cambio.
- **Suponer que las bifurcaciones públicas se vuelven privadas junto con el repositorio de origen.** Las bifurcaciones públicas existentes siguen siendo públicas y se separan en una red nueva.
- **Proteger `main` con un patrón que no coincide con esa rama.** Pruebe el patrón con los nombres exactos de las ramas en uso.
- **Examinar solo uno de varios conjuntos de reglas aplicables.** Evalúe en conjunto todas las reglas activas y la protección de ramas, porque los requisitos se agregan.
- **Exigir una comprobación de estado que nunca se informa.** Confirme que el nombre de la comprobación aparezca en una solicitud de incorporación de cambios de prueba antes de aplicar la regla.
:::

:::exam-lens Enfoque del examen
- Explique la visibilidad pública, privada e interna de los repositorios empresariales.
- Reconozca las consecuencias operativas de cambiar la visibilidad en cualquiera de los dos sentidos.
- Seleccione requisitos de ramas, como revisiones, comprobaciones, historial lineal o confirmaciones firmadas, para un flujo de trabajo determinado.
- Distinga la única regla de protección de ramas aplicable de los conjuntos de reglas superpuestos.
- Evalúe el efecto combinado de todas las reglas que apuntan a una rama protegida.
:::

## Resumen

- La visibilidad determina quién puede acceder al contenido del repositorio y tiene efectos posteriores.
- Un cambio de visibilidad no revoca una credencial filtrada ni hace privadas las bifurcaciones públicas.
- Las protecciones de ramas aplican condiciones de inserción y combinación a las ramas coincidentes.
- Varios conjuntos de reglas pueden aplicarse junto con la protección de ramas, y prevalece la regla duplicada más estricta.
- Como parte de la revisión del cambio, verifique los patrones, las comprobaciones, las omisiones, Pages, las bifurcaciones y la compatibilidad del plan.
