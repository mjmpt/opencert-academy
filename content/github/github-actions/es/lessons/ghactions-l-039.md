---
id: ghactions-l-039
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-7
lang: es
title: Establezca una política de acciones que coincida con el límite de confianza
summary: Restrinja qué acciones pueden ejecutarse y, después, deje explícita y sujeta a revisión la vía de excepción.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub)
  checked: '2026-12-13'
  expect:
  - require actions to be pinned to a full-length commit sha
  - limit the actions and reusable workflows a workflow can run
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/managing-organization-settings/disabling-or-limiting-github-actions-for-your-organization
  title: Disabling or limiting GitHub Actions for your organization (GitHub)
  checked: '2026-12-13'
  expect:
  - limit the actions and reusable workflows a workflow can run
  - require actions to be pinned to a full-length commit sha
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
Una empresa de servicios de salud encuentra una acción de terceros desconocida en una solicitud de incorporación de cambios de un repositorio de equipo. La acción solicita un token con permisos de escritura y no tiene un propietario documentado. El equipo de plataforma debe mantener disponible la automatización aprobada y, a la vez, impedir que se ejecuten acciones sin revisar en toda la organización.
:::

## Lo que necesita saber

### Alcance y herencia de las políticas

La configuración de las políticas de GitHub Actions controla qué acciones y flujos de trabajo reutilizables pueden usar las personas. Una organización puede establecer una política para sus repositorios, y un repositorio puede tener su propia configuración dentro de los límites impuestos por el nivel superior. La configuración empresarial también puede establecer un límite más amplio. La configuración efectiva es la que importa: un administrador de repositorio no puede usar una lista local de permitidos para anular una política de organización más restrictiva. Cuando un flujo de trabajo falla antes de su primer paso porque una acción no está permitida, compruebe la configuración empresarial y de organización que rige antes de cambiar YAML.

Las opciones generales tienen distintas consecuencias para la confianza. Permitir todas las acciones ofrece a los autores la mayor flexibilidad, pero cada autor de flujo de trabajo pasa a ser responsable de evaluar las nuevas dependencias. Permitir acciones creadas por GitHub limita el conjunto de fuentes, pero no significa que todas las acciones de cada categoría permitida sean adecuadas para todos los trabajos. Una política de acciones seleccionadas ofrece una lista más acotada. Puede permitir acciones de propietarios específicos, repositorios seleccionados o etiquetas y ramas seleccionadas, según el patrón de la política. Esos patrones deben corresponder a una decisión de revisión real, no a un comodín conveniente que vuelva insignificante la política.

GitHub también ofrece una configuración que exige que las acciones estén fijadas a un SHA de confirmación de longitud completa. Una etiqueta como `v4` es legible y práctica, pero su destino puede cambiar. Un SHA de confirmación completo identifica una revisión concreta. Fijar la referencia mantiene estable el código al que apunta, pero no certifica que el código sea seguro. Revise el código fuente de la acción, quién la mantiene, sus permisos, el historial de versiones y su comportamiento antes de aprobar el SHA. Repita esa revisión cuando lo actualice deliberadamente.

### Creadores no verificados y pruebas de revisión

Un indicador de verificación del creador o editor es una señal sobre su identidad. No reemplaza la revisión del código, las comprobaciones de procedencia ni la evaluación de aquello a lo que puede acceder una acción. A la inversa, una acción sin una insignia de verificación no es automáticamente maliciosa. Si la política de la organización lo permite, un propietario puede documentar por qué se necesita, inspeccionar el código fuente y las dependencias, comprobar la revisión exacta y registrar el nombre de la persona revisora. La pregunta fundamental es si la organización tiene un fundamento explícito y auditable para confiar en esa versión exacta de la acción.

Trate las acciones como dependencias de software. Se ejecutan con los permisos, el entorno y los datos de entrada disponibles para su trabajo. Una ficha de Marketplace sirve para descubrir acciones, no constituye una aprobación de seguridad. Lea `action.yml` y la implementación, confirme que el repositorio pertenece a quien se espera que lo mantenga y compruebe si la acción pasa valores no confiables a comandos de shell. Limite los permisos de `GITHUB_TOKEN` de manera independiente. Una acción confiable con permisos amplios aún puede causar daños innecesarios si se ve comprometida o se configura incorrectamente.

### Diseñar una política que pueda aplicarse

Una política útil define una configuración predeterminada, una persona responsable de mantener la lista de permitidos, un registro de revisión y un proceso de actualización. Mantenga el conjunto permitido lo bastante reducido para que quienes lo revisen puedan comprenderlo. Cuando sea práctico, use patrones exactos de repositorio y referencia. Si un equipo necesita una acción nueva, la solicitud debe identificar su propósito, el repositorio de origen, la revisión seleccionada, los permisos necesarios y una alternativa. Así, la persona responsable de la política puede añadir una excepción acotada y una segunda persona revisora puede confirmar el origen y el SHA.

