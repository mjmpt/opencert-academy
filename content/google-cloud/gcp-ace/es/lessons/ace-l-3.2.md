---
id: ace-l-3.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: es
title: "Gestionar Cloud Storage: control de versiones, ciclo de vida, retención y transferencias"
summary: "Proteja y gestione objetos con control de versiones, eliminación reversible, reglas de ciclo de vida, políticas de retención y Storage Transfer Service."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/object-versioning
    title: "Object versioning (Google Cloud)"
    checked: 2026-11-23
    expect: ["versioning"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Google Cloud)"
    checked: 2026-11-23
    expect: ["lifecycle"]
  - url: https://cloud.google.com/storage/docs/bucket-lock
    title: "Bucket Lock and retention policies (Google Cloud)"
    checked: 2026-11-23
    expect: ["retention policy", "bucket lock"]
  - url: https://cloud.google.com/storage/docs/soft-delete
    title: "Soft delete (Google Cloud)"
    checked: 2026-11-23
    expect: ["soft delete"]
  - url: https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/update
    title: "gcloud storage buckets update reference"
    checked: 2026-12-23
    expect: ["lifecycle-file"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un becario borró una carpeta de facturas de un bucket, y el equipo de finanzas descubrió que no existe una papelera de reciclaje. Al mismo tiempo, la auditoría exige que los contratos firmados se conserven durante siete años y que nadie pueda borrarlos, y el coste de almacenar los registros antiguos no deja de subir. Tiene que proteger los datos frente a accidentes, aplicar la retención y reducir el coste con automatización.
:::

## Versionado, ciclo de vida y retención
### Capas de protección

| Función | Qué hace | Mejor para |
|---|---|---|
| **Eliminación reversible (soft delete)** | Conserva los objetos borrados durante un periodo de retención (por defecto 7 días) para poder restaurarlos | Borrados accidentales |
| **Control de versiones de objetos** | Conserva las generaciones anteriores de un objeto cuando se sobrescribe o se borra | Sobrescrituras y ediciones |
| **Política de retención** | Impide borrar o sobrescribir hasta que un objeto alcanza una antigüedad mínima | Registros de cumplimiento normativo |
| **Bucket Lock** | Hace permanente una política de retención | Inmutabilidad regulatoria (WORM) |
| **Retenciones de objetos** | Retención temporal o basada en eventos sobre objetos concretos | Retenciones legales |

La **eliminación reversible** está activada por defecto en los buckets nuevos con una duración de siete días, y se puede fijar entre 7 y 90 días o desactivar. Los datos eliminados de forma reversible siguen generando coste de almacenamiento hasta que termina la duración. El **control de versiones** conserva las versiones no actuales, y cada versión cuesta lo mismo que un objeto activo, así que combínelo con una regla de ciclo de vida que elimine las versiones antiguas.

Una **política de retención** establece un periodo, por ejemplo siete años. Los objetos no se pueden borrar ni reemplazar hasta que su antigüedad supera ese periodo. **Bloquear** la política es irreversible: no se puede quitar ni acortar, y el bucket no se puede eliminar hasta que todos los objetos superen la retención. Bloquee solo cuando esté seguro.

### Gestión del ciclo de vida

Las **reglas de ciclo de vida** aplican una acción cuando se cumplen unas condiciones. Las acciones incluyen `Delete`, `SetStorageClass` (pasar a una clase más fría) y `AbortIncompleteMultipartUpload`. Las condiciones incluyen `age`, `createdBefore`, `matchesStorageClass`, `numNewerVersions`, `isLive` y prefijos. Las reglas se ejecutan de forma asíncrona, así que los cambios pueden tardar un día en aplicarse. Una política habitual mueve los registros a Nearline a los 30 días, a Coldline a los 90 y los elimina a los 365. Recuerde las duraciones mínimas de almacenamiento de la lección 2.2 al mover objetos.

### Mover y sincronizar datos

**Storage Transfer Service** copia datos entre buckets, desde otras nubes (AWS S3, Azure Blob) y desde sistemas de archivos locales con un agente, según programaciones y con sumas de comprobación. `gcloud storage cp` y `rsync` encajan con copias más pequeñas o puntuales. **Transfer Appliance** envía dispositivos de almacenamiento para conjuntos de datos muy grandes. Las opciones de **replicación entre buckets** las cubren las ubicaciones de doble región y multirregión, y la replicación turbo ofrece un punto de recuperación más rápido en las dobles regiones.

### Acceso y registros

El registro de auditoría a nivel de bucket guarda por defecto la actividad de administración, y los registros de auditoría de **Data Access** para lecturas y escrituras de objetos son opcionales y cuestan más. **Requester pays** traslada el coste de descarga a quien la solicita. El **acceso uniforme a nivel de bucket** mantiene IAM como única vía de acceso.

## Automatizar limpieza y transferencias

Restaure los objetos borrados por el becario usando la eliminación reversible. Liste los objetos eliminados de forma reversible y luego restaúrelos:

```bash
gcloud storage ls --soft-deleted gs://retail-invoices-prod/2026/10/
gcloud storage restore --all-versions gs://retail-invoices-prod/2026/10/*
```

Habilite el versionado y configure el ciclo de vida. La primera regla programa la eliminación de una versión no actual cuando existen al menos tres más recientes, incluida la versión activa si existe. Las reglas de logs cambian de clase por antigüedad y programan la eliminación al cabo de un año. Revise el archivo completo, pues la actualización establece la configuración de ciclo de vida del bucket.

```bash
gcloud storage buckets update gs://retail-invoices-prod --versioning
cat > lifecycle.json <<'EOF'
{
  "rule": [
    { "action": {"type": "Delete"},
      "condition": {"numNewerVersions": 3, "isLive": false} },
    { "action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
      "condition": {"age": 30, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
      "condition": {"age": 90, "matchesPrefix": ["logs/"]} },
    { "action": {"type": "Delete"},
      "condition": {"age": 365, "matchesPrefix": ["logs/"]} }
  ]
}
EOF
gcloud storage buckets update gs://retail-invoices-prod --lifecycle-file=lifecycle.json
```

Defina una política de retención de siete años en el bucket de contratos, y bloquéela después de la revisión legal:

```bash
gcloud storage buckets update gs://retail-contracts-prod --retention-period=7y
gcloud storage buckets update gs://retail-contracts-prod --lock-retention-period
```

Amplía o acorta la eliminación reversible de un bucket:

```bash
gcloud storage buckets update gs://retail-invoices-prod --soft-delete-duration=30d
```

Copie un bucket de S3 con Storage Transfer Service, programado cada noche:

```bash
gcloud transfer jobs create s3://legacy-s3-bucket gs://retail-archive-prod \
  --source-creds-file=aws-creds.json --schedule-repeats-every=1d --overwrite-when=different
```

El archivo de credenciales contiene secretos, así que mantenlo fuera del control de versiones y bórrelo después de usarlo. Terraform admite los mismos ajustes mediante los bloques `versioning`, `lifecycle_rule` y `retention_policy` de `google_storage_bucket`.

### Elegir una combinación de protección

| Requisito | Ajustes |
|---|---|
| Deshacer un borrado accidental | Eliminación reversible, 30 días |
| Deshacer una sobrescritura | Control de versiones con un límite de versiones |
| No se puede borrar durante siete años | Política de retención, bloqueada |
| Datos antiguos más baratos | Transiciones de clase por ciclo de vida |
| Recuperación entre regiones más rápida | Doble región con replicación turbo |

### Diseñar la retención para los tres tipos de datos

Para las facturas, finanzas necesita poder deshacer durante un mes, así que la eliminación reversible a 30 días más el control de versiones con una regla de limpieza cubren los borrados y las sobrescrituras. Para los contratos, el control es la política de retención: siete años, bloqueada, con Bucket Lock solo cuando el departamento jurídico lo apruebe, porque el bucket no se puede vaciar antes de tiempo ni siquiera un propietario del proyecto. Para los registros, la política de ciclo de vida de arriba mantiene el coste bajo y termina en el borrado al año. Cuando la auditoría pregunta quién borró algo, el registro de auditoría Data Access del bucket aporta el autor y la hora, y debe habilitarlo antes del evento, porque los registros no se crean de forma retroactiva.

Tenga cuidado al combinar funciones. Las retenciones de objetos y las políticas de retención interactúan: una retención bloquea el borrado incluso después de que termine la política. El control de versiones con una política de retención mantiene cada versión no actual bajo retención. Una regla de ciclo de vida que intente eliminar un objeto que todavía está en retención se bloquea hasta que se alcanza la antigüedad, así que no rompe el cumplimiento, pero puede dejarle un coste que no había previsto. Pruebe las combinaciones en un bucket de pruebas con periodos cortos y luego aplique los valores reales.

```oca-lab
{
  "id": "ace-l-3-2-gcloud-storage",
  "type": "terminal",
  "title": "Habilitar versionado y aplicar lifecycle en Cloud Storage",
  "prompt": "Describa el bucket de práctica, habilite el versionado en la simulación, compruebe el valor y revise lifecycle.json antes de aplicarlo.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "promptText": "storage-ops$",
  "hostTitle": "Laboratorio gcloud storage",
  "envBadge": "Simulación gcloud CLI",
  "welcome": "Opere gs://retail-eu-invoices con la CLI moderna gcloud storage.",
  "helpText": "Los cambios de bucket están simulados. Use Hint para los comandos admitidos y lea lifecycle.json para revisar sus reglas.",
  "commands": {
    "gcloud storage buckets describe gs://retail-eu-invoices": "default_storage_class: STANDARD\nlocation: EU\nname: retail-eu-invoices\nuniform_bucket_level_access: true\nversioning_enabled: false",
    "gcloud storage buckets update gs://retail-eu-invoices --versioning": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"": "True",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json": "Updating gs://retail-eu-invoices/...",
    "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing.json": "ERROR: lifecycle file missing.json was not found (simulated)."
  },
  "tasks": [
    {
      "id": "desc",
      "prompt": "Describa gs://retail-eu-invoices para verificar el versionado actual.",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices$"
      ],
      "success": "El versionado está deshabilitado actualmente."
    },
    {
      "id": "ver",
      "prompt": "Habilite el versionado de objetos en gs://retail-eu-invoices.",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --versioning",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --versioning$"
      ],
      "success": "Versionado habilitado contra sobrescrituras accidentales."
    },
    {
      "id": "check",
      "prompt": "Verifique que versioning_enabled devuelva True.",
      "hint": "gcloud storage buckets describe gs://retail-eu-invoices --format=\"value(versioning_enabled)\"",
      "accept": [
        "^gcloud storage buckets describe gs://retail-eu-invoices --format=\"value\\(versioning_enabled\\)\"$"
      ],
      "success": "Confirmado versioning_enabled=True."
    },
    {
      "id": "review",
      "prompt": "Lea lifecycle.json e identifique la regla de eliminación por número de versiones antes de aplicarla.",
      "hint": "cat lifecycle.json",
      "accept": [
        "^cat lifecycle\\.json$"
      ],
      "success": "El archivo incluye la condición por número de versiones, además de transiciones y borrado para logs/.",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$",
          "why": "Lea lifecycle.json antes de enviar la actualización."
        }
      ]
    },
    {
      "id": "life",
      "prompt": "Aplique lifecycle.json a gs://retail-eu-invoices.",
      "hint": "gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle.json",
      "accept": [
        "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=lifecycle\\.json$"
      ],
      "success": "La actualización simulada establece la configuración de ciclo de vida. Las reglas se aplican de forma asíncrona.",
      "diagnostics": [
        {
          "match": "^gcloud storage buckets update gs://retail-eu-invoices --lifecycle-file=missing\\.json$",
          "why": "El archivo disponible se llama lifecycle.json. Compruebe el directorio y el nombre del archivo."
        }
      ]
    }
  ],
  "cwd": "/home/storage-ops",
  "files": {
    "/home/storage-ops/lifecycle.json": "{\n  \"rule\": [\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"numNewerVersions\": 3, \"isLive\": false} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"NEARLINE\"},\n      \"condition\": {\"age\": 30, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"SetStorageClass\", \"storageClass\": \"COLDLINE\"},\n      \"condition\": {\"age\": 90, \"matchesPrefix\": [\"logs/\"]} },\n    { \"action\": {\"type\": \"Delete\"},\n      \"condition\": {\"age\": 365, \"matchesPrefix\": [\"logs/\"]} }\n  ]\n}\n"
  }
}
```

## Puntos críticos operativos

- **Bloquear una política de retención por error.** No se puede deshacer. Pruebe con una política que todavía no esté bloqueada.
- **Activar el control de versiones sin reglas de limpieza.** El coste crece sin límite.
- **Suponer que la eliminación reversible es una copia de seguridad.** Caduca, y no protege frente a un administrador que borra todo el bucket y espera.
- **Reglas de ciclo de vida que incumplen las duraciones mínimas.** Se aplican cargos por borrado anticipado.
- **Esperar que el ciclo de vida actúe de inmediato.** Se ejecuta periódicamente.
- **Dar permisos de borrado amplios.** Use los roles `objectUser` u `objectCreator` y evite `storage.admin` para usuarios habituales.

:::warning Bloquear una política de retención con Bucket Lock es permanente
Un **Bucket Lock** en una **Retention Policy** de Cloud Storage impide incluso a los Project Owner y Organization Admins acortar el periodo de retención o eliminar objetos antes de que venza. Pruebe exhaustivamente la duración de retención en un bucket que no sea de producción antes de bloquear datos sujetos a requisitos de cumplimiento.
:::

:::predict Un bucket de archivo recibe millones de archivos de registro diarios. Se consultan activamente durante 15 días, casi no se usan durante los 75 días siguientes y se eliminan al cabo de un año. ¿Cómo puede reducir el coste de almacenamiento sin ejecutar scripts cron?
Configure una política de **Object Lifecycle Management** en el bucket para pasar los objetos a **Nearline** (o **Coldline**) después de 15 a 30 días y añada una acción **Delete** después de 365 días.
:::

:::exam-lens Qué evalúa el examen
- Elija entre eliminación reversible, control de versiones, política de retención y Bucket Lock.
- Escriba reglas de ciclo de vida para transiciones de clase y borrado.
- Sabe que bloquear una política de retención es permanente.
- Elija Storage Transfer Service o Transfer Appliance según el origen y el tamaño.
- Restaure objetos borrados o sobrescritos.
:::
