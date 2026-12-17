---
exam: github-actions
lang: es
domain_names:
  gha-author: "Creación y gestión de flujos de trabajo"
  gha-consume: "Uso y diagnóstico de flujos de trabajo"
  gha-actions: "Creación y mantenimiento de acciones"
  gha-enterprise: "Administración empresarial de GitHub Actions"
  gha-secure: "Seguridad y optimización de la automatización"
level: Asociado
summary: Cree, diagnostique y proteja flujos de trabajo de GitHub Actions y acciones reutilizables en distintos repositorios.
audience: Administradores y desarrolladores que se preparan para la certificación de GitHub Actions y pueden leer YAML y revisar
  cambios en repositorios.
goal: Siga una ejecución desde su evento desencadenante hasta sus artefactos y elija controles que protejan los ejecutores
  compartidos, las credenciales y las versiones.
topics:
- Eventos, sintaxis de flujos de trabajo, trabajos y flujos de trabajo reutilizables
- Registros de ejecución, artefactos y solución de problemas
- Metadatos de acciones, entradas, salidas y control de versiones
- Políticas de la organización y administración de ejecutores
- Permisos de tokens, controles de la cadena de suministro y eficiencia de flujos de trabajo
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Learn how to avoid duplication when creating a workflow by reusing existing workflows
---

Un flujo de trabajo de lanzamiento se ejecuta correctamente en un repositorio y falla en otro. Ambos usan la misma acción. Empiece por el evento desencadenante, compare las entradas y los permisos del token, e inspeccione los registros del ejecutor para localizar el primer fallo.

Escribirá flujos de trabajo, diagnosticará ejecuciones omitidas o fallidas y decidirá cuándo empaquetar pasos repetidos como una acción. El curso también abarca la administración de ejecutores compartidos, las políticas de la organización, los artefactos de compilación y los controles de lanzamiento. Use un repositorio de pruebas con permisos limitados para comprobar un cambio antes de implementarlo en todos los equipos.
