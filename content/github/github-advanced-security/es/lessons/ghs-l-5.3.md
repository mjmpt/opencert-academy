---
id: ghs-l-5.3
exam: github-advanced-security
lang: es
title: "Personalizar suites de consultas CodeQL y análisis específicos por lenguaje"
summary: "Selecciona entre las suites default, security-extended y security-and-quality, configura paths-ignore, query-filters y paquetes CodeQL personalizados, y ajusta modelos de amenazas."
---

:::brief Ajustar la relación señal/ruido en un código base heredado de Python y Java
Un equipo de ingeniería de seguros ejecuta CodeQL con la suite de consultas `security-and-quality` en una plataforma de Java y Python de 15 años de antigüedad. Los pull requests se inundan con decenas de advertencias de mantenibilidad que no son de seguridad y hallazgos ruidosos dentro de `tests/fixtures/` y `legacy/vendor/`, lo que lleva a los desarrolladores a silenciar las notificaciones de CodeQL. Mientras tanto, el equipo de seguridad quiere una detección más sólida de algoritmos criptográficos débiles e inyección de comandos de CLI local. Adaptar la suite de consultas CodeQL, los filtros de rutas y los modelos de amenazas alinea las alertas con el riesgo operativo real.
:::

## Comparar suites de consultas CodeQL integradas

CodeQL incluye tres suites de consultas principales integradas por lenguaje. Cada suite equilibra precisión (bajos falsos positivos) frente a exhaustividad (cobertura más amplia de reglas) y diagnósticos de mantenibilidad:

| Suite de consultas | Consultas incluidas | Perfil de falsos positivos | Mejor encaje operativo |
|---|---|---|---|
| **`default`** | Consultas de seguridad principales de alta precisión y gravedad alta | Falsos positivos muy bajos | Despliegues iniciales en la organización, puertas estrictas de bloqueo en PR |
| **`security-extended`** | Todas las consultas de `default` más consultas de seguridad de gravedad menor o precisión media | Moderado; detecta criptografía sutil, SSRF y fallos de casos límite | Servicios sensibles en seguridad, equipos revisados por AppSec, campañas |
| **`security-and-quality`** | Todas las consultas de `security-extended` más calidad de código, código muerto y comprobaciones de mantenibilidad | Mayor volumen de alertas; mezcla defectos de calidad con fallos de seguridad | Auditorías de salud del código cuando las reglas no de seguridad no bloquean PRs |

En **default setup**, puedes alternar entre `default` y `security-extended` directamente en la configuración del repositorio o la organización sin escribir YAML. Para ejecutar `security-and-quality`, filtrar reglas individuales, cargar consultas `.ql` personalizadas o ajustar exclusiones de rutas dentro del analizador CodeQL, cambia a **advanced setup** y proporciona un archivo de configuración (o pasa `queries` / `packs` directamente en `github/codeql-action/init@v3`).

## Configurar `.github/codeql/codeql-config.yml`

Un archivo de configuración dedicado de CodeQL (almacenado normalmente en `.github/codeql/codeql-config.yml` y referenciado mediante `config-file: ./.github/codeql/codeql-config.yml` en `init@v3`) mantiene la gobernanza de consultas separada de la mecánica de los runners de CI. Incluso puedes referenciar un archivo de configuración central almacenado en otro repositorio privado de la misma organización (por ejemplo, `config-file: my-org/security-configs/.github/codeql/org-config.yml@main`) para que decenas de repositorios hereden reglas de consultas coherentes.

Los bloques clave de configuración incluyen:

- **`queries` y `disable-default-queries`**: De forma predeterminada, especificar `queries` adicionales las añade junto a la suite `default`. Establece `disable-default-queries: true` cuando reemplaces por completo la suite predeterminada (por ejemplo, sustituyendo `default` por `security-extended`, o ejecutando únicamente un paquete interno curado de consultas). Ten en cuenta que `uses: security-extended` ya incluye las consultas de `default`, por lo que establecer `disable-default-queries: true` evita ejecutar dos veces las consultas `default` o entrar en conflicto con exclusiones.
- **`paths` y `paths-ignore`**: Controla qué rutas de código fuente analiza CodeQL (en lenguajes interpretados) o de cuáles informa resultados (en lenguajes compilados). Observa que, en lenguajes compilados, `paths-ignore` filtra alertas durante el análisis en lugar de omitir la compilación.
- **`query-filters`**: Incluye o excluye consultas específicas por `id`, `tags`, `severity` o `precision` (por ejemplo, excluir `py/weak-sensitive-data-hashing` en un módulo de pruebas que no es de seguridad, o excluir todas las consultas con etiqueta `experimental`).
- **`packs`**: Descarga paquetes de consultas CodeQL versionados o extensiones de modelo publicados en GitHub Container Registry (`ghcr.io`), como `my-org/custom-java-queries@1.2.0`.

