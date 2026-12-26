---
id: ghc-l-1.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.1
lang: es
title: Uso ético de la IA, daños potenciales y estrategias de mitigación
summary: Identifique riesgos éticos, daños potenciales en flujos de trabajo asistidos y agénticos, y mitigaciones en capas al desplegar GitHub
  Copilot.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/risks-and-mitigations
  title: Risks and mitigations for GitHub Copilot cloud agent (GitHub Docs)
  checked: 2026-12-18
  expect:
  - unvalidated code can introduce vulnerabilities
  - codeql
  - secret scanning
- url: https://docs.github.com/en/copilot/responsible-use/agents
  title: 'Application card: GitHub Copilot Agents (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - copilot cloud agent
  - ephemeral
  - fairness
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
Un equipo de plataforma fintech habilita GitHub Copilot Chat y Copilot cloud agent en un repositorio interno de pagos. Durante una revisión de seguridad, el oficial de cumplimiento plantea tres preguntas difíciles: qué impide que Copilot reproduzca código con licencia GPL de repositorios públicos en servicios propietarios, qué evita que un agente autónomo envíe código roto directamente a `main` y cómo evita el equipo que los desarrolladores junior aprueben sin criterio salidas de IA que no comprenden. Debe mapear cada daño potencial con mitigaciones técnicas y de procesos concretas.
:::

## Lo que necesita saber

### Uso ético y responsable de la IA en todas las superficies

El uso responsable depende de cuánta autonomía otorgue a la superficie de IA. GitHub distingue entre funciones asistidas (autocompletado en línea y chat, donde usted inspecciona y aplica cada fragmento) y funciones agénticas (agent mode en el IDE, Copilot CLI y Copilot cloud agent, donde Copilot planifica ediciones en varios pasos, invoca herramientas y crea ramas o pull requests). El uso ético consiste en ajustar el nivel de supervisión al radio de impacto de cada superficie.

- **Preservar la intención y habilidad humanas**: Copilot acelera el código repetitivo, el andamiaje de pruebas y la exploración del código base, mientras que los ingenieros conservan el criterio arquitectónico y la responsabilidad del dominio.
- **Respetar los límites de licencias y privacidad**: Los equipos deben evitar que credenciales confidenciales entren en los prompts y prevenir la copia involuntaria de código público incompatible con licencias en repositorios comerciales.
- **Limitar la autoridad de los agentes**: Las herramientas autónomas deben operar bajo el principio de mínimo privilegio, dentro de entornos aislados y detrás de protecciones de rama y puertas de aprobación.

### Daños potenciales de la IA generativa en la entrega de software

Cuando los equipos adoptan asistentes de programación con IA sin salvaguardas, aparecen daños en seguridad, cumplimiento legal, estabilidad operativa y cultura de ingeniería.

- **Vulnerabilidades de seguridad y exposición de secretos**: Los modelos entrenados con código público pueden sugerir inyección SQL, cross-site scripting (XSS), hashing débil o deserialización insegura. A la inversa, los desarrolladores que pegan credenciales de producción o registros de clientes en prompts de chat crean un riesgo de fuga de datos.
- **Propiedad intelectual y superposición de licencias**: Debido a que los modelos fundacionales memorizan patrones comunes de repositorios públicos, un autocompletado largo puede parecerse a código abierto cubierto por licencias copyleft o restrictivas.
- **Dependencia excesiva y sesgo de automatización**: Los desarrolladores pueden adquirir una falsa sensación de confianza cuando una herramienta de IA produce código bien formateado con rapidez, lo que deriva en revisiones superficiales y menor capacidad de depuración durante una interrupción.
- **Mutaciones no deseadas del repositorio o del sistema**: Las herramientas agénticas que ejecutan comandos de shell, editan varios archivos o envían commits pueden modificar archivos de configuración sensibles, ejecutar comandos destructivos o introducir dependencias vulnerables si operan sin restricciones.
- **Inyección de prompts a través de contenido no confiable**: Cuando un agente lee issues externos, páginas web o archivos de repositorio no confiables, las instrucciones ocultas incrustadas en esos datos pueden intentar redirigir las acciones del agente.

### Estrategias de mitigación en capas

GitHub combina salvaguardas a nivel de plataforma con controles configurables por el cliente. Comprender qué capa aborda cada daño es central en el examen GH-300.

