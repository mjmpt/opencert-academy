---
id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: es
title: "Modelos de nube y modelos de servicio: nube privada, híbrida, multicloud, IaaS, PaaS y SaaS"
summary: "Cuándo una organización elige nube privada, nube híbrida o multicloud, y cómo IaaS, PaaS y SaaS reparten el trabajo entre cliente y proveedor."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Encrypt Cloud Interconnect traffic", "HA VPN over Cloud Interconnect"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe
    title: "gcloud compute instances describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a virtual machine instance"]
  - url: https://cloud.google.com/sdk/gcloud/reference/run/services/describe
    title: "gcloud run services describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["omitting metadata specific to this deployment and status info"]
  - url: https://cloud.google.com/run/docs/reference/rest/v1/namespaces.services
    title: "Cloud Run v1 Service resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["latestReadyRevisionName"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Manage Cloud Run revisions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["immutable revision"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "Cloud Run overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["fully managed application platform"]
  - url: https://cloud.google.com/compute/docs/reference/rest/v1/instances
    title: "Compute Engine v1 Instance resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["disks[].boot"]
  - url: https://cloud.google.com/run/docs/logging
    title: "Logging and viewing logs in Cloud Run (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Logs Explorer", "Cloud Run Revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres restricciones de despliegue dentro de un grupo hospitalario
Un grupo hospitalario regional enfrenta tres realidades arquitectónicas simultáneas. Primero, su base de datos principal de historia clínica electrónica (EHR) debe permanecer dentro del centro de datos del hospital hasta que cierre una revisión regulatoria. Segundo, el equipo de analítica clínica desea estudiar cohortes anonimizadas mediante BigQuery y modelos de IA de Google Cloud. Tercero, el grupo adquirió recientemente una cadena de clínicas más pequeña que opera su plataforma de citas en otro proveedor de nube pública. El CIO abre un ticket de arquitectura: "Aclaren qué modelo de nube describe nuestro entorno y asignen el mejor modelo de servicio para cada nueva carga de trabajo".
:::

## Modelos de despliegue: dónde residen las cargas de trabajo

Dos ejes separados clasifican con claridad la arquitectura en la nube. Los **modelos de despliegue** describen *dónde* se ejecuta la infraestructura y quién la comparte; los **modelos de servicio** describen *qué parte* de la pila de software y hardware administra el proveedor en nombre suyo.

- **Nube privada (private cloud)**: infraestructura dedicada de un solo inquilino con estilo de nube operada únicamente para una organización, ya sea en sus instalaciones o en un centro hospedado. Ofrece automatización y autoservicio junto con control máximo, aunque la organización conserva el gasto de capital en hardware, la planificación de capacidad y la carga de parches.
- **Nube híbrida (hybrid cloud)**: combina sistemas locales o de nube privada con una **nube pública**, para que las cargas aprovechen servicios de ambos entornos. El hospital que mantiene el EHR de forma local mientras analiza copias en Google Cloud opera un entorno **híbrido** clásico.
- **Multicloud**: consume servicios de **dos o más proveedores de nube pública** al mismo tiempo. Las organizaciones adoptan multicloud para elegir las mejores capacidades de cada proveedor, cumplir normativas regionales, evitar dependencia exclusiva o integrar adquisiciones (como la cadena de clínicas adquirida).

| Modelo de despliegue | Dónde se ejecutan las cargas | Impulsor frecuente de negocio | Compromiso operativo principal |
|---|---|---|---|
| Nube privada | Dedicada a una sola organización | Cumplimiento estricto, acoplamiento heredado, carga estable | Capacidad, costo de hardware y mantenimiento siguen internos |
| Nube híbrida | Instalaciones propias más nube pública conectada | Migración gradual, residencia local de datos, picos | Dos entornos que proteger, monitorear e interconectar |
| Multicloud | Dos o más proveedores de nube pública | Mejores herramientas, fusiones, resiliencia de proveedor | Exige más habilidades y gobernanza multinube |

Nube híbrida y multicloud **no son excluyentes**. Las grandes empresas reguladas suelen operar ambas a la vez, con estándares como las imágenes de contenedores OCI y herramientas como Kubernetes para facilitar la portabilidad.

## Modelos de servicio: equilibrar control frente a esfuerzo operativo

Los modelos de servicio definen cómo se reparte la responsabilidad entre el cliente y Google Cloud a lo largo de la pila tecnológica:

- **Infrastructure as a Service (IaaS)**: Google administra instalaciones físicas, hardware de red, almacenamiento, servidores y virtualización. El cliente administra sistemas operativos invitados, parches, runtimes, aplicaciones y datos (máquinas virtuales de **Compute Engine**). Elija IaaS cuando necesite control total del sistema operativo o software heredado certificado únicamente para versiones específicas del kernel.
- **Platform as a Service (PaaS)**: Google administra la plataforma y el escalado. El equipo aporta el código o una imagen de contenedor y configura el servicio, por ejemplo, en **Cloud Run** o **App Engine**. Si aporta una imagen propia, mantiene sus dependencias.
- **Software as a Service (SaaS)**: Google entrega una aplicación completa lista para usar desde el navegador (**Google Workspace**, **Looker**). Los clientes administran aprovisionamiento de usuarios, políticas de acceso y datos de negocio mientras eliminan casi todo el mantenimiento de infraestructura.

