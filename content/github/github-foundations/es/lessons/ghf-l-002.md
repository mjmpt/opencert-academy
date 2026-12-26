---
id: ghf-l-002
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.2
lang: es
title: Distinguir Git de GitHub en un flujo de trabajo de equipo
summary: Identifique Git como software de control de versiones y GitHub como una plataforma alojada que añade colaboración en repositorios y herramientas
  para proyectos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github
  title: GitHub FAQ
  checked: '2026-12-13'
  expect:
  - You can discuss specific projects and changes
  - You can discuss specific projects and changes
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - GitHub hosts Git repositories
  - git commit saves the snapshot to the project history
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
Un equipo de software mantiene una herramienta interna de inventario que usa el personal del almacén. Un desarrollador nuevo dice: «Confirmé la corrección en GitHub», pero la confirmación solo existe en la computadora portátil del desarrollador y el resto del equipo no puede verla. La persona responsable del equipo debe aclarar qué parte del flujo de trabajo gestiona Git y cuál depende de GitHub.
:::

## Lo que necesita saber

### Git es software de control de versiones

Git es un sistema distribuido de control de versiones. Registra los cambios en los archivos dentro de un repositorio y permite comparar versiones, crear ramas, hacer confirmaciones y combinar líneas de desarrollo. Estas operaciones están disponibles en una computadora local mediante comandos de Git o una aplicación cliente que utiliza Git. Un repositorio local puede tener un historial útil aunque la computadora esté temporalmente desconectada.

Git no requiere GitHub. Los equipos pueden usar Git con otro servicio de alojamiento, un remoto autogestionado o solo repositorios locales. Git proporciona el modelo de datos y los comandos para registrar y combinar cambios. Por sí solo, no proporciona un sitio web alojado con debates sobre incidencias, páginas para revisar solicitudes de cambios, membresía de organizaciones, tableros de proyectos ni un lugar centralizado donde el equipo pueda ver el trabajo compartido.

### GitHub es una plataforma creada en torno a Git

GitHub aloja repositorios de Git y añade herramientas para la colaboración y el trabajo de desarrollo de software. La página de un repositorio puede mostrar archivos e historial. Las incidencias ayudan a hacer seguimiento de tareas o defectos. Las solicitudes de cambios permiten que los colaboradores propongan cambios y los debatan antes de integrarlos. Según la configuración y el plan, los equipos también pueden usar GitHub para comprobaciones automatizadas, versiones, seguimiento de proyectos, funciones de seguridad y documentación.

Estas funciones están relacionadas, pero son distintas. Una solicitud de cambios es un objeto de colaboración de GitHub que compara ramas y permite debatir. Las confirmaciones y ramas que se comparan son datos de Git. GitHub proporciona una interfaz web y un flujo de trabajo en torno a ellos. Si un equipo usa otro servicio de alojamiento de Git, puede seguir creando ramas y confirmaciones con Git, aunque la interfaz de revisión y colaboración será diferente.

| Actividad | Función de Git | Función de GitHub |
|---|---|---|
| Registrar un cambio localmente | Crea una confirmación en el historial del repositorio local | No se requiere ninguna función para la confirmación local |
| Compartir el trabajo con el equipo | Envía o recupera confirmaciones mediante las operaciones remotas de Git | Aloja el repositorio compartido y muestra sus ramas |
| Proponer un cambio para revisión | Proporciona el historial de la rama y las diferencias | Proporciona el debate y el flujo de trabajo de revisión de la solicitud de cambios |
| Hacer seguimiento de un error | No define un sistema de seguimiento de incidencias | Proporciona incidencias y herramientas relacionadas para proyectos |

### Los estados local y remoto son independientes

Los desarrolladores suelen clonar un repositorio de GitHub. El clon es un repositorio local con archivos e historial. Después de editar un archivo, el desarrollador prepara y confirma el cambio localmente. En ese momento, la confirmación forma parte del historial de la rama local. No necesariamente ha llegado a GitHub. Un envío transmite las confirmaciones locales a una rama remota, siempre que haya acceso a la red y permisos suficientes.

La dirección inversa también importa. Si otro miembro del equipo envía una confirmación, puede que otro desarrollador tenga que recuperar o integrar las actualizaciones antes de que su copia local refleje ese trabajo. Un comando de estado local ayuda a distinguir los cambios locales actuales de la información de seguimiento remoto, pero la persona debe confirmar la rama y el remoto previstos antes de compartir. Un mensaje de confirmación satisfactorio no demuestra que el envío se haya completado.

GitHub tampoco hace que todos los cambios estén listos automáticamente para producción. Un repositorio puede alojar código que no se haya revisado. Los equipos deciden quién puede escribir, qué revisiones se exigen, si las comprobaciones deben aprobarse y cómo se realiza la implementación. Las funciones pueden imponer partes de ese proceso, pero los administradores deben configurarlas para que se ajusten a los requisitos de la organización.

Esta distinción es útil al asignar la responsabilidad del soporte. Un problema de Git puede reproducirse en la estación de trabajo de un desarrollador, mientras que un problema de acceso a GitHub puede afectar solo a un repositorio alojado o a una cuenta. Pregunte dónde se realizó la acción, qué comando o página se usó y si el cambio es local o remoto. Esta breve clasificación evita que los equipos traten un error de permisos como un defecto del historial de versiones o que consideren un comando local fallido como una incidencia del servicio de GitHub.

### La distinción ayuda a resolver problemas

