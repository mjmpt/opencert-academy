---
id: ghactions-l-036
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-4
lang: es
title: Limitar los permisos del token del flujo de trabajo al trabajo
summary: Comprenda el GITHUB_TOKEN de cada ejecución, conceda solo los permisos necesarios para el repositorio y elija una GitHub App o un PAT
  cuando su autoridad sea insuficiente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/authenticate-with-github_token
  title: Use GITHUB_TOKEN for authentication in workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use the permissions key in your workflow file to modify permissions for the GITHUB_TOKEN
  - minimum required permissions
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - permissions
  - The permissions are then adjusted based on any configuration within the workflow file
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
Un repositorio de documentación tiene un flujo de trabajo que comprueba enlaces y otro que etiqueta incidencias enviadas mediante un formulario de soporte. El comprobador de enlaces solo necesita acceso al contenido del repositorio, mientras que el trabajo de etiquetado debe poder escribir en las incidencias. El equipo de seguridad descubre que ambos trabajos heredan un amplio acceso al token y solicita una explicación clara del `GITHUB_TOKEN` integrado, su ciclo de vida y un diseño de permisos con privilegios mínimos.
:::

## Lo que necesita saber

### Función y duración del token

`GITHUB_TOKEN` es un token de acceso de instalación de GitHub App que se pone a disposición de un trabajo del flujo de trabajo para interactuar con GitHub. GitHub crea un token para la ejecución del flujo de trabajo, y sus permisos se pueden configurar mediante la clave `permissions` del flujo de trabajo. No es una credencial permanente que deba guardarse en archivos del repositorio ni copiarse entre ejecuciones. Trátelo como información confidencial mientras se ejecuta el trabajo. No lo imprima, no lo incluya en un artefacto ni lo utilice para un servicio no relacionado.

El token representa a la aplicación GitHub Actions en el contexto del repositorio, con los permisos permitidos por la política del repositorio o de la organización y el alcance solicitado por el flujo de trabajo. Esto difiere de un token de acceso personal (PAT), que es una credencial asociada a una cuenta de usuario y cuyo acceso depende de los permisos concedidos a ese usuario y del alcance configurado para el token. Un PAT puede durar más que una ejecución individual del flujo de trabajo y proporcionar acceso más allá de un solo repositorio. A veces se necesita un PAT para una operación admitida que `GITHUB_TOKEN` no puede realizar, pero crea un ciclo de vida de credenciales que debe administrarse y no debería ser la alternativa predeterminada.

### Permisos en el ámbito del flujo de trabajo y del trabajo

Utilice `permissions` para definir el acceso. En el ámbito del flujo de trabajo, establece una base para los trabajos. Un mapa en el ámbito del trabajo puede conceder a un trabajo determinado el acceso que necesita. Cuando especifica permisos, cualquier permiso que no aparezca en la lista se establece en `none`. Esto facilita auditar una lista breve y explícita frente a un conjunto amplio implícito. Entre las áreas de permisos habituales se incluyen `contents`, `issues`, `pull-requests`, `checks` y `packages`, cada una con acceso de lectura o escritura cuando sea compatible.

Por ejemplo, consultar el código del repositorio generalmente requiere `contents: read`. Crear una etiqueta de incidencia requiere `issues: write`. Un trabajo no debería recibir `contents: write` solo porque utiliza el token, y conceder `write-all` oculta qué capacidades necesita realmente. Un mínimo para todo el flujo de trabajo puede servir como valor predeterminado seguro, y se puede conceder acceso adicional a un trabajo específico solo para la operación que realiza. La configuración de la organización o del repositorio puede imponer restricciones adicionales; un flujo de trabajo no puede conceder autoridad que la política deniegue.

Una acción puede acceder al token mediante el contexto `github.token`, aunque el flujo de trabajo no se lo pase explícitamente como entrada. Por lo tanto, revisar únicamente los campos visibles de `with: token` no es suficiente. Tenga en cuenta todas las acciones y los scripts que se ejecutan en el trabajo, ya que pueden tener acceso al token del trabajo. Mantenga el código de terceros que no sea de confianza fuera de los trabajos con permiso de escritura, y fije y revise las acciones de acuerdo con la política de cadena de suministro del repositorio.

