---
id: ghs-l-1.2
exam: github-advanced-security
lang: es
title: "Aplicación de SDLC seguro y estrategias preventivas frente a basadas en puertas"
summary: "Diseñe controles shift-left en codificación, pull requests y fusiones equilibrando bloqueos preventivos en push y PR frente a detección posterior al merge y flujos basados en puertas."
---

:::brief Retrospectiva de ingeniería tras un incidente
Durante un lanzamiento trimestral, un desarrollador confirmó por accidente una contraseña de base de datos de staging en una rama de funcionalidad, la corrigió en un commit posterior y fusionó la pull request. Como el equipo solo revisaba las alertas de secret scanning posteriores al merge una vez por semana, la credencial permaneció dentro del historial de Git durante cinco días antes de que un responsable de incidentes la detectara. Al mismo tiempo, otro equipo configuró comprobaciones estrictas que bloqueaban cualquier advertencia menor de estilo de código, deteniendo hotfixes urgentes y empujando a los ingenieros a pedir excepciones de administrador.
:::

## Mapeo de controles de seguridad en el SDLC

Un **ciclo de vida de desarrollo de software seguro (SDLC)** integra la verificación en cada etapa del desarrollador en lugar de tratar la seguridad como una auditoría manual justo antes del despliegue en producción. En GitHub, cada etapa corresponde a mecanismos distintos con diferente latencia de respuesta y costo de remediación:

1. **Autoría y commit local**: Los desarrolladores configuran `.gitignore`, hooks pre-commit y comprobaciones en el IDE, y evitan colocar tokens en código fuente, pruebas o definiciones de flujos de trabajo. Los hooks locales ayudan a detectar errores temprano, pero pueden omitirse con `--no-verify`, por lo que las organizaciones no pueden depender únicamente de validaciones en el cliente.
2. **Push al remoto (`git push`)**: **Push protection** evalúa los commits del lado del servidor antes de actualizar referencias en GitHub. Bloquear un secreto aquí impide que la credencial entre al historial remoto de Git, eliminando la necesidad de rotar una clave expuesta o reescribir el historial de commits con `git filter-repo`.
3. **Pull request y fusión (`pull_request`)**: Los **análisis de CodeQL en pull requests**, las comprobaciones de **Dependency Review Action** y los **branch rulesets** inspeccionan solo los cambios introducidos por la rama antes de que el código llegue a `main`. Bloquear un merge cuando una pull request introduce una biblioteca de severidad crítica o una inyección SQL de severidad alta mantiene limpia la rama `main`.
4. **Posterior al merge y monitoreo continuo**: Las ejecuciones programadas de **CodeQL**, el **secret scanning** histórico y las **Dependabot alerts** detectan CVE recién divulgados y nuevos patrones de secretos en código que era seguro cuando se fusionó.

Desplazar la seguridad hacia la izquierda reduce tanto el esfuerzo de ingeniería como el radio de impacto de los incidentes. Quitar un secreto antes de que `git push` tenga éxito toma treinta segundos; revocar una clave de producción filtrada, auditar registros en la nube, purgar el historial de Git en todos los clones de desarrolladores y cerrar un ticket de incidente abierto puede llevar horas.

## Estrategias preventivas frente a estrategias basadas en puertas

Los arquitectos de seguridad eligen entre controles **preventivos** (detener cambios riesgosos antes de que entren a una rama o repositorio) y flujos **basados en puertas y detección** (permitir que los commits o compilaciones avancen mientras se señalan hallazgos para revisión o se bloquean solo en puertas de lanzamiento). Ninguno de los modelos encaja a ciegas en cualquier base de código; imponer bloqueos estrictos de merge por reglas ruidosas sin calibrar destruye la confianza del desarrollador, mientras que depender únicamente de alertas pasivas deja expuestas las ramas de producción.

| Dimensión de estrategia | Controles preventivos | Controles basados en puertas y detección |
|---|---|---|
| **Mecanismos principales** | Push protection, bloqueo estricto de Dependency Review en PR, branch rulesets con comprobaciones de CodeQL en PR | Alertas de secretos posteriores al merge, análisis programados de CodeQL, Dependabot alerts, puertas manuales de revisión |
| **Punto de ejecución** | Antes de guardar el commit (`git push`) o antes de fusionar la PR | Después de entrar el código a la rama, o en puntos de control programados o de lanzamiento |
| **Costo de remediación** | Muy bajo (el secreto nunca entra al historial remoto; el paquete vulnerable nunca se fusiona) | Moderado a alto (requiere rotación de claves, limpieza de historial o PR de corrección urgente) |
| **Impacto de falsos positivos** | Alta fricción si no está calibrado (detiene el flujo del desarrollador de inmediato) | Baja fricción inmediata, mayor acumulación de alertas si no se revisan |
| **Mejor ajuste** | Reglas de alta confianza: tokens de socios, CVE críticos, licencias prohibidas, consultas CodeQL de alta precisión | Paquetes de reglas exploratorios, limpieza de deuda heredada, CVE recién publicados en dependencias existentes |