Un enfoque de denegación predeterminada reduce las sorpresas, pero traslada el trabajo a la gobernanza. Los equipos necesitan una vía para solicitar dependencias aprobadas y tiempo suficiente para actualizar los flujos de trabajo. Si la política permite todas las acciones de una organización seleccionada, un repositorio comprometido o recién publicado dentro de esa organización podría ampliar el conjunto de confianza. El alcance debe corresponder a la propiedad y a la capacidad de revisión. Las excepciones de la política deben eliminarse cuando ningún flujo de trabajo las necesite.

Una política de acciones es una regla operativa, por lo que requiere un proceso de excepción que pueda seguirse durante una ventana de cambio real. Defina si los repositorios pueden usar todas las acciones, solo las acciones de propietarios seleccionados o únicamente un conjunto interno revisado. Incluya los flujos de trabajo reutilizables en la misma política, ya que pueden incorporar acciones adicionales a una ejecución. Si un equipo solicita una excepción, pida el repositorio, la referencia exacta de la acción, el propósito, quién la mantiene y las pruebas de revisión. Registre la decisión y una fecha de revisión en lugar de conceder un comodín sin límite de tiempo. Antes de aplicar la política, asegúrese de que los equipos comprendan su efecto en los flujos de trabajo existentes e identifique las ejecuciones bloqueadas mediante la interfaz de Actions. En el nivel del repositorio, compruebe que la configuración local no contradiga la política de la organización. Una política útil es lo bastante estricta para reducir las sorpresas y lo bastante clara para que quienes mantienen los repositorios puedan actualizar dependencias sin eludir la gobernanza. Vuelva a evaluar la lista de permitidos si cambia la propiedad de una acción o sus prácticas de publicación.

## Cómo funciona en la práctica

Primero, un equipo central de plataforma inventaría los flujos de trabajo y registra cada repositorio y referencia de acción externa. Compara la lista con la política de la organización, revisa cada implementación y selecciona los SHA de confirmación completos aprobados. Después aplica una política de acciones seleccionadas y comunica a los propietarios de los repositorios la vía para presentar solicitudes. Para una dependencia nueva, una solicitud de incorporación de cambios incluye el propósito de la acción y su referencia exacta. La persona revisora verifica el origen y los permisos; luego, quien es responsable de la política añade únicamente el patrón necesario.

Un flujo de trabajo de repositorio podría contener:

```yaml
steps:
  - uses: actions/checkout@<reviewed-full-commit-sha>
    with:
      persist-credentials: false
```

El marcador de posición representa un SHA de confirmación real, revisado y de 40 caracteres, no un valor literal que deba pegarse. El equipo consulta la documentación actual de GitHub para comprobar la sintaxis de los patrones de política y el comportamiento exacto de la configuración de su organización. No deduce un patrón a partir de un alcance de política diferente. Después de cambiar la política, ejecuta un flujo de trabajo representativo y pequeño, y revisa el registro de auditoría o la página de configuración para confirmar que la política prevista esté en vigor.

Cuando una ejecución indica que una acción está bloqueada, la persona responsable del incidente registra el repositorio, el flujo de trabajo, la referencia de la acción, el evento y el alcance de la política. Si se trata de una dependencia aprobada con una etiqueta desactualizada, actualice el flujo de trabajo al SHA revisado y pruébelo. Si la acción es desconocida, no amplíe la política solo para obtener una marca de verificación verde. Busque a la persona responsable del flujo de trabajo y determine si una acción de GitHub compatible o una acción interna mantenida puede satisfacer la necesidad.

| Control | Qué restringe | Qué no demuestra |
|---|---|---|
| Lista de permitidos de acciones seleccionadas | Qué fuentes o referencias pueden invocar los flujos de trabajo | Que el código permitido sea benigno |
| Requisito de SHA completo | Qué revisión inmutable se referencia | Que se haya revisado la revisión seleccionada |
| Verificación del editor | Una señal sobre la identidad del editor | Que la implementación aplique el principio de privilegio mínimo |
| Permisos del token del trabajo | Qué recursos puede modificar el token del flujo de trabajo | Que el código de la acción no exponga otros secretos |

### Diagnóstico práctico: resolver una action bloqueada en el ámbito que rige la política

Un workflow bloqueado antes de su primer step puede estar aplicando una política, no fallando dentro del código de la action. Registra repository, workflow, event, referencia exacta de action y error; después comprueba los ajustes enterprise y de organización antes de editar YAML. Una lista permitida a nivel de repository no puede anular un ajuste superior más restrictivo. Si la action es desconocida y solicita un token con permiso de escritura, no amplíes la política solo para conseguir una ejecución correcta.

