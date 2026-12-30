---
id: ghs-l-2.1
exam: github-advanced-security
lang: es
title: "Habilitación y configuración de GitHub Secret Protection en repositorios y organizaciones"
summary: "Despliegue GitHub Secret Protection a nivel de repositorio, organización y empresa, comprenda la cobertura de análisis en el historial de Git y superficies sin código, y distinga patrones de socios, genéricos y detectados por IA."
---

:::brief Postmortem de incidente sobre dispersión oculta de credenciales
Un equipo de plataforma empresarial migró 90 repositorios heredados desde un servidor Git interno hacia GitHub Enterprise Cloud. Los desarrolladores ya habían limpiado los archivos `.env` de la rama predeterminada `main`, por lo que la dirección asumió que no quedaba ningún secreto. Dos semanas después, una **Secret risk assessment** gratuita descubrió 34 tokens de nube codificados dentro de ramas de lanzamiento antiguas, descripciones de pull requests cerradas y una wiki de repositorio sin mantenimiento. Habilitar la protección de secretos únicamente en `main` o solo para commits nuevos habría dejado cada fuga histórica sin detectar.
:::

## Qué analiza GitHub Secret Protection

**GitHub Secret Protection** (antes integrado dentro de GitHub Advanced Security como secret scanning) detecta credenciales codificadas en repositorios antes de que los atacantes puedan recolectarlas. A diferencia de los analizadores estáticos de código que inspeccionan solo la instantánea más reciente de archivos fuente en una rama predeterminada, secret scanning evalúa **todo el historial de Git de un repositorio en todas las ramas**, además de superficies de colaboración sin código donde los ingenieros suelen pegar fragmentos de configuración al depurar incidentes:

- **Historial de commits de Git en cada rama y etiqueta**: Evalúa tanto ramas activas de funcionalidad como commits huérfanos o fusionados.
- **Issues**: Títulos, descripciones y comentarios en issues históricos abiertos y cerrados.
- **Pull requests**: Títulos, descripciones y comentarios de revisión.
- **GitHub Discussions y Wikis**: Páginas Markdown e hilos de discusión donde las guías de instalación suelen incluir tokens de ejemplo.
- **Gists secretos**: Evaluados para protecciones de secret scanning público o de socios cuando corresponde.

Cuando GitHub añade un nuevo patrón de secreto de socio o genérico a su catálogo de detectores, vuelve a analizar periódicamente de forma automática los repositorios habilitados para comprobar commits antiguos frente a nuevos formatos de credenciales sin activación manual. Tenga en cuenta que los repositorios públicos en GitHub.com también participan automáticamente en el **partner secret scanning**, donde GitHub analiza commits, gists y artefactos públicos y notifica directamente al proveedor SaaS o de nube emisor para que los tokens públicos comprometidos puedan revocarse con rapidez. En repositorios privados e internos, Secret Protection muestra esos hallazgos directamente a administradores de repositorio y security managers sin enviar código de repositorios privados al exterior.

## Patrones de socios, patrones genéricos y detección con IA

Secret Protection se apoya en múltiples capas complementarias de detección en lugar de una sola tabla de expresiones regulares. Cada familia de patrones equilibra precisión, tasa de falsos positivos y soporte de proveedores:

| Categoría de patrón | Cómo se definen los patrones | Credenciales típicas detectadas | Notas de disponibilidad y habilitación |
|---|---|---|---|
| **Patrones de socios (Partner patterns)** | Definidos junto con proveedores de nube y SaaS en el programa de socios de secret scanning de GitHub | Claves de AWS, tokens de Azure, PAT de GitHub, claves de Stripe, tokens de Slack, tokens de npm | Habilitados automáticamente con Secret Protection; admiten alertas a socios en repos públicos y validity checks para socios participantes |
| **Patrones genéricos (no de proveedor)** | Formatos estructurados o de alta entropía no vinculados a un único proveedor | Claves privadas (RSA, EC, SSH), cadenas de conexión a bases de datos, tokens bearer | Requiere activar el análisis de patrones genéricos o no de proveedor en la configuración de seguridad del repositorio o de la organización |
| **Secretos detectados por IA** | Clasificador respaldado por Copilot que detecta contraseñas no estructuradas y secretos arbitrarios | Contraseñas genéricas, cadenas bearer internas sin prefijos fijos | Opción opt-in bajo los ajustes de Secret Protection para organizaciones con Secret Protection |
| **Patrones personalizados** | Reglas regex de organización, repositorio o empresa definidas por su equipo | Tokens internos de servicio, claves API propietarias, prefijos JWT propios | Configurados manualmente o redactados con asistencia regex de Copilot; probados con simulacros (dry runs) antes de generar alertas |

:::exam-lens Separar alertas a socios de la protección de secretos privada
En GH-500, recuerde la distinción entre el **análisis de socios en repositorios públicos** y **GitHub Secret Protection para repositorios privados e internos**. GitHub analiza repositorios públicos y gists públicos automáticamente para avisar a **socios** (notificando al proveedor de nube para que revoque o advierta al cliente) incluso sin licencia de pago. Las alertas de usuario en repositorios públicos también son gratuitas, mientras que analizar repositorios privados e internos con alertas de usuario, patrones genéricos, detección con IA, patrones personalizados y delegated bypass requiere **GitHub Secret Protection**.
:::

