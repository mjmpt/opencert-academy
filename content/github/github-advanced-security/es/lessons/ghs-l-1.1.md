---
id: ghs-l-1.1
exam: github-advanced-security
lang: es
title: "Suites de GitHub Security, niveles de licencia y arquitectura de análisis"
summary: "Distinga las funciones base de los planes de GitHub frente a GitHub Secret Protection y GitHub Code Security, comprenda el licenciamiento por active committer y ubique dónde se ejecutan las cargas de análisis."
---

:::brief Revisión de compras y auditoría del lunes por la mañana
Un director de ingeniería de una fintech está migrando 180 repositorios privados y 12 repositorios públicos de SDK hacia GitHub Enterprise Cloud. Finanzas quiere limitar las licencias de complemento de pago a los equipos que realmente necesitan bloqueo de secretos y análisis con CodeQL, mientras que Cumplimiento asume que todas las funciones de la pestaña Security vienen incluidas automáticamente en el precio base del puesto Enterprise. Antes de asignar repositorios a configuraciones de seguridad, debe separar lo que funciona en cualquier plan de GitHub de lo que exige GitHub Secret Protection o GitHub Code Security.
:::

## Cómo empaqueta GitHub sus capacidades de seguridad

GitHub divide su catálogo de seguridad en tres niveles: funciones base incluidas en todos los planes de GitHub, **GitHub Secret Protection** y **GitHub Code Security**. Históricamente, las organizaciones adquirían una única licencia agrupada denominada GitHub Advanced Security (GHAS). En el empaquetado actual del producto, GitHub separa la seguridad de secretos y la seguridad del código de aplicación en dos productos independientes disponibles para organizaciones de GitHub Team y GitHub Enterprise Cloud, mientras mantiene muchas funciones de análisis sin costo adicional para repositorios públicos en GitHub.com.

Comprender el límite entre las funciones base y las suites de pago evita errores de arquitectura al incorporar repositorios. Las capacidades base como las políticas de seguridad `SECURITY.md`, el **dependency graph**, las **Dependabot alerts**, las **Dependabot security updates** y las **Dependabot version updates** funcionan en todos los planes de GitHub, incluidos los repositorios privados en GitHub Free, GitHub Team y GitHub Enterprise. No necesita adquirir ninguno de los productos de pago de Advanced Security para recibir alertas de vulnerabilidades de Dependabot ni pull requests automáticas de actualización de seguridad.

**GitHub Secret Protection** cubre la prevención y detección de fugas de credenciales en repositorios privados e internos. Proporciona secret scanning en todo el historial de Git, issues, pull requests, discusiones y wikis, junto con push protection, comprobaciones de validez de socios (validity checks), detección de patrones genéricos, detección de secretos con IA, patrones regex personalizados y flujos de omisión delegada (delegated bypass). **GitHub Code Security** cubre el descubrimiento de vulnerabilidades y el cumplimiento en la cadena de suministro, incluidos el análisis de código con CodeQL, cargas de archivos SARIF de terceros, Copilot Autofix para alertas de code scanning, **dependency review** en pull requests y capacidades avanzadas de Dependabot como reglas personalizadas de triaje automático.

| Capacidad | Todos los planes de GitHub (públicos y privados) | Repositorios públicos en GitHub.com (gratis) | GitHub Secret Protection | GitHub Code Security |
|---|---|---|---|---|
| **Política de seguridad (`SECURITY.md`) y avisos** | Incluido | Incluido | Incluido | Incluido |
| **Dependency graph y Dependabot alerts** | Incluido | Incluido | Incluido | Incluido |
| **Dependabot security y version updates** | Incluido | Incluido | Incluido | Incluido |
| **Alertas de secret scanning y push protection** | Solo públicos | Incluido | Incluido (privados e internos) | No incluido |
| **Patrones de secretos personalizados y delegated bypass** | Públicos (limitado) / Orgs de pago | Parcial | Incluido | No incluido |
| **CodeQL code scanning y carga SARIF** | Solo públicos | Incluido | No incluido | Incluido (privados e internos) |
| **Dependency review y control en PR** | Solo públicos | Incluido | No incluido | Incluido (privados e internos) |
| **Paneles de Security Overview y campañas** | Solo evaluación de riesgo | N/D | Vistas y campañas de secretos | Vistas y campañas de código y cadena de suministro |