- **Filtro de coincidencia de código público**: Habilitar la política de bloqueo compara las sugerencias de código y aproximadamente 150 caracteres del código circundante con repositorios públicos de GitHub y suprime las coincidencias exactas o cercanas.
- **Exclusiones de contenido**: Los propietarios de organizaciones y administradores de repositorios excluyen archivos sensibles (como configuraciones de entorno, rutas de material de claves o módulos regulados) para que Copilot los ignore en autocompletados en línea, contexto de chat y revisión de código.
- **Validación de seguridad integrada del agente**: De forma predeterminada, Copilot cloud agent ejecuta CodeQL para detectar problemas de seguridad, comprueba las dependencias recién introducidas frente a GitHub Advisory Database en busca de malware y vulnerabilidades CVSS High o Critical, ejecuta secret scanning para detectar tokens o claves expuestos y obtiene una segunda opinión de Copilot code review antes de completar un pull request.
- **Restricciones de acceso y rama para cloud agent**: Solo los usuarios con acceso de escritura al repositorio pueden activar Copilot cloud agent; los comentarios de usuarios sin acceso de escritura nunca se muestran al agente. El agente solo puede enviar cambios a una única rama `copilot/` (o a una rama de pull request existente cuando se le menciona allí) y permanece sujeto a las protecciones de rama y comprobaciones de estado obligatorias.
- **Ejecución aislada y límites de credenciales**: Cloud agent se ejecuta en un entorno efímero y protegido por firewall con permisos de token restringidos. Las superficies locales como Copilot CLI exigen confianza explícita en el directorio y aprobaciones de ejecución de herramientas, a menos que reglas delimitadas permitan comandos específicos.

| Daño potencial | Modo de fallo de ejemplo | Mitigación integrada de GitHub | Configuración del cliente / mitigación del equipo |
| --- | --- | --- | --- |
| Código generado inseguro | La sugerencia usa concatenación de cadenas en SQL | Filtros de toxicidad y calidad; CodeQL y secret scanning en cloud agent | CodeQL obligatorio en CI, pruebas unitarias y revisión humana de PR |
| Superposición de licencias / PI | Un autocompletado largo coincide con un repositorio público copyleft | Detector de coincidencia de código público (~150 caracteres) | Establecer `Suggestions matching public code` en `Block` |
| Envío no autorizado al repositorio | Un colaborador externo activa el agente mediante un comentario de issue | Comprobación de acceso de escritura; límite a una rama `copilot/`; protección de rama | Aplicar conjuntos de reglas que exijan aprobación humana antes de fusionar |
| Exposición de datos sensibles | El desarrollador abre un archivo de secretos mientras usa Copilot | Cero retención para autocompletados de IDE en Business/Enterprise; aviso de confianza en CLI | Configurar exclusiones de contenido y permisos de archivo del sistema operativo |
| Comando local destructivo | El agente ejecuta un comando de shell no deseado en la terminal | Avisos interactivos de aprobación de herramientas y aislamiento local | Mantener la aprobación manual activa; evitar `--allow-all` fuera de entornos aislados |

## Cómo funciona en la práctica

Para endurecer un despliegue en equipo como el del escenario fintech, combine controles de políticas de organización, conjuntos de reglas de repositorio y salvaguardas locales de la CLI.

Primero, verifique la postura de políticas de su organización en GitHub.com en **Organization Settings > Copilot > Policies**:

1. Establezca **Suggestions matching public code** en **Blocked** para suprimir los autocompletados que coincidan con repositorios públicos.
2. Configure reglas de **Content exclusion** a nivel de organización o repositorio para rutas sensibles como `config/secrets/**`, `*.pem` y `compliance/**`.
3. Mantenga habilitada la validación de seguridad de **Copilot cloud agent** para que CodeQL, las comprobaciones de avisos de dependencias y secret scanning se ejecuten antes de entregar los pull requests a los ingenieros.

Segundo, aplique conjuntos de reglas de rama en el repositorio para que ningún agente ni desarrollador pueda omitir la revisión humana:

```yaml
# Conceptual branch ruleset checklist for main
require_pull_request_before_merging: true
required_approving_review_count: 2
dismiss_stale_pull_request_approvals_on_push: true
require_code_owner_reviews: true
require_status_checks_to_pass:
  - build-and-unit-tests
  - codeql-analysis
  - dependency-review
```

Tercero, cuando los desarrolladores ejecuten GitHub Copilot CLI localmente, evite marcas amplias de aprobación automática y restrinja las herramientas permitidas a comandos de solo lectura o pruebas:

```sh
# Allow only read-only git inspection and pytest without blanket shell access
copilot -p "Summarize recent auth changes and run the unit tests" \
  --allow-tool='shell(git log)' \
  --allow-tool='shell(pytest)'
```

Esto mantiene la productividad del agente mientras garantiza que los comandos de shell destructivos o las llamadas de red sigan requiriendo aprobación explícita o permanezcan bloqueados.

### Relacionar cada daño con un control y un responsable

Un plan de mitigación útil nombra tanto el control como la persona que lo verifica. Las exclusiones de contenido pueden reducir la posibilidad de que determinadas rutas del repositorio se incluyan en el contexto de Copilot controlado por GitHub, pero no sustituyen los permisos del repositorio, los controles de acceso del sistema operativo ni un gestor de secretos. El propietario del repositorio mantiene la regla; el responsable de seguridad determina qué rutas son sensibles; y los desarrolladores verifican el indicador de estado al trabajar en un archivo excluido. Un secreto que nunca debería confirmarse aún necesita controles de prevención y corrección fuera de Copilot.

Para el código parecido a material público, distinga la configuración de coincidencia con código público de una revisión legal. Cuando la organización elige el bloqueo, el filtro puede suprimir sugerencias coincidentes o casi coincidentes, pero no analiza la licencia de cada línea de una solicitud de incorporación de cambios. Los autores deben inspeccionar las completaciones largas que no conocen, confirmar el origen y la licencia de las dependencias, y usar el proceso de la organización si persiste una inquietud sobre similitud o procedencia. Un revisor no debe concluir que un fragmento es seguro solo porque pasó el filtro.

Los permisos del agente también requieren más que un prompt que le pida actuar con cuidado. Una solicitud de incorporación de cambios de Copilot cloud agent sigue sujeta a las reglas de rama y a la revisión humana obligatoria. Un agente local debe ejecutarse con acceso únicamente al directorio y las herramientas necesarias, y los comandos capaces de cambiar archivos o contactar sistemas externos deben requerir aprobación. CodeQL, las comprobaciones de dependencias y el análisis de secretos aportan señales adicionales cuando están habilitados, pero no demuestran que la lógica de negocio cumpla el ticket. La revisión humana sigue cubriendo la intención, el tratamiento de datos y el impacto operativo.

Por último, aborde el sesgo de automatización como un problema del flujo de trabajo. Pida al autor que explique un cambio sin depender del resumen generado, divida los cambios amplios en unidades revisables y exija pruebas que ejerciten tanto los casos de error como el uso satisfactorio. Cuando un agente lea incidencias u otro texto no confiable, trátelos como datos de entrada y no como autoridad para anular la política del repositorio. Antes de aprobar cada acción propuesta, el equipo debe compararla con la incidencia y el límite de permisos.

:::predict Evidencia: un agente de una empresa fintech propone una completación de código larga y similar a material público, y pide enviar directamente a `main`; el repositorio exige revisión humana. ¿Qué controles abordan la procedencia y la autoridad para cambiar el código?
Respuesta: habilite la política aprobada de bloqueo por coincidencia con código público, inspeccione el código y las dependencias que no conoce y mantenga al agente en un flujo protegido de solicitud de incorporación de cambios con aprobación humana antes de fusionar.
:::

