---
id: ghf-l-003
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.3
lang: es
title: Leer repositorios, confirmaciones y ramas como partes de Git
summary: Explique cómo un repositorio contiene el historial del proyecto, las confirmaciones registran instantáneas y las ramas proporcionan líneas
  de desarrollo independientes.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The file history appears as snapshots in time called commits
  - The commits can be organized into multiple lines of development called branches
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A repository contains all of your code, your files, and each file's revision history
  - parallel version of your code that is contained within the repository
- url: https://docs.github.com/en/pull-requests/reference/branches
  title: Branches (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Branches let you develop features, fix bugs, or safely experiment with new ideas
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
El equipo web de una biblioteca pública está preparando una nueva página de búsqueda del catálogo mientras mantiene el sitio actual. Un miembro del personal ve el término `main` y supone que se refiere a todo el proyecto; otra persona llama rama a cada cambio guardado. El coordinador de lanzamientos necesita que todos comprendan el repositorio en su conjunto, las confirmaciones como instantáneas registradas y las ramas como líneas independientes para el trabajo propuesto.
:::

## Lo que necesita saber

### Repositorio: archivos del proyecto y su historial

Un repositorio de Git es el contenedor del proyecto que incluye archivos con seguimiento y su historial de revisiones. Los archivos pueden incluir código de la aplicación, documentación, pruebas y configuración. Un repositorio puede estar en el equipo de un desarrollador y también puede tener una copia remota alojada en GitHub. Un clon es una copia local de los datos y el historial de un repositorio, por lo que un desarrollador puede inspeccionar confirmaciones anteriores y trabajar sin editar directamente la copia alojada.

En GitHub, un repositorio también es la unidad donde los colaboradores consultan los archivos del proyecto y usan funciones de la plataforma, como las incidencias y las solicitudes de incorporación de cambios. La visibilidad y los permisos del repositorio determinan quién puede acceder a él. Esas propiedades de la plataforma no cambian el significado básico de Git: el repositorio contiene el contenido del proyecto y su historial registrado. No confunda un repositorio con una organización, que puede tener muchos repositorios, ni con una rama, que es una línea de desarrollo dentro de un repositorio.

### Confirmación: una instantánea registrada

Una confirmación registra una instantánea de los cambios preparados del proyecto en el historial del repositorio. Tiene un identificador y metadatos, incluido un mensaje que debe explicar el propósito del cambio. Las confirmaciones están conectadas en el historial, por lo que un equipo puede comparar un punto con otro y comprender cómo evolucionó el proyecto. Una confirmación puede incluir un cambio en un archivo o en varios archivos relacionados.

El área de preparación permite al autor elegir qué modificaciones contendrá la siguiente confirmación. Si un desarrollador editó la página del catálogo y un archivo de implementación que no está relacionado, puede preparar solo los archivos previstos. Revisar las diferencias preparadas antes de confirmar ayuda a que cada instantánea sea comprensible. La confirmación no incluye automáticamente todos los archivos del directorio de trabajo ni significa que el cambio se haya incorporado a la rama predeterminada.

### Rama: una línea de desarrollo móvil

Una rama proporciona una línea de desarrollo independiente en el repositorio. Los equipos suelen crear una rama a partir de una rama predeterminada para desarrollar una función o corrección sin cambiar de inmediato esa rama predeterminada. Las confirmaciones realizadas en la rama de trabajo amplían su historial. Luego, una solicitud de incorporación de cambios puede comparar esa rama con una rama base y presentar los cambios propuestos para su revisión.

Las ramas no son repositorios independientes. Comparten el historial del repositorio y pueden divergir a medida que se añaden confirmaciones. Cuando se acepta el trabajo, una fusión combina los cambios en otra rama. Un nombre de rama como `feature/catalog-search` es una etiqueta para una línea de desarrollo, no una copia permanente de cada archivo. La rama predeterminada es la rama principal del repositorio en GitHub y suele servir como base para el nuevo trabajo, pero el repositorio puede configurar otro nombre o establecer otra rama predeterminada.

| Concepto | Qué agrupa o registra | Ejemplo en el proyecto del catálogo |
|---|---|---|
| Repositorio | Archivos del proyecto e historial de revisiones | El proyecto completo del sitio web del catálogo |
| Confirmación | Una instantánea registrada de los cambios preparados | Añadir un campo de búsqueda y su prueba |
| Rama | Una línea independiente donde pueden acumularse confirmaciones | `feature/catalog-search` |
| Solicitud de incorporación de cambios | Una propuesta de GitHub para fusionar cambios de una rama | Revisar la función de búsqueda antes de fusionarla |

### Cómo se relacionan los tres conceptos

Considere el repositorio como el proyecto y su cronología registrada. Una confirmación es un punto de esa cronología. Una rama es una ruta con nombre a través de las confirmaciones donde puede avanzar el nuevo trabajo. Varias ramas pueden hacer referencia a algunas de las mismas confirmaciones anteriores y luego incorporar distintas confirmaciones posteriores. La rama no duplica todo el repositorio en otra ubicación; identifica una línea del historial.

Esta relación explica por qué una confirmación y una rama no son intercambiables. Una rama puede contener muchas confirmaciones. Una confirmación puede estar presente en más de una rama después de una fusión. El repositorio puede tener varias ramas, y cada rama apunta a una confirmación específica como su extremo actual. Cambiar archivos solo en el directorio de trabajo no crea una confirmación ni actualiza el historial registrado de una rama.

## Cómo funciona en la práctica

El coordinador pide a un desarrollador que cree una rama de función, realice una edición concreta y la registre antes de abrir una solicitud de incorporación de cambios. El desarrollador comienza en un clon local y comprueba la rama actual. Luego, crea una rama nueva y cambia a ella, edita la página de búsqueda, inspecciona el cambio, lo prepara y lo confirma:

```text
git status
git switch -c feature/catalog-search
git diff
git add src/catalog.html tests/catalog-search.test.js
git diff --staged
git commit -m "add catalog search field"
```

La nueva rama comienza en la confirmación de la rama actual. Las ediciones permanecen en el directorio de trabajo hasta que se preparan y confirman. Después de la confirmación, la rama apunta a una nueva instantánea que incluye los archivos seleccionados. El repositorio ahora tiene la nueva confirmación en su historial local, mientras que la rama predeterminada permanece sin cambios.

Después de compartir la rama en GitHub, el desarrollador abre una solicitud de incorporación de cambios cuya base es la rama predeterminada. Los revisores inspeccionan los archivos modificados, analizan la implementación y comprueban los resultados de las pruebas. La solicitud de incorporación de cambios compara la rama propuesta con la rama base. Una vez que el equipo la acepta, la fusión incorpora la función a la línea base. El método concreto de fusión puede variar según la política del repositorio, pero el objetivo conceptual es integrar los cambios aprobados.

Si es necesario pausar el trabajo, la rama conserva sus propias confirmaciones mientras continúan otros cambios en la rama predeterminada. Antes de fusionar, puede que el desarrollador tenga que incorporar actualizaciones de la rama base y resolver conflictos. Se produce un conflicto cuando Git no puede combinar automáticamente las ediciones, por ejemplo, cuando dos cambios modifican las mismas líneas de maneras incompatibles. Una persona debe revisar el resultado previsto, ejecutar las comprobaciones pertinentes y confirmar la resolución. Nunca resuelva un conflicto aceptando a ciegas uno de los lados sin comprender el impacto.

El coordinador puede responder con precisión a las preguntas terminológicas originales: `main` es la rama predeterminada configurada, no todo el repositorio. Cada confirmación es una instantánea registrada, y una rama es una línea de desarrollo que contiene confirmaciones. El repositorio abarca los archivos del proyecto y su historial.

:::predict Dos ramas apuntaban inicialmente al mismo commit. Una diseñadora crea un commit con una imagen nueva en una rama. ¿La verá automáticamente en los archivos de su rama otra persona que sigue en la rama sin cambios?
No. El commit nuevo avanza la rama usada para el trabajo. Compara los extremos de ambas ramas para encontrar la imagen y revisa el cambio antes de incorporarlo a la otra rama.
:::

:::warning Errores comunes
- **Llamar a una rama un repositorio independiente.** Una rama es una línea de desarrollo dentro de un repositorio.
- **Llamar a una confirmación una edición del directorio de trabajo.** Las ediciones sin confirmar aún no se han registrado en el historial.
- **Suponer que el nombre de la rama predeterminada es universal.** GitHub usa `main` de forma predeterminada en los repositorios nuevos, pero los administradores pueden configurar los nombres de las ramas.
- **Tratar una solicitud de incorporación de cambios como una confirmación.** Una solicitud de incorporación de cambios es una propuesta de GitHub que compara ramas y permite revisarlas.
- **Preparar todo sin inspeccionarlo.** Revise los archivos preparados y las diferencias para que una confirmación incluya el trabajo previsto.
:::

:::exam-lens Enfoque del examen
- Identifique un repositorio como los archivos del proyecto y su historial de revisiones.
- Identifique una confirmación como una instantánea registrada en el historial.
- Identifique una rama como una línea de desarrollo independiente dentro de un repositorio.
- Explique cómo una solicitud de incorporación de cambios utiliza ramas para proponer cambios para su revisión.
:::

## Resumen

- Un repositorio agrupa los archivos del proyecto y el historial registrado.
- Una confirmación registra una instantánea de los cambios preparados.
- Una rama proporciona una línea donde pueden desarrollarse nuevas confirmaciones por separado.
- Varias ramas pueden compartir el historial anterior y fusionarse más adelante.
- Las solicitudes de incorporación de cambios de GitHub comparan una rama propuesta con una rama base para facilitar el análisis y la revisión.
