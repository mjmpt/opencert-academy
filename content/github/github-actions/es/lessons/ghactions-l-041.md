---
id: ghactions-l-041
exam: github-actions
objective_ids:
- gha-secure-9
lang: es
title: Reutilice dependencias de forma segura y conserve evidencia útil del flujo de trabajo
summary: Elija cachés para entradas reutilizables, artefactos para resultados de ejecuciones y ajustes de retención que se adapten a las necesidades
  operativas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - Use artifacts when you want to save files produced by a job
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - An artifact is a file or collection of files produced during a workflow run
  - share that data with another job in the same workflow
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Configuring the retention period for checks, workflow runs, commit statuses, artifacts, and logs in your repository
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
Una empresa de software ejecuta un flujo de trabajo de pruebas en cada solicitud de incorporación de cambios. Cada ejecutor alojado limpio descarga las mismas dependencias de paquetes, mientras que el trabajo de publicación carga una compilación firmada y un informe de pruebas para los auditores. El equipo quiere ejecuciones más rápidas sin que la caché sea una entrada obligatoria, y necesita una regla de retención clara para la evidencia de publicación.
:::

## Lo que necesita saber

### La caché y el artefacto resuelven problemas distintos

Una caché de dependencias reutiliza archivos cuya descarga o regeneración es costosa, como el directorio de descargas de un gestor de paquetes. Puede reducir el tráfico de red y el tiempo transcurrido en ejecuciones posteriores. Es solo una optimización. El flujo de trabajo debe seguir funcionando aunque no haya una caché coincidente, ya que las entradas pueden no estar disponibles, ser desalojadas o quedar invalidadas por un cambio en la clave. Si se produce una ausencia de caché, la compilación debe resolver las dependencias desde el archivo de bloqueo y el registro habituales.

Un artefacto conserva los archivos producidos por una ejecución. Algunos ejemplos habituales son un paquete compilado, resultados de pruebas, capturas de pantalla, registros o un informe de cobertura. Un artefacto puede permanecer después de que termine el trabajo y puede pasar datos de un trabajo a otro. En cambio, una caché proporciona entradas reutilizables para una ejecución posterior. La caché no es un archivo adecuado para el binario exacto de publicación ni para el informe de auditoría, porque está diseñada para reutilizarse y puede reemplazarse o eliminarse.

### Claves, alcance y confianza

La clave de una caché debe cambiar cuando cambien las entradas de dependencias pertinentes. Un patrón habitual calcula el hash de un archivo de bloqueo, de modo que un grafo de dependencias actualizado genere una clave distinta. Una clave amplia puede restaurar archivos obsoletos o incompatibles. Una clave demasiado específica puede producir una ausencia de caché en cada ejecución. Use una clave de restauración solo cuando los datos almacenados en caché anteriormente sigan siendo seguros para reutilizarse y permita que el gestor de paquetes valide su propio contenido. No incluya credenciales, tokens, claves privadas ni otros secretos en una caché. Un flujo de trabajo que puede leer una caché recibe su contenido como entrada, así que trate los archivos restaurados como no confiables y asegúrese de que la compilación los valide o los regenere según sea necesario.

El acceso a la caché tiene reglas de alcance, incluidas restricciones por rama. No otorgue a un flujo de trabajo de solicitud de incorporación de cambios acceso de escritura innecesario a datos de caché compartidos. En particular, permitir que cambios no confiables escriban en una caché que luego consumen flujos de trabajo confiables crea una vía para envenenarla. Limite el acceso de escritura a flujos de trabajo cuyo código y desencadenadores se hayan revisado. La presencia de la caché no debe sustituir la obtención del código fuente revisado ni la validación de los resultados de compilación.

### La retención es una política operativa

Los artefactos y los registros tienen períodos de retención. La configuración del repositorio define un período para los objetos recién creados, sujeto a los límites de la organización o la empresa. Un flujo de trabajo también puede establecer un período de retención más corto para un artefacto individual cuando la acción de carga lo admita. Un cambio en la configuración del repositorio no es retroactivo para los artefactos existentes. Si una auditoría requiere un registro más prolongado, confirme el límite aplicable y conserve el registro requerido mediante un proceso de archivo aprobado, en lugar de suponer que un cambio de configuración prolongará las ejecuciones anteriores.

La retención debe ajustarse a su propósito. Es posible que los resultados de diagnóstico de corta duración solo deban estar disponibles el tiempo suficiente para que el equipo investigue un fallo. Puede que un artefacto de publicación deba seguir disponible durante el período de implementación y reversión admitido. Una retención muy prolongada aumenta el consumo de almacenamiento y mantiene disponibles los resultados de compilación sensibles durante más tiempo. Defina qué evidencia se necesita, quién puede descargarla y cómo gestionará el equipo su vencimiento antes de elegir una duración.

### Administración de API y permisos

