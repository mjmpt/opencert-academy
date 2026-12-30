---
id: ghs-l-4.4
exam: github-advanced-security
lang: es
title: "Personalizar operaciones de CodeQL y solucionar fallos de análisis"
summary: "Ajusta la asignación de memoria, hilos y caché de dependencias de CodeQL, y diagnostica sistemáticamente bases de datos vacías, errores de autobuild y fallos de carga SARIF."
---

:::brief Fallo nocturno de compilación tras el crecimiento del monorrepositorio
El monorrepositorio en C++ y Python de una empresa de robótica superó las 900,000 líneas de código y las ejecuciones nocturnas de CodeQL empezaron a fallar de manera impredecible. Los lunes, la rama de C++ falla con `No source code was seen during the build` tras un cambio en la caché de compilación; los martes, la rama de JavaScript sufre un error de falta de memoria durante la evaluación de consultas; y un paso personalizado de SARIF de terceros falla con `413 Payload Too Large`. Resolver estos errores operativos requiere ajustes específicos del workflow en lugar de deshabilitar el análisis de código.
:::

## Ajustar el rendimiento y la asignación de recursos de CodeQL

Los repositorios grandes exigen mucho de la CPU, la memoria y la E/S de disco tanto durante la extracción de la base de datos como durante la evaluación de consultas QL. Antes de dividir repositorios o eliminar consultas, aplica tres optimizaciones a nivel de workflow en `github/codeql-action`:

1. **Asignar memoria e hilos explícitamente (`ram` y `threads`)**: De forma predeterminada, `github/codeql-action/analyze` reserva una fracción conservadora de la memoria del host y utiliza todos los núcleos lógicos. En runners estándar alojados por GitHub de 2 vCPU / 7 GB, las bases de datos grandes de TypeScript o C++ pueden agotar el heap de la JVM o provocar saturación por intercambio (swap thrashing). Cambiar a runners más grandes alojados por GitHub (por ejemplo, 8 núcleos / 32 GB) y ajustar explícitamente `ram` (en MB) y `threads` evita terminaciones por falta de memoria manteniendo acotada la contención de hilos.
2. **Excluir directorios generados, de terceros y de pruebas (`paths-ignore`)**: Configura `paths-ignore` dentro de un archivo de configuración de CodeQL (`.github/codeql/codeql-config.yml`) en lugar de hacerlo solo en el disparador del workflow. Excluir `vendor/**`, `dist/**`, `third_party/**` y salidas protobuf generadas reduce drásticamente el tamaño de la base de datos y el tiempo de ejecución de las consultas sin omitir la lógica de la aplicación.
3. **Almacenar en caché dependencias de compilación, no la base de datos CodeQL**: Usa `actions/cache` (o las cachés integradas de `setup-java` / `setup-node`) para dependencias de Maven, Gradle, npm y Cargo de modo que los pasos `manual` o `autobuild` tarden segundos en restaurar paquetes en lugar de minutos descargándolos. Nunca reutilices una base de datos CodeQL antigua entre diferentes commits, porque las bases de datos parciales pierden cambios de flujo de datos entre archivos.

```yaml
- name: Initialize CodeQL
  uses: github/codeql-action/init@v3
  with:
    languages: c-cpp
    build-mode: manual
    ram: 24576
    threads: 4
    config-file: ./.github/codeql/codeql-config.yml

- name: Build without reusing stale object files
  run: |
    cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
    cmake --build build --clean-first

- name: Perform CodeQL Analysis
  uses: github/codeql-action/analyze@v3
  with:
    ram: 24576
    threads: 4
    upload-database: false
```

Observa el indicador `--clean-first` en la compilación de CMake. ¿Por qué la caché incremental de archivos objeto `.o` compilados rompe CodeQL? Porque CodeQL instrumenta las invocaciones del compilador durante la fase de compilación para capturar sintaxis y tipos del código fuente. Si una herramienta de compilación omite recompilar archivos `.cpp` porque ya existen artefactos `.o` en caché de una ejecución anterior del workflow, CodeQL nunca ve esos archivos fuente.

:::warning Las salidas de compilación en caché causan bases de datos CodeQL vacías
Almacenar en caché directorios de objetos compilados (`build/`, `target/`, `.gradle/caches/build-cache`) entre ejecuciones de CI puede hacer que `make`, `gradle` o `cmake` omitan por completo la compilación. Cuando cero archivos se compilan durante la ventana de compilación de CodeQL, `analyze` falla con **`No source code was seen during the build`**. Ejecuta siempre una compilación limpia (o deshabilita la caché de salidas de compilación para el trabajo de CodeQL manteniendo activas las cachés de descarga de dependencias).
:::

## Modos de fallo comunes y causas raíz

Cuando falla un trabajo de CodeQL o de escaneo de terceros, relaciona la firma exacta del error con su causa subyacente:

