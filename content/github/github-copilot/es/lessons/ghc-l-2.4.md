---
id: ghc-l-2.4
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-2.4
lang: es
title: Gestión de políticas y disponibilidad de funciones en toda la organización
summary: Configura las políticas de Copilot para empresas y organizaciones, habilita Copilot code review, incluidas las revisiones sin licencia,
  y gestiona la disponibilidad en los IDE y GitHub.com.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/manage-policies
  title: Managing policies and features for GitHub Copilot in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - cannot override that setting at the organization level
  - opt in to preview features
  - copilot policies
- url: https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-organization/enable-copilot-code-review
  title: Enabling GitHub Copilot code review in your organization (GitHub Docs)
  checked: 2026-12-18
  expect:
  - allow reviews without a copilot license
  - ai credit paid usage
  - copilot code review
- url: https://docs.github.com/en/copilot/reference/supported-surfaces-for-policies
  title: Supported surfaces for GitHub Copilot policies (GitHub Docs)
  checked: 2026-12-18
  expect:
  - supported surfaces
  - copilot in github mobile
  - mcp servers in copilot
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
Un administrador de empresa gestiona tres organizaciones de GitHub bajo una cuenta de GitHub Enterprise Cloud: `core-payments`, `internal-tools` y `sandbox-labs`. Los requisitos de cumplimiento exigen bloquear en todas partes las sugerencias que coincidan con código público, mantener desactivados los servidores MCP en `core-payments` y permitir que `sandbox-labs` los pruebe, habilitar Copilot code review incluso para contratistas que no tengan una licencia individual de Copilot y evitar que las funciones en versión preliminar aparezcan en los IDE de los equipos de producción. Debes configurar correctamente las políticas de empresa y organización.
:::

## Lo que necesitas saber

### Jerarquía de políticas de empresa y organización y resolución de conflictos

Con **Copilot Business** y **Copilot Enterprise**, la gobernanza comienza en el nivel de empresa (**Enterprise > AI controls**) y se extiende a las organizaciones (**Organization Settings > Copilot > Policies**). Entender la precedencia de las políticas es esencial para GH-300:

- **Controles de empresa con tres estados**: Para la mayoría de las políticas, el propietario de una empresa elige **Enabled** (forzado para todas las organizaciones), **Disabled** (forzado para todas las organizaciones) o **Let organizations decide** (delega el control a cada propietario de organización). Cuando una empresa fuerza `Enabled` o `Disabled`, los propietarios de organización ven la configuración bloqueada y no pueden cambiarla.
- **Licencias asignadas por la empresa**: Los usuarios a quienes se concede Copilot directamente en el nivel de empresa, en lugar de a través de una organización, no se rigen por la opción "Let organizations decide". En su lugar, la configuración de empresa **Policies for enterprise-assigned users** define su estado predeterminado.
- **Conflictos entre varias organizaciones y empresas**: Si un desarrollador tiene licencias de Copilot de varias organizaciones dentro de la *misma* empresa y esas organizaciones establecen políticas en conflicto, suele prevalecer la política **menos restrictiva** (con excepciones documentadas). En cambio, si un usuario recibe licencias de *distintas* empresas, casi siempre se aplica la política **más restrictiva** entre las empresas. Cuando se incorpora a un suscriptor de un plan personal a un plan Business o Enterprise, se cancela su plan individual para que las preferencias personales no puedan eludir la política corporativa.

### Habilitar las políticas de Copilot code review

Las organizaciones pueden activar **Copilot code review** en **Organization Settings > Copilot > Policies** (a menos que la empresa lo haya bloqueado) y permitir que se revisen las solicitudes de incorporación de cambios incluso cuando sus autores no tengan una licencia de Copilot:

1. Asegúrate de que la organización (o empresa) tenga un plan de Copilot y un método de facturación registrado. No es estrictamente necesario asignar licencias pagadas de Copilot para habilitar las revisiones de código pagadas por la organización.
2. En **Billing**, configura **AI credit paid usage** como **Enabled** (o como **Enabled for selected products** y activa el uso pagado de AI Credits de Copilot).
3. Configura **Copilot code review** como **Enabled**.
4. Configura **Choose how members with a Copilot license are billed** como **Organization** (para que las revisiones no se detengan cuando se agoten los créditos Pro personales de un desarrollador).
5. Activa **Allow reviews without a Copilot license** para que las solicitudes de incorporación de cambios de colaboradores de la organización sin licencia también reciban revisiones de IA, pagadas con los AI Credits de la organización.

