---
id: ghf-l-010
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.3
lang: es
title: Gestionar archivos del repositorio mediante un cambio revisado
summary: Creación y revisión de cambios en archivos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/working-with-files/managing-files/creating-new-files
  title: Creating new files (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can create new files directly on GitHub in any repository you have write access to
- url: https://docs.github.com/en/repositories/working-with-files/managing-files/adding-a-file-to-a-repository
  title: Adding a file to a repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can upload and commit an existing file to a repository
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
Un equipo regional de operaciones mantiene un repositorio para la configuración de sitios. El propietario de un servicio solicita un nuevo runbook y una pequeña corrección a un archivo de contactos existente antes de una ventana de mantenimiento programada. Varios operadores pueden escribir en el repositorio, pero la rama predeterminada está protegida y los revisores necesitan un registro claro de lo que cambió.
:::

## Lo que necesita saber

### Crear un archivo en el lugar adecuado

El editor web de GitHub puede crear un archivo si tiene acceso de escritura. Navegue hasta el repositorio y la carpeta prevista, use **Add file** y luego **Create new file**. Introduzca un nombre de archivo, incluida su extensión. Una barra en el nombre crea una ruta de directorios anidados. Obtenga una vista previa del contenido renderizado antes de proponer el cambio. El archivo no resulta útil solo por existir; su nombre, ubicación y relación con la documentación cercana deben facilitar su localización.

Si no tiene acceso de escritura, GitHub puede bifurcar el proyecto en su cuenta personal y ayudarle a enviar una solicitud de incorporación de cambios. Este comportamiento permite contribuir sin conceder acceso directo al repositorio de origen. Los conjuntos de reglas del repositorio también pueden bloquear un cambio propuesto, por lo que un error al crear un archivo puede deberse a una política y no a un editor defectuoso. No eluda la restricción publicando una copia en otro lugar. Pregunte a un administrador del repositorio cuál es la vía de contribución aprobada.

### Cargar un archivo existente

Use el flujo de carga cuando el archivo de origen ya exista en su estación de trabajo. La interfaz de navegador de GitHub admite hasta 100 archivos a la vez y limita cada archivo cargado desde el navegador a 25 MiB. La carga mediante la línea de comandos de Git admite archivos de hasta 100 MiB cada uno; los archivos más grandes requieren Git Large File Storage. Estos son límites del servicio, no tamaños de archivo recomendados. Un archivo generado de 20 MiB puede caber técnicamente en el límite del navegador, pero aun así ser un cambio deficiente para el repositorio si corresponde almacenarlo en un sistema de artefactos.

La carga desde el navegador no aplica el comportamiento de `.gitattributes`, como la conversión automática de finales de línea. Si el repositorio depende de esas reglas, use Git para que los atributos se apliquen durante el flujo normal de clonación y confirmación. Considere también si el archivo es código fuente, salida generada, un artefacto o un secreto. Nunca incluya credenciales ni tokens personales en un repositorio. La protección de inserción puede bloquear secretos compatibles en el navegador, pero ese es un control de seguridad, no un motivo para cargar material sensible y comprobar si se acepta.

### Hacer que un cambio sea revisable

Una confirmación registra un cambio en el historial del repositorio. Para una rama predeterminada protegida, proponga los cambios en una rama nueva y abra una solicitud de incorporación de cambios. Incluya un mensaje de confirmación breve que describa el trabajo y use la solicitud de incorporación de cambios para explicar el motivo operativo, los archivos afectados y la validación realizada. Un revisor debe poder relacionar la solicitud con el ticket y decidir si el cambio es seguro.

La vista previa es importante para Markdown, imágenes y documentos estructurados. Un archivo puede ser sintácticamente válido y, aun así, resultar engañoso al renderizarse. Revise los encabezados, enlaces, tablas, bloques de código y rutas relativas. En el caso de la configuración, revise el diff real y valídelo con el analizador o la herramienta pertinente antes de solicitar aprobación. No describa un archivo como probado si solo inspeccionó su vista previa renderizada.

### Elegir un método que preserve el comportamiento del repositorio

| Método | Uso más adecuado | Control que debe recordar |
|---|---|---|
| Editor web de GitHub | Un pequeño cambio de texto o un nuevo archivo Markdown | Vista previa, elección de rama y política de revisión |
| Carga desde el navegador | Unos pocos archivos existentes que no dependan de atributos de Git | 25 MiB por archivo y comportamiento de finales de línea |
| Línea de comandos de Git | Cambios repetibles, reglas de atributos y archivos más grandes | Inspeccione el diff y prepare solo las rutas previstas |
| Git LFS | Activos grandes sujetos a seguimiento que superan los límites normales de archivos | Confirme la política de LFS y el acceso del repositorio |

Un repositorio puede usar plantillas y automatización para facilitar la incorporación de los archivos esperados. Siga esas convenciones en lugar de inventar una nueva estructura de directorios para una sola solicitud. El propietario del archivo o la guía de contribución puede especificar requisitos de nomenclatura, metadatos o validación.

## Cómo funciona en la práctica

El ticket de operaciones solicita `runbooks/edge-cache-restart.md` y una corrección de `contacts/region-west.yaml`. Primero, el operador confirma el repositorio de destino y consulta sus instrucciones de contribución. La rama predeterminada está protegida, así que el operador crea una rama de trabajo en lugar de confirmar directamente en ella.

Para el runbook, el operador selecciona **Add file** y luego **Create new file**, introduce `runbooks/edge-cache-restart.md` y redacta el procedimiento con requisitos previos, impacto, reversión y verificación. La barra crea la ruta anidada cuando es necesario. El operador obtiene una vista previa de Markdown y comprueba que todos los comandos estén claramente identificados y sean seguros para el equipo host previsto. Para la corrección de YAML, el operador usa la copia de trabajo local porque los `.gitattributes` del repositorio normalizan los finales de línea y hay disponible un validador de YAML.

La revisión local comprueba solo los archivos solicitados:

```text
git status --short
git diff --check
git diff -- runbooks/edge-cache-restart.md contacts/region-west.yaml
```

El operador valida el YAML con el comando documentado del proyecto y luego confirma los dos archivos con un mensaje como `Document edge cache restart`. En la solicitud de incorporación de cambios, la descripción incluye un enlace al ticket, indica la ventana de mantenimiento prevista y registra el resultado de la validación. Un revisor confirma la rama de destino, las rutas de los archivos, el contenido y las comprobaciones de política antes de aprobar. Después de la fusión, el solicitante verifica que el runbook aparezca en el repositorio y que el valor del contacto coincida con el registro aprobado.

Esta secuencia evita un error común: considerar que una carga de archivo exitosa equivale a completar el trabajo. El cambio está completo cuando el contenido previsto está en la rama revisada, se superan los controles del repositorio y el propietario operativo confirma el resultado. Si la interfaz rechaza una escritura, determine si el rechazo se debe al acceso, a la protección de ramas o a un conjunto de reglas. No copie el archivo en un repositorio personal sin seguimiento como sustituto.

### Aplicar el mismo razonamiento a otros cambios

Para corregir una línea del README, puede bastar el editor del navegador. Para un lote de archivos generados, una rama local ofrece un mejor control del diff y una validación repetible. Para un artefacto binario de lanzamiento, use la política de artefactos o LFS del proyecto en lugar de tratar el repositorio de código fuente como almacenamiento de uso general. Seleccione el flujo de trabajo según el comportamiento del repositorio que deba preservarse, no solo según qué botón sea más rápido.

:::predict Una pull request para corregir un comando de configuración también sustituye seis capturas de pantalla de un rediseño no relacionado. ¿Cómo puede facilitar la revisión la persona autora?
Separa el trabajo de capturas de la corrección del comando. Comprueba la lista de archivos y el diff resultantes y pide a quien revisa que verifique el comando en el directorio documentado.
:::

```oca-lab
{
  "id": "ghf-010-review",
  "type": "branch",
  "title": "Revisar una corrección de configuración",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una persona de soporte tiene una guía actualizada en un portátil. El repository requiere revisión. ¿Cómo debe proponer el cambio?",
      "choices": [
        {
          "label": "Coloca la guía en la ruta prevista de una rama y abre una pull request.",
          "verdict": "best",
          "outcome": "Quienes revisan pueden inspeccionar la revisión propuesta.",
          "explain": "La rama mantiene el cambio separado hasta terminar el proceso de revisión.",
          "next": "second"
        },
        {
          "label": "Carga una segunda copia junto a la guía actual y deja enlazadas ambas.",
          "verdict": "avoid",
          "outcome": "Quienes leen encuentran dos procedimientos de configuración en conflicto.",
          "explain": "Un segundo archivo no aclara qué versión debe sustituir las instrucciones anteriores."
        }
      ]
    },
    "second": {
      "prompt": "El cambio propuesto muestra una guía eliminada y un archivo nuevo en otro directorio. El equipo de soporte espera que siga funcionando el enlace original. ¿Qué debe pedir quien revisa?",
      "choices": [
        {
          "label": "Aprueba basándose solo en el nuevo nombre de archivo.",
          "verdict": "avoid",
          "outcome": "No se ha probado el punto de entrada antiguo.",
          "explain": "El nombre de archivo no confirma que se resuelvan las referencias existentes."
        },
        {
          "label": "Comprueba la ruta prevista y prueba los enlaces existentes antes de integrar.",
          "verdict": "best",
          "outcome": "La revisión cubre cómo llegan las personas lectoras a la guía.",
          "explain": "Mover el archivo puede romper referencias entrantes aunque el comando sea correcto."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Editar directamente la rama predeterminada.** Use la rama aprobada y la vía de solicitud de incorporación de cambios cuando la protección exija revisión.
- **Suponer que la carga desde el navegador aplica los atributos de Git.** Use un flujo de trabajo local con Git cuando importen los finales de línea o los filtros.
- **Tratar un límite de tamaño como una recomendación de diseño.** Almacene los productos de compilación grandes en el sistema de artefactos aprobado.
- **Cargar un secreto porque existe la protección de inserción.** Mantenga los secretos fuera del control de código fuente y use el almacén de secretos aprobado.
- **Ignorar las convenciones del repositorio.** Consulte las directrices de contribución, la nomenclatura y la validación antes de añadir una ruta nueva.
:::

:::exam-lens Enfoque del examen
- Elija entre crear un archivo en la interfaz web, cargar un archivo existente y usar Git.
- Reconozca cómo afectan el acceso, la protección de ramas y los conjuntos de reglas a los cambios en archivos.
- Identifique los límites de tamaño de carga del navegador y de la línea de comandos.
- Explique por qué el historial del repositorio y la revisión mediante solicitudes de incorporación de cambios permiten una colaboración controlada.
:::

## Resumen

- GitHub admite la creación de archivos en el navegador y la carga de archivos existentes.
- Una barra en un nombre de archivo nuevo crea una ruta anidada.
- Las cargas desde el navegador tienen un comportamiento de tamaño y de `.gitattributes` diferente al de Git.
- Los cambios en ramas protegidas deben seguir el proceso de revisión del repositorio.
- Valide el contenido e inspeccione el diff antes de solicitar aprobación.