| Síntoma de error | Causa raíz probable | Acción correctiva |
|---|---|---|
| `No source code was seen during the build` | La herramienta de compilación omitió compilar (archivos `.o` en caché), directorio de trabajo incorrecto o envoltorio de compilador no admitido | Ejecuta una compilación limpia (`--clean-first` / `mvn clean`), verifica `build-mode: manual` o prueba `build-mode: none` donde sea compatible |
| `We were unable to automatically build your code` | `autobuild` no pudo inferir scripts de compilación propios, autenticación de registro privado o faltan bibliotecas del SO | Instala las dependencias del SO necesarias, cambia `build-mode` a `manual` e invoca los comandos exactos de compilación |
| Falta de memoria (`Java heap space` / salida 137) | El código base o la suite de consultas supera la RAM del runner | Pasa a un runner más grande, establece `ram` y reduce `threads`, excluye `dist/` y `vendor/` mediante `paths-ignore` |
| `SARIF file is too large` / HTTP 413 | Carga sin comprimir o SARIF comprimido con gzip supera los 10 MB | Comprime SARIF con gzip antes de subir, divide análisis de monorrepositorio por directorio y `category`, o filtra reglas ruidosas que no sean de seguridad |
| `Resource not accessible by integration` (HTTP 403) | Al trabajo le falta `security-events: write` o se ejecuta en contexto de fork no confiable | Agrega `security-events: write` bajo `permissions` del trabajo para ejecuciones en ramas/PR confiables |
| La carga de base de datos falla o agota tiempo en `analyze` | Proxy de red, paquete de base de datos sobredimensionado o límites de disco de GHES | Establece `upload-database: false` si no se necesita almacenar el artefacto de base de datos; verifica el acceso HTTPS saliente del runner |

## Flujos de diagnóstico y laboratorio de solución de problemas

Cuando los registros no señalan de inmediato un fallo, habilita el **registro de depuración de CodeQL** pasando `debug: true` a `github/codeql-action/init@v3` (o estableciendo el secreto de repositorio `ACTIONS_STEP_DEBUG` en `true`) y estableciendo temporalmente `upload: false` en `analyze@v3` para inspeccionar localmente el artefacto SARIF generado con `actions/upload-artifact`. También puedes verificar qué archivos extrajo realmente CodeQL usando el comando `codeql database print-baseline` sobre un paquete de base de datos descargado.

Recorre el árbol de decisión interactivo de solución de problemas a continuación para diagnosticar un fallo con múltiples síntomas en el monorrepositorio de robótica.

```oca-lab
{
  "id": "ghs-l-4-4-troubleshoot-branch",
  "type": "branch",
  "title": "Diagnosticar análisis fallidos de CodeQL y SARIF",
  "prompt": "Dos trabajos fallaron durante la noche en el monorrepositorio de robótica. Elige la acción de diagnóstico que corrija cada causa raíz sin debilitar la cobertura de seguridad.",
  "trademark": "Simulación en el navegador basada en la documentación de GitHub. GitHub, CodeQL y GitHub Advanced Security son marcas comerciales de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "start": "step1",
  "nodes": {
    "step1": {
      "prompt": "El trabajo de CodeQL en C++ falla durante analyze con: 'Error: No source code was seen during the build.' Al revisar el YAML, actions/cache restaura el directorio ./build antes de ejecutar cmake --build build. ¿Cuál es la corrección adecuada?",
      "choices": [
        {
          "label": "Eliminar la caché de objetos en ./build (o pasar --clean-first) para que cada unidad de traducción C++ compile mientras CodeQL rastrea",
          "next": "step2",
          "verdict": "best",
          "outcome": "Rastreo del compilador restaurado",
          "explain": "CodeQL observa las llamadas al compilador entre init y analyze. Los archivos objeto en caché omiten la compilación, generando una base de datos vacía."
        },
        {
          "label": "Cambiar la rama C++ de la matriz a build-mode: autobuild manteniendo habilitada la caché de ./build",
          "verdict": "avoid",
          "outcome": "El fallo persiste",
          "explain": "Incluso autobuild falla u omite archivos si los archivos objeto preexistentes impiden que el compilador se ejecute, y los indicadores personalizados de CMake siguen requiriendo comandos manuales."
        },
        {
          "label": "Agregar continue-on-error: true a github/codeql-action/analyze@v3",
          "verdict": "avoid",
          "outcome": "Punto ciego silencioso",
          "explain": "Ignorar los errores de analyze oculta la base de datos vacía y deja el código base de C++ sin analizar."
        }
      ]
    },
    "step2": {
      "prompt": "A continuación, un paso de escáner de contenedores de terceros sube un archivo SARIF sin comprimir de 38 MB mediante REST API y recibe HTTP 413 (SARIF file is too large). ¿Qué debes cambiar primero?",
      "choices": [
        {
          "label": "Comprimir con gzip y codificar en base64 la carga SARIF (o usar github/codeql-action/upload-sarif@v3), y dividir componentes sobredimensionados por category distinta",
          "verdict": "best",
          "outcome": "Carga útil aceptada bajo el límite de 10 MB gzip",
          "explain": "GitHub aplica un límite de 10 MB en cargas SARIF comprimidas con gzip. Comprimir JSON suele reducir 38 MB por debajo de 4 MB, y dividir por category mantiene las ejecuciones por debajo de 5,000 resultados almacenados."
        },
        {
          "label": "Dejar el SARIF sin comprimir y aumentar timeout-minutes del trabajo del workflow a 120",
          "verdict": "avoid",
          "outcome": "HTTP 413 continúa",
          "explain": "Los ajustes de tiempo de espera no cambian el límite de carga útil de 10 MB comprimidos con gzip."
        },
        {
          "label": "Truncar a ciegas el arreglo JSON a las primeras 100 entradas sin importar la gravedad",
          "verdict": "avoid",
          "outcome": "Alertas críticas descartadas",
          "explain": "El truncamiento arbitrario descarta hallazgos de gravedad alta. Comprime primero con gzip y luego acota ejecuciones limpiamente por componente o gravedad."
        }
      ]
    }
  }
}
```