:::exam-lens Reconocer los límites de producto en GH-500
Los escenarios del examen suelen evaluar si un requisito exige **GitHub Secret Protection**, **GitHub Code Security** o ninguna licencia adicional. Si un repositorio privado solo necesita alertas de vulnerabilidades en dependencias y actualizaciones automáticas de versiones, Dependabot base lo resuelve en cualquier plan. Si un equipo necesita comprobaciones de dependency review en pull requests, SAST con CodeQL o ingestión de SARIF en un repositorio privado, requiere **GitHub Code Security**. Bloquear tokens codificados de forma rígida antes de que lleguen a una rama privada exige **GitHub Secret Protection**.
:::

## Visibilidad del repositorio y mecánica de licenciamiento

La visibilidad del repositorio modifica directamente lo que está habilitado y lo que consume una licencia de pago. En GitHub.com, los repositorios públicos reciben análisis con CodeQL, dependency review y alertas de secret scanning sin consumir puestos de complemento de pago. Además, GitHub ejecuta automáticamente el análisis de secretos de socios en todos los repositorios públicos y gists públicos para notificar a los proveedores de credenciales cuando se filtran claves abiertas, y los usuarios tienen push protection habilitada por defecto en sus pushes personales hacia repositorios públicos.

Para repositorios privados e internos dentro de una organización en GitHub Team o GitHub Enterprise Cloud, GitHub factura **GitHub Secret Protection** y **GitHub Code Security** por **active committer** (usuario con actividad reciente de commits). Un active committer es un usuario que ha creado un commit enviado mediante push al menos a un repositorio con ese producto habilitado durante los últimos 90 días. Un mismo desarrollador que envía commits a diez repositorios protegidos dentro de la misma empresa consume una sola licencia por cada producto habilitado que utilice. Por el contrario, archivar o deshabilitar la función en un repositorio hace que los nuevos commits dejen de contarse hacia el total de active committers tras expirar la ventana deslizante de 90 días, mientras que revisores de solo lectura, comentaristas de issues y gestores de seguridad que inspeccionan alertas sin hacer push de código no consumen licencias de committer.

Las organizaciones también pueden ejecutar una **Secret risk assessment** gratuita desde la pestaña Security de la organización antes de comprar licencias. Esa evaluación analiza los repositorios accesibles y reporta el volumen de secretos históricos expuestos sin activar push protection continua ni flujos de alertas, brindando a la dirección evidencia concreta para presupuestar licencias.

:::warning Sorpresas de licenciamiento con bots y múltiples alias de correo
La medición de active committers rastrea direcciones de correo electrónico únicas de autoría en commits de Git vinculadas a cuentas de GitHub (o correos sin vincular al contar puestos empresariales). Los bots automatizados de CI que envían aumentos de versión con correos de autor distintos, o desarrolladores que hacen push con correos personales no verificados en su configuración local de Git, pueden inflar el consumo de active committers si no se consolidan o se vinculan a sus cuentas de GitHub.
:::

## Dónde se ejecutan los motores de análisis

No todas las funciones de GHAS corren en el mismo entorno de cómputo. Separar los **servicios administrados por GitHub** de los **trabajos de CI ejecutados en runners** explica por qué algunas funciones empiezan a operar segundos después de activar una opción mientras otras consumen minutos de flujo de trabajo y herramientas de compilación.

