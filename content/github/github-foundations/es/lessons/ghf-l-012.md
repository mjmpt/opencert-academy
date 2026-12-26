---
id: ghf-l-012
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.5
lang: es
title: Mantenga un repositorio utilizable a medida que cambia
summary: Mantener una superficie de colaboración clara y segura.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
  title: Archiving repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can archive a repository to make it read-only for all users
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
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
Un grupo de ciencia de datos ha terminado un proyecto piloto y se prepara para entregar su repositorio al equipo central de ingeniería. El proyecto aún tiene incidencias abiertas, instrucciones de configuración desactualizadas y una rama que ya no debería recibir cambios. El equipo debe preservar el historial útil, aclarar la titularidad y evitar convertir por error un proyecto activo en uno de solo lectura.
:::

## Lo que necesita saber

### El mantenimiento es una tarea operativa recurrente

El mantenimiento de un repositorio abarca más que eliminar archivos antiguos. Incluye una titularidad clara, información actualizada sobre configuración y soporte, incidencias que permitan actuar, acceso adecuado y una decisión sobre si el desarrollo continúa. Un repositorio que sigue visible pero no tiene un responsable conocido genera incertidumbre para los usuarios. Una revisión de mantenimiento debería identificar un equipo responsable, la rama o versión con soporte y cómo informan los usuarios de los problemas.

Las buenas prácticas de mantenimiento dependen del propósito del repositorio. Un repositorio de plantilla debería tener un alcance claro y contenido inicial que pueda copiarse de forma segura. Un equipo debería revisar los archivos de la plantilla cuando cambien su proceso de compilación o su línea base de seguridad. Un repositorio con configuración reutilizable debería evitar instrucciones obsoletas que fomenten valores predeterminados inseguros. Antes de archivar un proyecto finalizado, actualice su README y descripción, y cierre o resuelva las incidencias y solicitudes de incorporación de cambios cuando corresponda.

### Las plantillas, las bifurcaciones y los repositorios activos son distintos

Un repositorio de plantilla proporciona un punto de partida para crear repositorios nuevos con una estructura conocida. Resulta útil cuando los equipos necesitan un conjunto coherente de carpetas, flujos de trabajo y documentación. Una bifurcación es una copia independiente conectada a un repositorio de origen, que se usa habitualmente para proponer contribuciones o experimentar de forma independiente. Un repositorio activo normal es la ubicación oficial donde sus responsables gestionan el trabajo en curso. Son relaciones distintas y deben elegirse deliberadamente.

Una plantilla no es un mecanismo de sincronización. Los cambios en la plantilla original no actualizan automáticamente los repositorios creados previamente a partir de ella. Una bifurcación tampoco equivale automáticamente a una plantilla: conserva una relación con un proyecto de origen y se utiliza habitualmente en flujos de trabajo de contribución. Documente qué repositorio es responsable de las versiones y qué ubicación recibe los cambios.

### Archive solo cuando se pretenda que sea de solo lectura

Archivar un repositorio lo convierte en uno de solo lectura para todos los usuarios e indica que ya no recibe mantenimiento activo. Una vez archivados, su código, incidencias, solicitudes de incorporación de cambios, etiquetas, hitos, proyectos, wiki, versiones, confirmaciones, etiquetas de versión, ramas, reacciones, alertas de análisis de código, comentarios y permisos pasan a ser de solo lectura. Los colaboradores con acceso solo pueden bifurcar o marcar el proyecto con una estrella. No puede agregar ni quitar colaboradores o equipos mientras el repositorio esté archivado. Para realizar cambios, primero debe desarchivarlo.

Antes de archivar, GitHub recomienda cerrar las incidencias y solicitudes de incorporación de cambios, y actualizar el README y la descripción del repositorio. Esto es tanto una medida de comunicación como una tarea de mantenimiento. Informe a los usuarios si existe un reemplazo, si el software sigue disponible y adónde deben dirigirse los informes de seguridad. Archivar no significa eliminar. Los usuarios aún pueden buscar repositorios, incidencias y solicitudes de incorporación de cambios archivados.

