---
id: cdl-l-5.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: es
title: "Google como parte de su equipo de seguridad: defensa en profundidad, inteligencia de amenazas y seguridad de la IA"
summary: "Cómo Google Cloud protege cada capa de la pila de IA, qué añaden Google Threat Intelligence, Security Command Center y Google Security Operations, el valor de la infraestructura segura desde el diseño y herramientas de seguridad de IA como Gemini in Google Security Operations, AI Protection y Model Armor."
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/products/threat-intelligence
    title: "Google Threat Intelligence (Google Cloud)"
    checked: 2026-11-24
    expect: ["Mandiant", "VirusTotal"]
  - url: https://cloud.google.com/security-command-center/docs/security-command-center-overview
    title: "Security Command Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Security Command Center"]
  - url: https://cloud.google.com/chronicle/docs/secops/secops-overview
    title: "Google Security Operations overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Google Security Operations"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Model Armor", "prompt injection"]
  - url: https://cloud.google.com/docs/security/infrastructure/design
    title: "Google infrastructure security design overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["infrastructure", "Titan"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres ingenieros protegen los datos de una empresa de salud
Una startup de salud en rápido crecimiento cuenta con apenas tres ingenieros de seguridad para resguardar expedientes clínicos y un nuevo chatbot Gemini para pacientes. Cada semana llegan 4000 alertas y un bucket de pruebas quedó expuesto al público durante un día. El CISO pregunta a la junta: "No podemos contratar un SOC de treinta personas de la noche a la mañana. ¿Cómo podemos usar las herramientas de Google Cloud para decidir qué alertas investigar primero?"
:::

## Defensa en profundidad en infraestructura y pila de IA

La **defensa en profundidad** apila controles independientes para que un solo fallo no exponga datos críticos. Google diseña su propia **infraestructura segura desde el diseño**: centros físicos blindados, servidores y redes propios y chips criptográficos **Titan** que verifican integridad de arranque. Para cargas de IA extiende la protección a **cinco capas**: **infraestructura**, **datos**, **modelos**, **plataforma** y **agentes**.

```oca-walkthrough
{
  "id": "cdl-5-2-defense-in-depth-flow",
  "mode": "flow",
  "title": "Capas de defensa en profundidad y protección IA en Google Cloud",
  "caption": "Siga cómo las amenazas enfrentan defensas independientes desde hardware Titan hasta postura SCC, Model Armor y detección correlacionada en SecOps.",
  "trademark": "Arquitectura de seguridad ilustrativa para Google Cloud Digital Leader. Google Cloud, Titan, Security Command Center, Model Armor y Google Security Operations son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "nodes": [
    { "id": "infra", "label": "Hardware Titan e Infra" },
    { "id": "posture", "label": "Security Command Center" },
    { "id": "ai", "label": "Model Armor y AI Prot." },
    { "id": "secops", "label": "Google SecOps + Gemini" }
  ],
  "steps": [
    {
      "label": "1. Base segura desde el diseño",
      "note": "Centros de datos propios, redes dedicadas y chips Titan verifican integridad criptográfica de arranque bajo cada VM de cliente automáticamente.",
      "activeNodes": ["infra"],
      "badge": "Inherited base"
    },
    {
      "label": "2. Gestión proactiva de postura",
      "note": "Security Command Center detecta malas configuraciones (como buckets públicos o IAM excesivo) continuamente y prioriza el riesgo.",
      "activeNodes": ["infra", "posture"],
      "activeEdge": "infra->posture",
      "badge": "Posture (SCC)"
    },
    {
      "label": "3. Barreras en tiempo de ejecución IA",
      "note": "AI Protection inventaría activos IA mientras Model Armor inspecciona prompts y respuestas para bloquear inyecciones y fugas de PII.",
      "activeNodes": ["posture", "ai"],
      "activeEdge": "posture->ai",
      "badge": "AI safety"
    },
    {
      "label": "4. Detección y respuesta unificadas",
      "note": "Google SecOps correlaciona logs de nube, identidad y endpoint con Google Threat Intelligence; Gemini acelera el triaje y los resúmenes.",
      "activeNodes": ["ai", "secops"],
      "activeEdge": "ai->secops",
      "badge": "SIEM / SOAR"
    }
  ]
}
```

## Google Threat Intelligence, SCC, SecOps y seguridad para IA

| Necesidad de negocio | Oferta de Google Cloud | Valor clave entregado |
|---|---|---|
| Conocer atacantes antes del golpe | **Google Threat Intelligence** | Une **visibilidad global Google**, **Mandiant** y **VirusTotal** |
| Hallar y priorizar malas configs | **Security Command Center (SCC)** | Detecta buckets públicos, IAM amplio, fallos y rutas de riesgo |
| Correlacionar logs y responder | **Google Security Operations** | SIEM + SOAR unificado sobre nube, identidad, endpoint y red |
| Acelerar equipos pequeños | **Gemini in Google SecOps** | Búsqueda natural, resúmenes de casos y pasos guiados |
| Inventariar y gobernar IA | **AI Protection** | Descubre modelos/datasets y evalúa riesgos específicos de IA |
| Bloquear inyección y fugas LLM | **Model Armor** | Filtra entradas y salidas frente a jailbreaks, inyección y PII |

## Una semana después de activar el plan en capas

