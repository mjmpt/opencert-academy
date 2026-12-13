---
exam: github-foundations
lang: es
id: ghf-l-002
title: Distinguir Git de GitHub en un flujo de trabajo de equipo
summary: Identifique Git como software de control de versiones y GitHub como una plataforma alojada que añade colaboración
  en repositorios y herramientas para proyectos.
---

## Escenario

Un equipo de software mantiene una herramienta interna de inventario que usa el personal del almacén. Un desarrollador nuevo dice: «Confirmé la corrección en GitHub», pero la confirmación solo existe en la computadora portátil del desarrollador y el resto del equipo no puede verla. La persona responsable del equipo debe aclarar qué parte del flujo de trabajo gestiona Git y cuál depende de GitHub.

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

## Errores frecuentes

- **Usar «Git» y «GitHub» como sinónimos.** Nombre con precisión la acción de control de versiones local o la función de la plataforma de alojamiento.
- **Suponer que una confirmación local está en línea.** Compruebe el estado del envío y la rama remota antes de decirle a una persona revisora que el trabajo está listo.
- **Suponer que GitHub es propietario de todos los repositorios de Git.** Git se puede usar con otros servicios de alojamiento o sin un servicio alojado.
- **Suponer que GitHub aprueba o implementa código automáticamente.** Los requisitos de revisión y la automatización de la implementación deben configurarse.
- **Enviar cambios a un remoto sin verificar.** Confirme la URL del repositorio y la rama antes de publicar el trabajo.

## Enfoque del examen

- Indique que Git registra y combina cambios del proyecto como software de control de versiones.
- Indique que GitHub aloja repositorios de Git y añade herramientas para la colaboración y los proyectos.
- Distinga una confirmación local de un envío y de una solicitud de cambios de GitHub.

## Resumen

- Git es software distribuido de control de versiones, no un servicio de alojamiento.
- Git se puede usar sin GitHub y GitHub puede alojar repositorios de Git compartidos.
- Una confirmación local registra una instantánea en el historial local.
- Un envío comparte confirmaciones con un repositorio remoto alojado en GitHub o en otro servicio.
- Las incidencias, las solicitudes de cambios, las páginas de revisión y las herramientas para proyectos son funciones de la plataforma que complementan los flujos de trabajo de Git.