La decisión debería tener en cuenta las obligaciones y dependencias. Si los consumidores aún necesitan versiones o soporte, una transferencia o un modo de mantenimiento pueden ser más adecuados. Si el repositorio contiene una plantilla reutilizable, asegúrese de que los usuarios entiendan su estado antes de archivarlo. Si la decisión es reversible, registre quién puede desarchivarlo y cómo se gestionará una solicitud de cambio.

### Elija la acción que corresponda a la intención

| Necesidad | Enfoque adecuado | Límite importante |
|---|---|---|
| Iniciar un proyecto nuevo con archivos estándar | Usar un repositorio de plantilla | Las copias existentes no se sincronizan |
| Contribuir a un proyecto de origen | Bifurcar y proponer un cambio | La bifurcación es una copia independiente con sus propios cambios |
| Continuar el desarrollo activo | Mantener activo el repositorio oficial | Mantener la titularidad, el acceso y el proceso de revisión |
| Conservar un proyecto finalizado como registro | Archivar después de los avisos y la limpieza | El contenido y la configuración del repositorio pasan a ser de solo lectura |
| Reanudar el trabajo en un archivo | Desarchivar mediante la configuración del repositorio | Confirmar primero la titularidad y el acceso previsto |

## Cómo funciona en la práctica

El grupo de ciencia de datos comprueba primero si el equipo central de ingeniería se hará cargo del mantenimiento del proyecto piloto. El equipo acepta la titularidad e identifica el repositorio como la futura fuente de versiones. Antes de la transferencia, el grupo actualiza el README con la versión con soporte, los pasos de configuración, las limitaciones conocidas y la nueva vía de contacto. Revisa las incidencias y solicitudes de incorporación de cambios abiertas con sus responsables en lugar de cerrarlas sin explicación.

A continuación, el equipo comprueba si el proyecto piloto debería convertirse en una plantilla. Contiene una estructura de proyecto genérica y archivos de flujo de trabajo aprobados, así que ingeniería crea una plantilla independiente con mantenimiento, después de quitar los datos específicos del proyecto y los secretos. Validan que el flujo de trabajo de la plantilla no dé por supuesto que tiene acceso a los entornos del proyecto piloto original. Los proyectos nuevos pueden usar la plantilla, mientras que los proyectos existentes siguen siendo copias independientes que requieren sus propias actualizaciones.

El antiguo repositorio piloto contiene cuadernos experimentales que deberían seguir disponibles para auditorías, pero ya no acepta cambios. El equipo confirma que no haya compromisos de soporte pendientes, actualiza el README y la descripción con la ubicación de reemplazo y el estado, y cierra o transfiere el trabajo pendiente con notas claras. Un administrador navega a **Settings** del repositorio, abre **Danger Zone**, selecciona **Archive this repository**, lee las advertencias, escribe el nombre del repositorio y confirma la acción.

Después del archivado, el equipo comprueba el resultado que ven los usuarios visitando el repositorio como un colaborador normal. El contenido sigue siendo legible, pero no se pueden hacer ediciones. Si más adelante surge una corrección necesaria, un administrador debe desarchivar primero el repositorio, realizar el cambio aprobado y luego decidir si vuelve a archivarlo. El equipo no promete que los colaboradores puedan cambiar los permisos o agregar colaboradores mientras el repositorio siga archivado.

### Mantenga los límites claros después de la transferencia

El equipo central registra cuál es la ubicación oficial y quién se encarga de los informes de seguridad. Revisa periódicamente si la plantilla aún refleja las prácticas actuales de compilación y acceso. Si un panel contiene un enlace al repositorio original, su responsable actualiza el enlace para que apunte al reemplazo. Estos pequeños pasos de seguimiento evitan que los usuarios encuentren un archivo conservado y lo confundan con el proyecto con mantenimiento activo.

