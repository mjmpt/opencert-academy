---
id: ghs-l-6.2
exam: github-advanced-security
lang: es
title: "Configurar default setups, configuraciones de seguridad personalizadas y herencia"
summary: "Aplica configuraciones recomendadas por GitHub y personalizadas, gestiona asignaciones predeterminadas para nuevos repositorios y controla la herencia y las anulaciones por imposición."
---

:::brief Deriva entre 250 repositorios de ingeniería
Un equipo de plataforma empresarial habilitaba anteriormente las funciones de seguridad manualmente repositorio por repositorio. En seis meses, 40 repositorios recién creados se lanzaron sin Push Protection, en 18 repositorios los mantenedores locales desactivaron Dependabot security updates y 12 repositorios con compilaciones C++ personalizadas fallaron cuando alguien intentó sobrescribir accidentalmente sus workflows avanzados de CodeQL. Estandarizar mediante **configuraciones de seguridad de GitHub** con valores predeterminados explícitos y reglas de herencia evita la deriva de configuración sin romper pipelines personalizados.
:::

## Configuraciones recomendadas por GitHub frente a configuraciones personalizadas

Una **configuración de seguridad (security configuration)** es una plantilla reutilizable de ajustes de habilitación que abarca Supply Chain Security, Code Security y Secret Protection, y que los propietarios de organización o empresa adjuntan a repositorios en masa.

GitHub ofrece dos tipos de configuración en **Organization Settings > Code security > Configurations**:

1. **Configuración recomendada por GitHub (`GitHub recommended`)**: Una línea base integrada y no editable mantenida por GitHub. Habilita dependency graph, alertas de Dependabot, Dependabot security updates, CodeQL default setup (suite estándar `default`), secret scanning y push protection sin bloquear (`Enforce`) los ajustes frente a cambios a nivel de repositorio. Usa *GitHub recommended* al incorporar repositorios estándar rápidamente sin reglas de gobernanza personalizadas.
2. **Configuraciones de seguridad personalizadas (`Custom security configurations`)**: Plantillas editables donde los administradores especifican interruptores exactos para cada función de seguridad, eligen suites de consultas (`default` frente a `security-extended`) y modelos de amenazas para CodeQL default setup, habilitan **descarte delegado de alertas** o **omisión delegada**, activan la detección genérica de secretos sin proveedor y deciden si **Imponer (`Enforce`)** esos ajustes.

| Función de configuración | GitHub recommended | Configuración de seguridad personalizada |
|---|---|---|
| **Interruptores editables** | No (línea base gestionada por GitHub) | Sí (control total por función: `Enabled`, `Disabled` o `Not set`) |
| **Bloqueo por imposición** | No impuesta (admins de repo pueden cambiar ajustes locales) | Configurable (`Enforce` bloquea ajustes gestionados frente a cambios de admins de repo) |
| **Elección de suite CodeQL** | Suite estándar `default` | Selecciona `default` o `security-extended`, más modelo de amenazas `remote` / `local` |
| **Flujos delegados** | Usa valores predeterminados estándar | Configura explícitamente omisión delegada de push y descarte delegado de alertas |
| **Asignación predeterminada para repos nuevos** | Puede establecerse como predeterminada de la org | Puede establecerse como predeterminada por separado para repos **públicos** y **privados/internos** |

## Definir valores predeterminados y gestionar la herencia `"Not set"`

Cada configuración de seguridad personalizada te permite establecer cada capacidad individual en uno de tres estados:

- **`Enabled`**: Activa la función en cada repositorio adjunto (para CodeQL default setup, configura default setup salvo que la configuración avanzada se gestione según tu ajuste de sobrescritura).
- **`Disabled`**: Desactiva la función en cada repositorio adjunto.
- **`Not set`**: Deja completamente intacto el ajuste actual del repositorio para esa función.

Usar **`Not set`** estratégicamente es esencial en organizaciones heterogéneas. Supón que 200 repositorios usan CodeQL default setup, mientras que 15 repositorios C++ ejecutan configuraciones avanzadas personalizadas en `.github/workflows/codeql.yml`. Si adjuntas indiscriminadamente una configuración impuesta con **Code scanning default setup: `Enabled`**, entras en conflicto o deshabilitas workflows avanzados según el alcance. En su lugar, crea dos configuraciones:

1. **`Tier-1 Standard Apps`** (establecida como predeterminada para nuevos repositorios privados/internos): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: Enabled (`security-extended`)**.
2. **`Tier-1 Custom Build Apps`** (aplicada explícitamente a los 15 repositorios C++): `Enforced`, **Secret Protection: Enabled**, **Push Protection: Enabled**, **Dependabot alerts & security updates: Enabled**, **Code scanning default setup: `Not set`** (dejando intactos los archivos `.github/workflows/codeql.yml` personalizados mientras mantiene bloqueados Secret Protection y Dependabot).

```json
{
  "name": "Tier-1 Custom Build Apps",
  "description": "Enforces Secret Protection and Dependabot while preserving custom CodeQL workflows",
  "enforcement": "enforced",
  "dependency_graph": "enabled",
  "dependabot_alerts": "enabled",
  "dependabot_security_updates": "enabled",
  "code_scanning_default_setup": "not_set",
  "secret_scanning": "enabled",
  "secret_scanning_push_protection": "enabled",
  "secret_scanning_validity_checks": "enabled"
}
```

:::exam-lens Cómo interactúan `"Not set"` y `"Enforced"`
En GH-500, recuerda dos reglas sobre las configuraciones **Enforced**:
1. Solo los campos establecidos explícitamente en **`Enabled`** o **`Disabled`** quedan bloqueados por la imposición; cualquier campo establecido en **`Not set`** permanece bajo el control del administrador del repositorio.
2. Cuando marcas una configuración como **predeterminada para repositorios recién creados** (configurada por separado para repositorios **públicos** frente a **privados e internos**), cada nuevo repositorio hereda automáticamente esa configuración al crearse, eliminando la brecha donde ocurre un primer push antes de activar las funciones de seguridad.
:::

