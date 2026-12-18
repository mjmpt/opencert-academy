---
id: ghc-l-1.2b
exam: github-copilot
lang: es
title: "Operación responsable de GitHub Copilot en flujos de trabajo en equipo"
summary: "Establezca gobernanza de equipo, responsabilidad humana en la revisión, límites de aprobación de agentes y prácticas de transparencia para operar Copilot."
---

## Escenario

Seis meses después de desplegar GitHub Copilot Business, una empresa SaaS ve duplicarse el volumen de pull requests, mientras los revisores de código se quejan de pull requests masivos de 1,500 líneas asistidos por IA que mezclan refactorización, nuevas funciones y pruebas generadas en un solo commit. Un ingeniero también pregunta si Copilot code review puede satisfacer la regla de cumplimiento de dos revisores del repositorio para que los revisores humanos no tengan que mirar cambios rutinarios. Debe definir prácticas operativas responsables para la organización de ingeniería.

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

## Errores comunes

- **Medir el éxito de Copilot únicamente por líneas de código aceptadas**: Un alto volumen de aceptación sin dar seguimiento a errores escapados, hallazgos de seguridad o latencia de revisión premia diffs inflados y sin revisar.
- **Permitir que Copilot code review sustituya la revisión humana entre pares**: Las revisiones automatizadas de IA detectan muchos errores con rapidez, pero no comprenden el apetito de riesgo organizacional ni los compromisos de negocio.
- **Permitir que los agentes se ejecuten sin control sobre archivos no relacionados**: Omitir `/plan` o no delimitar los conjuntos de trabajo produce diffs extensos que agotan la atención del revisor.
- **Asumir que el registro de auditoría empresarial captura los prompts locales del IDE**: El registro de auditoría registra cambios de políticas, eventos de puestos y acciones de agentes en GitHub.com, no los prompts individuales escritos en el editor local de un desarrollador.
- **Habilitar funciones en vista previa en repositorios regulados sin evaluación**: Las capacidades en vista previa pueden cambiar de comportamiento o carecer de cobertura completa de políticas; pruébelas primero en repositorios que no sean de producción.

## Enfoque del examen

- Sepa que los desarrolladores humanos conservan la responsabilidad del código asistido por IA, y que Copilot code review emite por defecto revisiones `Comment` que no omiten las aprobaciones humanas requeridas.
- Identifique cómo los equipos operan Copilot de forma segura: PR pequeños y acotados, custom instructions compartidas, conjuntos de reglas de rama, aprobaciones de agentes con intervención humana y registros de auditoría respaldados por SIEM.
- Distinga lo que registra el registro de auditoría de GitHub (cambios de políticas, asignaciones de puestos, actividad de agentes en GitHub.com durante 180 días) de lo que excluye (texto de prompts en el IDE local).
- Comprenda por qué planificar antes de la ejecución de agentes y mantener las salvaguardas del repositorio bajo control de versiones evitan derivas en el equipo.

## Resumen

- La operación responsable de Copilot requiere responsabilidad humana, PR pequeños y revisables, y aprobaciones humanas obligatorias en ramas protegidas.
- Los equipos codifican normas de arquitectura, seguridad y pruebas en custom instructions compartidas del repositorio y listas de verificación de PR.
- Los flujos agénticos se mantienen seguros mediante vistas previas con `/plan`, permisos de herramientas delimitados, conjuntos de reglas de rama y entornos en la nube controlados.
- Los administradores supervisan la postura de gobernanza con registros de auditoría (`action:copilot`, `actor:Copilot`), streaming SIEM y métricas de calidad en lugar de volumen bruto de código.
