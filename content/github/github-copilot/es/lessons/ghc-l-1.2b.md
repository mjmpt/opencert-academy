---
id: ghc-l-1.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.2
lang: es
title: Operación responsable de GitHub Copilot en flujos de trabajo en equipo
summary: Establezca gobernanza de equipo, responsabilidad humana en la revisión, límites de aprobación de agentes y prácticas de transparencia
  para operar Copilot.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
  title: Review AI-generated code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - human expertise
  - pull requests
  - best practices
- url: https://docs.github.com/en/copilot/get-started/enterprise-ai-governance
  title: Adopting GitHub Copilot in your enterprise (GitHub Docs)
  checked: 2026-12-26
  expect:
  - governance controls
  - audit logs
  - getting approval of GitHub Copilot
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
Seis meses después de desplegar GitHub Copilot Business, una empresa SaaS ve duplicarse el volumen de pull requests, mientras los revisores de código se quejan de pull requests masivos de 1,500 líneas asistidos por IA que mezclan refactorización, nuevas funciones y pruebas generadas en un solo commit. Un ingeniero también pregunta si Copilot code review puede satisfacer la regla de cumplimiento de dos revisores del repositorio para que los revisores humanos no tengan que mirar cambios rutinarios. Debe definir prácticas operativas responsables para la organización de ingeniería.
:::

## Lo que necesita saber

### Responsabilidad humana y titularidad de la revisión

Operar GitHub Copilot de forma responsable significa mantener responsables a los ingenieros humanos en cada punto de decisión. Ni las sugerencias en línea de Copilot ni Copilot cloud agent asumen la propiedad legal, de seguridad u operativa del código fusionado. En un equipo, el autor del pull request sigue siendo responsable de comprender cada línea que envía, explicar por qué el diseño encaja en el sistema y confirmar que las comprobaciones automatizadas reflejan los requisitos reales.

- **Valores predeterminados de Copilot code review**: Por defecto, Copilot code review publica una revisión `Comment` en lugar de `Approve` o `Request changes`, por lo que no cuenta para las aprobaciones humanas requeridas en las protecciones de rama. Incluso cuando se configura para aprobar, los equipos regulados mantienen obligatorias las aprobaciones de code owners humanos para las ramas de producción.
- **Pull requests pequeños y revisables**: La programación de alto rendimiento con IA facilita generar diffs sobredimensionados. Los equipos responsables imponen pull requests pequeños y delimitados para que los revisores humanos puedan inspeccionar realmente la lógica, el manejo de errores y los límites de seguridad en lugar de ojear miles de líneas.
- **Transparencia en los flujos de trabajo**: Los equipos documentan dónde está aprobada la asistencia de IA, comparten custom instructions bajo control de versiones (`.github/copilot-instructions.md`) y preservan la visibilidad de auditoría para las acciones agénticas.

### Control de operaciones agénticas y permisos

A medida que los equipos pasan de autocompletados en línea a agent mode, Copilot CLI y Copilot cloud agent, la operación responsable requiere salvaguardas operativas explícitas.

- **Puntos de control con intervención humana**: En agent mode del IDE y en Copilot CLI, los desarrolladores revisan los planes propuestos antes de la ejecución (usando Plan mode o `/plan`), inspeccionan los diffs de archivos transmitidos y confirman los comandos de terminal antes de ejecutarlos, salvo que se aprueben explícitamente listas de permitidos estrechas.
- **Entornos delimitados de cloud agent**: Para Copilot cloud agent, los conjuntos de reglas del repositorio gobiernan las ramas protegidas, y los administradores controlan la configuración personalizada del entorno, las reglas de firewall y las listas de servidores MCP permitidos para que los agentes no puedan exfiltrar tokens ni llamar a API externas no aprobadas.
- **Auditabilidad y gobernanza de políticas**: Los administradores de empresa y de organización supervisan los cambios de políticas, las asignaciones de puestos y la actividad de agentes en GitHub.com mediante el registro de auditoría (retenido durante 180 días y transmisible en streaming a un SIEM), teniendo presente que los prompts locales del IDE no se registran en el registro de auditoría empresarial.

