---
id: ghs-l-5.1
exam: github-advanced-security
lang: es
title: "Mapear flujos de remediación con CVE, CWE y GitHub Advisory Database"
summary: "Distingue los identificadores CVE, CWE y GHSA, utiliza los metadatos revisados de GitHub Advisory Database para clasificar alertas y coordina avisos de seguridad de repositorio mediante forks privados."
---

:::brief Análisis postmortem de incidente sobre avisos mal clasificados
Durante una revisión trimestral de vulnerabilidades, un equipo de seguridad de aplicaciones recibe dos alertas el mismo día: una alerta de Dependabot que referencia `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) en una dependencia de registro en Java, y una alerta de CodeQL etiquetada como `CWE-502` (`java/unsafe-deserialization`) en una función auxiliar interna de serialización. Los ingenieros junior intentan buscar un parche CVE para la función auxiliar interna e ignoran el identificador GHSA porque suponen que solo importan los ID de CVE. Separar las clases de debilidad de las vulnerabilidades publicadas de paquetes alinea de inmediato ambas vías de remediación.
:::

## Distinguir los identificadores CVE, CWE y GHSA

Las alertas de seguridad en GitHub Code Security y Supply Chain Security se apoyan en tres estándares de clasificación complementarios. Tratarlos como intercambiables provoca retrasos al enrutar correcciones entre actualizaciones de bibliotecas y parches en código propio.

- **CVE (Common Vulnerabilities and Exposures)**: Identificador estandarizado (como `CVE-2024-3094`) asignado por una CVE Numbering Authority (CNA) a una **vulnerabilidad específica en un paquete o producto de software publicado específico**. Las alertas de Dependabot y los escáneres de contenedores de terceros referencian CVEs porque un proveedor o mantenedor publica una versión de paquete parcheada.
- **CWE (Common Weakness Enumeration)**: Taxonomía de **clases de debilidades de software subyacentes** (como `CWE-89` para inyección SQL, `CWE-79` para Cross-Site Scripting o `CWE-502` para deserialización de datos no confiables). Las reglas de CodeQL etiquetan las alertas con ID de CWE porque el código personalizado propio rara vez tiene un CVE público; los desarrolladores corrigen el patrón de código directamente en lugar de actualizar un paquete externo.
- **GHSA (GitHub Security Advisory)**: Identificador nativo de GitHub (como `GHSA-xxxx-xxxx-xxxx`) dentro de **GitHub Advisory Database**. Cada aviso de paquete rastreado por GitHub recibe un ID GHSA, se haya emitido o no un CVE todavía. Muchos avisos incluyen tanto un ID GHSA como un ID CVE mapeado, además de etiquetas CWE que describen la categoría del fallo.

| Identificador | Alcance | Fuente principal en GitHub | Acción típica de remediación |
|---|---|---|---|
| **CVE** | Fallo específico en un artefacto publicado de terceros o de código abierto | Alertas de Dependabot, Advisory Database | Actualizar dependencia a versión parcheada o aplicar mitigación del proveedor |
| **CWE** | Patrón general de debilidad de codificación entre lenguajes | Alertas de CodeQL, reglas SARIF, metadatos de Advisory | Refactorizar código propio (parametrizar consultas, validar entrada, eliminar sumideros inseguros) |
| **GHSA** | Registro canónico de aviso en GitHub Advisory Database | Alertas de Dependabot, Repository Security Advisories | Rastrear rangos afectados del ecosistema, versiones parcheadas y contexto CVSS/EPSS |

:::exam-lens Mapear identificadores a herramientas de GitHub
En preguntas del GH-500, una etiqueta **CWE** asociada a código de aplicación personalizado apunta a remediación con **CodeQL / Code Security** (ediciones de código y Autofix). Un registro **CVE** o **GHSA** mapeado a un manifiesto o archivo de bloqueo (`pom.xml`, `package-lock.json`) apunta a **Dependabot / Supply Chain Security** (actualizaciones de versión y security updates).
:::

## Dentro de GitHub Advisory Database

**GitHub Advisory Database** agrega inteligencia de vulnerabilidades procedente de la National Vulnerability Database (NVD), fuentes de ecosistemas (npm, PyPI, Maven, NuGet, RubyGems, Go, Rust, Composer, Actions, Swift, Erlang y otros), avisos publicados por mantenedores en repositorios y el equipo de curación de seguridad de GitHub.

GitHub divide los avisos globales en dos niveles:

1. **Avisos revisados por GitHub (GitHub-reviewed advisories)**: Curados y verificados por analistas de seguridad de GitHub en cuanto a precisión, rangos exactos de versiones semánticas afectadas, versiones parcheadas, mapeos CWE y puntuaciones CVSS. **Solo los avisos revisados por GitHub generan alertas de Dependabot** en repositorios que usan el dependency graph. Esta curación evita que fuentes ruidosas no verificadas inunden a los equipos de ingeniería con falsas alarmas.
2. **Avisos no revisados (Unreviewed advisories)**: Entradas automatizadas importadas desde fuentes externas como NVD (que a menudo incluyen software fuera de ecosistemas, paquetes de SO o metadatos de versión incompletos) que no han completado la revisión de analistas de GitHub. Siguen siendo consultables en la base de datos global y mediante API para inteligencia de amenazas, sin disparar automáticamente alertas de Dependabot.

Cada aviso revisado expone contexto estructurado de remediación:

- **Coordenadas de ecosistema y paquete** (por ejemplo, `npm`, `maven`, `pip`, `go`) junto con **rangos exactos de versiones afectadas** y **primera versión parcheada**.
- **Vector CVSS y gravedad** (`Critical`, `High`, `Medium`, `Low`), complementados en Dependabot con la probabilidad **EPSS (Exploit Prediction Scoring System)** y contexto de **vulnerabilidad explotada conocida** para que los equipos prioricen fallos alcanzables y atacados activamente sobre problemas teóricos de baja probabilidad.
- **Clasificación de malware**: Los avisos revisados por GitHub también marcan paquetes maliciosos (a menudo asignando IDs GHSA directamente sin esperar un CVE tradicional) para que los equipos eliminen de inmediato dependencias comprometidas en lugar de buscar una actualización de parche inofensiva.

```bash
# Consultar un aviso revisado directamente con GitHub CLI
gh api /advisories/GHSA-jfh8-c2jp-5v3q \
  --jq '{ghsa_id, cve_id, severity, cwes: [.cwes[].cwe_id], vulnerabilities: [.vulnerabilities[] | {package: .package.name, patched: .first_patched_version}]}'