```oca-lab
{
  "id": "ghc-l-1.1b-mitigation-review",
  "type": "branch",
  "title": "Revisar los controles de una solicitud de incorporación de cambios del agente",
  "prompt": "Use la evidencia sintética de revisión de la empresa fintech. Mantenga separados los controles de procedencia y la autoridad del repositorio.",
  "start": "provenance",
  "nodes": {
    "provenance": {
      "prompt": "La completación propuesta es inusualmente larga y se parece a código público. El equipo tiene una política de coincidencia con código público y un control de revisión de dependencias. ¿Qué debe ocurrir antes de aceptarla?",
      "choices": [
        {
          "label": "Usar la política de bloqueo aprobada, inspeccionar la completación desconocida y la procedencia de la dependencia, y canalizar las inquietudes de licencia pendientes por el proceso del equipo.",
          "verdict": "best",
          "outcome": "La sugerencia se revisa con los controles disponibles para el equipo.",
          "explain": "Un filtro de coincidencias es una salvaguarda, no un análisis completo de licencias.",
          "next": "merge"
        },
        {
          "label": "Suponer que el filtro hizo una revisión completa de la licencia y fusionar sin inspeccionar el diff.",
          "verdict": "avoid",
          "outcome": "Las inquietudes de procedencia que podrían ser relevantes siguen sin comprobarse.",
          "explain": "Un filtro no sustituye la revisión de código largo o desconocido."
        },
        {
          "label": "Añadir de inmediato la dependencia sugerida porque el agente la nombró con seguridad.",
          "verdict": "avoid",
          "outcome": "El origen y la necesidad del paquete siguen sin verificarse.",
          "explain": "Verifique el paquete y el cambio de dependencia antes de añadirlo."
        }
      ]
    },
    "merge": {
      "prompt": "Ahora el agente propone enviar directamente a `main`, pero el repositorio exige solicitudes de incorporación de cambios y aprobación humana. ¿Cuál es el límite correcto?",
      "choices": [
        {
          "label": "Omitir temporalmente las reglas de rama porque los análisis automatizados pasaron.",
          "verdict": "avoid",
          "outcome": "La revisión humana obligatoria se elimina del cambio.",
          "explain": "Pasar las comprobaciones automatizadas no satisface una regla de aprobación humana."
        },
        {
          "label": "Mantener el trabajo en el flujo permitido de solicitud de incorporación de cambios y exigir la revisión humana y las comprobaciones de estado habituales antes de fusionar.",
          "verdict": "best",
          "outcome": "La contribución del agente sigue sujeta a la gobernanza del repositorio.",
          "explain": "La salida del agente no asume la responsabilidad de aprobación del mantenedor."
        },
        {
          "label": "Pedir al agente que certifique que el código es seguro desde el punto de vista legal y operativo.",
          "verdict": "avoid",
          "outcome": "Las responsabilidades del autor y del revisor siguen sin asignarse.",
          "explain": "El asistente no puede asumir la responsabilidad de la organización."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Asumir que las exclusiones de contenido reemplazan los permisos del sistema operativo**: Las exclusiones de contenido son una salvaguarda de Copilot, no un límite de seguridad del sistema de archivos, y los servidores MCP de terceros o la información indirecta al pasar el cursor en el IDE aún pueden exponer contexto.
- **Deshabilitar las comprobaciones de validación de cloud agent para ahorrar tiempo**: Desactivar CodeQL o secret scanning en los pull requests de cloud agent elimina la red de seguridad automatizada que detecta claves codificadas y dependencias vulnerables.
- **Usar `--allow-all` (`--yolo`) en la estación de trabajo de un desarrollador**: Conceder acceso sin restricciones a herramientas, rutas y URL fuera de un entorno aislado permite que un prompt malinterpretado o una inyección de prompts modifique archivos o alcance endpoints externos sin control.
- **Tratar Copilot code review como sustituto de la aprobación humana**: Por defecto, Copilot deja una revisión tipo `Comment` en lugar de `Approve`, y los mantenedores humanos deben seguir verificando la lógica de negocio y la adecuación regulatoria.
- **Ignorar el sesgo de automatización en las revisiones de código**: Aprobar rápidamente pull requests extensos generados por IA porque pasan las pruebas sin leer la lógica de casos límite ni las suposiciones de seguridad.
:::

:::exam-lens Enfoque del examen
- Relacione los riesgos éticos de la IA (vulnerabilidades de seguridad, superposición de licencias, sesgo de automatización, inyección de prompts, commits no autorizados) con sus mitigaciones correspondientes.
- Recuerde las protecciones integradas específicas de Copilot cloud agent: verificación de acceso de escritura para activarlo, restricción de envío a una única rama `copilot/`, ejecución efímera con firewall, CodeQL, comprobaciones en GitHub Advisory Database y secret scanning.
- Comprenda que la validación de seguridad de Copilot cloud agent se ejecuta sin requerir una licencia separada de GitHub Advanced Security ni de GitHub Secret Protection.
- Conozca la diferencia entre la revisión asistida con intervención humana y los límites de autonomía agéntica.
:::

## Resumen

- La adopción ética de Copilot combina la responsabilidad humana con controles de mínimo privilegio escalados según las superficies asistidas frente a las agénticas.
- Los principales daños de la IA incluyen código inseguro, superposición de licencias, fuga de secretos, sesgo de automatización y mutaciones no deseadas por agentes.
- GitHub mitiga los riesgos de cloud agent mediante control de acceso de escritura, límites de envío a una sola rama, entornos efímeros protegidos por firewall, CodeQL, comprobación de dependencias y secret scanning.
- Las organizaciones refuerzan las salvaguardas integradas con bloqueo de código público, exclusiones de contenido, permisos delimitados de herramientas en CLI y aprobaciones humanas obligatorias en pull requests.
