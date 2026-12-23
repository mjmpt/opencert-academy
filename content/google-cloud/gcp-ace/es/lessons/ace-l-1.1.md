---
id: ace-l-1.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.1]
lang: es
title: "Jerarquía de recursos, proyectos y políticas de organización"
summary: "Diseñe la estructura de organización, carpetas y proyectos, aplique barreras con la política de organización y entienda qué significa la herencia para el acceso."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Google Cloud)"
    checked: 2026-11-23
    expect: ["resource hierarchy", "folders", "inherit"]
  - url: https://cloud.google.com/resource-manager/docs/organization-policy/overview
    title: "Introduction to the Organization Policy Service (Google Cloud)"
    checked: 2026-11-23
    expect: ["constraints", "organization policy"]
  - url: https://cloud.google.com/resource-manager/docs/creating-managing-projects
    title: "Creating and managing projects (Google Cloud)"
    checked: 2026-11-23
    expect: ["project id", "project number"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un minorista se está mudando a Google Cloud. Tiene tres departamentos (comercio electrónico, finanzas y datos), y cada uno necesita un entorno de desarrollo y uno de producción. Seguridad fija tres reglas: ninguna VM de producción puede tener una IP externa, los recursos solo se pueden crear en regiones de la UE, y cada ingeniero inicia sesión con una identidad corporativa. Usted es el primer ingeniero de nube del proyecto y tiene que convertir esas reglas en una estructura y un conjunto de barreras antes de que alguien cree una VM.
:::

## Árbol de recursos y política de organización
### La jerarquía de recursos

Cada recurso de Google Cloud vive en un árbol. En la parte superior está el nodo **organización**, que está vinculado a un dominio de Cloud Identity o de Google Workspace. Debajo hay **carpetas** opcionales, que pueden anidarse. Debajo de ellas están los **proyectos**, y dentro de los proyectos están los propios recursos: VM, buckets, conjuntos de datos, temas y demás.

El árbol importa por dos razones. Primero, **las políticas de permiso de IAM se heredan**: un rol concedido en una carpeta se aplica a todos los proyectos y recursos que están debajo. Segundo, **las políticas de organización también se heredan** de la misma manera. Establece una regla una vez en un nodo alto y se cumple en todos los niveles inferiores, salvo que un nodo inferior tenga permiso explícito para anularla.

Un proyecto es la unidad a la que se asocia la mayoría de las cosas. Es el contenedor de los recursos, el lugar donde se habilitan las API, la unidad para las cuotas y, por defecto, la unidad que se vincula a una cuenta de facturación. Un proyecto tiene tres identificadores:

| Identificador | Quién lo define | ¿Puede cambiar? | Uso típico |
|---|---|---|---|
| Nombre del proyecto | Usted | Sí | Etiqueta legible en la consola |
| ID del proyecto | Usted (único a nivel global) | No, es permanente | Se usa en gcloud, las API y Terraform |
| Número del proyecto | Google | No | Se usa en el agente de servicio y en algunos nombres de miembro de IAM |

Google también describe los proyectos como el lugar donde puede ver y eliminar todo como una sola unidad. Al eliminar un proyecto se inicia un cierre y un periodo de recuperación durante el cual el proyecto todavía se puede restaurar. Por eso los proyectos son un límite limpio para un entorno, un equipo o una aplicación.

### Diseñar la estructura

No existe una única estructura correcta, pero hay algunos patrones comunes. Una carpeta por departamento, con subcarpetas `prod` y `dev`, mantiene los accesos y las políticas fáciles de razonar. Un proyecto separado por entorno y por aplicación evita un proyecto compartido en el que la cuota o las decisiones de API de un equipo afecten a otro. Algunos proyectos suelen existir fuera de las carpetas de aplicaciones: un proyecto de red compartida (ver la lección 3.3), un proyecto central de registros y un proyecto central de monitorización.

```
Organization: retail.example
  Folder: ecommerce
    Folder: prod        (project: ecom-web-prod-4821)
    Folder: dev         (project: ecom-web-dev-4822)
  Folder: finance
    Folder: prod
    Folder: dev
  Folder: shared-services
    Project: net-hub-prod
    Project: logging-central
```

Cree las piezas con gcloud:

```bash
gcloud resource-manager folders create --display-name="ecommerce" --organization=ORG_ID
gcloud resource-manager folders create --display-name="prod" --folder=PARENT_FOLDER_ID
gcloud projects create ecom-web-prod-4821 --folder=PROD_FOLDER_ID --name="E-commerce web prod"
```

Si no tiene una organización (una cuenta gratuita de Gmail no tiene ninguna), los proyectos quedan en la parte superior sin padre y no hay nada de lo que heredar. Las políticas de organización y las carpetas necesitan una organización.

### Política de organización

El **Organization Policy Service** permite a un administrador definir **restricciones** sobre cómo se pueden configurar los recursos. Una restricción es una regla como "ninguna IP externa en las VM". Una política aplica una restricción a un nodo de la jerarquía. La política de organización es independiente de IAM: IAM dice quién puede hacer algo, la política de organización dice qué se permite que exista, sin importar quién lo pida. Un propietario de proyecto no puede crear una VM con IP externa si la restricción lo prohíbe.

Restricciones que debe reconocer por su finalidad y su nombre:

| Restricción | Efecto |
|---|---|
| `compute.vmExternalIpAccess` | Controla qué VM pueden tener IP externa |
| `gcp.resourceLocations` | Limita las ubicaciones donde se pueden crear recursos |
| `iam.disableServiceAccountKeyCreation` | Bloquea la creación de claves de cuenta de servicio gestionadas por el usuario |
| `compute.requireOsLogin` | Obliga a usar OS Login en las VM |
| `storage.uniformBucketLevelAccess` | Exige acceso uniforme a nivel de bucket en los buckets nuevos |

Las restricciones son **booleanas** (activadas o desactivadas) o de **lista** (valores permitidos o denegados). También existen restricciones gestionadas y restricciones personalizadas, pero a nivel de asociado necesita conocer la idea y los nombres habituales.

## Aplicar controles paso a paso

Este es el conjunto de reglas del minorista, aplicado paso a paso.

1. Busque el ID de su organización y defina el proyecto en el que trabaja:

```bash
gcloud organizations list
gcloud config set project ecom-web-prod-4821
```

2. Restringe las ubicaciones de recursos a la UE para toda la organización. El valor `in:eu-locations` es un grupo de valores que mantiene Google:

```bash
cat > eu-only.yaml <<'EOF'
constraint: constraints/gcp.resourceLocations
listPolicy:
  allowedValues:
    - in:eu-locations
EOF
gcloud resource-manager org-policies set-policy eu-only.yaml --organization=ORG_ID
```

3. Deniega las IP externas en las VM de producción estableciendo la restricción de tipo lista solo en las carpetas de producción:

```bash
cat > no-ext-ip.yaml <<'EOF'
constraint: constraints/compute.vmExternalIpAccess
listPolicy:
  allValues: DENY
EOF
gcloud resource-manager org-policies set-policy no-ext-ip.yaml --folder=PROD_FOLDER_ID
```

4. Verifique qué está en vigor en un proyecto, incluido lo que hereda:

```bash
gcloud resource-manager org-policies describe compute.vmExternalIpAccess --effective --project=ecom-web-prod-4821
```

Terraform expresa la misma intención. El recurso `google_org_policy_policy` define una restricción en un padre:

```hcl
resource "google_org_policy_policy" "no_external_ip" {
  name   = "folders/${var.prod_folder_id}/policies/compute.vmExternalIpAccess"
  parent = "folders/${var.prod_folder_id}"
  spec {
    rules {
      deny_all = "TRUE"
    }
  }
}
```

Después de estos pasos, un desarrollador en un proyecto de producción que ejecute `gcloud compute instances create` con una dirección externa recibe un error de condición previa no cumplida que nombra la restricción. Ese error, y no una denegación de IAM, es la pista de que interviene la política de organización.

### Leer una pregunta sobre herencia

La herencia funciona hacia abajo y se acumula. Si una carpeta concede `roles/viewer` a un grupo y el proyecto concede `roles/editor` al mismo grupo, el grupo tiene ambos roles en ese proyecto. No puede quitar un permiso heredado en un nivel inferior simplemente omitiéndolo. Lo restringe con una **política de denegación** (lección 4.1b) o, en el caso de reglas de configuración, con una política de organización. En la política de organización, un hijo puede heredar la política del padre, combinarse con ella o reemplazarla, según cómo esté escrita la política.

```oca-walkthrough
{
  "id": "ace-l-1-1-resource-hierarchy",
  "mode": "flow",
  "platform": "Google Cloud Resource Manager",
  "title": "Herencia en nodos de organización, carpeta y proyecto",
  "caption": "Cómo fluyen hacia abajo las políticas IAM allow y las restricciones de política de organización.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "nodes": [
    {
      "id": "org",
      "label": "Organización",
      "sub": "retail.example"
    },
    {
      "id": "folder",
      "label": "Carpeta",
      "sub": "ecommerce / prod"
    },
    {
      "id": "proj",
      "label": "Proyecto",
      "sub": "ecom-web-prod-4821"
    },
    {
      "id": "res",
      "label": "Recursos",
      "sub": "VMs, Buckets, Datasets"
    }
  ],
  "steps": [
    {
      "label": "1. Control en Organización",
      "note": "Restricciones como gcp.resourceLocations=in:eu-locations en la Organización aplican a todas las carpetas y proyectos inferiores.",
      "activeNodes": [
        "org"
      ]
    },
    {
      "label": "2. Agrupación en Carpetas",
      "note": "Las carpetas prod aplican compute.vmExternalIpAccess=DENY y agrupan roles IAM por departamento.",
      "activeNodes": [
        "folder"
      ]
    },
    {
      "label": "3. Límite de Proyecto",
      "note": "Los proyectos alojan APIs habilitadas, cuotas y vínculos de facturación. El Project ID es único y permanente.",
      "activeNodes": [
        "proj"
      ]
    },
    {
      "label": "4. Política efectiva",
      "note": "Cada VM o bucket hereda los roles allow y políticas de organización superiores; verifique con --effective.",
      "activeNodes": [
        "res"
      ]
    }
  ]
}
```

## Puntos críticos operativos

- **Intentar renombrar el ID del proyecto.** El ID es permanente. Si eligió uno malo, cree un proyecto nuevo y migre. El nombre del proyecto se puede editar en cualquier momento.
- **Resolver un problema de política con IAM.** Si la creación de una VM falla por una violación de restricción, añadir roles no ayuda. Necesita un administrador de políticas de organización para cambiar la política o una excepción basada en etiquetas.
- **Definir políticas proyecto por proyecto.** Las políticas pertenecen a la carpeta o a la organización para que los proyectos nuevos queden cubiertos. Las políticas por proyecto se olvidan con facilidad.
- **Suponer que una cuenta gratuita tiene organización.** Las carpetas y las políticas de organización solo existen cuando un dominio de Cloud Identity o de Workspace está verificado y existe el recurso de organización.
- **Conceder roles a personas concretas.** Use grupos, para que la gente entre y salga sin editar políticas. Las políticas tienen un límite de tamaño y una lista larga de usuarios es difícil de auditar.
- **Olvidar el periodo de cierre.** Un proyecto eliminado no desaparece de inmediato. Se puede restaurar durante la ventana de recuperación, lo que es a la vez una red de seguridad y una cuestión de cumplimiento normativo.

:::exam-lens Qué evalúa el examen
- Dado un requisito, decide si lo resuelve IAM (quién puede actuar) o la política de organización (qué puede existir).
- Coloque una barrera o un rol en el nivel adecuado: organización para reglas de toda la empresa, carpeta para departamento o entorno, proyecto para una sola carga de trabajo.
- Conoce qué identificadores de proyecto son permanentes y cuáles pueden cambiar.
- Reconoce las restricciones habituales por su finalidad: IP externas, ubicaciones de recursos, claves de cuenta de servicio, OS Login.
- Explique cómo la herencia afecta a la política efectiva de un proyecto.
:::
