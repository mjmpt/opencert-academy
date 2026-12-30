---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: es
title: "Gestión de la configuración para testware y flujos de trabajo de gestión de defectos"
summary: "Utilizar líneas base, control de versiones y trazabilidad de la gestión de la configuración para mantener coherente el testware, y redactar informes de defecto completos y reproducibles gestionados mediante un flujo claro de triaje."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fallo fantasma en un portal hospitalario de resultados de laboratorio
Una evaluadora de integración ejecuta un paquete de regresión sobre la compilación `v4.2.1-rc3` y observa que los informes de laboratorio en PDF pierden su columna de rango de referencia. Abre un ticket rápido que dice "PDF roto, prioridad alta" sin ID de compilación, versión de navegador, ID de orden de muestra ni pasos para reproducir. El desarrollador asignado descarga la última rama `main` (`v4.2.2-dev`), abre un PDF de otro paciente, ve la columna intacta y marca el ticket como "No se puede reproducir". Dos días después, el hospital rechaza la versión candidata después de que los médicos reportan la columna faltante en datos similares a producción. Tanto la **gestión de la configuración** como la **gestión de defectos** fallaron en el mismo incidente.
:::

## Cómo la gestión de la configuración apoya a las pruebas

La **gestión de la configuración (CM)** proporciona la disciplina para identificar, controlar y rastrear los productos de trabajo a lo largo del desarrollo y las pruebas (FL-5.4.1, K2). En pruebas, esos productos de trabajo controlados se denominan **elementos de configuración** e incluyen planes de prueba, estrategias de prueba, condiciones de prueba, casos de prueba, scripts de prueba, conjuntos de datos de prueba, resultados de prueba, registros de prueba, informes de prueba y los componentes de software bajo prueba (a menudo llamados **objetos de prueba** o elementos de prueba).

Los activos complejos, como todo un entorno de prueba de preproducción, también se rastrean como elementos de configuración compuestos: la CM registra cada componente dentro del entorno (versión del motor de base de datos, resumen inmutable de la imagen del contenedor, nivel de parches del sistema operativo, configuración de banderas de funcionalidad, versión del servicio simulado), sus versiones exactas y cómo se relacionan entre sí.

Cuando un elemento de configuración se revisa y aprueba formalmente para pruebas, se convierte en una **línea base**. A partir de ese momento, cualquier cambio debe pasar por un proceso controlado de cambios en lugar de una edición silenciosa e improvisada. Como la CM registra cada transición de una línea base a la siguiente, un equipo puede **revertir a una línea base anterior** siempre que lo necesite para reproducir un resultado de prueba previo, confirmar una regresión o superar una auditoría regulatoria externa.

Para apoyar eficazmente las pruebas, la CM establece tres garantías:

- **Identificación única y control de versiones:** cada elemento de configuración (incluido cada elemento de prueba dentro del software bajo prueba) recibe un ID único y un número de versión, y todas las modificaciones se registran bajo control de versiones.
- **Seguimiento de cambios y mapeo de relaciones:** la CM registra qué versiones cambiaron, por qué, quién lo hizo y cómo se conectan los artefactos (por ejemplo, el requisito `REQ-214` se vincula con el caso de prueba `TC-089`, que se ejecuta contra el servicio `pdf-renderer:4.2.1-rc3` usando los datos de prueba `lab-panel-v2.json`). Esto garantiza una **trazabilidad** ininterrumpida a lo largo de todo el proceso de prueba.
- **Referenciación inequívoca dentro del testware:** los casos de prueba, registros de prueba e informes de defecto apuntan a versiones e ID exactos en lugar de etiquetas vagas como "último entorno de preproducción" o "la hoja de cálculo que Juan envió la semana pasada".

En los pipelines modernos de DevOps, la CM automatizada se integra directamente con la integración continua, la entrega continua y el despliegue continuo: los commits de Git etiquetan el código de la aplicación junto con los scripts de prueba automatizados, los registros de contenedores fijan resúmenes inmutables de imagen y las plantillas de infraestructura como código recrean entornos de prueba efímeros idénticos bajo demanda.

:::predict Una evaluadora actualiza un script de regresión automatizado para adaptarlo a un botón de pago rediseñado en una rama de funcionalidad, pero ejecuta el nuevo script contra una rama de entrega anterior que todavía usa el diseño previo. Todas las pruebas fallan. ¿Qué garantía de CM se rompió?
**La alineación de versiones y la referenciación inequívoca entre elementos de configuración.** Los scripts de prueba y el elemento de prueba (la rama de entrega de la aplicación) deben mantenerse bajo control de versiones de forma conjunta o fijados a líneas base coincidentes para que la revisión correcta del testware se ejecute contra la compilación de software correspondiente.
:::

## Flujo de trabajo de gestión de defectos desde el descubrimiento hasta el cierre