:::exam-lens Elegir el control adecuado según el riesgo
En GH-500, busque señales sobre **confianza** y **radio de impacto**. Las comprobaciones de alta confianza con consecuencias irreversibles, como claves API de socios codificadas entrando al historial de Git, exigen bloqueo **preventivo** mediante push protection. La deuda técnica heredada amplia o las reglas informativas ruidosas deben ejecutarse primero en modo de **detección o aviso** (o limitadas únicamente a los diffs de nuevas PR) mientras los equipos reducen las alertas existentes mediante campañas de seguridad.
:::

## Aplicar puertas en pull requests sin bloquear deuda heredada

Los equipos que adoptan GitHub Code Security en un monolito de diez años suelen dudar en activar comprobaciones de estado obligatorias porque el repositorio ya tiene 400 alertas de CodeQL o 30 paquetes desactualizados. GitHub resuelve esta tensión evaluando los **diffs de pull request** en lugar de hacer fallar una PR por problemas preexistentes en líneas no tocadas:

- **CodeQL en pull requests**: Por defecto, el análisis de CodeQL en pull requests reporta y hace fallar las comprobaciones de estado según las **nuevas alertas introducidas en la pull request** (y las alertas cuya severidad alcanza el umbral configurado en los ajustes de CodeQL del repositorio, como `Critical and High` o `All`), en vez de bloquear a un desarrollador que corrige un error ajeno.
- **Dependency Review Action**: Inspecciona el delta entre la rama base y la rama de origen en `package-lock.json`, `pom.xml`, `go.sum` u otros manifiestos. Una pull request falla solo cuando el diff **agrega o actualiza** una dependencia con una vulnerabilidad o licencia no permitida.
- **Repository rulesets**: Sustituyen a las antiguas reglas de protección de ramas por **rulesets** componibles a nivel de organización o repositorio que exigen comprobaciones de estado concretas (como `CodeQL` o `Dependency Review`) y umbrales de alertas de code scanning antes de fusionar hacia ramas protegidas como `main` o `release/*`.

A continuación se muestra un patrón práctico de flujo de trabajo en GitHub Actions que aplica puertas de seguridad previas al merge en `pull_request` limitando los fallos a riesgos altos o críticos:

```yaml
name: PR Security Gates
on:
  pull_request:
    branches: [ main ]

permissions:
  contents: read
  pull-requests: write
  security-events: read

jobs:
  dependency-gate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      - name: Check added dependencies and licenses
        uses: actions/dependency-review-action@v4
        with:
          fail-on-severity: high
          deny-licenses: GPL-3.0, AGPL-3.0
```

:::warning Omisiones de push protection sin gobernanza
Habilitar push protection por sí solo no garantiza cero secretos filtrados si cualquier desarrollador con acceso de escritura puede pulsar **bypass** sin supervisión. Combine push protection preventivo con **delegated bypass** para que los pushes rutinarios sigan siendo ágiles mientras las excepciones exigen aprobación de revisores o equipos de seguridad designados.
:::

## Equilibrio entre fricción y cobertura entre equipos

Al desplegar prácticas de SDLC seguro en toda una organización, mida tanto los **bloqueos preventivos** como la **velocidad de remediación de alertas** en **Security Overview**:

- **Cobertura de habilitación**: Rastree qué repositorios tienen activos push protection, Dependabot security updates y CodeQL, priorizando los servicios expuestos a internet y los repositorios con datos regulados.
- **Tasa de omisión y falsos positivos**: En las métricas de secret scanning de Security Overview, supervise con qué frecuencia los desarrolladores omiten push protection y por qué (`false_positive`, `used_in_tests` o `will_fix_later`). Un pico de omisiones `false_positive` en un patrón personalizado indica que el patrón requiere reglas de contexto más estrictas antes de mantenerlo en modo bloqueo.
- **Tiempo medio de remediación (MTTR)**: Compare qué tan rápido cierran los equipos las alertas recién introducidas frente al backlog histórico. Si las comprobaciones de PR bloquean fallos nuevos con precisión mientras las campañas de seguridad atacan las 20 principales alertas heredadas por sprint, mejoran tanto la velocidad de entrega como la postura de seguridad.