```yaml
name: "Enterprise AppSec CodeQL Config"

disable-default-queries: true

queries:
  - uses: security-extended
  - uses: ./custom-queries/internal-auth.ql

paths:
  - src
  - services
paths-ignore:
  - "**/test/**"
  - "tests/fixtures/**"
  - "legacy/vendor/**"

query-filters:
  - exclude:
      id: java/overly-permissive-file-permissions
  - exclude:
      tags contain:
        - maintainability
```

:::exam-lens Comprender cómo interactúa `disable-default-queries` con `queries`
Si añades `uses: security-extended` bajo `queries:` sin establecer `disable-default-queries: true`, CodeQL ejecuta tanto la suite implícita `default` como `security-extended` (y cualquier `query-filters` que excluya una consulta de `default` sigue funcionando, aunque ocurre resolución redundante de suites). Peor aún, si deseas ejecutar *únicamente* un paquete de consultas interno personalizado (`my-org/custom-pack`), omitir `disable-default-queries: true` continúa ejecutando también todas las consultas integradas de `default`.
:::

Ahora configura un archivo de configuración de CodeQL para el repositorio en el entorno de trabajo del navegador.

```oca-lab
{
  "id": "ghs-l-5-3-codeql-config",
  "type": "code",
  "lang": "yaml",
  "file": ".github/codeql/codeql-config.yml",
  "title": "Personalizar la suite de consultas CodeQL, exclusiones de rutas y filtros de consultas",
  "prompt": "Actualiza codeql-config.yml para que CodeQL deshabilite la suite predeterminada implícita, utilice security-extended, ignore los archivos test/** y excluya el ID de consulta ruidoso js/redundant-operation.",
  "trademark": "Simulación en el navegador basada en la documentación de GitHub. GitHub, CodeQL y GitHub Advanced Security son marcas comerciales de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "starter": "name: Custom CodeQL Config\ndisable-default-queries: TODO_DISABLE\nqueries:\n  - uses: TODO_SUITE\npaths-ignore:\n  - TODO_PATH\nquery-filters:\n  - exclude:\n      id: TODO_QUERY_ID\n",
  "hint": "Establece disable-default-queries: true, uses: security-extended, paths-ignore: test/** e id: js/redundant-operation.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplaza cada marcador TODO con el valor de configuración requerido."
    }
  ],
  "tests": [
    {
      "name": "Deshabilita consultas predeterminadas implícitas",
      "mustMatch": "^disable-default-queries:\\s*true\\s*$",
      "okMsg": "Suite predeterminada implícita deshabilitada.",
      "failMsg": "Establece disable-default-queries: true."
    },
    {
      "name": "Habilita la suite de consultas security-extended",
      "mustMatch": "^\\s+-\\s+uses:\\s*security-extended\\s*$",
      "okMsg": "Suite security-extended seleccionada.",
      "failMsg": "Establece uses: security-extended debajo de queries."
    },
    {
      "name": "Ignora rutas test/**",
      "mustMatch": "^\\s+-\\s+[\"']?test/\\*\\*[\"']?\\s*$",
      "okMsg": "Rutas de pruebas excluidas del análisis.",
      "failMsg": "Agrega test/** debajo de paths-ignore."
    },
    {
      "name": "Excluye js/redundant-operation",
      "mustMatch": "^\\s+id:\\s*js/redundant-operation\\s*$",
      "okMsg": "ID de consulta ruidosa filtrado.",
      "failMsg": "Establece id: js/redundant-operation debajo de query-filters exclude."
    }
  ]
}
```

## Modelos de amenazas y ajuste del análisis específico por lenguaje

Más allá de seleccionar consultas, CodeQL modela **qué fuentes de entrada se consideran no confiables** mediante **modelos de amenazas (threat models)**. De forma predeterminada, CodeQL activa el modelo de amenazas **`remote`**, tratando sockets de red, encabezados de solicitudes HTTP, parámetros URL y cargas de webhooks externos como fuentes de contaminación no confiables.

Para herramientas CLI, clientes de escritorio, procesadores por lotes o utilidades de CI que procesan archivos locales no confiables, variables de entorno o entrada estándar, puedes habilitar el modelo de amenazas **`local`** en `github/codeql-action/init@v3` (o dentro de `codeql-config.yml`):

```yaml
- name: Initialize CodeQL with extended threat model
  uses: github/codeql-action/init@v3
  with:
    languages: java-kotlin, python
    threat-models: remote, local
    config-file: ./.github/codeql/codeql-config.yml
```