## Aplicar configuraciones y default setup a escala

Al habilitar **default setup** de CodeQL en decenas o cientos de repositorios a la vez (ya sea mediante una configuración de seguridad o mediante **Bulk actions** en **Security Overview > Coverage**), GitHub ejecuta una comprobación automática previa de elegibilidad en cada repositorio:

- GitHub inspecciona los lenguajes detectados en el repositorio.
- Si un repositorio contiene únicamente **lenguajes no compatibles** o ya utiliza un workflow de CodeQL en **advanced setup**, GitHub informa por qué default setup no pudo aplicarse limpiamente en lugar de hacer fallar compilaciones en silencio.
- Donde es elegible, GitHub aprovisiona default setup con la suite de consultas elegida (`default` o `security-extended`) y el modelo de amenazas (`remote` o `remote, local`), encolando de inmediato análisis iniciales de línea base.

También puedes inspeccionar y crear configuraciones personalizadas de forma programática mediante la GitHub REST API antes de desplegarlas entre unidades de negocio:

```bash
# Crear una configuración de seguridad personalizada de organización con GitHub CLI
gh api -X POST /orgs/acme-org/code-security/configurations \
  -f name="Tier-1 Standard Apps" \
  -f description="Enforced Secret Protection, Dependabot, and CodeQL default setup" \
  -f dependency_graph="enabled" \
  -f dependabot_alerts="enabled" \
  -f dependabot_security_updates="enabled" \
  -f code_scanning_default_setup="enabled" \
  -f secret_scanning="enabled" \
  -f secret_scanning_push_protection="enabled" \
  -f secret_scanning_validity_checks="enabled" \
  -f enforcement="enforced"
```

Al desplegar default setup a escala desde **Security Overview > Coverage**, filtra primero los repositorios por cobertura de lenguajes, estado activo o visibilidad. Excluir repositorios archivados y repositorios con lenguajes no compatibles mantiene los diagnósticos de despliegue enfocados en fallos de compilación accionables en lugar de advertencias ruidosas de elegibilidad.

## Resolver conflictos con workflows avanzados existentes

Una pregunta frecuente de despliegue es qué ocurre cuando una organización habilita **Code scanning default setup** mediante una configuración de seguridad en un repositorio que ya ejecuta un workflow personalizado `.github/workflows/codeql.yml`. Por diseño, un repositorio no puede ejecutar CodeQL default setup y un workflow avanzado de CodeQL simultáneamente porque ambos mecanismos competirían por el mismo almacén de alertas de CodeQL.

Al aplicar una configuración que establece `code_scanning_default_setup` en `enabled`, GitHub comprueba si existen configuraciones avanzadas previas. A menos que un administrador elija explícitamente sobrescribir las configuraciones avanzadas (o desvincule el archivo de workflow anterior), GitHub preserva los workflows personalizados u omite los repositorios en conflicto e informa el estado del conflicto en el resumen del despliegue. Para organizaciones que mantienen una mezcla de microservicios estándar y aplicaciones compiladas especializadas, mantener dos configuraciones personalizadas dedicadas (`Enabled` para aplicaciones estándar, `Not set` para repositorios con workflow propio) proporciona una herencia predecible sin borrar accidentalmente pipelines de C++ ajustados manualmente ni consultas personalizadas.

También puedes imponer **configuraciones de seguridad empresariales** creadas a nivel de empresa y distribuidas hacia las organizaciones miembro. Una configuración propiedad de la empresa garantiza que cada organización de la compañía parta de la misma línea base de seguridad validada, mientras permite a los Organization Owners gestionar ajustes locales no impuestos o asignar configuraciones específicas de la organización cuando la política empresarial lo permite.

:::warning Las configuraciones impuestas anulan los interruptores locales del repositorio
Una vez que se adjunta una configuración de seguridad personalizada **Enforced** a un repositorio, los administradores de repositorio ven esos controles atenuados en **Settings > Code security** con un aviso que indica gestión por una configuración de organización o empresa. Para conceder a un repositorio individual una excepción temporal (por ejemplo, deshabilitar Dependabot security updates en un servicio archivado), debes desacoplar ese repositorio hacia una configuración de excepción separada o establecer el campo específico en `Not set` en la plantilla impuesta.
:::

:::predict Predice antes de comprobar: tu organización crea una configuración personalizada llamada `Baseline-Dev` con `Push protection: Enabled`, `Code scanning default setup: Not set` y `Enforcement: Enforced`, y la establece como predeterminada para nuevos repositorios privados. Se crea el nuevo repositorio `billing-worker`, y un Repository Admin abre Settings para desactivar Push Protection y habilitar CodeQL default setup. ¿Qué acción tiene éxito?
Desactivar Push Protection queda **bloqueado** porque Push Protection está explícitamente en `Enabled` dentro de una configuración `Enforced`. Habilitar CodeQL default setup **tiene éxito** porque `code_scanning_default_setup` está en `Not set` en `Baseline-Dev`, dejando a los administradores del repositorio libertad para configurar CodeQL localmente.
:::

Volviendo al parque de 250 repositorios de ingeniería, el equipo de plataforma asigna una configuración personalizada impuesta como **predeterminada para todos los repositorios privados e internos recién creados**, aplica la configuración estándar en 235 microservicios y aplica una segunda configuración impuesta con `code_scanning_default_setup: not_set` a los 15 repositorios C++ personalizados para que sus workflows avanzados permanezcan intactos mientras Secret Protection y Dependabot siguen bloqueados.