### Gestionar la disponibilidad de funciones en los IDE y GitHub.com

Hay políticas distintas para las diferentes superficies y capacidades de Copilot:

- **Capacidades de IDE y editores**: Las políticas controlan **Editor preview features**, **Suggestions matching public code**, **MCP servers in Copilot** (desactivados de forma predeterminada), **Configure models / custom models**, **Copilot Memory** y **Copilot CLI** frente a **The GitHub Copilot app** (son políticas distintas).
- **GitHub.com y Mobile**: **Copilot in GitHub.com** controla el chat web y la asistencia con repositorios, y muestra dos opciones adicionales de Business/Enterprise cuando está habilitada: **Opt in to user feedback collection** y **Opt in to preview features**. **Copilot in the cloud** controla las sesiones del agente en la nube (entornos aislados en la nube y GitHub Actions) y tiene una política secundaria, **Copilot in GitHub Mobile**. Para que funcione el acceso desde dispositivos móviles, deben estar habilitadas tanto la política principal como la secundaria.
- **Diferencias en la cobertura de las superficies**: No todas las políticas se aplican de la misma manera en cada superficie. Por ejemplo, Copilot in the cloud abarca los entornos aislados en la nube (predeterminados para las sesiones interactivas) y GitHub Actions (que se usan al asignar incidencias o mencionar a `@Copilot` en una PR), y los conectores MCP verificados funcionan en los entornos aislados en la nube, pero no en las sesiones de GitHub Actions.

| Requisito de gobernanza | Nivel de política y configuración | Efecto para los desarrolladores |
| --- | --- | --- |
| Bloquear coincidencias con código público en toda la empresa | Empresa: `Suggestions matching public code` = `Disabled` (Blocked) | Bloqueado en todas las organizaciones; los propietarios de organización no pueden permitir coincidencias |
| Permitir pruebas de MCP en una sola organización | Empresa: `MCP servers in Copilot` = `Let organizations decide`; `sandbox-labs` = `Enabled` | Solo los miembros de `sandbox-labs` pueden conectar servidores MCP |
| Habilitar Copilot en GitHub Mobile | Empresa/organización: `Copilot in the cloud` = `Enabled` Y `Copilot in GitHub Mobile` = `Enabled` | Ambas políticas, la principal y la secundaria, deben permitir el acceso |
| Evitar funciones beta no aprobadas en los IDE y la web | Organización: `Editor preview features` = `Disabled`; `Opt in to preview features` sin marcar | Los usuarios solo ven funciones disponibles de forma general |
| Revisar PR de autores sin licencia | Organización: `Copilot code review` = `Enabled`, facturado a `Organization`, `Allow reviews without a Copilot license` = activado | Los AI Credits de la organización pagan todas las revisiones de PR |

## Cómo funciona en la práctica

Implementa paso a paso el escenario de empresa, desde los controles de IA de la empresa hasta las políticas de organización.

Primero, en el nivel de **Enterprise** (**Enterprise > AI controls > Copilot > Policies**):

1. Configura **Suggestions matching public code** como **Disabled** (bloquear coincidencias con código público) para que ninguna organización pueda relajar las protecciones de propiedad intelectual.
2. Configura **MCP servers in Copilot** como **Let organizations decide** para que `core-payments` mantenga la función desactivada mientras `sandbox-labs` pueda activarla.
3. Configura **Editor preview features** como **Disabled** (o como **Let organizations decide** si solo `sandbox-labs` debe probar las funciones en versión preliminar).

Segundo, configura `core-payments` (**Organization Settings > Copilot > Policies**):

1. Confirma que **MCP servers in Copilot** esté configurado como **Disabled**.
2. Confirma que **Copilot in GitHub.com** esté configurado como **Enabled** y que **Opt in to preview features** esté desmarcado.
3. En **Billing**, habilita **AI credit paid usage**, habilita **Copilot code review**, configura la facturación de los miembros con licencia para que sea a cargo de **Organization** y activa **Allow reviews without a Copilot license**.
4. En **Copilot > Models**, permite solo los modelos de producción aprobados y deshabilita los modelos experimentales no aprobados.