Habilitar `local` junto con `remote` indica a CodeQL que rastree argumentos de línea de comandos (`sys.argv`, `args[]`), lecturas de archivos locales y variables de entorno como posibles fuentes controladas por un atacante. Dado que las fuentes `local` son benignas en servicios backend estrictamente aislados, activa `local` de manera selectiva en utilidades CLI, analizadores y herramientas para desarrolladores en lugar de hacerlo globalmente en todos los microservicios web.

Para **cobertura de frameworks específicos por lenguaje**, CodeQL se apoya en **model packs (extensiones de datos)** para comprender envoltorios internos propietarios (por ejemplo, un framework RPC interno en Java o un auxiliar personalizado de base de datos en Python). En lugar de reescribir complejas consultas `.ql`, los equipos de seguridad crean modelos de extensión de datos YAML declarando firmas personalizadas `sourceModel`, `sinkModel` y `summaryModel` y los publican en un paquete de extensión de CodeQL, permitiendo que las consultas estándar `security-extended` rastreen contaminación limpiamente a través de SDK internos de la empresa.

Además, los **query packs** permiten a los equipos de AppSec empaquetar y versionar reglas `.ql` y bibliotecas `.qll` personalizadas junto con un manifiesto `qlpack.yml` y publicarlas en GitHub Packages (`ghcr.io`). Referenciar un paquete publicado dentro de `codeql-config.yml` mediante `packs: [my-org/internal-auth-queries@1.4.0]` evita duplicar archivos `.ql` sin procesar en decenas de repositorios y permite fijar versiones semánticas por línea de producto.

:::warning Los filtros de ruta no impiden que CodeQL se ejecute en disparadores de workflow
Recuerda la diferencia entre `on.pull_request.paths-ignore` en `.github/workflows/codeql.yml` y `paths-ignore` dentro de `codeql-config.yml`. Colocar `tests/fixtures/**` dentro de `codeql-config.yml` indica a CodeQL que omita o filtre hallazgos de esos directorios sin dejar de ejecutar el workflow y cumplir las comprobaciones de estado obligatorias del PR. Colocar `paths-ignore` en el disparador del workflow de GitHub Actions omite toda la ejecución del workflow.
:::

## Gobernar query packs personalizados y validación de despliegue

Promover un query pack `.ql` personalizado o un archivo `codeql-config.yml` modificado en decenas de repositorios conlleva el mismo riesgo operativo que desplegar una nueva regla de WAF en modo bloqueo. Despliega los cambios de detección en tres fases controladas:

1. **Evalúa el rendimiento en repositorios representativos**: Ejecuta el query pack candidato sobre dos o tres servicios activos con distintos frameworks, registrando la sobrecarga de tiempo de ejecución y el volumen de alertas frente a la suite base `security-extended`.
2. **Publica mediante etiquetas de versión semántica**: Publica los query packs y extension packs en GitHub Packages (`ghcr.io`) usando etiquetas inmutables para que los equipos puedan fijar versiones estables conocidas (`@1.4.0`) y revertir limpiamente si una regla nueva introduce falsos positivos.
3. **Mide la relación señal/ruido antes de imponer puertas**: Recopila los resultados de clasificación (`fixed` frente a `false positive`) durante una ventana informativa antes de añadir la categoría de consultas a un ruleset de bloqueo del repositorio.

Este despliegue por etapas preserva la confianza de los desarrolladores en las comprobaciones de CodeQL mientras amplía de forma constante la cobertura de detección para frameworks específicos de la organización e invariantes internas de seguridad.

:::predict Predice antes de comprobar: tu herramienta CLI en Java lee archivos de configuración `.xml` no confiables desde disco (`Files.readString`) y pasa los valores a un parser XML. Bajo la configuración predeterminada de CodeQL (`threat-models: remote`), la vulnerabilidad XXE no se marca. ¿Por qué, y qué cambio único la expone?
Bajo el modelo de amenazas predeterminado **`remote`**, las lecturas del sistema de archivos local se tratan como confiables. Agregar **`threat-models: remote, local`** (ya sea en `init@v3` o en `codeql-config.yml`) marca las lecturas de archivos locales y los argumentos CLI como fuentes no confiables, permitiendo que la consulta XXE existente rastree la ruta de contaminación.
:::

Volviendo al equipo de ingeniería de seguros, reemplazar `security-and-quality` por `security-extended` dentro de `.github/codeql/codeql-config.yml`, excluir `tests/fixtures/**` y `legacy/vendor/**`, filtrar etiquetas ruidosas de mantenibilidad y habilitar el modelo de amenazas `local` solo en sus utilidades de ingestión CLI restaura la confianza de los desarrolladores mientras detecta fallos de mayor riesgo.