| Capa de la pila | Instalaciones propias | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Datos de negocio y acceso de usuarios | Cliente | Cliente | Cliente | Cliente |
| Código y lógica de la aplicación | Cliente | Cliente | Cliente | Proveedor |
| Mantenimiento del sistema anfitrión o del entorno administrado | Cliente | Cliente | Proveedor | Proveedor |
| Virtualización, servidores y almacenamiento | Cliente | Proveedor | Proveedor | Proveedor |
| Centro de datos físico y energía | Cliente | Proveedor | Proveedor | Proveedor |

## Inspeccionar una VM de Compute Engine y un servicio de Cloud Run

Dos equipos comparten la responsabilidad de los sistemas del hospital. Infraestructura debe identificar el disco de arranque de la VM de radiología antes de actualizar el sistema operativo invitado. El equipo de aplicaciones acaba de desplegar su API de derivaciones en Cloud Run y debe confirmar qué revisión atiende las solicitudes. Registre los dos hallazgos en el ticket de cambio.

El terminal usa los comandos de Google para [describir una instancia de Compute Engine](https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe#EXAMPLES) e [inspeccionar un servicio de Cloud Run](https://cloud.google.com/sdk/gcloud/reference/run/services/describe#EXAMPLES). Los nombres, la imagen y las salidas son simulados. La VM está en la zona `us-central1-a` y el servicio Cloud Run en la región `us-central1`. Use **Hint** para ver el comando completo con el proyecto y la ubicación de cada tarea.

```oca-lab
{
  "id": "cdl-l-1-2-gcloud-service-responsibility",
  "type": "terminal",
  "title": "Identifique el disco de arranque y la revisión de Cloud Run que atiende solicitudes",
  "prompt": "Inspeccione la VM de radiología, exporte la configuración de la API y verifique qué revisión recibe tráfico.",
  "promptText": "cloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulation",
  "welcome": "Simulación de Google Cloud CLI. La salida está abreviada. Los comandos son de solo lectura.",
  "helpText": "Use Hint para ver el comando documentado de la tarea actual. Ejecútelo aquí para inspeccionar el recurso simulado.",
  "trademark": "Google Cloud, Compute Engine y Cloud Run son marcas comerciales de Google LLC. OpenCert Academy es independiente.",
  "commands": {
    "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml": "disks:\n- boot: true\n  deviceName: radiology-viewer\n  mode: READ_WRITE\n  source: https://www.googleapis.com/compute/v1/projects/oca-hospital-review/zones/us-central1-a/disks/radiology-viewer\n  type: PERSISTENT\nname: radiology-viewer\nstatus: RUNNING",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100\nstatus:\n  latestCreatedRevisionName: referrals-api-00007-j7m\n  latestReadyRevisionName: referrals-api-00006-z3t\n  traffic:\n  - percent: 100\n    revisionName: referrals-api-00006-z3t"
  },
  "tasks": [
    {
      "id": "identify-vm-boot-disk",
      "prompt": "Inspeccione la VM en us-central1-a. Localice el disco marcado con boot: true.",
      "hint": "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml",
      "accept": [
        "^gcloud\\s+compute\\s+instances\\s+describe\\s+radiology\\-viewer\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-zone=us\\-central1\\-a\\s+\\-\\-format=yaml$"
      ],
      "success": "La VM radiology-viewer está en RUNNING. El disco persistente del mismo nombre es el de arranque."
    },
    {
      "id": "export-service-config",
      "prompt": "Exporte la configuración del servicio Cloud Run en us-central1. Identifique la imagen configurada.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$"
      ],
      "success": "La configuración especifica la imagen referrals-api de Artifact Registry."
    },
    {
      "id": "read-serving-revision",
      "prompt": "Lea el estado del servicio Cloud Run. Compare la última revisión creada con la que recibe tráfico.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=yaml$"
      ],
      "success": "La revisión 00007 es la última creada. La revisión 00006 está lista y todavía recibe el 100 % del tráfico.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$",
          "why": "El formato export omite el estado del servicio. Use --format=yaml para consultar la revisión lista y el tráfico."
        }
      ]
    }
  ]
}
```

### Qué registrar en el ticket de cambio

- **VM de radiología.** El campo `disks[].boot` identifica el disco de arranque. `status: RUNNING` confirma que la VM está encendida. Antes de programar el mantenimiento, Infraestructura comprueba por separado la versión del sistema invitado y sus parches instalados.
- **Configuración de la API.** El campo `spec.template.spec.containers[].image` muestra la imagen configurada. Adjunte la exportación a la revisión del cambio. El equipo de aplicaciones mantiene las dependencias de la imagen al día.
- **Tráfico de la API.** El campo `status.latestCreatedRevisionName` identifica la revisión más reciente. `status.traffic` indica que las solicitudes aún llegan a la revisión anterior. En [Logs Explorer](https://cloud.google.com/run/docs/logging#viewing-logs-cloud-logging), elija **Cloud Run Revision** y filtre por `referrals-api-00007-j7m`. Revise los eventos de la nueva revisión antes de cerrar el cambio.

## Mapa limpio de las cargas de trabajo del grupo hospitalario

Aplicar ambos ejes convierte un debate vago en una tabla defendible de portafolio:

```text
Workload                     Deployment model   Service model          Rationale
---------------------------  -----------------  ---------------------  ---------------------------------------
Core EHR database            Private / on-prem  On-premises (retain)   Open regulatory review pending
Cohort research analytics    Hybrid             PaaS (BigQuery)        Query de-identified cloud copies
Clinic booking platform      Multicloud         SaaS (acquired vendor) Inherited during clinic acquisition
New patient web portal       Public cloud       PaaS (Cloud Run)       Equipo pequeño, escalado administrado
Legacy radiology imaging     Public cloud       IaaS (Compute Engine)  Vendor certifies custom OS image only
Staff email and documents    Public cloud       SaaS (Workspace)       Commodity workload; zero server value
```

Observe que **elegir un modelo de servicio es reversible en el tiempo**. Cuando cierre la revisión regulatoria, el hospital podrá migrar el EHR hacia servicios administrados; más adelante, ingeniería podrá refactorizar el servidor de radiología en contenedores sobre GKE o Cloud Run para eliminar por completo los parches de SO.

## Gobernanza, identidad y costos entre modelos

Pasar de un único centro de datos privado a **nube híbrida** o **multicloud** transforma los hábitos operativos diarios mucho más allá del alojamiento de servidores:

- **Identidad y acceso consistentes**: mantener directorios separados para instalaciones locales, Google Cloud y un segundo proveedor genera cuentas huérfanas y brechas de auditoría. Centralizar inicio de sesión único (SSO) y federar roles mediante Cloud IAM mantiene bajas uniformes en cada entorno.
- **Redes y latencia**: planifique la conexión entre los sistemas locales y la VPC. Cloud VPN cifra el tráfico. Cloud Interconnect ofrece conectividad privada. Configure su cifrado por separado, por ejemplo con HA VPN over Cloud Interconnect. Mantenga las capas de aplicación cercanas a sus bases de datos principales para evitar viajes lentos entre centros.
- **Carga de habilidades y herramientas**: operar dos nubes públicas exige dominar gramáticas IAM, paneles de facturación, consolas de monitoreo y redes distintas. Una plataforma de contenedores común y estándares SQL facilitan el trabajo en ambos entornos. Pruebe por separado la red y las reglas de IAM de cada proveedor.
- **Desviación de responsabilidad compartida**: en IaaS, los equipos deben sostener parches, firewalls de host y simulacros de respaldo igual que en local. En PaaS y SaaS, el foco operativo sube hacia higiene de configuración, privilegio mínimo en IAM, reglas DLP y revisión de registros de auditoría.

## Cuándo sigue teniendo sentido la nube privada

Aunque la nube pública gana en demanda elástica, IA administrada y alcance global, la **nube privada** sigue siendo adecuada en casos puntuales: leyes estrictas de soberanía que prohíben alojamiento externo, cargas muy estables sobre hardware ya amortizado o sistemas industriales en planta con latencia ultrabaja. Revise esos supuestos cada año conforme los proveedores incorporan nuevos límites regionales y controles soberanos. Documente cada excepción con propietario, justificación de cumplimiento y fecha de revisión para que las retenciones locales temporales no se conviertan en islas permanentes sin gestión.

Registrar el **nivel de modelo de servicio** de cada carga en un catálogo central permite a la dirección ver dónde se invierten realmente las horas de ingeniería. Los equipos que avanzan de IaaS hacia PaaS y SaaS recuperan tiempo de mantenimiento para entregar funciones más rápido y fortalecer su postura de seguridad por defecto.

:::predict Un gerente de clínica dice: "Compramos correo SaaS, así que Google Cloud ahora es responsable si un empleado comparte hojas de cálculo de pacientes públicamente o cae en phishing". Es correcto?
**No.** En **todos** los modelos de nube (incluido SaaS), el **cliente sigue siendo responsable** de las identidades de usuario, el cumplimiento de MFA, los permisos de acceso, la clasificación de datos y las políticas de uso compartido externo. Pasar a SaaS delega hardware y parches, nunca la gobernanza de datos.
:::

:::warning Evite elegir IaaS por costumbre o llamar multicloud a una nube híbrida
Al migrar a Compute Engine, su equipo conserva el mantenimiento del sistema invitado. Considere Cloud Run para una aplicación que pueda ejecutar en un contenedor administrado y asigne un responsable de sus dependencias. Un centro de datos conectado a un proveedor público forma un entorno híbrido. Usar servicios de varios proveedores públicos crea un entorno multicloud.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-1.2
Distinga despliegues **privado**, **híbrido** y **multicloud** mediante pistas como residencia local de datos, picos o adquisiciones. Asocie cargas a **IaaS**, **PaaS** o **SaaS** equilibrando **control** frente a **esfuerzo operativo**, y recuerde que **los datos, usuarios y decisiones de acceso permanecen siempre en el cliente**.
:::