Tercero, verifica la herencia de políticas con una cuenta de prueba en `core-payments`: abre VS Code y comprueba que las funciones en versión preliminar y las herramientas MCP sigan sin estar disponibles, mientras que las solicitudes de incorporación de cambios abiertas por un compañero sin licencia sigan activando Copilot code review.

:::predict `core-payments` tiene configurada y forzada a nivel de empresa la coincidencia con código público en Disabled; `sandbox-labs` necesita probar MCP y los equipos de producción no deben ver las funciones preliminares del editor. ¿Qué ajustes corresponden al nivel de empresa y cuáles quedan a elección de cada organización?

**Respuesta:** Mantenga la coincidencia con código público en Disabled a nivel de empresa para que las organizaciones no puedan relajarla. Configure MCP como Let organizations decide; déjelo en Disabled en `core-payments` y habilítelo solo en `sandbox-labs`. Mantenga deshabilitadas las funciones preliminares del editor en las organizaciones de producción.
:::

:::warning Errores habituales
- **Configurar `Copilot in GitHub Mobile` como Enabled cuando `Copilot in the cloud` está Disabled**: Como Mobile es una política secundaria de `Copilot in the cloud`, los usuarios pierden el acceso desde dispositivos móviles a menos que ambas políticas estén habilitadas.
- **Esperar que los propietarios de organización puedan cambiar una opción de empresa configurada como `Enabled` o `Disabled`**: Solo `Let organizations decide` permite personalizar la configuración en el nivel de organización.
- **Suponer que la política `Copilot CLI` también controla `The GitHub Copilot app`**: GitHub gestiona esas dos superficies con políticas distintas.
- **Dejar la facturación de Copilot code review a cargo de las licencias individuales**: Si los miembros usan créditos personales o no tienen una licencia de Copilot, las revisiones se detienen cuando se agotan los créditos o se omiten las PR de autores sin licencia, a menos que la organización pague y habilite las revisiones sin licencia.
- **Suponer que dos organizaciones de la misma empresa aplican la configuración más estricta**: Dentro de una misma empresa, las políticas en conflicto de distintas organizaciones suelen resolverse con la opción *menos restrictiva*, mientras que los conflictos entre empresas se resuelven con la opción *más restrictiva*.
:::

:::exam-lens Temas clave del examen
- Conoce las tres opciones de política de empresa (**Enabled**, **Disabled**, **Let organizations decide**) y las reglas de resolución de conflictos (la opción menos restrictiva entre organizaciones de una misma empresa y la más restrictiva entre empresas distintas).
- Ordena los pasos para habilitar **Copilot code review** en todas las PR, incluidos la activación del uso pagado de AI Credits, la facturación a la organización y la activación de **Allow reviews without a Copilot license**.
- Reconoce las políticas específicas de cada superficie (`Copilot in GitHub.com`, `Opt in to preview features`, `Opt in to user feedback collection`, `Copilot in the cloud` y su política secundaria `Copilot in GitHub Mobile`, `MCP servers in Copilot`, y las políticas distintas de CLI y la aplicación).
- Consulta la matriz de superficies compatibles para decidir dónde se aplica una política (IDE, entorno aislado en la nube, GitHub Actions, CLI, aplicación de Copilot, revisión de código).
:::

## Resumen

- Las políticas de empresa están por encima de las políticas de organización y pueden bloquear funciones globalmente o delegar su control mediante `Let organizations decide`.
- Las organizaciones habilitan Copilot code review, incluidas las revisiones de PR sin licencia, activando el uso pagado de AI Credits y la facturación a la organización.
- Hay políticas distintas para los IDE, CLI, la aplicación de Copilot, GitHub.com, los entornos aislados en la nube/Actions, GitHub Mobile, los servidores MCP, los modelos y las funciones en versión preliminar.
- Los conflictos de políticas se resuelven aplicando la opción menos restrictiva entre organizaciones de una empresa y la más restrictiva entre empresas distintas.