:::exam-lens Distinguir errores de extracción de base de datos frente a evaluación de consultas
En GH-500, distingue los **fallos de extracción** (`No source code was seen during the build`, fallos de `autobuild`, archivos `.o` en caché, SDK faltantes) de los **fallos de evaluación de consultas o carga** (`OutOfMemoryError`, tiempo agotado, `413 Payload Too Large` por encima de 10 MB gzip, `403` por falta de `security-events: write`). Los errores de extracción se corrigen entre `init` y `analyze` (compilación limpia, modo `manual`, dependencias del SO); los errores de evaluación y carga se corrigen mediante dimensionamiento del runner, `ram`/`threads`, `paths-ignore`, compresión gzip y `permissions` del trabajo.
:::

## Lista de verificación diagnóstica para fallos recurrentes de CodeQL y SARIF

Cuando un repositorio empieza a fallar de manera intermitente entre pull requests, revisa los registros del workflow en secuencia en lugar de aumentar los tiempos de espera a ciegas.

| Síntoma en los registros del workflow | Causa raíz probable | Remediación específica |
|---|---|---|
| `No source code was seen during the build` | El compilador omitió archivos fuente o la caché de compilación restauró artefactos `.o` | Deshabilita la caché de objetos durante las ejecuciones de CodeQL o ejecuta un comando de compilación limpia entre `init` y `analyze` |
| `Error: CodeQL database creation timed out` | Directorios generados sin filtrar, paquetes de terceros o CPU insuficiente en el runner | Agrega entradas `paths-ignore` en `codeql-config.yml` y divide los lenguajes en trabajos paralelos de matriz |
| `java.lang.OutOfMemoryError` durante `analyze` | Asignación de RAM predeterminada agotada al evaluar consultas profundas de flujo de datos | Pasa a un runner más grande y especifica valores explícitos de `ram` y `threads` en `github/codeql-action/init@v3` |
| HTTP `413` o `Too many results` al cargar | Carga SARIF sin comprimir por encima del límite de 10 MB gzip o más de 5,000 hallazgos | Comprime las cargas con gzip mediante `upload-sarif@v3` y asigna etiquetas `category` distintas por escáner o módulo |
| HTTP `403 Resource not accessible by integration` | Alcance faltante del token del workflow o regla de rama restringida | Concede `security-events: write` (y `contents: read`) a nivel de trabajo y verifica `actions: read` en repositorios privados |

Registrar la versión de CodeQL CLI, la memoria del runner y el tamaño de la base de datos durante cada análisis programado crea una línea base fiable para que las regresiones de rendimiento salgan a la luz de inmediato tras una actualización del compilador, un cambio de versión del paquete de consultas o la importación de un nuevo paquete en el monorrepositorio.

:::predict Predice antes de comprobar: tu repositorio usa `build-mode: manual` para Java con `mvn test-compile`, y el workflow falla con `Java heap space` durante el paso **Perform CodeQL Analysis** (`analyze@v3`), no durante la compilación de Maven. ¿Qué ajuste resuelve el fallo?
Ajustar **`ram`** (y pasar a un runner con más memoria, además de `paths-ignore` para fuentes generadas) en `init@v3` y `analyze@v3`. Dado que Maven ya finalizó con éxito, la base de datos CodeQL ya se había creado; el error de falta de memoria ocurrió dentro del evaluador de consultas de CodeQL durante `analyze@v3`.
:::

Volviendo al monorrepositorio de robótica, eliminar la caché obsoleta de archivos objeto con `--clean-first`, actualizar los runners de JavaScript/C++ con `ram: 24576` explícito y reglas `paths-ignore` para archivos generados, y dejar que `upload-sarif@v3` comprima con gzip los hallazgos de terceros elimina los tres fallos nocturnos sin sacrificar cobertura.