:::predict Prediga antes de comprobar: un equipo habilita `actions/dependency-review-action@v4` con `fail-on-severity: high` en `pull_request`, y un desarrollador abre una PR modificando `README.md` en un repositorio que ya tiene 15 alertas de Dependabot de severidad alta en `package-lock.json`. ¿Fallará el trabajo de Dependency Review en esa PR?
No. Dependency Review evalúa los **cambios de dependencias (delta)** introducidos por la pull request respecto a la rama destino. Como `README.md` no introduce cambios vulnerables en manifiestos ni lockfiles, la comprobación de la PR pasa, manteniendo la deuda existente desacoplada del trabajo de funcionalidad no relacionado.
:::

## Laboratorio de decisión: seleccionar controles SDLC por carga de trabajo

Use el árbol de decisión siguiente para elegir el equilibrio correcto entre bloqueos preventivos y detección basada en puertas en distintos escenarios de ingeniería.

```oca-lab
{
  "id": "ghs-l-1-2-sdlc-strategy",
  "type": "branch",
  "title": "Selector de estrategia SDLC para equipos de ingeniería",
  "prompt": "Evalúe cada escenario de repositorio y elija la estrategia de control en GitHub que previene fugas reales sin detener el trabajo de ingeniería no relacionado.",
  "trademark": "Escenario ilustrativo de flujo de seguridad basado en la documentación de GitHub. GitHub es una marca comercial de GitHub, Inc. OpenCert Academy no está afiliada ni respaldada por GitHub.",
  "start": "payments-repo",
  "nodes": {
    "payments-repo": {
      "prompt": "Escenario 1: En un microservicio de pagos se envió un token de staging a una rama de funcionalidad y luego se eliminó en un segundo commit. ¿Qué control evita que la credencial entre jamás en el historial remoto de Git?",
      "choices": [
        {
          "label": "Habilitar GitHub Secret Protection con push protection en el repositorio.",
          "verdict": "best",
          "outcome": "Bloqueo preventivo de secretos aplicado",
          "explain": "Push protection inspecciona los pushes en el servidor antes de actualizar referencias remotas, deteniendo secretos de socios y genéricos antes de que entren al historial de Git.",
          "next": "legacy-monolith"
        },
        {
          "label": "Programar una revisión semanal en Security Overview de alertas de secret scanning posteriores al merge.",
          "verdict": "avoid",
          "outcome": "Persiste la exposición posterior al merge",
          "explain": "Las alertas posteriores al merge detectan secretos filtrados solo después de que el commit ya quedó almacenado en el historial de Git, exigiendo rotación de credenciales y limpieza de historial."
        }
      ]
    },
    "legacy-monolith": {
      "prompt": "Escenario 2: Un monolito Java heredado tiene 250 alertas existentes de CodeQL y 18 alertas abiertas de Dependabot. La dirección quiere bloquear nuevos fallos de severidad alta en pull requests sin congelar hoy todas las correcciones de errores. ¿Qué debe configurar?",
      "choices": [
        {
          "label": "Exigir análisis de CodeQL en PR (bloqueando solo nuevas alertas altas o críticas) y Dependency Review Action en pull requests, mientras organiza la deuda heredada en una campaña de seguridad.",
          "verdict": "best",
          "outcome": "Puertas de PR limitadas al delta combinadas con campaña de remediación",
          "explain": "Las comprobaciones en PR evalúan los cambios introducidos en el diff de la PR, evitando regresiones sin bloquear correcciones no relacionadas, mientras las campañas de seguridad reducen las alertas existentes."
        },
        {
          "label": "Bloquear cada pull request del repositorio siempre que exista cualquier alerta abierta de Dependabot o CodeQL en la rama predeterminada.",
          "verdict": "avoid",
          "outcome": "El desarrollo se detiene por el backlog ajeno",
          "explain": "Bloquear todas las PR por deuda preexistente en la rama predeterminada paraliza parches urgentes y empuja a los equipos a desactivar las comprobaciones."
        }
      ]
    }
  }
}
```

## Aplicación de las lecciones de la retrospectiva

Volviendo al incidente del lanzamiento trimestral, dos cambios concretos eliminan ambos modos de fallo:

- **Detener secretos en la puerta**: Habilitar **push protection** para que una contraseña de base de datos de staging o una clave API se rechace antes de que el primer commit salga de la estación de trabajo del desarrollador, en lugar de esperar días a una revisión de alertas posterior al merge.
- **Limitar las puertas de PR a diffs y severidades de alta señal**: Exigir comprobaciones de CodeQL en PR y `actions/dependency-review-action` con severidad `high` o `critical` mediante rulesets de repositorio, gestionando los hallazgos informativos de menor severidad y la deuda histórica con análisis programados y campañas de seguridad.
