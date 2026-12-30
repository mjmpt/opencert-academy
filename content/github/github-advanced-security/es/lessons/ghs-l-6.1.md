---
id: ghs-l-6.1
exam: github-advanced-security
lang: es
title: "Desplegar las suites de GitHub Security en empresa, organización y repositorios"
summary: "Planifica despliegues escalonados de GitHub Code Security y GitHub Secret Protection en los niveles de empresa, organización y repositorio, considerando las diferencias arquitectónicas entre GHEC y GHES."
---

:::brief Despliegue de seguridad empresarial en entornos en la nube y locales
Una empresa manufacturera global opera 14 organizaciones en GitHub Enterprise Cloud (GHEC) junto con una instancia aislada de GitHub Enterprise Server (GHES) que ejecuta repositorios propietarios de firmware embebido. La dirección adquirió licencias independientes de **GitHub Secret Protection** para los 1,200 desarrolladores y de **GitHub Code Security** para los 450 ingenieros que construyen plataformas orientadas a clientes. El equipo de plataforma necesita un plan de despliegue por fases que respete los límites de licencias, distinga los derechos entre repositorios públicos y privados, y tenga en cuenta las restricciones de infraestructura de GHES.
:::

## Comprender las suites de GitHub Security y el alcance de licencias

GitHub ofrece sus capacidades de seguridad de aplicaciones mediante dos productos modulares (anteriormente empaquetados exclusivamente como **GitHub Advanced Security**, o GHAS):

- **GitHub Secret Protection**: Incluye alertas de secret scanning, push protection, comprobaciones de validez para tokens de socios compatibles, patrones secretos personalizados y detección genérica de contraseñas asistida por IA.
- **GitHub Code Security**: Incluye análisis de código con CodeQL y SARIF de terceros, Copilot Autofix, Dependabot security updates y reglas de auto-triage, y aplicación de Dependency Review.

Ambas suites miden el consumo de licencias por **committers activos** durante una ventana móvil de **90 días** en **repositorios privados e internos** donde el producto está habilitado. Si un desarrollador realiza commits en cinco repositorios privados habilitados dentro de la misma empresa, GitHub cuenta a ese desarrollador como **un único** puesto de committer con licencia. En GitHub.com, los **repositorios públicos** reciben las funciones principales de code scanning, secret scanning y seguridad de dependencias sin costo de licencia adicional y sin consumir puestos de pago.

Dado que GitHub ofrece Code Security y Secret Protection de forma independiente, una empresa puede habilitar **Secret Protection** ampliamente en todas las organizaciones (para detener fugas de credenciales en todas partes) mientras acota **Code Security** a organizaciones de aplicaciones de alto riesgo o a oleadas de despliegue gradual.

## Jerarquía de despliegue multinivel: empresa, organización y repositorio

Desplegar suites de seguridad un repositorio a la vez genera deriva de configuración y deja desprotegidos los repositorios recién creados. En su lugar, GitHub estructura la administración en tres niveles anidados:

1. **Nivel de empresa**: Los propietarios de empresa supervisan el consumo total de committers activos, definen **políticas de seguridad empresariales** (controlando si las organizaciones pueden habilitar Code Security o Secret Protection, o prohibiéndolas en organizaciones específicas) y crean **configuraciones de seguridad empresariales** que pueden publicarse en organizaciones miembro.
2. **Nivel de organización**: Los Organization Owners y **Security Managers** crean o aplican **configuraciones de seguridad** (como *GitHub recommended* o configuraciones personalizadas) en todos los repositorios, grupos seleccionados de repositorios o repositorios recién creados de forma predeterminada. Realizan el seguimiento de adopción, tendencias de alertas y brechas de cobertura en **Security Overview**.
3. **Nivel de repositorio**: Los administradores de repositorio habilitan o personalizan funciones (por ejemplo, cambiar CodeQL de default setup a un workflow avanzado `.github/workflows/codeql.yml`) a menos que una configuración de seguridad de organización o empresa bloquee explícitamente esos ajustes mediante imposición (`Enforce`).

Una secuencia probada de despliegue empresarial avanza en cuatro etapas:

1. **Visibilidad base (Semana 1)**: Habilitar **Security Overview** y el dependency graph en las organizaciones objetivo, y estimar el recuento de committers activos desde **Enterprise Settings > Billing** (o mediante la REST API) antes de activar interruptores de imposición.
2. **Defensa de credenciales en el push (Semanas 2 a 3)**: Desplegar primero **Secret Protection** con **Push Protection** en repositorios privados e internos para detener nuevas fugas de inmediato mientras los equipos clasifican alertas históricas de secretos.
3. **Piloto de Code Security sin bloqueo (Semanas 4 a 6)**: Habilitar **Code Security** (comenzando con **default setup** de CodeQL y la suite de consultas `default`) en repositorios piloto sin rulesets que bloqueen fusiones, verificando la capacidad de los runners y la adopción de Autofix.
4. **Imposición y campañas (Semana 7 en adelante)**: Adjuntar **rulesets** de rama que bloqueen alertas High/Critical recién introducidas en `main`, habilitar el **descarte delegado de alertas** y lanzar **security campaigns** para reducir alertas heredadas.

:::exam-lens Comportamiento entre repositorios públicos y privados
Recuerda cómo cambia la visibilidad la disponibilidad de funciones y licencias en GH-500. En GitHub.com, los **repositorios públicos** incluyen análisis de CodeQL, secret scanning y Dependency Review sin puestos de pago, mientras que los **repositorios privados e internos** requieren licencias activas de **GitHub Code Security** o **GitHub Secret Protection** por cada committer activo en 90 días. Ten en cuenta también que las **funciones exclusivas de empresa** como Enterprise Security Overview y los rulesets de gobernanza empresarial siguen requiriendo niveles de licencia Enterprise.
:::