### Alineación de normas del equipo, custom instructions y retroalimentación

La operación responsable funciona mejor cuando los estándares viven en el repositorio y no en la memoria informal. Los equipos codifican reglas de arquitectura, API prohibidas, expectativas de pruebas y listas de verificación de revisión en `.github/copilot-instructions.md` y `.github/instructions/*.instructions.md`. Cuando Copilot hace sugerencias útiles o poco útiles en GitHub.com o en IDE compatibles (cuando la política de la organización permite recopilar retroalimentación), los ingenieros envían valoraciones de pulgar arriba o abajo sin pegar datos confidenciales, y los líderes revisan las métricas de uso de Copilot junto con las tasas de defectos y los tiempos de ciclo de PR en lugar de medir líneas brutas de código generadas.

| Área operativa | Práctica de IA sin control | Práctica responsable de equipo con Copilot | Mecanismo de gobernanza |
| --- | --- | --- | --- |
| Tamaño de pull request | Volcados de IA de 1,500 líneas mezclando ediciones sin relación | PR pequeños de propósito único con revisión humana resumida | Plantillas de PR y normas de revisión del equipo |
| Autoridad de aprobación | Confiar en la revisión de IA para fusionar en `main` | Aprobaciones humanas de code owners requeridas junto con comprobaciones de CI | Conjuntos de reglas de rama del repositorio |
| Ejecución de agentes | `--allow-all` generalizado en terminales locales | Planificar primero, aprobaciones manuales o con `--allow-tool` estrictamente acotado | Modos de permiso de CLI y configuración gestionada por empresa |
| Estándares de código del equipo | Cada desarrollador redacta prompts de forma improvisada | Archivos compartidos de instrucciones y prompts bajo control de versiones | `.github/copilot-instructions.md` y `.github/prompts/` |
| Monitoreo de cumplimiento | Seguir solo tasa de aceptación o líneas generadas | Revisar registros de auditoría, alertas SIEM y métricas de defectos y seguridad | Registro de auditoría empresarial (`180` días) y streaming SIEM |

## Cómo funciona en la práctica

Lleve a la práctica las operaciones responsables en los estándares del repositorio, las plantillas de PR y las comprobaciones de gobernanza del administrador.

Primero, agregue una sección concisa en `.github/pull_request_template.md` para que los autores confirmen la validación del código asistido por IA antes de solicitar revisión:

```markdown
## Validation Checklist
- [ ] I reviewed all lines in this diff, including any AI-generated or agent-edited code.
- [ ] Unit and integration tests cover edge cases and failure paths, not just happy paths.
- [ ] No secrets, tokens, or new unvetted dependencies were introduced.
- [ ] Local build, linter, and security checks passed.
```

Segundo, estandarice las expectativas del equipo en `.github/copilot-instructions.md` para que Copilot respete automáticamente las salvaguardas operativas en VS Code, JetBrains, CLI y Copilot code review:

```markdown
# Team Engineering Standards
- Keep changes tightly scoped to the requested issue; avoid unrelated refactoring in the same diff.
- Require explicit error handling and structured logging without sensitive user fields.
- Flag any new external package or network call for security review before use.
```

Tercero, verifique la preparación de la organización y la auditoría utilizando la sintaxis de búsqueda del registro de auditoría de GitHub en GitHub.com (`Enterprise Settings > Audit log` u `Organization Settings > Audit log`):

```text
action:copilot
actor:Copilot
```

Filtrar por `action:copilot` muestra cambios de políticas o puestos (como `copilot.cfb_seat_assignment_created`), mientras que `actor:Copilot` rastrea las acciones agénticas en GitHub.com. Transmitir esos eventos a su SIEM conserva el historial más allá de la ventana de retención de 180 días del registro de auditoría de GitHub.

### Hacer visible la gobernanza en cada traspaso

