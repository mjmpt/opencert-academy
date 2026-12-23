---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: es
title: "Cómputo en Google Cloud: Compute Engine, GKE, Cloud Run y Cloud Run functions"
summary: "El valor de negocio de ejecutar máquinas virtuales en Compute Engine, contenedores en GKE y código serverless en Cloud Run y Cloud Run functions, y cómo elegir entre ellos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["virtual machine"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes", "Autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run", "scale"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run functions"]
  - url: https://docs.cloud.google.com/run/docs/configuring/execution-environments
    title: "Cloud Run execution environments"
    checked: 2026-12-23
    expect: ["sandboxed"]
  - url: https://docs.cloud.google.com/run/docs/configuring/billing-settings
    title: "Cloud Run billing settings"
    checked: 2026-12-23
    expect: ["Request-based billing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Picos electorales saturan el escalado manual
Una editorial digital opera su sitio de noticias, un servicio de transcodificación de video y pequeños scripts para redimensionar imágenes al subirlas. Cuando surge una noticia importante, el tráfico se multiplica por diez en cinco minutos. El equipo dedica la mitad de la semana a aplicar parches en VMs y redimensionar clústeres manualmente. Tras una lentitud en noche electoral, la dirección ordena asignar cada carga al servicio de cómputo autoescalable correcto de Google Cloud.
:::

## Comparar los cuatro servicios principales de cómputo

| Opción de cómputo | Qué administra el cliente | Escalado y facturación | Caso ideal |
|---|---|---|---|
| **Compute Engine** (VMs) | SO, parches, software, diseño de escala | Instance groups; factura mientras corre la VM | Apps heredadas, control total de SO o GPUs especiales |
| **GKE** (Kubernetes administrado) | Cargas (**Autopilot**) o nodos (**Standard**) | Pods + nodos; Autopilot cobra recursos pedidos | Flotas amplias de microservicios con portabilidad Kubernetes |
| **Cloud Run** (contenedores serverless) | Imagen de contenedor o código | Autoescala por solicitud, **hasta cero** | Apps web, APIs HTTP y tráfico con picos |
| **Cloud Run functions** (eventos) | Una función ligera | Por evento/HTTP; cobro por ejecución | Automatizaciones reactivas a Cloud Storage o Pub/Sub |

```oca-lab
{
  "id": "cdl-4-2-compute-choice-branch",
  "type": "branch",
  "title": "Árbol de decisión: elija Compute Engine, GKE, Cloud Run o Cloud Run functions",
  "prompt": "Seleccione el servicio de cómputo más administrado de Google Cloud que cumpla las restricciones técnicas de la carga.",
  "trademark": "Ejercicio ilustrativo de selección de cómputo para Google Cloud Digital Leader. Google Cloud, Compute Engine, GKE, Cloud Run y Cloud Run functions son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "La carga exige control total del sistema operativo, kernels personalizados o imágenes de VM certificadas por el fabricante?",
      "choices": [
        {
          "label": "Sí, debe ejecutar una imagen de SO o kernel específico",
          "outcome": "Compute Engine",
          "verdict": "best",
          "explain": "Compute Engine le permite elegir y administrar el SO invitado. Use un grupo de instancias administrado para reemplazar instancias o escalarlas a partir de una plantilla común."
        },
        {
          "label": "No, podemos desplegar código, funciones o contenedores estándar",
          "next": "c2"
        },
        {
          "label": "La aplicación requiere un kernel del fabricante. Desplegarla como contenedor en Cloud Run",
          "outcome": "El entorno de ejecución no puede cargar el kernel necesario",
          "verdict": "avoid",
          "explain": "Cloud Run ejecuta contenedores en un entorno aislado que administra Google. El contenedor no arranca una imagen de SO invitado ni reemplaza el kernel. Use Compute Engine si la aplicación debe arrancar una imagen de VM certificada por el fabricante."
        }
      ]
    },
    "c2": {
      "prompt": "Qué describe mejor la forma de la carga y al equipo operativo?",
      "choices": [
        {
          "label": "Script pequeño disparado por cargas de archivos o eventos Pub/Sub",
          "outcome": "Cloud Run functions",
          "verdict": "best",
          "explain": "Cloud Run functions responde a eventos de Cloud Storage o Pub/Sub en un entorno administrado. Estime el costo con la facturación de Cloud Run y los servicios que entregan los eventos."
        },
        {
          "label": "App web sin estado, API REST o microservicio con picos en contenedor",
          "outcome": "Cloud Run",
          "verdict": "best",
          "explain": "Cloud Run administra las instancias de contenedor. Un servicio puede escalar a cero cuando su mínimo de instancias es cero."
        },
        {
          "label": "Flota compleja de servicios interdependientes que requieren portabilidad Kubernetes",
          "outcome": "GKE (prefiera Autopilot primero)",
          "verdict": "best",
          "explain": "GKE Autopilot ejecuta APIs completas de Kubernetes mientras Google administra nodos, parches y endurecimiento base."
        }
      ]
    }
  }
}
```

## Facturación, portabilidad, escalado y habilidades del equipo

Cada servicio ofrece una relación distinta entre control y simplicidad:

- **Compute Engine** brinda máxima flexibilidad de sistema operativo, migraciones lift-and-shift rápidas, tipos de máquina optimizados (memoria o GPU), descuentos por compromiso para cargas 24x7 y **Spot VMs** para trabajos interrumpibles.
- **Google Kubernetes Engine (GKE)** administra planos de control Kubernetes en modo **Autopilot** (Google gestiona nodos, endurecimiento y escalado automático) o **Standard** (control fino de node pools).
- **Cloud Run** ejecuta contenedores sin estado estándar tras endpoints HTTPS automáticos, absorbe picos de noticias de último momento en segundos y escala a cero por la noche para minimizar facturas ociosas. Si una aplicación sensible a latencia no tolera el breve arranque en frío, configure un mínimo pequeño de instancias activas.
- **Cloud Run functions** (antes Cloud Functions) ejecuta código ligero disparado por eventos de Cloud Storage, Pub/Sub o HTTP sin mantener servidores en espera.

Los contenedores estándar **OCI** garantizan portabilidad a largo plazo: una imagen compilada para **Cloud Run** se despliega luego en **GKE** sin reescribir código cuando el equipo requiere orquestación avanzada.

## Evaluar habilidades, seguridad y cuellos de botella secundarios

Elegir cómputo es también una decisión sobre **personas**: una o dos APIs avanzan más rápido en **Cloud Run** sin administrar clústeres; docenas de microservicios ganan aislamiento y descubrimiento en **GKE Autopilot**; software comercial atado a kernels específicos permanece en **Compute Engine**. En VMs aplique parches continuos y evite SSH público usando túneles IAP; en GKE y Cloud Run escanee imágenes en CI/CD, use usuarios no root y asigne una **cuenta de servicio** de privilegio mínimo por carga.

Incluso el autoescalado choca con límites aguas abajo: escalar Cloud Run de 2 a 200 contenedores puede saturar conexiones de una base relacional. Proteja dependencias con **pooling de conexiones**, caché **Cloud CDN**, colas **Pub/Sub** y pruebas de carga previas a eventos pico. Aproveche **división de tráfico y reversiones instantáneas** en Cloud Run, flujos GitOps en GKE y plantillas MIG en Compute Engine. Conecte cada nivel a **Cloud Logging** y **Cloud Monitoring**, revise periódicamente el ajuste de tamaño junto con reportes de **Cloud Billing** y documente una rúbrica clara de selección en el manual de ingeniería para acelerar nuevos proyectos.

## Comparar tráfico, arranque en frío y evolución de arquitectura

Elegir entre **Compute Engine**, **GKE**, **Cloud Run** y **Cloud Run functions** nunca es definitivo. Una API de campaña estacional que arranca en **Cloud Run** aprovecha el escalado automático hasta cero durante meses tranquilos, pagando únicamente por solicitudes procesadas. Si el volumen crece más adelante y se vuelve constante 24x7, el equipo puede activar descuentos por compromiso o migrar la **misma imagen de contenedor OCI** hacia **GKE Autopilot** sin reescribir código. De modo inverso, scripts periódicos alojados en VMs ociosas suelen reducir costos al instante al refactorizarse como **Cloud Run functions** disparadas por eventos de Cloud Storage o Pub/Sub.

En cada revisión semestral de plataforma, compare uso real de CPU/memoria, latencia percibida por el usuario (incluido cualquier arranque en frío) y gasto mensual por servicio. Mantener plantillas de contenedor estandarizadas, escaneo de vulnerabilidades en CI/CD y observabilidad uniforme garantiza que mover cargas entre servicios sea seguro, rápido y auditado.

Al presentar estas decisiones a la dirección ejecutiva, vincule cada opción con resultados claros: menor tiempo de aplicación de parches, mayor velocidad de lanzamiento, absorción automática de picos y facturas alineadas directamente con la demanda real del cliente.

En proyectos con cargas mixtas, combine servicios con naturalidad: **Cloud Run** para frontends y APIs HTTP, **Cloud Run functions** para transformaciones rápidas disparadas por eventos, **GKE Autopilot** para flotas amplias de microservicios y **Compute Engine** únicamente para software heredado que exige control total del sistema operativo. Ese equilibrio simplifica la guardia nocturna, reduce la superficie de parches y mantiene el costo predecible durante todo el año. Documente también criterios claros de reversión, pruebas de carga previas a campañas de alto tráfico y presupuestos por proyecto para evitar sorpresas financieras cuando el autoescalado responda ante picos imprevistos.

## Rearquitectura de la editorial para la próxima elección

```text
Workload                 Legacy setup          Target Google Cloud    Primary business win
-----------------------  --------------------  ---------------------  -----------------------------------
Breaking-news website    6 manually scaled VMs Cloud Run              10x burst scaling; scale to zero
Video transcoding farm   4 oversized VMs       GKE Autopilot          Parallel batch containers; auto nodes
Upload thumbnail script  Cron job on a VM      Cloud Run functions    Triggered by Cloud Storage finalize
Vendor-certified ad srv  2 legacy VMs          Compute Engine (MIG)   Retains vendor-certified OS build
```

:::predict Una startup de dos desarrolladores crea una API JSON sin estado con tráfico esporádico de día y nulo de noche. Deben crear un clúster GKE Standard?
**No.** Administrar nodos Kubernetes añade complejidad innecesaria para un solo servicio pequeño. Despliegue el contenedor en **Cloud Run** con autoescalado hasta cero y terminación HTTPS automática.
:::

:::warning Regla práctica: elija el servicio más administrado posible
Baje hacia VMs (**Compute Engine**) solo cuando licencias, kernels especiales o hardware exclusivo exijan control total. Priorice **Cloud Run**, **Cloud Run functions** o **GKE Autopilot**.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-4.2
Asocie requisitos de negocio entre **Compute Engine**, **GKE** (**Autopilot vs. Standard**), **Cloud Run** (escala a cero) y **Cloud Run functions** (eventos). Relacione la forma del tráfico con el costo serverless frente a VM.
:::