Para una solicitud legítima de dependencia, pide propósito, repository upstream, revisión exacta, permisos y evidencia de revisión. Verifica quién es la persona propietaria y el source; inspecciona la implementación de la action y su acceso a datos del job. Después, pide a quien posee la política que añada solo el patrón mínimo necesario. Vuelve a comprobar el ajuste efectivo y ejecuta un workflow representativo. Elimina la excepción cuando ningún workflow la necesite.

:::predict Evidencia: una ejecución del repository queda bloqueada antes del primer step por la política de organización. No está documentada la persona propietaria de la action, el job del workflow tiene permiso de escritura y alguien mantenedor propone permitir toda action de cualquier propietario. ¿Debe quien posee la política añadir ese wildcard?
No. Primero verifica el ámbito de la política aplicable y evalúa el source, propietario, revisión y permisos necesarios de la action exacta. Si se aprueba, añade una excepción reducida para la dependencia revisada y mantén los permisos del token del job con privilegio mínimo. Un wildcard amplio permitiría sources no relacionados sin establecer confianza.
:::

```oca-lab
{
  "id": "gha-039-action-policy-review",
  "type": "branch",
  "title": "Revisar una action bloqueada antes de conceder una excepción",
  "prompt": "Solicitud de política sintética: una action desconocida está bloqueada antes del primer step. No está claro quién la mantiene, el workflow solicita un token con permiso de escritura y la política de plataforma solo permite referencias de actions revisadas. Elige el paso de revisión y después el cambio de política.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué debe ocurrir antes de cambiar la lista permitida?",
      "choices": [
        {
          "label": "Verifica el repository upstream y la revisión exactos, inspecciona el código y los permisos, y registra una revisión con responsable identificado.",
          "verdict": "best",
          "outcome": "Esto establece qué código se solicita y qué acceso necesita.",
          "explain": "Una action bloqueada no es motivo para confiar en un source desconocido.",
          "next": "second"
        },
        {
          "label": "Permite todas las actions de todos los propietarios para que el workflow se ejecute.",
          "verdict": "avoid",
          "outcome": "Esto elimina el límite del source sin resolver dudas de propiedad ni permisos.",
          "explain": "Revisa la dependencia exacta y mantén reducido su alcance."
        }
      ]
    },
    "second": {
      "prompt": "La action pasa la revisión y el workflow la necesita. ¿Qué respuesta de política encaja?",
      "choices": [
        {
          "label": "Elimina la política de organización y deja que las personas mantenedoras de repositorios decidan por separado.",
          "verdict": "avoid",
          "outcome": "Eso amplía la confianza a workflows y repositorios no relacionados.",
          "explain": "Mantén intacta la política aplicable."
        },
        {
          "label": "Pide a quien posee la política que añada el patrón reducido del source o referencia revisados y después verifica los ajustes efectivos.",
          "verdict": "best",
          "outcome": "Una excepción acotada coincide con la dependencia aprobada y conserva el límite de política.",
          "explain": "Registra la decisión y la fecha de revisión."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Tratar una insignia de Marketplace como una aprobación.** Revise el código fuente y la revisión exacta; después, registre la decisión.
- **Permitir todas las acciones para desbloquear un flujo de trabajo.** Identifique la referencia que falló y conceda la excepción de política más acotada que esté justificada.
- **Suponer que un SHA completo significa que el código es seguro.** Fijar la referencia la mantiene estable; una revisión humana o automatizada aún debe evaluar el comportamiento.
- **Usar un comodín amplio para un propietario sin revisar quién es responsable.** Confirme quién puede publicar dentro de ese alcance y si la organización puede revisar los cambios.
- **Olvidar los flujos de trabajo reutilizables.** Incluya sus fuentes en el inventario y el análisis de políticas, no solo las acciones individuales.
- **Cambiar la configuración del repositorio sin comprobar la herencia.** Determine si los controles empresariales o de organización rigen la configuración efectiva.
:::

:::exam-lens Enfoque del examen
- Elija una política de acciones seleccionadas cuando una organización necesite una lista explícita de fuentes permitidas.
- Explique la ventaja y la limitación de seguridad de fijar acciones a un SHA de confirmación de longitud completa.
- Distinga las señales sobre la identidad del editor de una revisión de seguridad de la implementación.
- Diagnostique una acción bloqueada comprobando el alcance de la política efectiva y la fuente referenciada.
:::

## Resumen

- Las políticas de acciones controlan las dependencias que se pueden usar en los ámbitos empresarial, de organización y de repositorio.
- Las listas de permitidos acotadas reducen la exposición, pero requieren un proceso de excepciones mantenido.
- Los SHA de confirmación completos hacen que las referencias sean inmutables, pero no intrínsecamente confiables.
- Revise el código fuente, los permisos, el editor y la revisión exacta antes de aprobar.
- Incluya los flujos de trabajo reutilizables en el mismo inventario de dependencias.