Dado que descubrir defectos es un objetivo central de las pruebas, los equipos necesitan un **proceso compartido de gestión de defectos** seguido por todas las partes interesadas (FL-5.5.1, K3). Conviene notar una precisión relevante de la terminología CTFL: cuando un evaluador registra por primera vez una observación inesperada, se trata estrictamente de una **anomalía** (ISO/IEC/IEEE 29119-3 llama *informes de incidente* a los informes de defecto). Durante el triaje y la investigación, la anomalía puede resultar un defecto real de código, o puede tratarse de un falso positivo provocado por datos de prueba erróneos, un fallo de entorno, un malentendido del usuario o una solicitud de cambio no aprobada.

Las anomalías pueden notificarse en cualquier fase del SDLC, y lo ideal es que los equipos gestionen los **hallazgos de pruebas estáticas** (como alertas de análisis estático o defectos de revisión) mediante un flujo de trabajo comparable para que nada pase inadvertido.

Como mínimo, un proceso de gestión de defectos define:

1. **Reglas de clasificación** (severidad, prioridad, componente afectado, categoría de causa raíz).
2. **Un ciclo de vida del defecto** que lleva cada informe de forma ordenada desde el descubrimiento hasta el cierre:
   - **Registrar (Nuevo/Abierto):** documentar la anomalía con suficiente detalle reproducible y evidencia.
   - **Analizar y clasificar:** reproducir el comportamiento, descartar duplicados o falsos positivos, asignar severidad y prioridad y vincular los requisitos o elementos de riesgo afectados.
   - **Decidir la respuesta:** elegir si corregir ahora, posponer a una entrega posterior, marcar como duplicado, rechazar (no es un defecto / funciona según lo diseñado) o convertir en solicitud de cambio.
   - **Corregir y probar de confirmación:** el desarrollador resuelve el defecto; el evaluador ejecuta pruebas de confirmación (repruebas) sobre la compilación corregida y pruebas de regresión sobre las áreas impactadas.
   - **Cerrar (o Reabrir):** cerrar si las pruebas de confirmación pasan; reabrir con nueva evidencia si el fallo persiste.

Los informes de defecto bien gestionados cumplen **tres objetivos distintos**:

- Proporcionan a desarrolladores e ingenieros evidencia precisa suficiente para diagnosticar y resolver el problema con rapidez.
- Aportan datos objetivos para seguir la calidad del producto de trabajo (recuentos abiertos, tendencias de severidad, densidad de defectos).
- Revelan patrones que impulsan la **mejora de procesos** en desarrollo y pruebas (por ejemplo, configuraciones erróneas repetidas que señalan falta de automatización de CM o requisitos ambiguos).

## Anatomía de un informe de defecto completo

Comparar un ticket vago con un informe de defecto completo de pruebas dinámicas según CTFL v4.0 demuestra por qué la completitud reduce drásticamente el tiempo de triaje:

| Campo del informe de defecto | Propósito | Ejemplo del portal hospitalario de laboratorio |
|---|---|---|
| **Identificador único** | Rastrea el informe de forma inequívoca entre herramientas, commits y notas de versión (a menudo autogenerado) | `DEF-4812` |
| **Título (resumen)** | Descripción concisa en una línea que combina componente, condición y fallo | `El informe PDF de laboratorio omite la columna de rango de referencia para paneles de química con >12 analitos` |
| **Fecha, organización emisora, autor y rol** | Establece responsabilidad y pista de auditoría (a menudo autocompletado) | `2026-12-28`, QA de TI Clínica, Maya Chen (Evaluadora de Integración) |
| **Objeto de prueba y entorno de prueba** | Versión/compilación exacta bajo prueba más SO, navegador, BD, banderas de configuración y hardware | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 en Windows 11, clúster de preproducción `eu-west-2` |
| **Contexto del defecto** | Caso de prueba, actividad de prueba, fase del SDLC, técnica de prueba, lista de verificación o datos sintéticos | Pruebas de integración de sistema, `TC-PDF-014` (BVA >12 filas), datos sintéticos `chem-panel-15.json` |
| **Descripción y evidencia de reproducción** | Pasos numerados para reproducir más registros, volcados de BD, capturas o grabaciones adjuntas | 1. Iniciar sesión como `clinician_qa` 2. Abrir orden `ORD-9021` 3. Hacer clic en Exportar PDF. Adjuntos: `def4812-missing-col.png`, `renderer-err.log` |
| **Resultados esperados frente a reales** | Elimina conjeturas sobre por qué la observación cuenta como fallo | **Esperado:** la columna de rango de referencia se muestra en la página 1 y continúa correctamente en la página 2. **Real:** el encabezado de columna y todos los valores de rango desaparecen cuando hay más de 12 filas. |
| **Severidad (impacto)** | Grado de impacto negativo sobre las partes interesadas, operaciones o requisitos | `Alta` (los médicos podrían malinterpretar resultados fuera de rango sin consulta manual) |
| **Prioridad (urgencia de corrección)** | Urgencia comercial y de cronograma para resolver el defecto | `Urgente / P1` (bloquea la versión candidata próxima para el hospital) |
| **Estado** | Estado actual del ciclo de vida en el flujo de trabajo | `Abierto` (posteriormente `En espera de corrección`, `En espera de pruebas de confirmación`, `Reabierto`, `Cerrado`, `Pospuesto`, `Duplicado` o `Rechazado`) |
| **Referencias** | Enlaces a casos de prueba, requisitos, elementos de riesgo o defectos relacionados | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning No confunda severidad con prioridad
La **severidad** mide el *impacto* técnico o sobre las partes interesadas del defecto; la **prioridad** mide *qué tan pronto* debe corregirlo el equipo. Una falta de ortografía en un pie de página interno de administración tiene **severidad baja y prioridad baja**, mientras que una errata en el nombre de la empresa en la pantalla inicial de un lanzamiento regulatorio puede tener **severidad técnica baja pero prioridad de negocio alta**. A la inversa, un fallo grave que ocurre solo dentro de un script obsoleto de migración de un único cliente puede tener **severidad alta pero prioridad baja**.
:::