El autor, el revisor, el propietario del repositorio y el administrador de la organización tienen responsabilidades distintas. El autor entiende y explica cada línea enviada. Los revisores evalúan el diseño y las pruebas. Los propietarios del repositorio configuran la protección de ramas y mantienen las instrucciones del repositorio. Los administradores de la organización deciden qué funciones de Copilot y ajustes de comentarios están disponibles. Un flujo claro asigna cada comprobación a uno de estos roles, en lugar de suponer que una revisión de IA o un estado correcto ya se hizo cargo.

Cuando un cambio de 1.500 líneas mezcla refactorización, funciones y pruebas generadas, conviene dividirlo en solicitudes de incorporación de cambios que se puedan revisar por separado siempre que sea práctico. La división ayuda a relacionar cada cambio con un requisito y facilita localizar una regresión. Si no se puede separar el trabajo de forma segura, el autor aún puede agrupar los commits relacionados, aportar un resumen preciso e identificar los archivos y pruebas de mayor riesgo. Hay que inspeccionar las pruebas generadas para confirmar que comprueban resultados importantes y no solo la salida actual del código.

Use instrucciones del repositorio para conservar expectativas estables como las versiones de runtime compatibles, las bibliotecas aprobadas, los comandos de compilación y el registro prohibido. Use archivos de instrucciones específicos de rutas cuando distintos directorios necesiten reglas diferentes. Estos archivos dan contexto a Copilot; no sustituyen las comprobaciones del compilador, las reglas de rama ni los controles de acceso. Una plantilla de solicitud de incorporación de cambios puede pedir al autor que confirme que leyó el diff, ejecutó las comprobaciones pertinentes y declaró las dependencias nuevas. Mantenga la lista breve para que se complete en vez de copiarse mecánicamente.

Un registro de auditoría puede ayudar al administrador a revisar cambios de políticas, eventos de asignación de plazas y actividad de agentes en GitHub.com. No contiene una transcripción de todos los prompts del IDE local. No defina un objetivo de supervisión suponiendo que esos prompts se registran. Combine los eventos de auditoría disponibles con los registros de revisión de solicitudes, resultados de CI, informes de defectos y hallazgos de seguridad. Las métricas deben ayudar al equipo a descubrir controles débiles, no premiar más líneas generadas ni fusiones más rápidas a costa de la revisión cuidadosa.

:::predict Evidencia: una solicitud de incorporación de cambios de 1.500 líneas mezcla refactorización y funciones, y el repositorio exige dos aprobaciones humanas; la revisión de Copilot publica por defecto una revisión `Comment`. ¿Qué debe hacer el equipo?
Respuesta: divida el trabajo en cambios de alcance acotado cuando sea práctico, mantenga las aprobaciones humanas requeridas y exija que el autor y los revisores inspeccionen el diff y la evidencia de pruebas pertinente.
:::