### Elegir entre GITHUB_TOKEN y un PAT

Prefiera `GITHUB_TOKEN` para operaciones en el repositorio actual cuando sus permisos cubran la tarea. Su alcance en el ámbito del trabajo y su integración con el flujo de trabajo reducen la necesidad de crear y rotar una credencial almacenada manualmente. Utilice un token de instalación de GitHub App o un PAT solo cuando una operación específica requerida o un diseño entre repositorios exija un acceso más amplio que el token integrado no pueda proporcionar. Conceda a esa credencial únicamente los repositorios y permisos necesarios, guárdela como secreto y planifique su rotación y revocación.

Un PAT no es simplemente una versión más potente de `GITHUB_TOKEN`. Es una credencial distinta, con otro propietario, duración y modelo de permisos. Un PAT puede tener autoridad vinculada a un usuario y seguir siendo válido fuera de la ejecución, por lo que su divulgación accidental puede tener un impacto más amplio. Si un flujo de trabajo requiere acceso a otro repositorio, evalúe un token de instalación de GitHub App o un PAT de alcance limitado y granular, según la política de la organización. No amplíe los permisos de todos los trabajos del flujo de trabajo para dar cabida a una sola integración.

## Cómo funciona en la práctica

El comprobador de documentación lee archivos con seguimiento. El etiquetador lee los metadatos del repositorio y actualiza una incidencia. El equipo concede acceso de solo lectura al contenido en el ámbito del flujo de trabajo y luego concede acceso de escritura a incidencias únicamente al trabajo de etiquetado. El token se pasa a GitHub CLI mediante una variable de entorno, lo que evita incrustar el valor secreto en el texto del comando.

```yaml
name: Repository maintenance
on:
  workflow_dispatch:
permissions:
  contents: read
jobs:
  check-docs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/check-links.sh
  label-issue:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      issues: write
    steps:
      - name: Add support label
        env:
          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: gh issue edit 42 --add-label triaged
```

Los permisos del flujo de trabajo hacen que el acceso predeterminado al contenido sea de solo lectura. El mapa explícito del segundo trabajo contiene la autoridad adicional de `issues: write` que necesita; los permisos omitidos no están disponibles para ese trabajo. En un flujo de trabajo de producción, el número de incidencia debería provenir de una entrada del evento validada, en lugar de ser un ejemplo fijo. El ejemplo utiliza un número fijo para que la decisión sobre los permisos quede clara. GitHub CLI utiliza la variable de entorno `GH_TOKEN`, mientras que el valor secreto no se escribe en el cuerpo del script.

La revisión parte de la operación y razona hacia atrás. El comprobador necesita el contenido del repositorio y no tiene motivos para crear una versión. El etiquetador necesita acceso de escritura a las incidencias, pero no necesita modificar el contenido del repositorio. A continuación, el equipo verifica la política del repositorio y de la organización, e inspecciona las acciones que ejecuta cada trabajo. Si una función posterior necesita publicar un paquete, añada el permiso del paquete solo al trabajo de publicación. No cambie el valor predeterminado para los trabajos no relacionados.

Si una solicitud no se puede realizar con el token integrado, documente qué operación de la API o qué límite entre repositorios causa esa carencia. A continuación, elija una GitHub App o un PAT aprobado, limite el acceso a repositorios y permisos, guárdelo en un almacén de secretos y documente quién lo rota. Si se filtra una credencial, revóquela o rótela de inmediato e inspeccione los registros y artefactos del flujo de trabajo. Incluso un token integrado de corta duración requiere un manejo cuidadoso durante su ejecución.

### Comparación de credenciales

