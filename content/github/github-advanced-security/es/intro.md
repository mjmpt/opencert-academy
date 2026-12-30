---
exam: github-advanced-security
lang: es
domain_names:
  ghs-1: "Descripción de las suites, características y ecosistema de GitHub Security"
  ghs-2: "Configuración y uso de Secret Protection (antes secret scanning)"
  ghs-3: "Configuración y uso de la seguridad de la cadena de suministro (antes Dependabot y Dependency Review)"
  ghs-4: "Configuración y uso de Code Security (antes Code Scanning con CodeQL)"
  ghs-5: "Operaciones de seguridad: buenas prácticas, priorización y remediación"
  ghs-6: "Administración de las suites de GitHub Security"
level: Asociado
summary: "GitHub Advanced Security (GH-500): Secret Protection, push protection, seguridad de la cadena de suministro con Dependabot y Dependency Review, análisis de código con CodeQL, operaciones de seguridad y gobernanza empresarial."
audience: "Para ingenieros de DevSecOps, administradores de seguridad y desarrolladores que protegen repositorios, canalizaciones y cadenas de suministro de software en GitHub."
goal: "Demostrar que sabe configurar GitHub Secret Protection y GitHub Code Security, prevenir fugas de credenciales, gestionar alertas de dependencias y CodeQL, priorizar la remediación a escala y gobernar políticas de seguridad en organizaciones y empresas."
topics:
  - "Suites de GitHub Security, licenciamiento, estrategias de SDLC seguro, ciclo de vida de alertas y gobernanza de acceso"
  - "Secret Protection: secret scanning, push protection, comprobaciones de validez, omisión delegada, exclusiones y patrones personalizados"
  - "Seguridad de la cadena de suministro: dependency graph, exportación de SBOM, alertas y actualizaciones de Dependabot, Dependency Review y políticas de seguridad"
  - "Code Security: análisis con CodeQL y SARIF de terceros, configuración de flujos de trabajo, triaje y automatización"
  - "Operaciones y administración de seguridad: priorización con EPSS, campañas de seguridad, Security Overview y configuraciones de seguridad personalizadas"
origin: ai-draft
status: draft
sources:
  - url: https://learn.microsoft.com/en-us/credentials/certifications/github-advanced-security/
    title: "Certificaciones de GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["GitHub Advanced Security"]
  - url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/gh-500
    title: "Guía de estudio del examen GH-500: GitHub Advanced Security (Microsoft Learn)"
    checked: 2026-12-30
    expect: ["Study guide for Exam GH-500"]
  - url: https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security
    title: "Acerca de GitHub Advanced Security (GitHub Docs)"
    checked: 2026-12-30
    expect: ["GitHub Code Security", "GitHub Secret Protection"]
---
Este curso cubre los seis dominios del examen GitHub Advanced Security (GH-500) en 28 lecciones. Cada lección parte de un incidente realista de ingeniería u operaciones de seguridad, como un token de socio expuesto en una pull request, una vulnerabilidad transitiva en un lockfile de producción o el despliegue de una configuración de seguridad personalizada en cientos de repositorios, y explica paso a paso la interfaz de GitHub, las configuraciones YAML y los flujos con la CLI que lo resuelven. Los objetivos amplios se dividen en sublecciones enfocadas, marcadas con el sufijo `b`, para que cada archivo de configuración, regla regex y política de gobernanza cuente con ejemplos dedicados y tablas comparativas. El banco de práctica reúne 75 preguntas de escenario basadas en el examen de 100 minutos, con una puntuación aprobatoria en escala de 700 sobre 1000. Este curso está disponible en inglés, español, portugués brasileño, coreano y japonés.
