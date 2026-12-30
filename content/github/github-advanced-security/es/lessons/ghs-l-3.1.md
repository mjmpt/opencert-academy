---
id: ghs-l-3.1
exam: github-advanced-security
lang: es
title: "Dependency graph, GitHub Advisory Database y exportación de SBOM"
summary: "Comprenda cómo construye GitHub el dependency graph a partir de manifiestos, lockfiles y la Dependency Submission API, cómo compara paquetes con la GitHub Advisory Database y cómo exporta SBOM en formato SPDX."
---

:::brief Cuestionario de compras de cliente empresarial
Un cliente empresarial del sector salud solicita un **Software Bill of Materials (SBOM)** legible por máquina para sus servicios backend de Java y Node.js antes de renovar el contrato. Cuando su responsable de lanzamientos exporta el SBOM del repositorio Java, solo aparecen 14 paquetes directos de `pom.xml`, faltando 110 bibliotecas transitivas descargadas por Maven durante la compilación. Mientras tanto, el servicio de Node.js exporta cada dependencia anidada sin problemas. Comprender cómo construye GitHub el **dependency graph** explica esa diferencia de inmediato.
:::

## Cómo construye GitHub el dependency graph

El **dependency graph** es la base para Dependabot alerts, Dependabot security updates, Dependency Review y la exportación de SBOM. Disponible en todos los planes de GitHub (habilitado por defecto en repositorios públicos y opcional a nivel de repositorio u organización en repositorios privados), rastrea dos relaciones para la **rama predeterminada** de un repositorio:

- **Dependencias (Dependencies)**: Ecosistemas externos, bibliotecas y flujos de trabajo de GitHub Actions de los que depende su repositorio.
- **Dependientes (Dependents)**: Repositorios y paquetes públicos o internos en GitHub que dependen de su repositorio (visibles cuando su paquete se publica y rastrea).

GitHub rellena el dependency graph mediante tres mecanismos de entrada distintos, cada uno con un nivel diferente de visibilidad sobre paquetes **directos** frente a **transitivos (indirectos)**:

| Fuente de entrada | Archivos o mecanismo típicos | Dependencias directas | Dependencias transitivas | Versiones fijadas exactas |
|---|---|---|---|---|
| **Solo archivos de manifiesto** | `package.json`, `pom.xml`, `requirements.txt`, `pyproject.toml` | Sí | No (salvo que exista lockfile o envío de compilación) | A menudo rangos de versiones (`^4.18.0`) |
| **Lockfiles** | `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `go.sum`, `Cargo.lock`, `poetry.lock` | Sí | Sí | Sí (versiones resueltas exactas) |
| **Dependency Submission API** | Flujo de CI o herramienta de compilación (plugins Maven/Gradle, detectores Go/C++) que envía instantáneas al compilar | Sí | Sí (resueltas durante la compilación real) | Sí (refleja banderas de compilación y matriz de SO) |

Como `pom.xml` declara únicamente dependencias directas y no tiene un lockfile estándar confirmado, el analizador estático de GitHub por sí solo únicamente ve esos 14 artefactos Java directos. Ejecutar un flujo de GitHub Actions con una acción de envío de dependencias de Maven o Gradle (o **automatic dependency submission** para ecosistemas compatibles en GitHub Code Security) resuelve el árbol completo de dependencias de Maven durante la compilación y envía una instantánea a la **Dependency Submission API** de GitHub, incorporando las 110 dependencias transitivas al grafo.

:::exam-lens Por qué los lockfiles y las instantáneas de compilación determinan la precisión de las alertas
En GH-500, los escenarios suelen preguntar por qué un repositorio recibe una alerta de Dependabot para una biblioteca transitiva vulnerable en Node.js o Go mientras un repositorio de Maven o Gradle pasa por alto vulnerabilidades transitivas. El análisis estático de `package-lock.json` o `go.sum` revela paquetes transitivos automáticamente, mientras que los ecosistemas sin lockfiles confirmados (como compilaciones de Maven, Gradle o C/C++) requieren la **Dependency Submission API** durante las compilaciones de CI para capturar dependencias transitivas.
:::

## Emparejamiento de paquetes en la GitHub Advisory Database

Una vez que el dependency graph conoce las coordenadas de sus paquetes (ecosistema, nombre del paquete y versión), GitHub las cruza de forma continua con la **GitHub Advisory Database**. A diferencia de fuentes aisladas de CVE sin procesar, la GitHub Advisory Database combina varias fuentes de inteligencia verificadas:

1. **Avisos revisados por GitHub**: Curados por investigadores de seguridad de GitHub con nombres de paquete verificados, rangos exactos de versiones afectadas, versiones parcheadas, puntuaciones CVSS, clasificaciones CWE e identificadores **GHSA** específicos de ecosistema junto con los ID estándar **CVE**.
2. **National Vulnerability Database (NVD) y avisos de proveedores**: Mapeados a ecosistemas de paquetes compatibles (`npm`, `pip`, `maven`, `nuget`, `rubygems`, `go`, `cargo`, `composer`, `pub`, `actions` y otros).
3. **Avisos de malware**: Entradas que marcan paquetes maliciosos publicados en registros públicos (asignados habitualmente con severidad crítica para que los equipos los retiren de inmediato).

Cada vez que GitHub añade o actualiza un aviso en la base de datos, o cada vez que un push a la rama predeterminada modifica un manifiesto, un lockfile o una instantánea de dependencias enviada, Dependabot vuelve a evaluar el dependency graph sin esperar a un trabajo programado de CI.

:::warning Limitaciones con código bifurcado (forked) e incluido (vendored)
El dependency graph analiza manifiestos de paquetes reconocidos, lockfiles, archivos de flujo de trabajo de GitHub Actions (`.github/workflows/*.yml`) e instantáneas de la Dependency Submission API. Si un equipo copia una biblioteca C de terceros o un paquete JavaScript directamente dentro de `vendor/` sin un manifiesto ni una instantánea de compilación, el dependency graph **no** inventariará esa copia incluida de forma automática.
:::

## Exportación de Software Bills of Materials (SBOM) en formato SPDX

Estándares de cumplimiento como la Orden Ejecutiva 14028, directrices de dispositivos médicos de la FDA y cuestionarios de compras empresariales exigen cada vez más **SBOM** legibles por máquina. GitHub exporta el dependency graph de cualquier repositorio en el formato JSON estándar de la industria **SPDX** (System Package Data Exchange) directamente desde la interfaz del repositorio (**Insights** -> **Dependency graph** -> **Export SBOM**) o mediante la API REST.

Cada documento SPDX exportado incluye:

- **Metadatos del documento**: `spdxVersion` (`SPDX-2.3`), marca de tiempo de creación, herramienta creadora (`GitHub.com-Dependency-Graph`) y espacio de nombres del documento.
- **Arreglo de paquetes (`packages`)**: Cada dependencia rastreada con su nombre, `versionInfo` resuelta, `licenseConcluded` o `licenseDeclared` declarada o detectada (cuando está disponible en metadatos del registro) y una referencia externa **Package URL (`purl`)** (por ejemplo, `pkg:npm/express@4.19.2`).
- **Relaciones**: Aristas `DESCRIBES` y `DEPENDS_ON` que enlazan el paquete raíz del repositorio con sus componentes directos y transitivos.

Recuerde que un SBOM es tan completo como el dependency graph subyacente. Si un repositorio omite lockfiles o envíos de dependencias en tiempo de compilación, su JSON SPDX exportado también omitirá los componentes transitivos. Exportar un SBOM también entrega a los equipos de compras y respuesta a incidentes un inventario puntual que pueden consultar sin conexión durante divulgaciones de día cero, como buscar en todos los SBOM de lanzamientos archivados un paquete y versión recién afectados sin volver a clonar etiquetas históricas ni reconstruir imágenes de contenedor antiguas. Al evaluar la completitud de los SBOM en una cartera empresarial, verifique que cada servicio compilado genere una instantánea antes de etiquetar un lanzamiento.

:::predict Prediga antes de comprobar: su repositorio usa `requirements.txt` con rangos abiertos `>=` y sin lockfile, y `Dependabot` está habilitado. ¿Puede GitHub exportar un SBOM en formato SPDX y qué limitación aparece dentro de la lista `packages` exportada?
GitHub **sí puede** exportar un SBOM JSON en formato SPDX a partir de `requirements.txt`, porque el analizador estático de manifiestos aún rellena las dependencias directas. Sin embargo, sin un lockfile ni una instantánea de compilación de la Dependency Submission API, el SBOM listará únicamente los paquetes **directos** con las cadenas de restricción declaradas en lugar de versiones exactas resueltas y dependencias **transitivas** de Python.
:::

## Inspección del dependency graph y exportación de SBOM con la CLI

Los ingenieros de plataforma y lanzamientos automatizan la recopilación de SBOM en canalizaciones de entrega mediante `gh api` para que cada lanzamiento etiquetado archive un artefacto SPDX verificado:

```bash
# Export a repository's current dependency graph as SPDX JSON
gh api /repos/octo-health/patient-portal/dependency-graph/sbom > sbom-patient-portal.spdx.json

# Summarize package count and sample PURLs from the exported SPDX SBOM
jq '{
  spdxVersion: .sbdxVersion // .sbom.spdxVersion,
  name: .sbom.name,
  packageCount: (.sbom.packages | length),
  samplePackages: (.sbom.packages[:5] | map({name: .name, version: .versionInfo, license: .licenseConcluded}))
}' sbom-patient-portal.spdx.json

# Check whether automatic dependency graph is enabled via repository metadata
gh api repos/octo-health/patient-portal \
  --jq '{dependency_graph: .security_and_analysis.dependency_graph.status}'
```

Observe que el endpoint REST `/repos/{owner}/{repo}/dependency-graph/sbom` envuelve la carga útil SPDX bajo un objeto de nivel superior `.sbom`. Extraer `.sbom` en la automatización de lanzamientos genera un documento JSON SPDX 2.3 autónomo listo para escáneres de cumplimiento posteriores o portales de entrega a clientes.

## Resolución de la brecha de SBOM para compras del sector salud

Para entregar SBOM completos tanto de los servicios de Node.js como de Java antes de renovar el contrato:

- **Servicio Node.js**: Mantener `package-lock.json` confirmado y sincronizado en `main`; el analizador nativo de GitHub ya captura paquetes npm directos y transitivos en la exportación SPDX.
- **Servicio Java**: Añadir un paso de flujo de trabajo en GitHub Actions (o activar automatic dependency submission para Java si usa GitHub Code Security) que resuelva el árbol de dependencias de Maven durante compilaciones de CI y envíe instantáneas mediante la **Dependency Submission API**.
- **Archivado de lanzamientos**: Ejecutar `gh api /repos/{owner}/{repo}/dependency-graph/sbom` en su flujo de trabajo de lanzamiento para guardar el JSON `.sbom` SPDX completo junto con los artefactos de compilación firmados.