Cuando falla un comando, primero identifique la capa implicada. Si `git commit` indica que no hay nada preparado, hay que revisar el flujo de trabajo local de Git. Si se rechaza un envío porque la rama remota ha cambiado, el desarrollador debe integrar el historial remoto. Si una solicitud de cambios no se puede integrar porque falló una comprobación obligatoria, corresponde revisar el estado de la revisión o de la automatización en GitHub. Esta distinción evita un error de soporte frecuente: buscar en la configuración de GitHub una solución para un problema de confirmación local o suponer que un comando de Git creó una revisión en línea.

## Cómo funciona en la práctica

El desarrollador nuevo ha hecho y confirmado una pequeña corrección. La persona responsable del equipo le pide que compruebe el estado local y la rama, y luego la comparta con el remoto correcto. Una secuencia típica de comandos es:

```text
git status
git branch --show-current
git remote -v
git push --set-upstream origin fix/inventory-label
```

El primer comando informa sobre los cambios locales y el estado de la rama. El siguiente confirma el nombre de la rama actual. La lista de remotos ayuda a verificar que `origin` apunte al repositorio de GitHub previsto y no a una bifurcación o un proyecto no relacionado. El envío publica la rama y establece su relación de seguimiento ascendente. Después, el desarrollador puede abrir una solicitud de cambios en GitHub para comparar la rama propuesta con la rama de destino y solicitar una revisión.

Si la confirmación ya está en la rama remota, quizá el problema sea simplemente que la persona revisora está consultando otra rama o repositorio. Si se rechazó el envío porque el remoto contiene trabajo nuevo, el desarrollador debe inspeccionar e integrar esos cambios conforme al procedimiento del equipo y luego volver a enviar. Evite forzar el envío sobre trabajo compartido, salvo que la política del repositorio y los colaboradores lo permitan explícitamente.

La persona responsable del equipo puede explicar el resultado con claridad: Git creó la confirmación local y administra su historial. El envío usó Git para transferir esa confirmación a GitHub. Ahora GitHub aloja la rama y proporciona la interfaz de solicitud de cambios usada para la revisión. La rama solo se puede integrar después de completar las comprobaciones y aprobaciones acordadas; la implementación es un paso posterior, controlado por el proceso de publicación del equipo.

:::predict Una colega puede ver un commit nuevo en su portátil aunque no esté conectada. El repository compartido aún muestra la revisión anterior. ¿Dónde se registró el cambio y qué debe comprobar antes de pedir revisión?
Git registró el commit localmente. Cuando vuelva a conectarse, debe comprobar el remote y la rama previstos, publicar la rama y verificar el commit en GitHub antes de pedir que lo revisen.
:::

```oca-lab
{
  "id": "ghf-002-review",
  "type": "branch",
  "title": "Seguir una revisión ausente",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El historial local contiene un commit de documentación. El equipo no lo encuentra en la rama remota. ¿Qué debe comprobar primero la autora?",
      "choices": [
        {
          "label": "Compara la rama local y su destino con la rama que el equipo está viendo.",
          "verdict": "best",
          "outcome": "La autora puede identificar un cambio aún no publicado o dirigido a otra rama.",
          "explain": "Un commit local de Git no demuestra que haya avanzado la rama compartida.",
          "next": "second"
        },
        {
          "label": "Pide a alguien del equipo que vuelva a crear el cambio en un comentario de issue.",
          "verdict": "avoid",
          "outcome": "El historial del repository sigue sin incluir la revisión.",
          "explain": "Una issue puede describir el trabajo, pero no publicar un commit existente."
        }
      ]
    },
    "second": {
      "prompt": "La autora publica la rama correcta. Quien mantiene el proyecto ya puede ver el commit y quiere una conversación asociada a los cambios propuestos. ¿Qué acción corresponde?",
      "choices": [
        {
          "label": "Envía solo el mensaje del commit por chat.",
          "verdict": "avoid",
          "outcome": "Quien revisa no tiene una comparación compartida en el repository.",
          "explain": "Un mensaje puede llamar la atención sobre un cambio sin crear la revisión solicitada."
        },
        {
          "label": "Abre una pull request contra la rama base prevista.",
          "verdict": "best",
          "outcome": "Quienes revisan pueden inspeccionar las diferencias y comentarlas.",
          "explain": "La pull request conecta los cambios de la rama propuesta con su revisión."
        }
      ]
    }
  }
}
```

:::warning Errores frecuentes
- **Usar «Git» y «GitHub» como sinónimos.** Nombre con precisión la acción de control de versiones local o la función de la plataforma de alojamiento.
- **Suponer que una confirmación local está en línea.** Compruebe el estado del envío y la rama remota antes de decirle a una persona revisora que el trabajo está listo.
- **Suponer que GitHub es propietario de todos los repositorios de Git.** Git se puede usar con otros servicios de alojamiento o sin un servicio alojado.
- **Suponer que GitHub aprueba o implementa código automáticamente.** Los requisitos de revisión y la automatización de la implementación deben configurarse.
- **Enviar cambios a un remoto sin verificar.** Confirme la URL del repositorio y la rama antes de publicar el trabajo.
:::

:::exam-lens Enfoque del examen
- Indique que Git registra y combina cambios del proyecto como software de control de versiones.
- Indique que GitHub aloja repositorios de Git y añade herramientas para la colaboración y los proyectos.
- Distinga una confirmación local de un envío y de una solicitud de cambios de GitHub.
:::

## Resumen

- Git es software distribuido de control de versiones, no un servicio de alojamiento.
- Git se puede usar sin GitHub y GitHub puede alojar repositorios de Git compartidos.
- Una confirmación local registra una instantánea en el historial local.
- Un envío comparte confirmaciones con un repositorio remoto alojado en GitHub o en otro servicio.
- Las incidencias, las solicitudes de cambios, las páginas de revisión y las herramientas para proyectos son funciones de la plataforma que complementan los flujos de trabajo de Git.