## Comparar GitHub Enterprise Cloud (GHEC) y GitHub Enterprise Server (GHES)

Aunque tanto GHEC como GHES comparten los mismos flujos principales de CodeQL, Secret Protection y Dependabot, los entornos autoalojados de GHES introducen dependencias operativas que cambian la forma en que los administradores despliegan y mantienen las funciones de seguridad.

| Capacidad operativa | GitHub Enterprise Cloud (GHEC) | GitHub Enterprise Server (GHES) |
|---|---|---|
| **Alojamiento de runners de Actions** | Runners estándar y más grandes alojados por GitHub disponibles de inmediato | Deben aprovisionarse runners de Actions autoalojados dimensionados para RAM/CPU de CodeQL |
| **Actualizaciones de CodeQL CLI y consultas** | Automáticas mediante `github/codeql-action` y default setup | Requiere sincronización periódica del paquete de acciones CodeQL o carga de paquetes sin conexión en redes aisladas |
| **GitHub Advisory Database** | Sincronización en vivo automática | Sincroniza mediante **GitHub Connect**; las instancias totalmente aisladas requieren importación manual del paquete de avisos |
| **Funciones impulsadas por IA (Copilot Autofix, detección IA de secretos)** | Disponibles de forma nativa mediante servicios en la nube de GitHub (cuando la política lo habilita) | Requiere versión compatible de GHES y conectividad en la nube / políticas de integración de Copilot; no disponible en instancias estrictamente aisladas sin red |
| **SKUs modulares independientes** | GitHub Code Security y Secret Protection disponibles por separado | Admitido en versiones recientes de GHES (3.17+); versiones anteriores usan licencia GHAS unificada |
| **Comprobaciones de validez de socios en secret scanning** | Habilitadas directamente por HTTPS | Requiere conectividad saliente (o reglas de GitHub Connect / proxy) para alcanzar endpoints externos de verificación de socios |

En **GHES**, la planificación de capacidad es la mayor restricción de despliegue. Habilitar default setup de CodeQL en 500 repositorios simultáneamente sin aprovisionar suficientes runners autoalojados de Actions encola compilaciones durante horas. Los administradores escalonan el despliegue por lotes de organizaciones, dimensionan runners autoalojados con suficiente RAM (al menos de 16 GB a 32 GB para monorrepositorios grandes de C++ o Java) y prealmacenan en caché el paquete de CodeQL en imágenes de runner o registros internos de paquetes cuando el acceso saliente a Internet está restringido.

:::warning GHES aislado y funciones dependientes de la nube
En un despliegue de GHES aislado o sin conexión HTTPS saliente hacia GitHub.com, la sincronización automática de **GitHub Connect**, las **comprobaciones de validez de socios** en vivo para secret scanning y los servicios alojados en la nube de **Copilot Autofix** no pueden alcanzar endpoints externos. Planifica programaciones manuales de sincronización del paquete de CodeQL y de Advisory Database, y apóyate en el análisis determinista de CodeQL y guías internas de remediación en instancias aisladas.
:::

## Rastrear la cobertura del despliegue con Security Overview

Durante un despliegue en organización o empresa, **Security Overview** actúa como plano de control central. Desde **Organization > Security > Overview** (o **Enterprise > Code Security**), los Security Managers inspeccionan cuatro vistas principales:

- **Vista Coverage**: Muestra qué repositorios tienen Code Security (CodeQL default o advanced setup), Secret Protection, Push Protection, alertas de Dependabot y Dependency Review habilitados frente a deshabilitados.
- **Vista Risk**: Muestra los recuentos de alertas abiertas en los tres pilares (`Code scanning`, `Secret scanning`, `Dependabot`) filtrables por equipo, visibilidad del repositorio, gravedad o antigüedad de la alerta.
- **Vistas Alerts**: Enumeran alertas entre repositorios para que los Security Managers puedan lanzar **security campaigns** o detectar debilidades sistémicas (por ejemplo, `CWE-79` en 20 repositorios frontend).
- **Metrics / Enablement trends**: Rastrean la velocidad de apertura frente al cierre de alertas, bloqueos de push protection de secretos y tasas de omisión a lo largo del tiempo.

```bash
# Comprobar el resumen de configuraciones de Code Security de la organización con GitHub CLI
gh api /orgs/acme-mfg/code-security/configurations \
  --jq '.[] | {id, name, target_type, code_scanning_default_setup, secret_scanning, secret_scanning_push_protection}'
```

:::predict Predice antes de comprobar: tu empresa tiene 300 desarrolladores que realizan commits en repositorios privados en `org-web` (donde solo está habilitado Secret Protection) y 100 de esos mismos desarrolladores también realizan commits en repositorios privados en `org-core` (donde están habilitados tanto Secret Protection como Code Security). ¿Cuántos puestos de **Secret Protection** y cuántos de **Code Security** se consumen en toda la empresa?
La empresa consume **300** puestos de Secret Protection (contando committers activos únicos entre ambas organizaciones sin contar dos veces a los 100 desarrolladores superpuestos) y **100** puestos de Code Security (únicamente los desarrolladores que realizan commits en repositorios donde Code Security está habilitado).
:::

Volviendo al despliegue manufacturero global, el equipo de plataforma habilita primero **Secret Protection** en las 14 organizaciones de GHEC, escalona default setup de **Code Security** en repositorios piloto y configura importaciones programadas sin conexión de paquetes de CodeQL y Advisory Database junto con runners autoalojados de Actions dedicados de 32 GB para el entorno aislado de firmware en GHES.
