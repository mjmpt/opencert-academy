---
id: ghc-l-2.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.2
lang: es
title: Configuración, funciones y comandos de GitHub Copilot CLI
summary: Instale, autentique y opere GitHub Copilot CLI en Linux, macOS y Windows mediante subcomandos principales y flujos de trabajo personalizados.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli
  title: GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - interactive interface
  - programmatic interface
  - shift + tab
- url: https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli
  title: Installing GitHub Copilot CLI (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '@github/copilot'
  - winget install github.copilot
  - brew install --cask copilot-cli
- url: https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference
  title: GitHub Copilot CLI command reference (GitHub Docs)
  checked: 2026-12-18
  expect:
  - copilot init
  - copilot mcp
  - copilot config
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
Un equipo de DevOps administra manifiestos de Kubernetes, canalizaciones de CI y scripts de despliegue en bash principalmente por SSH y multiplexores de terminal en lugar de dentro de un IDE gráfico. Solicitan una guía de configuración estandarizada para desplegar GitHub Copilot CLI en portátiles de desarrolladores (macOS, Windows PowerShell y Ubuntu Linux), autenticar limpiamente, conectar custom instructions y servidores MCP, y saber qué subcomandos de CLI sustituyen las búsquedas manuales en terminal.
:::

## Lo que necesita saber

### Qué es GitHub Copilot CLI y cómo beneficia a los desarrolladores

GitHub Copilot CLI es un agente de programación autónomo y nativo de terminal (`copilot`) incluido en todos los planes de GitHub Copilot (incluidos Copilot Free, Student, Pro, Pro+, Max, Business y Enterprise, sujeto a políticas de organización y empresa). En lugar de obligar a los ingenieros centrados en terminal a cambiar al navegador o al IDE, Copilot CLI se ejecuta directamente en el shell para responder preguntas sobre el código base, planificar implementaciones, editar archivos, ejecutar comandos de compilación y prueba e interactuar con issues y pull requests de GitHub.

Los beneficios clave incluyen:

- **Cero cambio de editor**: Funciona en shells de Linux, Terminal de macOS, PowerShell de Windows, WSL y sobre SSH o terminales integradas de IDE.
- **Dos modelos de ejecución**: Admite tanto **sesiones interactivas** conversacionales (`copilot`) como **automatización programática** de una sola ejecución (`copilot -p "..."`) para scripts y canalizaciones de CI.
- **Integración nativa con GitHub y extensibilidad**: Se conecta con custom instructions (`copilot init`), servidores MCP (`copilot mcp`), complementos (`copilot plugin`), habilidades de agente (`copilot skill`) y flujos de trabajo dinámicos (`copilot workflow run`).

### Requisitos previos de plataforma y pasos de instalación

Copilot CLI admite Linux, macOS (macOS 14 o posterior; Ventura 13.5+ en modo de mejor esfuerzo) y Windows (PowerShell 5.1 o PowerShell más reciente, además de WSL). En Linux se requieren las bibliotecas de ejecución de OpenSSL (`libssl` y `libcrypto` para OpenSSL 3 u OpenSSL 1.1.1 equivalente). Si recibe Copilot a través de una organización o empresa, su administrador debe mantener habilitada la política **Copilot CLI** (tenga en cuenta que es independiente de la política de la aplicación GitHub Copilot).

GitHub ofrece cuatro métodos oficiales de instalación:

1. **npm (todas las plataformas, requiere Node.js 22 o posterior)**: `npm install -g @github/copilot` (si `~/.npmrc` establece `ignore-scripts=true`, anúlelo con `npm_config_ignore_scripts=false npm install -g @github/copilot`).
2. **WinGet (Windows)**: `winget install GitHub.Copilot`.
3. **Homebrew (macOS y Linux)**: `brew install --cask copilot-cli`.
4. **Script de instalación (macOS y Linux)**: `curl -fsSL https://gh.io/copilot-install | bash` (o `wget -qO- https://gh.io/copilot-install | bash`), con variables de entorno opcionales `PREFIX` o `VERSION`.

Para autenticarse, ejecute `copilot login` desde el shell (con `--host HOST` opcional para entornos GHE.com) o escriba `/login` dentro de una sesión interactiva para completar OAuth. Windows y macOS también admiten inicio de sesión elegible de Microsoft Entra o proveedores de modelos personalizados (BYOK).

### Subcomandos clave de CLI y capacidades interactivas

Fuera de una sesión interactiva, el binario `copilot` expone subcomandos dedicados para configuración, personalización y actualizaciones:

- `copilot`: Inicia la interfaz interactiva de terminal, que alterna mediante `Shift + Tab` entre tres modos: **modo ask/execute** predeterminado, **modo plan** (analiza requisitos y construye un plan antes de editar) y **modo Autopilot** (ejecuta tareas multipaso de forma autónoma).
- `copilot config [KEY] [VALUE]`: Lee o actualiza ajustes de la CLI de forma no interactiva.
- `copilot init`: Genera custom instructions de Copilot adaptadas al repositorio actual.
- `copilot mcp`: Administra configuraciones de servidores de Model Context Protocol desde la línea de comandos.
- `copilot plugin` y `copilot skill`: Lista, instala, habilita, deshabilita o elimina complementos y habilidades de agente.
- `copilot completion SHELL`: Imprime scripts de autocompletado con tabulador para `bash`, `zsh` o `fish`.
- `copilot update` / `copilot version`: Actualiza el binario o comprueba el estado de la versión.
- `copilot app`: Abre mediante enlace profundo el directorio actual en una nueva sesión de la aplicación de escritorio de GitHub Copilot.
- `copilot help [TOPIC]`: Muestra ayuda enfocada para `billing`, `config`, `commands`, `environment`, `logging`, `monitoring`, `permissions`, `providers` y `sandbox`.

| Instalación / comando | Plataforma o alcance objetivo | Propósito principal |
| --- | --- | --- |
| `npm install -g @github/copilot` | Linux, macOS, Windows (Node.js 22+) | Instalación multiplataforma con npm |
| `winget install GitHub.Copilot` | Windows | Instalación nativa de paquete en Windows |
| `brew install --cask copilot-cli` | macOS y Linux | Instalación mediante cask de Homebrew |
| `curl -fsSL https://gh.io/copilot-install \| bash` | macOS y Linux | Instalador oficial de shell (admite `PREFIX` y `VERSION`) |
| `copilot login` / `/login` | Todas las plataformas | Autenticación OAuth (`--host` para GHE.com) |
| `copilot init` | Raíz del repositorio | Crea la estructura inicial de custom instructions del repositorio |
| `copilot mcp` | Entorno CLI | Configura herramientas MCP externas y fuentes de datos |

## Cómo funciona en la práctica

Recorra una configuración completa de desarrollador en Linux/macOS y la incorporación inicial de un repositorio desde la terminal:

```sh
# 1. Install GitHub Copilot CLI via the official script or npm
curl -fsSL https://gh.io/copilot-install | bash

# 2. Verify installation and enable bash tab completion
copilot version
copilot completion bash >> ~/.bashrc

# 3. Authenticate with GitHub via OAuth
copilot login

# 4. Initialize repository custom instructions and inspect CLI settings
cd ~/repos/platform-infra
copilot init
copilot config
```

Una vez autenticado, inspeccione los temas de ayuda antes de iniciar la automatización del equipo:

```sh
# Review permission rules and sandbox controls
copilot help permissions
copilot help sandbox

# Check configured custom instructions and MCP servers in the repo
copilot instruction
copilot mcp
```

Ejecutar `copilot instruction` lista todas las fuentes de custom instructions detectadas para el directorio de trabajo actual (nivel de usuario, `.github/copilot-instructions.md` y reglas específicas por ruta), confirmando que las sesiones de terminal siguen exactamente los mismos estándares que el IDE.

### Separar las comprobaciones de instalación, autenticación y permisos

Una instalación funcional es solo el primer punto de control. Después de instalar con un método aprobado para el sistema operativo, verifique que el ejecutable esté en la ruta de comandos esperada y use `copilot version` para registrar la versión instalada. Si el comando no se inicia, compruebe los requisitos previos documentados para esa plataforma, como el requisito de Node.js para npm o la dependencia de runtime de OpenSSL en Linux. Evite ejecutar repetidamente distintos instaladores hasta identificar qué requisito o política bloqueó el primer intento.

La autenticación es un paso distinto de la instalación. Use el flujo de inicio de sesión compatible con el host de GitHub que administra la cuenta del desarrollador. En un entorno administrado por una organización, confirme que esté habilitada la política pertinente de Copilot CLI; no suponga que una política separada de la aplicación Copilot habilita la CLI. No pegue un token OAuth en un ticket de soporte ni en el historial del shell. Si la autenticación falla, registre el host, la versión del cliente y el texto del error que no sea sensible; después, pida al administrador que confirme la licencia y la política.

Antes de usar la CLI en un repositorio del equipo, revise su aviso de confianza del directorio y decida si los archivos y comandos de ese directorio están dentro de la autoridad del operador. Use la interfaz interactiva para una tarea que se beneficie de preguntas y revisión humana. Use un prompt programático solo cuando la canalización pueda proporcionar todo el contexto necesario y capturar un resultado acotado. Ambos métodos pueden producir salidas incorrectas; la automatización no convierte una solicitud en lenguaje natural en un paso de compilación determinista.

Los temas de ayuda y las referencias de comandos son más seguros que adivinar un subcomando desconocido. `copilot help` puede dirigir al operador a documentación sobre permisos, configuración o aislamiento. Compruebe las instrucciones personalizadas y la configuración MCP solo después de que el equipo haya aprobado las fuentes e integraciones pertinentes. Un servidor configurado puede exponer datos o acciones adicionales, por lo que su propietario debe entender a qué puede acceder. Al terminar la incorporación, registre la versión instalada, el host de autenticación, el estado de la política, el origen de las instrucciones del repositorio y el modo de permisos de menor privilegio utilizado en la prueba.

:::predict Evidencia: el portátil Ubuntu tiene instalado el ejecutable de la CLI, pero `copilot login` falla; el equipo tiene una licencia asignada por la organización y una política de Copilot CLI controlada por un administrador. ¿Qué debe verificar a continuación el operador?
Respuesta: registre la versión del cliente y el error sin datos sensibles, confirme los requisitos de la plataforma y el host de GitHub correcto, y pida al administrador que verifique la licencia y la política independiente de CLI antes de reinstalar.
:::

:::warning Errores comunes
- **Instalar con Node.js anterior a la versión 22 o scripts npm bloqueados**: Usar `npm install -g @github/copilot` en un entorno Node antiguo o con `ignore-scripts=true` en `~/.npmrc` rompe la instalación salvo que se corrija.
- **Confundir la política de Copilot CLI con la política de la aplicación GitHub Copilot**: Las organizaciones controlan `Copilot CLI` y `The GitHub Copilot app` con políticas separadas; habilitar una no habilita automáticamente la otra.
- **Omitir las dependencias de ejecución OpenSSL en Linux**: La falta de paquetes `libssl`/`libcrypto` en contenedores Linux mínimos impide que el binario de la CLI arranque.
- **Usar inicio de sesión de Microsoft Entra en Linux**: La autenticación de Microsoft Entra para Copilot CLI solo es compatible en Windows y macOS; los entornos Linux usan GitHub OAuth o rutas de token/proveedor admitidas.
- **Ignorar `copilot help permissions` antes de ejecutar scripts**: No configurar o comprender las reglas de aprobación de herramientas provoca avisos interactivos inesperados o automatización bloqueada en scripts.
:::

:::exam-lens Enfoque del examen
- Defina GitHub Copilot CLI y distinga su modo interactivo (`copilot` con modos ask/execute, plan y Autopilot) de su modo programático (`copilot -p`).
- Conozca las rutas oficiales de instalación (`npm install -g @github/copilot` que requiere Node.js 22+, `winget install GitHub.Copilot`, `brew install --cask copilot-cli` y el script `gh.io/copilot-install`) y el requisito previo de OpenSSL en Linux.
- Relacione los subcomandos de CLI (`copilot login`, `copilot init`, `copilot config`, `copilot mcp`, `copilot plugin`, `copilot skill`, `copilot update`) con sus tareas.
- Reconozca que los administradores de organización y empresa pueden deshabilitar Copilot CLI de forma independiente mediante política.
:::

## Resumen

- GitHub Copilot CLI lleva la programación agéntica, la exploración de código base y la ejecución de tareas en GitHub directamente a terminales de Linux, macOS y Windows.
- La instalación funciona mediante npm (Node.js 22+), WinGet, Homebrew o el script oficial de instalación, seguido de `copilot login`.
- Los subcomandos clave gestionan configuración (`config`), custom instructions (`init`, `instruction`), servidores MCP (`mcp`), complementos (`plugin`), habilidades (`skill`) y actualizaciones (`update`).
- El modo interactivo admite modos ask/execute, plan y Autopilot alternados con `Shift + Tab`, mientras que el modo programático admite scripts no interactivos.
