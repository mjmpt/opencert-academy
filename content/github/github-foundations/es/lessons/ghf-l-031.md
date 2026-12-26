---
id: ghf-l-031
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.1
lang: es
title: Valor del código abierto y financiación sostenible
summary: Explique los beneficios prácticos de la colaboración de código abierto y cómo GitHub Sponsors puede apoyar a las personas y organizaciones
  que mantienen proyectos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github
  title: Exploring projects on GitHub
  checked: '2026-12-13'
  expect:
  - Discover interesting projects on GitHub
  - contribute to open source by collaborating with other people
- url: https://docs.github.com/en/sponsors/getting-started-with-github-sponsors/about-github-sponsors
  title: About GitHub Sponsors
  checked: '2026-12-13'
  expect:
  - financially support the people and organizations
  - design, build, and maintain the open source projects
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
Un hospital regional utiliza una biblioteca de programación de código abierto en varias herramientas internas. Un equipo pequeño mantiene la dependencia y hay una actualización de seguridad pendiente de revisión. El departamento de compras pregunta si el hospital puede ayudar a sostener el proyecto sin tomar el control de este. La persona responsable de la plataforma debe explicar el valor del desarrollo abierto y elegir una vía de apoyo adecuada.
:::

## Lo que necesita saber

### Inspección y reutilización compartidas
Los proyectos de código abierto ponen el código fuente a disposición bajo una licencia que define cómo otras personas pueden usarlo, modificarlo y redistribuirlo. La disponibilidad del código fuente permite inspeccionarlo y adaptarlo, pero no significa que todas las licencias otorguen los mismos derechos ni eliminen las obligaciones. La organización debe identificar la licencia del proyecto e involucrar a la persona responsable de los asuntos legales o de las políticas cuando la redistribución o la modificación sean relevantes. El beneficio práctico es que los equipos pueden estudiar los detalles de la implementación, reproducir un defecto y proponer una corrección sobre el mismo código que utilizan otras personas.

La reutilización puede reducir el esfuerzo duplicado. El hospital no necesita crear desde cero una biblioteca de programación de propósito general si un proyecto existente satisface sus requisitos. La reutilización desplaza el esfuerzo hacia la integración, las pruebas y la responsabilidad operativa. También crea una relación de dependencia. El equipo debe hacer seguimiento de las versiones, las vulnerabilidades, las expectativas de soporte y el estado del proyecto original. La disponibilidad de código abierto no constituye un acuerdo de nivel de servicio. Es posible que quienes mantienen el proyecto sean voluntarios o pertenezcan a una organización pequeña con capacidad limitada.

### Colaboración y revisión
Un repositorio público ofrece un espacio compartido para el código, las incidencias y los cambios propuestos. Las personas colaboradoras pueden informar de problemas, aclarar el comportamiento, mejorar la documentación y enviar código. La revisión de varias personas puede hacer visibles las suposiciones y ayudar a que el proyecto atienda a una gama más amplia de usuarios. La revisión por sí sola no garantiza la corrección. El proyecto sigue necesitando pruebas, responsabilidades de mantenimiento claras, disciplina en las publicaciones y un método para gestionar los problemas de seguridad.

Por tanto, el valor del desarrollo abierto va más allá de no tener que pagar por la adquisición. Puede incluir un aprendizaje más rápido gracias al trabajo previo, portabilidad, revisión de la comunidad y la posibilidad de participar en el rumbo del proyecto. Los costos siguen existiendo: alguien debe evaluar la licencia, probar las actualizaciones, responder a los incidentes y mantener los cambios locales. Si un equipo conserva una modificación privada durante años, asume el esfuerzo de volver a aplicarla y validarla.

### GitHub Sponsors
GitHub Sponsors permite que las personas y las organizaciones apoyen económicamente a los desarrolladores y organizaciones que diseñan, crean y mantienen los proyectos de código abierto de los que dependen. Quien patrocina selecciona un perfil patrocinado que reúna los requisitos y un nivel ofrecido por esa cuenta. La persona responsable del perfil determina los niveles y beneficios disponibles. El patrocinio es una forma de dirigir apoyo al trabajo del proyecto; no otorga permisos sobre el repositorio, un tiempo de respuesta garantizado ni la propiedad del proyecto.

Una persona responsable del mantenimiento puede cumplir los requisitos gracias a distintos tipos de contribución, no solo al código. La documentación de GitHub incluye como ejemplos de contribución los informes de errores, la clasificación de incidencias, la documentación, la mentoría, el diseño y la gestión de proyectos. Esto importa cuando una organización depende de un trabajo que a menudo no es visible en los artefactos de publicación. Patrocinar a quien mantiene la documentación o a una organización del proyecto puede apoyar una capacidad que mejora directamente la facilidad de uso de la dependencia.