1. **Servicios alojados en la plataforma GitHub**: El analizador del dependency graph, la comparación de alertas de Dependabot contra la GitHub Advisory Database, la creación de pull requests de Dependabot, el secret scanning sobre commits y superficies sin código (issues, PR, wikis y discusiones) y las comprobaciones previas a la recepción de push protection se ejecutan directamente sobre la infraestructura administrada de GitHub. Push protection evalúa de forma síncrona los objetos Git entrantes durante `git push` antes de actualizar referencias remotas, por lo que no añade tiempo de espera de flujos de GitHub Actions ni requiere un archivo `.github/workflows/*.yml`.
2. **Runners de GitHub Actions y CI externo**: **CodeQL code scanning** (tanto en configuración predeterminada como avanzada), las herramientas de análisis estático de terceros que emiten archivos **SARIF**, la **Dependency Review Action** (`actions/dependency-review-action`) y las instantáneas en tiempo de compilación de la **Dependency Submission API** se ejecutan dentro de runners de CI. Los lenguajes compilados como Java, C#, C/C++, Go y Swift suelen requerir un paso completo de compilación durante el análisis de CodeQL para que el extractor rastree las invocaciones al compilador, lo que consume minutos de Actions o capacidad de runners autoalojados.

:::predict Prediga antes de comprobar: una organización habilita GitHub Secret Protection en un monorrepositorio privado y un desarrollador pregunta por qué no apareció ningún archivo en `.github/workflows/` y si el análisis consumirá sus minutos mensuales de runners de GitHub Actions. ¿Cuál es la respuesta precisa?
Secret scanning y push protection funcionan como **servicios de la plataforma GitHub**, no como flujos de trabajo de GitHub Actions. No se requiere ningún archivo YAML de flujo de trabajo, y las comprobaciones de secret scanning o push protection consumen cero minutos de GitHub Actions. En cambio, habilitar CodeQL (configuración predeterminada o avanzada) o Dependency Review Action sí ejecuta trabajos en runners de GitHub Actions (o CI externo) y consume capacidad de runners.
:::

## Inspección del estado de seguridad con GitHub CLI

Los administradores auditan programáticamente la visibilidad de los repositorios, las funciones del plan y la habilitación actual de seguridad mediante la CLI `gh` y la API REST antes de aplicar políticas en toda la organización. Los comandos siguientes inspeccionan la configuración de seguridad de un repositorio y actualizan la de un repositorio concreto.

```bash
# Inspect security_and_analysis status for a repository
gh api repos/octo-fintech/payments-api \
  --jq '{visibility: .visibility, security_and_analysis: .security_and_analysis}'

# Check whether vulnerability alerts (Dependabot alerts) are active (HTTP 204 = enabled, 404 = disabled)
gh api -i repos/octo-fintech/payments-api/vulnerability-alerts

# Enable secret scanning and push protection on a private repository via REST API
gh api --method PATCH repos/octo-fintech/payments-api \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled'
```

En la respuesta JSON de `repos/{owner}/{repo}`, el objeto `security_and_analysis` expone claves individuales como `secret_scanning`, `secret_scanning_push_protection`, `secret_scanning_non_provider_patterns`, `secret_scanning_ai_detection` y `dependabot_security_updates`. Observe que `vulnerability-alerts` usa un endpoint dedicado aparte que devuelve `204 No Content` cuando está habilitado porque las alertas de Dependabot pertenecen al nivel base de la plataforma y no a un producto de pago de Advanced Security.

## Resolución de la revisión de compras del lunes

Aplicar esta arquitectura a la migración fintech ofrece a Finanzas y Cumplimiento un plan de despliegue claro:

- **12 repositorios públicos de SDK**: Dejar sin licencias de pago asignadas porque los repositorios públicos en GitHub.com reciben CodeQL, dependency review y secret scanning sin costo adicional.
- **Los 180 repositorios privados**: Habilitar las alertas base de Dependabot y las Dependabot security updates en toda la organización sin costo adicional de licencia.
- **Repositorios privados con claves de nube, tokens de pago o código regulado**: Aplicar **GitHub Secret Protection** para detener credenciales codificadas en el momento del push y **GitHub Code Security** donde los equipos requieran SAST con CodeQL y puertas de dependency review en pull requests.
- **Planificación de capacidad de runners**: Presupuestar minutos de GitHub Actions o runners autoalojados específicamente para compilaciones de CodeQL y comprobaciones de `dependency-review-action`, apoyándose en la infraestructura nativa de GitHub para push protection, secret scanning y Dependabot alerts.