## Escenario interactivo: completitud y triaje del informe de defecto

Recorra el incidente del portal hospitalario de resultados de laboratorio y decida cómo hacer avanzar el informe sin perder tiempo ni ocultar un defecto bloqueante para el lanzamiento.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Completitud del informe de defecto y flujo de trabajo de triaje",
  "prompt": "Una evaluadora envió un ticket mínimo ('PDF roto, prioridad alta') y un desarrollador en una rama más reciente respondió 'No se puede reproducir'. Guíe el triaje correctamente.",
  "trademark": "ISTQB es una marca registrada de International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Como líder de triaje frente al ticket incompleto, ¿cuál es su mejor acción inmediata?",
      "choices": [
        {
          "label": "Cerrar el ticket como Rechazado de inmediato para que deje de afectar la métrica de defectos abiertos",
          "verdict": "avoid",
          "outcome": "Defecto clínico potencialmente grave descartado en silencio",
          "explain": "Cerrar una anomalía sin investigar solo para maquillar métricas oculta un riesgo real. Un campo faltante indica que se necesita más evidencia, no un rechazo prematuro."
        },
        {
          "label": "Solicitar los campos faltantes de CM y reproducción: ID exacto de compilación/entorno, conjunto de datos de prueba, pasos numerados, resultados esperados frente a reales y registros/capturas",
          "next": "retest",
          "verdict": "best",
          "outcome": "Evidencia reproducible reunida sobre la línea base exacta",
          "explain": "Un buen triaje mantiene visibles las anomalías mientras reúne referencias de versión inequívocas (`pdf-renderer:4.2.1-rc3`), datos de prueba (`chem-panel-15.json`), comportamiento esperado frente a real y registros para que los desarrolladores reproduzcan exactamente el mismo fallo."
        },
        {
          "label": "Asignar el ticket a todos los desarrolladores de backend a la vez y elevar su prioridad a P0 sin reproducir",
          "verdict": "avoid",
          "outcome": "Múltiples equipos saturados sin ningún detalle procesable",
          "explain": "Escalar la prioridad sin ID de compilación, pasos ni registros desperdicia tiempo de ingeniería en equipos que ni siquiera pueden comprobar si comparten la línea base defectuosa."
        }
      ]
    },
    "retest": {
      "prompt": "Los desarrolladores obtuvieron la línea base `pdf-renderer:4.2.1-rc3`, reprodujeron el defecto usando `chem-panel-15.json` y fusionaron una corrección en `4.2.1-rc4`. ¿Qué permite pasar el informe de defecto a Cerrado?",
      "choices": [
        {
          "label": "Mover el informe directamente a Cerrado en cuanto el desarrollador fusione el pull request",
          "verdict": "avoid",
          "outcome": "Se omitieron las verificaciones de confirmación y regresión",
          "explain": "Fusionar código no confirma que el defecto esté corregido en un elemento de prueba compilado. El informe debe pasar a 'En espera de pruebas de confirmación' hasta que pruebas verifique la corrección en el entorno objetivo."
        },
        {
          "label": "Cambiar el estado a 'En espera de pruebas de confirmación', volver a ejecutar `TC-PDF-014` más las pruebas de regresión PDF relacionadas en `4.2.1-rc4`, y cerrar solo cuando pasen los resultados esperados",
          "verdict": "best",
          "outcome": "Cierre verificado preservando la trazabilidad",
          "explain": "Ejecutar pruebas de confirmación sobre la línea base corregida exacta demuestra que el fallo original desapareció, las pruebas de regresión protegen los diseños cercanos y registrar el ID de compilación aprobada preserva toda la trazabilidad de CM antes de cerrar."
        }
      ]
    }
  }
}
```

:::exam-lens Qué espera CTFL v4.0 en las secciones 5.4 y 5.5
En **gestión de la configuración (5.4)**, preste atención a palabras clave como **elemento de configuración**, **línea base** (elemento aprobado modificable solo mediante control de cambios), **revertir para reproducir** y **trazabilidad**. En **gestión de defectos (5.5, K3)**, espere escenarios prácticos que pidan detectar campos esenciales *faltantes* en un borrador de informe de defecto (compilación/entorno, resultados esperados frente a reales, pasos para reproducir, severidad frente a prioridad, registros/capturas o referencias) o elegir el siguiente estado correcto del ciclo de vida (nunca cerrar antes de aprobar las pruebas de confirmación, y mantener el triaje coherente tanto en pruebas dinámicas como estáticas).
:::