Antes de patrocinar, identifique la cuenta que recibirá el apoyo y las expectativas de la organización. Lea el perfil y las descripciones de los niveles. Quien patrocina puede recibir actualizaciones de la cuenta patrocinada, según la configuración, pero eso no equivale a un contrato de soporte. Si la dependencia es crítica para el negocio, complemente el apoyo a la comunidad con un plan interno para las actualizaciones, la respuesta a incidentes y la sustitución. No prometa que un patrocinio resolverá un problema específico, salvo que la persona responsable del mantenimiento acepte ese trabajo por separado.

## Cómo funciona en la práctica

Primero, el hospital registra el nombre de la biblioteca, la versión actual, la licencia y los servicios internos que dependen de ella. El equipo de seguridad comprueba si la actualización aborda el riesgo informado y la prueba en un entorno de preparación. El departamento de compras consulta a quienes mantienen el proyecto si hay patrocinios disponibles. El perfil del proyecto incluye un enlace a una cuenta patrocinada, por lo que el departamento de compras revisa ese perfil y los niveles publicados.

Un breve registro de decisión podría tener este aspecto:

```text
Dependency: clinic-scheduler
Current version: 4.2.1
Proposed version: 4.3.0
Use: appointment reminder service, staff portal
License review: approved for current internal use
Support action: propose monthly sponsorship to project organization
Operational owner: Platform Engineering
```

Este registro no implica que el patrocinio compre una corrección. Por separado, el equipo abre una incidencia clara con los pasos para reproducirla, el comportamiento esperado, el comportamiento observado y los detalles pertinentes de la versión. Si puede aportar una modificación de forma segura, sigue las instrucciones de contribución del proyecto y prueba el cambio localmente. Quienes mantienen el proyecto conservan la autoridad para revisar y aceptar la contribución.

Antes de autorizar el pago, el departamento de compras debe verificar el beneficiario, la frecuencia del nivel, el importe y los beneficios indicados. Si la organización no puede patrocinar mediante su método de facturación habitual, puede aplazar el apoyo financiero y aun así contribuir con documentación, detalles para reproducir el problema o código. La decisión de patrocinar también debe tener una persona responsable interna que pueda revisar las renovaciones e informar si la dependencia sigue utilizándose.

## Comparación

| Método de apoyo | Qué proporciona | Qué no proporciona |
|---|---|---|
| GitHub Sponsors | Apoyo financiero a un desarrollador o una organización que reúna los requisitos | Correcciones garantizadas, tiempos de respuesta ni derechos de acceso |
| Informe de incidencia | Detalles para reproducir el problema y un registro público de este | Un compromiso de que quienes mantienen el proyecto implementarán una corrección |
| Contribución de código | Un cambio propuesto para que el proyecto lo revise | Aceptación automática ni publicación en el proyecto original |
| Bifurcación interna | Control sobre una copia local y sus cambios | Mantenimiento del proyecto original ni menos trabajo para volver a aplicar cambios |

:::predict Evidencia: el hospital depende de una biblioteca de planificación mantenida por un equipo pequeño; una actualización espera revisión y compras quiere ayudar a sostener el proyecto sin asumir su propiedad ni esperar una garantía de tiempo de respuesta. ¿Qué vía de apoyo coincide con el objetivo y qué trabajo operativo sigue siendo responsabilidad del hospital?
Respuesta: considera GitHub Sponsors para la persona mantenedora u organización elegible tras revisar su perfil y nivel, mientras el hospital conserva la responsabilidad interna de evaluar dependencias, actualizaciones, incidentes y planes de sustitución. El patrocinio no concede acceso al repository ni garantiza un tiempo de respuesta.
:::

