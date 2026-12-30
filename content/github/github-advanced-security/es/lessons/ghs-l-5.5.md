---
id: ghs-l-5.5
exam: github-advanced-security
lang: es
title: "Aplicar shift-left con seguridad preventiva en las capas de push, PR y dependencias"
summary: "Combina Push Protection de Secret Protection, comprobaciones de CodeQL y Dependency Review en pull requests y automatización continua de Dependabot en un SDLC por capas orientado a la prevención."
---

:::brief Romper el ciclo de remediación posterior a la fusión
Un equipo de comercio electrónico de ritmo ágil dependía anteriormente de análisis semanales posteriores a la fusión y hojas de cálculo mensuales de auditoría manual. Cada lunes, los ingenieros pasaban horas rotando claves en la nube filtradas en el historial de Git, revirtiendo pull requests que incorporaban paquetes npm vulnerables o con licencia GPL, y parcheando inyecciones SQL ya desplegadas en staging. Rediseñar su SDLC en torno a comprobaciones preventivas por capas detiene secretos en `git push` y detecta código y dependencias vulnerables dentro del pull request antes de la fusión.
:::

## Prevención temprana frente a detectar y remediar después

Los programas de seguridad tradicionales analizan `main` después de fusionar el código y crean tickets de Jira días o semanas más tarde. Para entonces, las credenciales filtradas ya residen en el historial de Git y en forks compartidos, las dependencias vulnerables han entrado en compilaciones de staging y los desarrolladores ya pasaron a otras funcionalidades.

La **seguridad shift-left (orientada a la prevención)** acerca la detección lo más posible a la autoría del código en tres puntos de control de cumplimiento:

1. **Momento del push (`git push` / commit en editor web)**: Bloquea credenciales codificadas antes de que entren jamás en el historial remoto de Git.
2. **Momento del pull request (previo a la fusión)**: Evalúa vulnerabilidades en el diff de código, CVEs de dependencias introducidas y cumplimiento de licencias antes de que el código llegue a ramas protegidas.
3. **Monitoreo continuo de la rama base**: Detecta CVEs recién divulgados y nuevas detecciones de consultas CodeQL en código existente y abre pull requests de remediación automatizados.

| Punto de control del SDLC | Función preventiva de GitHub | Qué detiene antes de llegar a `main` | Velocidad de remediación del desarrollador |
|---|---|---|---|
| **Push / commit** | Secret Protection **Push Protection** (y patrones personalizados) | Tokens de API, claves en la nube, claves privadas, secretos internos propios | Eliminación local inmediata y `git commit --amend` antes de que el historial remoto almacene el secreto |
| **Pull request (código)** | **Code Security (CodeQL)** + **Copilot Autofix** + ruleset de gravedad | Fallos recién introducidos de inyección, XSS, autenticación y rutas | Minutos mediante anotación en línea en el PR y sugerencia de Autofix en un clic |
| **Pull request (dependencias)** | **Dependency Review** (`dependency-review-action`) | Paquetes vulnerables recién añadidos y licencias de código abierto no permitidas | Minutos sustituyendo la versión del paquete en el PR antes de la fusión |
| **Rama predeterminada (post-fusión)** | **Dependabot security updates** + CodeQL programado + **Security campaigns** | CVEs zero-day divulgados tras la fusión y reglas CodeQL recién añadidas | PRs automatizados de Dependabot y lotes de Autofix en campañas |

## Capa 1: Prevenir fugas de secretos en el momento del push

Una vez que un secreto llega a un commit de Git en una rama remota compartida, eliminarlo en un commit posterior no lo revoca; cualquiera que haya descargado el historial conserva la credencial, lo que obliga a rotar por completo las credenciales y reescribir el historial.

**Push Protection** (parte de GitHub Secret Protection) inspecciona los commits de forma síncrona durante `git push`, ediciones en la interfaz web y escrituras de archivos por API frente a patrones de socios de GitHub y **patrones personalizados configurados** (cuando están habilitados para push protection). Cuando ocurre una coincidencia:

- GitHub rechaza el push antes de que el commit alcance la rama remota.
- La salida de terminal identifica el archivo exacto, el número de línea y el tipo de secreto (por ejemplo, `Amazon AWS Access Key ID` o un token interno de firma propio), junto con una URL de un solo uso si se permite un flujo de omisión.
- Si está activa la **omisión delegada (delegated bypass)**, los desarrolladores no pueden autoaprobar excepciones; un Security Manager revisa la justificación antes de permitir un push (por ejemplo, una cadena intencionada de prueba unitaria).

:::exam-lens Por qué Push Protection supera al escaneo de secretos posterior a la fusión
El escaneo de secretos posterior a la fusión detecta credenciales filtradas **después** de que el commit ya esté almacenado en el historial remoto, exigiendo revocación y rotación inmediata de claves. **Push Protection** impide que el secreto entre en el repositorio remoto en primer lugar, eliminando costosas rotaciones de respuesta a incidentes por commits accidentales de desarrolladores.
:::

## Capa 2: Puertas previas a la fusión de CodeQL y Dependency Review

En el límite del pull request, dos comprobaciones complementarias inspeccionan **únicamente el delta neto de seguridad** introducido por el PR sin bloquear a los desarrolladores por deuda heredada no relacionada:

1. **Comprobaciones de Code Security en pull requests**: Ejecutar CodeQL (y herramientas SARIF de terceros) en `pull_request` analiza el commit de fusión del PR y compara los hallazgos contra la rama base. Combinado con un **code scanning protection ruleset** (`High or higher` para alertas de seguridad), cualquier fallo recién introducido bloquea la fusión y presenta **Copilot Autofix** en línea para que el autor lo resuelva dentro del mismo PR.
2. **Dependency Review y `actions/dependency-review-action`**: Inspecciona cambios en manifiestos y archivos de bloqueo (`package-lock.json`, `pom.xml`, `go.mod`, `requirements.txt`, `Cargo.lock`) en el diff del pull request. Cada PR muestra un diff enriquecido de **Dependency Review** en la pestaña **Files changed** destacando paquetes añadidos, actualizados o eliminados y cualquier CVE conocido de **GitHub Advisory Database**.

Aplicar Dependency Review como una puerta estricta previa a la fusión requiere agregar el workflow **`actions/dependency-review-action`** y marcar su comprobación como obligatoria en los rulesets del repositorio:

```yaml
name: "Dependency Review"

on:
  pull_request:
    branches: ["main"]

permissions:
  contents: read

jobs:
  dependency-review:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Repository
        uses: actions/checkout@v4

      - name: Dependency Review
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
          comment-summary-in-pr: always
```

Este workflow rechaza pull requests que introduzcan cualquier versión de dependencia con vulnerabilidad `high` o `critical` (`fail-on-severity: high`) o cualquier paquete con una licencia copyleft restringida (`deny-licenses`), mientras publica un comentario resumen claro directamente en el PR. Observa que también puedes usar `allow-licenses` en lugar de `deny-licenses` (mutuamente excluyentes) cuando la política legal exige una lista explícita de permitidos como `MIT, Apache-2.0, BSD-3-Clause`.

:::warning Las comprobaciones de estado obligatorias necesitan disparadores consistentes
Si marcas `dependency-review` o `CodeQL` como **comprobación de estado obligatoria** en un ruleset de repositorio o regla de protección de rama, asegúrate de que el workflow se active en `pull_request` dirigido a `main` sin omitir PRs sin cambios en manifiestos mediante `on.pull_request.paths`. La acción `dependency-review-action` finaliza en segundos en PRs sin ediciones de manifiestos, manteniendo satisfechas limpiamente las comprobaciones de fusión.
:::

## Capa 3: Resiliencia continua posterior a la fusión

Las puertas preventivas de push y PR detienen secretos y vulnerabilidades **conocidas** en el momento de entrada, pero código que pasó limpiamente en enero puede volverse vulnerable en marzo cuando se publica un nuevo CVE en GitHub Advisory Database o se lanza una nueva consulta CodeQL.

Cerrar esa ventana posterior a la fusión completa el ciclo shift-left:

- **Alertas y security updates de Dependabot**: Cruza continuamente el dependency graph contra registros GHSA recién revisados y abre automáticamente PRs dirigidos que actualizan paquetes vulnerables a versiones parcheadas.
- **Version updates de Dependabot con `groups`**: Mantiene las dependencias actualizadas proactivamente mediante programaciones en `.github/dependabot.yml` y agrupa actualizaciones menores o de parche en PRs por lotes para que las actualizaciones de seguridad se apliquen sin problemas sin romper APIs mayores.
- **Ejecuciones programadas de CodeQL**: Los disparadores `schedule` semanales o nocturnos reevalúan `main` frente a paquetes de consultas CodeQL actualizados, haciendo aflorar patrones recién detectables en **Security campaigns** donde Agentic o Copilot Autofix acelera la remediación.

Al diseñar `.github/dependabot.yml` para la resiliencia de Capa 3, agrupa dependencias relacionadas en únicos PRs por lotes (por ejemplo, agrupando semanalmente actualizaciones menores y de parche de `@aws-sdk/*`) y configura `open-pull-requests-limit` con criterio para que los equipos de ingeniería revisen menos PRs de dependencias bien probados en lugar de decenas de alertas fragmentadas. Combinado con Push Protection en la Capa 1 y comprobaciones de PR en la Capa 2, la automatización continua en la rama base evita que la deuda técnica se acumule en silencio.

:::predict Predice antes de comprobar: un ingeniero añade una nueva dependencia `"evil-utils": "1.0.2"` (con CVE `Critical` conocido y licencia `AGPL-3.0`) a `package.json` y `package-lock.json` en un PR dirigido a `main`. Secret Protection Push Protection pasa, y CodeQL no encuentra problemas en los archivos `.js` de la aplicación. ¿Qué control shift-left detiene este PR antes de la fusión?
**Dependency Review (`actions/dependency-review-action`)** emparejado con una comprobación de estado obligatoria en el ruleset del repositorio. Push Protection solo busca secretos, y CodeQL analiza código fuente en lugar de metadatos de licencias o avisos de paquetes de terceros. Dependency Review inspecciona el diff del manifiesto y hace fallar el PR tanto por `fail-on-severity` como por `deny-licenses`.
:::

Volviendo al equipo de ingeniería de comercio electrónico, activar **Push Protection** en todos los repositorios, emparejar **rulesets de CodeQL en PR** con **Copilot Autofix**, imponer `actions/dependency-review-action` para CVEs High+ y licencias restringidas y mantener activos los **Dependabot security updates** en `main` elimina las rotaciones de credenciales tras la fusión y detecta cambios riesgosos antes de que termine la revisión.