## Habilitación de Secret Protection a escala de repositorio y organización

Puede habilitar Secret Protection en un repositorio individual o gobernar cientos de repositorios de manera uniforme mediante **Security configurations** a nivel organizacional:

1. **Nivel de repositorio**: Vaya a la pestaña **Settings** del repositorio, abra **Security and quality** (o **Code security** según la vista de interfaz) y luego **Advanced Security**, y habilite **Secret Protection** (y opcionalmente **Push protection**, **Generic/non-provider patterns** y **AI-detected secret scanning**).
2. **Security Configurations de la organización**: En **Settings** -> **Advanced Security** -> **Configurations** de la organización, los administradores pueden aplicar la configuración de seguridad **recomendada por GitHub** o crear una **Custom security configuration**. Una configuración personalizada define estados exactos (`Enabled`, `Disabled` o `Not set`) para Secret Protection, Push Protection, Validity checks, patrones genéricos y detección con IA, además de si la configuración se aplica automáticamente por defecto a **todos los repositorios recién creados** o solo a determinados repositorios públicos, privados o internos.
3. **Secret risk assessment (auditoría previa a la compra o despliegue)**: Antes de activar alertas en toda la organización, los organization owners o security managers en GitHub Team o Enterprise pueden abrir la pestaña **Security and quality** de la organización -> **Assessments** -> **Scan your organization** para generar un informe gratuito que cuantifica secretos expuestos en todos los repositorios.

:::warning Activar alertas sin aplicar política en repositorios nuevos
Activar Secret Protection repositorio por repositorio genera brechas de cobertura cada vez que un desarrollador crea un nuevo repositorio de microservicio un viernes por la tarde. Adjunte siempre una **Security configuration** predeterminada para repositorios privados e internos recién creados en los ajustes de la organización, y marque los controles críticos como **Enforced** si los administradores de repositorio no deben poder desactivarlos localmente.
:::

## Configuración de Secret Protection con GitHub CLI y API REST

Los equipos de ingeniería de plataforma automatizan la incorporación de repositorios y verifican la desviación de configuración entre repositorios mediante `gh api`. Tenga en cuenta que deshabilitar y volver a habilitar opciones mediante la API REST respeta las reglas de cumplimiento de la organización: si una configuración de seguridad organizacional impone Secret Protection, un administrador de repositorio no puede desactivarla localmente.

```bash
# Enable Secret Protection, push protection, non-provider patterns, and AI detection on one repository
gh api --method PATCH repos/octo-platform/billing-service \
  -f 'security_and_analysis[secret_scanning][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_push_protection][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_non_provider_patterns][status]=enabled' \
  -f 'security_and_analysis[secret_scanning_ai_detection][status]=enabled'

# Audit all repositories in an organization where secret scanning is currently disabled
gh api --paginate orgs/octo-platform/repos \
  --jq '.[] | select(.archived == false and .security_and_analysis.secret_scanning.status != "enabled") | {name: .name, visibility: .visibility, secret_scanning: .security_and_analysis.secret_scanning.status}'
```

Al consultar `orgs/{org}/repos`, filtrar por `.archived == false` mantiene las listas de remediación centradas en repositorios de desarrollo activos, aunque durante la migración conviene analizar una vez los repositorios archivados si conservan credenciales de producción vigentes.

:::predict Prediga antes de comprobar: su organización crea una configuración de seguridad personalizada que habilita Secret Protection y la establece como predeterminada para nuevos repositorios privados, pero deja **Non-provider patterns** en `Not set`. ¿Qué ocurre cuando un desarrollador envía un commit con una clave privada RSA sin prefijo (`-----BEGIN RSA PRIVATE KEY-----`) a un repositorio privado recién creado?
Como **Non-provider (generic) patterns** está en `Not set` (deshabilitado por defecto salvo habilitación explícita), Secret Protection detectará tokens con prefijo de socio (como `ghp_` o `AKIA...`), pero **no** señalará secretos genéricos estructurados como claves privadas o cadenas de conexión hasta que se habilite el análisis de patrones no de proveedor en la configuración de seguridad o en los ajustes del repositorio.
:::

## Cierre de la brecha de migración heredada

Aplicar Secret Protection de forma sistemática evita la dispersión oculta hallada en el postmortem:

- **Analizar todo el historial una vez al incorporar**: Habilitar Secret Protection inspecciona automáticamente cada rama histórica, commit, issue, descripción de PR y wiki en los 90 repositorios migrados, sacando a la luz los 34 tokens ocultos de inmediato.
- **Activar patrones genéricos e IA en aplicaciones de alto riesgo**: Incluir patrones no de proveedor (para claves privadas y URL de bases de datos) y detección con IA dentro de una configuración de seguridad personalizada orientada a repositorios de backend e infraestructura.
- **Imponer valores predeterminados para nuevos repositorios**: Asignar la configuración de seguridad personalizada como predeterminada de la organización para nuevos repositorios privados e internos para que ningún servicio futuro salga a producción sin supervisión.