GitHub proporciona puntos de conexión REST para la configuración de Actions y la administración de artefactos. Los puntos de conexión administrativos requieren autorización y permisos adecuados. Un flujo de trabajo no debe recibir permisos de administración del repositorio solo para cargar un artefacto de compilación. Para la carga habitual de artefactos, prefiera el token de alcance limitado disponible para el trabajo. Encargue a un administrador o a un proceso de mantenimiento controlado por separado que cambie los ajustes de retención de todo el repositorio. Si una automatización llama a un punto de conexión de configuración, compruebe los requisitos de permisos y la respuesta del punto de conexión antes de considerar que la política ha cambiado.

## Cómo funciona en la práctica

El equipo usa un proyecto de Node con un archivo de bloqueo confirmado en el repositorio. La clave de la caché de dependencias se basa en el sistema operativo y el hash del archivo de bloqueo. La compilación siempre ejecuta el comando de instalación del gestor de paquetes, que valida el grafo de dependencias y completa las entradas que falten en la caché. El trabajo de publicación carga el archivo final y el informe de pruebas como artefactos, y les asigna nombres con el identificador de ejecución del flujo de trabajo o el identificador de confirmación para que el personal de respuesta pueda identificar su origen.

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-node@v4
    with:
      node-version: '22'
      cache: npm
      cache-dependency-path: package-lock.json
  - run: npm ci
  - run: npm test
```

Esta caché de setup-node está destinada a los datos de paquetes de npm, no al archivo de publicación. Las versiones exactas de las acciones que se muestran son ilustrativas; los flujos de trabajo de producción deben seguir la política del repositorio para fijar versiones de acciones. Una ausencia de caché no omite `npm ci`, así que el gestor de paquetes sigue instalando desde el archivo de bloqueo. Una actualización de dependencias cambia el hash del archivo de bloqueo y evita que el conjunto de dependencias anterior se considere una coincidencia exacta.

Después de que la compilación y las pruebas se completen correctamente, conserve sus resultados por separado:

```yaml
- name: Upload release evidence
  uses: actions/upload-artifact@v4
  with:
    name: release-evidence-${{ github.sha }}
    path: |
      dist/application.tar.gz
      reports/junit.xml
    retention-days: 30