| Credencial | Identidad y alcance | Uso habitual |
|---|---|---|
| `GITHUB_TOKEN` | Token de la aplicación GitHub Actions para el contexto del repositorio del flujo de trabajo, con permisos configurados para el trabajo | Operaciones habituales en el repositorio del flujo de trabajo |
| Token de instalación de GitHub App | Identidad de la aplicación con límites de instalación y permisos | Automatización administrada que requiere repositorios o integraciones seleccionados |
| Token de acceso personal | Credencial vinculada a un usuario con acceso configurado a la cuenta o a los repositorios | Una operación específica para la que las alternativas aprobadas no sean adecuadas |

### Diagnóstico práctico: separar la autoridad del token de los dos jobs

El comprobador de enlaces y quien etiqueta issues comparten workflow, pero eso no significa que necesiten los mismos permisos de token. El comprobador lee archivos rastreados y puede usar el permiso base de lectura de contents del workflow. Quien etiqueta necesita permiso de escritura en issues para añadir su etiqueta; no necesita escritura en contents. Revisa el mapa efectivo tanto a nivel de workflow como de job, porque un mapa de permisos a nivel de job cambia lo que recibe ese job y los permisos omitidos pasan a none.

Inspecciona también el código que se ejecuta en cada job, no solo las entradas visibles del token. Una action puede acceder a github.token aunque el workflow no lo pase mediante with. Si se ejecuta una action no confiable en el job con capacidad de escritura de quien etiqueta, el acceso al token del job forma parte del riesgo. Separa los jobs o mueve la action no confiable a un job de solo lectura antes de ampliar permisos.

:::predict Evidencia: check-docs solo lee archivos rastreados, mientras que label-issue debe añadir una etiqueta a una issue. Actualmente el workflow concede contents: write e issues: write a ambos jobs. ¿Qué cambio de permisos corresponde al trabajo indicado?
Establece como base del workflow permisos de lectura para contents y luego concede issues: write solo a label-issue. El comprobador no necesita permisos de escritura y quien etiqueta no necesita contents: write. Revisa todas las actions del job con permisos de escritura porque pueden acceder a github.token mediante el context.
:::

:::warning Errores habituales
- **Suponer que todos los trabajos necesitan el mismo acceso.** Establezca una base de solo lectura y conceda acceso adicional únicamente al trabajo que realiza una escritura.
- **Utilizar `write-all` para resolver un error de permisos.** Identifique la operación de API que ha fallado y conceda el permiso específico correspondiente.
- **Creer que una acción no puede ver el token si no se le pasa explícitamente.** Las acciones pueden acceder a `github.token`; considere cada acción del trabajo parte del límite de confianza del token.
- **Utilizar un PAT para el trabajo habitual en el mismo repositorio.** Empiece con `GITHUB_TOKEN` y configure el permiso mínimo necesario.
- **Tratar un PAT como si tuviera el alcance de una ejecución.** Tiene su propio ciclo de vida, propietario, alcance y necesidades de revocación.
- **Suponer que el YAML del flujo de trabajo anula la política empresarial.** La configuración de la organización y del repositorio puede restringir los permisos disponibles para las ejecuciones.
:::

:::exam-lens Enfoque del examen
- Explique que `GITHUB_TOKEN` se proporciona para las operaciones del flujo de trabajo y que sus permisos se pueden configurar.
- Identifique los mapas de permisos en el ámbito del flujo de trabajo y del trabajo, incluido el efecto de los permisos omitidos.
- Relacione una operación de API con su permiso mínimo, como `issues: write` para modificar incidencias.
- Distinga el token de la aplicación Actions de un PAT vinculado a un usuario y reconozca el riesgo asociado al ciclo de vida de las credenciales.
- Recuerde que las acciones pueden acceder al token mediante el contexto aunque no tengan una entrada explícita.
:::

## Resumen

- Utilice el `GITHUB_TOKEN` de la ejecución para las operaciones habituales en su repositorio cuando su alcance sea suficiente.
- Establezca permisos explícitos y conceda a los trabajos solo los que requieran sus operaciones.
- Audite todas las acciones de un trabajo, ya que el token puede estar disponible mediante el contexto.
- Un PAT está vinculado a un usuario y se administra por separado; resérvelo para necesidades justificadas.
- Respete las políticas de la organización y del repositorio que restrinjan aún más el acceso al token del flujo de trabajo.