```text
Lunes    SCC detecta un nuevo bucket de pruebas público en minutos; su responsable lo corrige ese mismo día
Martes   Una solicitud de equipo rojo pide al bot de pacientes otros registros; Model Armor la bloquea
Viernes  Google SecOps condensa 4000 alertas sin procesar en 12 casos correlacionados;
         Gemini resume cada caso para que los 3 ingenieros los revisen antes del almuerzo
```

## Por dentro de la infraestructura segura desde el diseño de Google

A diferencia de proveedores que ensamblan servidores genéricos en edificios alquilados, Google diseña y opera su propia pila completa:

- **Seguridad física en centros de datos**: perímetros escalonados, biometría, videovigilancia continua, detección por láser y escoltas estrictas.
- **Silicio propio e integridad de arranque Titan**: chips criptográficos **Titan** establecen una raíz de confianza que verifica que servidores y firmware arranquen únicamente código firmado por Google sin alteraciones.
- **Red global privada y cifrado entre servicios**: el tráfico entre centros viaja por fibra dedicada protegida con cifrado por capas e identidad criptográfica de servicios.
- **Parches automatizados y recuperación rápida**: automatización a escala de flota aplica correcciones de kernel e hipervisor con impacto mínimo en cargas de clientes.

## Cómo Mandiant, VirusTotal y Google potencian Threat Intelligence

**Google Threat Intelligence** fusiona tres fuentes complementarias: la **visibilidad global de Google** (DNS, navegación segura, telemetría anti-phishing de Gmail), la **experiencia en primera línea de Mandiant** (miles de respuestas reales a brechas y perfiles de actores) y el **repositorio colaborativo de VirusTotal** (hashes maliciosos, URLs y análisis de malware). Integrar esos indicadores en **Google Security Operations** permite detectar campañas emergentes automáticamente sobre meses de registros históricos.

## Seguridad de IA generativa y hoja de ruta para equipos pequeños

**AI Protection** inventaría modelos, datasets, notebooks y pipelines descubriendo endpoints públicos o permisos excesivos. **Model Armor** opera como firewall en tiempo de ejecución filtrando **prompts entrantes** (inyección, jailbreaks, URLs maliciosas) y **respuestas salientes** (fugas de PII o secretos). Junto a **Gemini in Google Security Operations**, un equipo de tres ingenieros mantiene cobertura empresarial consolidando postura, inteligencia, SIEM/SOAR y seguridad IA. Active primero **SCC** para cerrar malas configuraciones críticas, enrute logs hacia **Google SecOps**, añada **Model Armor** delante de cada chatbot Gemini y programe revisiones trimestrales informadas por amenazas. Recuerde que el cliente conserva siempre la propiedad de políticas, revisiones IAM y correcciones.

## Valor empresarial de consolidar posture, inteligencia y SecOps

Un equipo pequeño pierde horas valiosas alternando entre consolas aisladas con formatos de alerta incompatibles. Cuando los hallazgos de **Security Command Center**, los indicadores de **Google Threat Intelligence** y los eventos correlacionados de **Google Security Operations** convergen en un solo flujo, el tiempo desde la alerta hasta la decisión cae drásticamente. Sumar **Gemini in Google Security Operations** permite buscar en lenguaje natural y resumir casos complejos en minutos, mientras **AI Protection** y **Model Armor** resguardan chatbots y agentes frente a inyección de prompts y fugas de datos.

Mida el retorno de la plataforma mediante cuatro indicadores sencillos: tiempo medio de detección (MTTD), tiempo medio de respuesta (MTTR), reducción de falsos positivos y porcentaje de malas configuraciones críticas cerradas dentro de SLA. Esas métricas demuestran ante la junta cómo aprovechar la escala de Google sin perder rendición de cuentas.

En paralelo, capacite a desarrolladores y responsables de producto para que comprendan las fronteras de seguridad de sus propios modelos y agentes: nunca incruste secretos en prompts de sistema, aplique **Model Armor** antes de exponer endpoints **Gemini** al público y verifique regularmente hallazgos de **AI Protection** para mantener inventariados todos los activos generativos dentro de cada proyecto de Google Cloud. Complemente estas medidas con simulacros periódicos de respuesta a incidentes y revisiones ejecutivas de métricas clave para reforzar la preparación continua del equipo.

Para investigar el bucket de pruebas, el primer ingeniero identifica el recurso, el permiso que permitió el acceso público y el intervalo de exposición. El segundo revisa los registros disponibles en busca de lecturas durante ese intervalo. El tercero verifica que la corrección siga vigente y documenta qué datos faltan. Si no se registraron las lecturas, el informe debe indicar que se desconoce si alguien consultó los archivos.

:::predict Un ejecutivo pregunta la diferencia entre Security Command Center y Google Security Operations. ¿Cómo lo resume en una frase?
**Security Command Center** descubre y prioriza **riesgos y malas configuraciones de postura** dentro de Google Cloud, mientras **Google Security Operations** ofrece **SIEM y SOAR** unificados para detección y respuesta sobre logs de nube, endpoint, identidad y red.
:::

:::warning Las decisiones de contención requieren revisión humana
**Gemini in Google SecOps** resume alertas y redacta consultas rápido, pero los ingenieros humanos siguen validando contenciones y escalamientos críticos.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-5.2
Memorice las tres fuentes de **Google Threat Intelligence** (**Google, Mandiant y VirusTotal**), las **cinco capas de seguridad IA**, el hardware **Titan** y las diferencias entre **SCC**, **Google SecOps**, **Gemini in SecOps**, **AI Protection** y **Model Armor**.
:::