```oca-lab
{
  "id": "ghc-l-1.2b-review-governance",
  "type": "branch",
  "title": "Mantener revisables los cambios asistidos por IA",
  "prompt": "Use la solicitud sintética y la evidencia de aprobación del repositorio para elegir un flujo revisable.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Una solicitud de incorporación de cambios de 1.500 líneas mezcla una refactorización, una función nueva y pruebas generadas. Los revisores no pueden identificar rápidamente el cambio de comportamiento. ¿Qué debe hacer el autor?",
      "choices": [
        {
          "label": "Mantener todo el diff y pedir a Copilot que lo resuma como único material de revisión.",
          "verdict": "avoid",
          "outcome": "La lógica subyacente y las aserciones de prueba siguen sin examinarse.",
          "explain": "Un resumen ayuda a navegar, pero no sustituye la lectura del diff."
        },
        {
          "label": "Dividirla en solicitudes de incorporación de cambios de alcance acotado cuando sea seguro y explicar en la descripción los archivos y pruebas que no se puedan separar.",
          "verdict": "best",
          "outcome": "Los revisores pueden relacionar cada cambio con su requisito y su evidencia.",
          "explain": "Un alcance menor ayuda a inspeccionar el comportamiento en vez de hojear un diff sin relación.",
          "next": "approval"
        },
        {
          "label": "Eliminar las pruebas generadas para acortar el diff sin revisar su propósito.",
          "verdict": "avoid",
          "outcome": "Puede perderse cobertura útil y el código sigue sin verificarse.",
          "explain": "Inspeccione las aserciones y conserve las pruebas que validan requisitos importantes."
        }
      ]
    },
    "approval": {
      "prompt": "Copilot publicó una revisión `Comment`, pero las reglas de rama exigen dos aprobaciones humanas. ¿Se puede fusionar la solicitud solo con esa revisión?",
      "choices": [
        {
          "label": "Sí. Trate cualquier comentario de revisión automatizado como una de las aprobaciones humanas requeridas.",
          "verdict": "avoid",
          "outcome": "No se cumple el requisito de aprobación configurado.",
          "explain": "El estado de revisión y la identidad del revisor importan para la regla de rama."
        },
        {
          "label": "Sí, si CI está en verde, porque las comprobaciones automatizadas sustituyen la revisión.",
          "verdict": "avoid",
          "outcome": "Aún falta la segunda revisión humana.",
          "explain": "La evidencia de CI y la aprobación humana cumplen funciones distintas."
        },
        {
          "label": "No. Mantenga las dos aprobaciones humanas requeridas y verifique las comprobaciones y la explicación del autor antes de fusionar.",
          "verdict": "best",
          "outcome": "Se mantiene el límite de aprobación declarado por el repositorio.",
          "explain": "Una revisión Comment predeterminada no satisface el requisito de aprobación humana."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Medir el éxito de Copilot únicamente por líneas de código aceptadas**: Un alto volumen de aceptación sin dar seguimiento a errores escapados, hallazgos de seguridad o latencia de revisión premia diffs inflados y sin revisar.
- **Permitir que Copilot code review sustituya la revisión humana entre pares**: Las revisiones automatizadas de IA detectan muchos errores con rapidez, pero no comprenden el apetito de riesgo organizacional ni los compromisos de negocio.
- **Permitir que los agentes se ejecuten sin control sobre archivos no relacionados**: Omitir `/plan` o no delimitar los conjuntos de trabajo produce diffs extensos que agotan la atención del revisor.
- **Asumir que el registro de auditoría empresarial captura los prompts locales del IDE**: El registro de auditoría registra cambios de políticas, eventos de puestos y acciones de agentes en GitHub.com, no los prompts individuales escritos en el editor local de un desarrollador.
- **Habilitar funciones en vista previa en repositorios regulados sin evaluación**: Las capacidades en vista previa pueden cambiar de comportamiento o carecer de cobertura completa de políticas; pruébelas primero en repositorios que no sean de producción.
:::

:::exam-lens Enfoque del examen
- Sepa que los desarrolladores humanos conservan la responsabilidad del código asistido por IA, y que Copilot code review emite por defecto revisiones `Comment` que no omiten las aprobaciones humanas requeridas.
- Identifique cómo los equipos operan Copilot de forma segura: PR pequeños y acotados, custom instructions compartidas, conjuntos de reglas de rama, aprobaciones de agentes con intervención humana y registros de auditoría respaldados por SIEM.
- Distinga lo que registra el registro de auditoría de GitHub (cambios de políticas, asignaciones de puestos, actividad de agentes en GitHub.com durante 180 días) de lo que excluye (texto de prompts en el IDE local).
- Comprenda por qué planificar antes de la ejecución de agentes y mantener las salvaguardas del repositorio bajo control de versiones evitan derivas en el equipo.
:::

## Resumen

- La operación responsable de Copilot requiere responsabilidad humana, PR pequeños y revisables, y aprobaciones humanas obligatorias en ramas protegidas.
- Los equipos codifican normas de arquitectura, seguridad y pruebas en custom instructions compartidas del repositorio y listas de verificación de PR.
- Los flujos agénticos se mantienen seguros mediante vistas previas con `/plan`, permisos de herramientas delimitados, conjuntos de reglas de rama y entornos en la nube controlados.
- Los administradores supervisan la postura de gobernanza con registros de auditoría (`action:copilot`, `actor:Copilot`), streaming SIEM y métricas de calidad en lugar de volumen bruto de código.