```oca-lab
{
  "id": "ghf-l-031-upstream-support",
  "type": "branch",
  "title": "Apoyar una dependencia upstream sin confundir la propiedad",
  "prompt": "Usa la evidencia sintética de compras y mantenimiento para elegir una vía de apoyo y una protección interna.",
  "start": "support-goal",
  "nodes": {
    "support-goal": {
      "prompt": "El hospital quiere apoyar al pequeño equipo que mantiene su biblioteca de planificación, pero no quiere tomar el control ni suponer que acordó un nivel de servicio. ¿Qué debe evaluar compras?",
      "choices": [
        {
          "label": "Revisa el perfil de la persona mantenedora u organización elegible y el nivel de GitHub Sponsors ofrecido; documenta que el patrocinio apoya el trabajo, pero no promete respuesta ni derechos sobre el repository.",
          "verdict": "best",
          "outcome": "El apoyo propuesto coincide con el objetivo y se entienden sus límites.",
          "explain": "La cuenta patrocinada establece los niveles y beneficios; patrocinar no es un contrato de propiedad o soporte.",
          "next": "dependency-plan"
        },
        {
          "label": "Patrocina el proyecto y trata el pago como compromiso garantizado de entregar en una fecha fija la actualización de seguridad pendiente.",
          "verdict": "avoid",
          "outcome": "Compras registra una expectativa que el patrocinio no establece.",
          "explain": "Un nivel no garantiza tiempo de respuesta ni la entrega de una corrección concreta."
        }
      ]
    },
    "dependency-plan": {
      "prompt": "El hospital decide patrocinar a quien mantiene el proyecto. La biblioteca sigue siendo importante para el negocio y la actualización aún espera revisión. ¿Qué trabajo debe conservar internamente el hospital?",
      "choices": [
        {
          "label": "Deja de seguir actualizaciones e incidentes porque el patrocinio transfiere el mantenimiento al equipo upstream.",
          "verdict": "avoid",
          "outcome": "El hospital deja su propio riesgo de dependencia sin responsable.",
          "explain": "El patrocinio no transfiere las responsabilidades locales de integración y operación."
        },
        {
          "label": "Controla la versión y el estado de vulnerabilidades de la dependencia, prueba las actualizaciones, define responsables de incidentes y mantén un plan de sustitución independiente del patrocinio.",
          "verdict": "best",
          "outcome": "El hospital conserva la responsabilidad operativa mientras apoya el trabajo upstream.",
          "explain": "La disponibilidad de código abierto y el patrocinio no proporcionan una garantía interna de nivel de servicio."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que «código abierto» significa que no hay obligaciones.** Compruebe la licencia específica y cómo se distribuye el software.
- **Tratar un nivel de patrocinio como un contrato de soporte.** Lea las condiciones del nivel y organice el soporte operativo por separado.
- **Financiar solo el trabajo visible en el código.** Considere las contribuciones de documentación, clasificación de incidencias y mantenimiento que permiten seguir usando el proyecto.
- **Ignorar la responsabilidad interna.** Asigne a alguien el seguimiento de las versiones, los avisos de seguridad y las pruebas de actualización.
- **Mantener una modificación privada durante mucho tiempo sin un plan.** Envíe una contribución cuando corresponda o asigne presupuesto al mantenimiento de la divergencia.
:::

:::exam-lens Enfoque del examen
- Explique por qué la disponibilidad del código fuente puede permitir su inspección, reutilización y contribución, aunque siga siendo necesario revisar la licencia.
- Distinga el apoyo de la comunidad de un compromiso contractual de servicio.
- Identifique GitHub Sponsors como una forma de apoyar económicamente a las personas colaboradoras y las organizaciones de proyectos que reúnan los requisitos.
- Reconozca que el uso de código abierto sigue requiriendo responsabilidad operativa y mantenimiento de las dependencias.

### Evaluar el valor a lo largo del tiempo
Una evaluación útil considera todo el ciclo de vida, no solo la instalación inicial. Pregunte cómo publica versiones el proyecto, cómo comunica los cambios incompatibles, cómo gestiona las vulnerabilidades informadas y cómo documenta las versiones admitidas. Compare esas prácticas con la función de la dependencia en su servicio. Una herramienta utilizada en un prototipo no crítico puede requerir una revisión menos exhaustiva que una biblioteca que procesa registros de pacientes o controla un flujo de trabajo de producción. El objetivo es asumir una responsabilidad proporcional, no tratar todas las dependencias como si tuvieran el mismo riesgo.

La participación en proyectos de código abierto también puede mejorar la comprensión de la organización. Una incidencia bien redactada obliga al equipo a aislar las condiciones que provocan un fallo. Una contribución a la documentación puede revelar una suposición de configuración compartida por varios grupos internos. Si se aceptan en el proyecto original, estas mejoras benefician a otras personas, mientras que quien contribuye aprende gracias a la revisión y las convenciones del proyecto. Mantenga las pruebas internas porque la aceptación en el proyecto original no valida la implementación, la configuración ni el tratamiento de datos de la organización.
:::

## Resumen

- El desarrollo abierto puede facilitar la inspección, reutilización, discusión y mejora del código.
- Las condiciones de la licencia siguen siendo relevantes para el uso, la modificación y la redistribución.
- GitHub Sponsors dirige apoyo financiero a desarrolladores y organizaciones que reúnen los requisitos.
- El patrocinio no otorga por sí mismo control, garantiza una corrección ni sustituye la planificación interna del soporte.
- Los equipos deben hacer seguimiento de las dependencias que utilizan y contribuir de maneras acordes con las pautas del proyecto.