```

El propietario del repositorio comprueba si la organización permite esta duración y si los requisitos de auditoría o reversión de publicaciones exigen un período más largo. Si un trabajo de mantenimiento independiente cambia la retención de la organización mediante la API REST, utiliza una identidad administrativa con el alcance adecuado y verifica el estado devuelto. No expone esa credencial al código de solicitudes de incorporación de cambios.

Use la página de la ejecución para confirmar si el paso de caché informa de una coincidencia o una ausencia y, después, compare la duración de varias ejecuciones representativas. Una sola coincidencia no demuestra que haya una mejora útil en la velocidad. Compruebe que las compilaciones limpias se completen correctamente tras quitar temporalmente la caché, porque la capacidad de recuperación forma parte del diseño. En el caso de los artefactos, descargue uno de una ejecución completada e inspeccione la lista de archivos y su procedencia. Confirme que la fecha de vencimiento del artefacto se ajuste al proceso de publicación. El equipo registra su decisión sobre la retención en la documentación de operaciones del repositorio, no en una suposición incorporada a una clave de caché.

### Tabla comparativa

| Necesidad | Uso | Motivo |
|---|---|---|
| Reutilizar descargas de paquetes | Caché de dependencias | Las entradas pueden acelerar ejecuciones posteriores y reconstruirse tras una ausencia de caché |
| Pasar un informe de pruebas entre trabajos | Artefacto del flujo de trabajo | Conserva los resultados producidos por una ejecución |
| Conservar el paquete exacto de publicación para su revisión | Artefacto del flujo de trabajo | El archivo está vinculado a una ejecución o confirmación específica |
| Conservar temporalmente una descarga del compilador | Caché de dependencias | Es reutilizable y se puede recuperar |
| Almacenar credenciales para la implementación | Ninguno | Los secretos deben guardarse en secretos protegidos o gestionarse mediante un flujo de identidad |

### Diagnóstico práctico: comprobar que la cache se pueda recuperar y la identidad del artifact

El directorio de descargas de paquetes del job de pruebas es una entrada reutilizable, así que corresponde a una dependency cache cuya clave use el lockfile y la plataforma pertinente. El paquete release y el informe de pruebas son resultados de una ejecución; consérvalos como artifacts cuando jobs posteriores o auditores necesiten esos archivos exactos. No guardes credenciales en ninguno de los dos lugares. Un acierto de cache no demuestra que algo sea correcto: el gestor de paquetes debe validar las dependencias y el build debe pasar con la cache vacía.

Revisa la ruta del artifact y la identidad de la ejecución antes de usarlo después. Un nombre como release-evidence no basta si varios commits produjeron artifacts con nombres parecidos. Cuando corresponda, incluye un identificador de ejecución o commit, inspecciona la lista descargada y confirma que el periodo de retención cubra la necesidad de auditoría. Los cambios de ajustes del repository no amplían retroactivamente la retención de artifacts existentes; conserva los registros obligatorios con el proceso de archivado aprobado.

:::predict Evidencia: npm ci usa package-lock.json y puede funcionar con normalidad sin cache; el job release debe pasar el tarball exacto y el informe JUnit a un step de auditoría. ¿Qué salidas deben usar cache y cuáles deben conservarse como artifacts?
Usa una dependency cache para las descargas reutilizables del gestor de paquetes, con clave basada en el lockfile y la plataforma pertinente. Conserva el tarball producido y el informe JUnit como artifacts vinculados a la ejecución. La instalación debe funcionar aunque no haya acierto de cache, y se deben registrar el nombre del artifact, el commit source y la retención.
:::

```oca-lab
{
  "id": "gha-041-cache-artifact-boundary",
  "type": "branch",
  "title": "Separar la reutilización de dependencias de la evidencia de release",
  "prompt": "Ejecución sintética: npm ci lee package-lock.json y tiene éxito sin datos de cache. El job release crea un tarball y un informe JUnit que debe inspeccionar un job de auditoría. Elige dónde almacenar la entrada reutilizable y después cómo retener las salidas.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué debe almacenar el equipo en cache?",
      "choices": [
        {
          "label": "Descargas del gestor de paquetes con clave basada en el lockfile y la plataforma pertinente.",
          "verdict": "best",
          "outcome": "Esto agiliza la configuración repetida y permite a npm ci resolver dependencias cuando no hay acierto de cache.",
          "explain": "Una cache es una optimización, no una entrada obligatoria.",
          "next": "second"
        },
        {
          "label": "El tarball exacto de release para que las ejecuciones posteriores puedan omitir el build.",
          "verdict": "avoid",
          "outcome": "La cache es una entrada reutilizable reemplazable, no un archivo para la salida exacta de release.",
          "explain": "Asegura que los fallos de cache se puedan recuperar y reconstruye desde el lockfile."
        }
      ]
    },
    "second": {
      "prompt": "¿Cómo deben conservarse el tarball y el informe para el job de auditoría?",
      "choices": [
        {
          "label": "Ponlos en la dependency cache y da por hecho que estarán disponibles hasta la auditoría.",
          "verdict": "avoid",
          "outcome": "Las entradas de cache se pueden reemplazar, desalojar o invalidar, y no proporcionan el registro de release necesario.",
          "explain": "Usa artifacts para las salidas que deban conservarse."
        },
        {
          "label": "Cárgalos como artifacts de la ejecución con nombres rastreables y un periodo de retención adecuado para la auditoría.",
          "verdict": "best",
          "outcome": "Los artifacts conservan salidas producidas por esta ejecución para uso posterior y revisión.",
          "explain": "Registra la ejecución y el commit asociados a los archivos."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Tratar una coincidencia de caché como prueba de que todo es correcto.** Aun así, hay que probar el código fuente actual y el archivo de bloqueo. El contenido de la caché puede estar obsoleto o no ser confiable.
- **Guardar evidencia de compilación en una caché.** La caché puede desalojarse o reemplazarse. Cargue los resultados necesarios como artefactos.
- **Usar una clave para conjuntos de dependencias cambiantes.** Incluya el hash de un archivo de bloqueo pertinente para que las actualizaciones generen automáticamente una nueva clave exacta.
- **Almacenar secretos junto a los archivos de paquetes en la caché.** Quienes lean la caché pueden recuperar los datos almacenados. Mantenga las credenciales fuera de ella y cambie cualquier secreto que se haya incluido por accidente.
- **Aumentar la retención sin comprobar los límites de la política.** La configuración de la organización y la empresa puede limitar el período elegido para un repositorio.
- **Suponer que los cambios en la política afectan a las ejecuciones anteriores.** La configuración de retención se aplica a los elementos recién creados; inspeccione por separado la evidencia existente.
:::

:::exam-lens Enfoque del examen
- Elija una caché para las dependencias reutilizables y un artefacto para los archivos producidos por una ejecución.
- Explique por qué el flujo de trabajo debe seguir siendo correcto cuando se produce una ausencia de caché.
- Seleccione una clave de caché que cambie con las entradas de dependencias.
- Aplique la retención según las necesidades de evidencia, el acceso y los límites configurados.
- Separe el acceso habitual a artefactos de los cambios administrativos de retención.
:::

## Resumen

- Las cachés reutilizan archivos recuperables y pueden acelerar ejecuciones posteriores del flujo de trabajo.
- Los artefactos conservan resultados y pueden transferirlos entre trabajos.
- Las claves de caché deben seguir las entradas que determinan el contenido almacenado.
- Nunca trate los datos de la caché como un almacén de secretos ni como un archivo confiable de publicaciones.
- La retención está sujeta a los límites del repositorio, la organización y la empresa.
- Un cambio en la configuración de retención no prolonga la duración de los artefactos ya creados.