En un repositorio activo, el mantenimiento incluye revisar los permisos y las comprobaciones obligatorias cuando cambia la titularidad. Retire el acceso solo mediante el proceso habitual de la organización y conserve el contexto de auditoría necesario. Mantenga las plantillas de incidencias y las instrucciones de contribución alineadas con las expectativas actuales de soporte. Un repositorio puede permitir técnicamente la escritura y aun así tener un mantenimiento deficiente si las solicitudes desaparecen sin clasificación. El objetivo es que el estado y la vía para actuar sean claros.

:::predict Un repository retirado debe seguir disponible como referencia histórica. Un proyecto sucesor ya acepta nuevas contribuciones. ¿Qué debe comprobar quien posee el repository antes de archivarlo?
Confirma que no quede trabajo que requiera escritura, traslada o resuelve las tareas abiertas y dirige a quienes leen al sucesor. Verifica que dejar el original en modo de solo lectura encaje en el plan de retención.
:::

```oca-lab
{
  "id": "ghf-012-review",
  "type": "branch",
  "title": "Retirar un proyecto de forma segura",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La biblioteca antigua recibirá una corrección final la semana que viene. Después el equipo quiere conservar un registro de solo lectura. ¿Cuándo debe archivarla quien la posee?",
      "choices": [
        {
          "label": "Termina y verifica la corrección final antes de archivar.",
          "verdict": "best",
          "outcome": "El cambio previsto aún puede pasar por revisión.",
          "explain": "El archivado deja el repository en solo lectura mientras permanezca archivado.",
          "next": "second"
        },
        {
          "label": "Archívalo ahora y espera que quienes colaboran integren la corrección con normalidad.",
          "verdict": "avoid",
          "outcome": "La integración prevista no puede continuar como se esperaba.",
          "explain": "El modo de solo lectura entra en conflicto con la actualización pendiente."
        }
      ]
    },
    "second": {
      "prompt": "La corrección se publicó. Algunas personas siguen llegando mediante marcadores antiguos. ¿Qué paso de transición les ayuda a encontrar soporte?",
      "choices": [
        {
          "label": "Actualiza el README antiguo con el proyecto sustituto y la vía de soporte antes de archivarlo.",
          "verdict": "best",
          "outcome": "Quienes llegan desde un marcador tienen un destino claro.",
          "explain": "La introducción conservada puede explicar dónde se trasladó el mantenimiento activo."
        },
        {
          "label": "Elimina el proyecto antiguo y confía en que los usuarios encuentren el sustituto.",
          "verdict": "avoid",
          "outcome": "Los enlaces históricos pierden su destino previsto.",
          "explain": "La eliminación contradice el requisito de conservar el registro."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Archivar para ocultar un proyecto sin terminar.** Resuelva la titularidad y comunique el estado antes de convertirlo en uno de solo lectura.
- **Suponer que archivar equivale a eliminar.** Los repositorios archivados siguen apareciendo en las búsquedas y conservan su contenido.
- **Esperar que una plantilla actualice las copias existentes.** Planifique cómo recibirán los consumidores los cambios futuros.
- **Usar una bifurcación como copia oficial con mantenimiento sin decirlo.** Aclare quién es responsable del proyecto de origen y de las versiones.
- **Dejar obsoletas las incidencias y las instrucciones durante la transferencia.** Actualice las indicaciones del repositorio y gestione deliberadamente el trabajo abierto.
:::

:::exam-lens Enfoque del examen
- Diferenciar una plantilla, una bifurcación, un repositorio activo y uno archivado.
- Identificar el efecto del archivado en el contenido, la colaboración y los permisos.
- Reconocer las tareas de comunicación y limpieza recomendadas antes de archivar.
- Elegir acciones de mantenimiento que aclaren la titularidad y el estado a los usuarios.
:::

## Resumen

- El mantenimiento requiere una titularidad clara, instrucciones actualizadas y clasificación de incidencias.
- Las plantillas proporcionan un punto de partida; no sincronizan las copias existentes.
- Las bifurcaciones conservan una relación con un repositorio de origen y permiten trabajo independiente.
- Archivar conserva un repositorio localizable mediante búsquedas y convierte su contenido en uno de solo lectura.
- Actualice la información de estado y soporte antes de cerrar la colaboración activa.