```

## Flujos de remediación de extremo a extremo entre alertas y avisos

Resolver vulnerabilidades de manera consistente requiere conectar las señales de detección con correcciones coordinadas entre repositorios privados y proyectos de código abierto ascendentes.

Para **código interno propio y consumidores descendentes**, los equipos siguen un ciclo unificado de remediación en cuatro etapas:

1. **Detectar y enriquecer**: Combinar alertas de CodeQL (fallos propios etiquetados con CWE), alertas de Dependabot (exposiciones en dependencias con GHSA/CVE) y alertas de Secret Protection dentro de la pestaña **Security** del repositorio y **Security Overview** de la organización.
2. **Contextualizar**: Para dependencias, inspeccionar si el paquete vulnerable vive en dependencias de tiempo de ejecución en producción o solo en herramientas de prueba de desarrollo (`scope`), comprobar la probabilidad de explotación EPSS y verificar si existe una versión parcheada. Para hallazgos de CodeQL, rastrear el grafo de flujo de datos **Show paths** de fuente a sumidero.
3. **Remediar**: Aplicar Dependabot security updates (pull requests automatizados que actualizan a `first_patched_version`), o aplicar Copilot Autofix o refactorización manual de código para hallazgos CWE de CodeQL.
4. **Verificar y cerrar**: Fusionar una vez que pasen las pruebas de CI y las comprobaciones de PR de Code Security, confirmando que la alerta pasa a `fixed` en la rama predeterminada.

Cuando tu organización **mantiene un paquete de código abierto o una biblioteca interna compartida** y recibe un reporte de vulnerabilidad, publicar un fallo sin parche en un issue público expone a los usuarios descendentes antes de que exista corrección. En su lugar, GitHub ofrece **Repository Security Advisories** y **Private Vulnerability Reporting**:

1. **Habilitar Private Vulnerability Reporting**: Permite a investigadores externos enviar borradores estructurados de avisos de forma privada bajo **Security > Advisories** en lugar de abrir issues públicos en GitHub.
2. **Colaborar en un fork privado temporal**: Los mantenedores abren un **fork privado temporal** directamente desde el borrador del aviso. Los colaboradores desarrollan, prueban y revisan entre pares el parche de forma privada sin filtrar commits ni nombres de ramas en el repositorio público.
3. **Solicitar un CVE (si es CNA autorizado)**: Los mantenedores pueden solicitar un identificador CVE directamente a GitHub (actuando como CNA) dentro del formulario de borrador del aviso antes de la divulgación.
4. **Publicar y activar alertas descendentes**: Fusionar el fork privado en el repositorio público y hacer clic en **Publish advisory** divulga la corrección, publica el **GHSA** en GitHub Advisory Database y notifica automáticamente a los repositorios descendentes mediante alertas de Dependabot una vez que GitHub revisa el registro.

:::warning Evita divulgar parches zero-day en PRs públicos antes de coordinar el aviso
Abrir un pull request público titulado "Fix SQL injection in auth middleware" antes de publicar una versión parcheada o preparar un aviso de seguridad alerta a atacantes que monitorean flujos públicos de commits. Usa un **fork privado temporal** vinculado a un borrador de Repository Security Advisory hasta que el artefacto parcheado esté listo para distribuirse.
:::

:::predict Predice antes de comprobar: un investigador reporta una vulnerabilidad crítica en tu biblioteca npm pública mediante Private Vulnerability Reporting. Creas un fork privado temporal desde el borrador del aviso y subes una corrección allí. ¿Pueden ver tus commits en ese fork privado temporal los forks públicos no invitados o colaboradores externos?
**No.** Un fork privado temporal es visible únicamente para administradores del repositorio, Security Managers con permisos de avisos y colaboradores invitados explícitamente en ese borrador de aviso. Sus commits permanecen aislados de forks públicos y feeds de commits hasta que fusiones y publiques el aviso.
:::

Volviendo al análisis postmortem de la revisión trimestral, el equipo enruta `GHSA-jfh8-c2jp-5v3q` (`CVE-2021-44228`) a un PR de Dependabot security update usando la versión parcheada del aviso revisado por GitHub, y asigna la alerta `CWE-502` de CodeQL al equipo de backend para reemplazar la deserialización insegura de Java por listas de permitidos estrictas de tipos.
