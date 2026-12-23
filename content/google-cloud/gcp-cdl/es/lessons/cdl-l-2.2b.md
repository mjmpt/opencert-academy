---
id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: es
title: "Clases de Cloud Storage, Autoclass y migración de bases de datos a Google Cloud"
summary: "Cómo Standard, Nearline, Coldline y Archive equilibran el precio de almacenamiento con el acceso, qué hace Autoclass y las formas de migrar o modernizar una base de datos existente."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/storage/docs/availability-durability
    title: "Data availability and durability (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["asynchronous", "replication"]
  - url: https://cloud.google.com/database-migration/docs/mysql/promote-migration
    title: "Promote a MySQL migration (Database Migration Service documentation)"
    checked: 2026-12-23
    expect: ["Stop all writes", "replication delay"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES
    title: "gcloud storage objects describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a Cloud Storage object", "--raw"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES
    title: "gcloud storage buckets describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["Describe a Cloud Storage bucket", "--raw"]
  - url: https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status
    title: "View a bucket's Autoclass status (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["terminalStorageClass", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket
    title: "Get the lifecycle configuration for a bucket (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["lifecycle_config", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects#resource
    title: "Cloud Storage JSON API Objects resource"
    checked: 2026-12-23
    expect: ["storageClass", "timeCreated"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/buckets#resource
    title: "Cloud Storage JSON API Buckets resource"
    checked: 2026-12-23
    expect: ["autoclass.terminalStorageClass", "lifecycle"]
  - url: https://cloud.google.com/storage/docs/object-holds
    title: "Object holds (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["individual objects", "temporary holds"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["SetStorageClass", "object hold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de costos de almacenamiento y garantía MySQL por vencer
Un despacho jurídico regional debe conservar cada expediente de cliente durante al menos siete años según su política interna, a partir del cierre de cada caso. Los abogados abren los expedientes activos a diario; los cerrados se consultan ocasionalmente por apelaciones; y los mayores de tres años casi nunca se tocan pero no pueden eliminarse. Al mismo tiempo, la facturación corre en un servidor MySQL autoadministrado cuya garantía expira el próximo trimestre. El gerente de TI recibe dos tickets vinculados: reducir el gasto de almacenamiento a largo plazo con seguridad y migrar la base de facturación fuera del servidor antiguo con el mínimo tiempo de inactividad.
:::

## Clases de Cloud Storage: ajustar el precio a la frecuencia de acceso

Cada objeto en **Cloud Storage** tiene una **clase de almacenamiento**. Lo fundamental es que **las cuatro clases ofrecen idéntica alta durabilidad y acceso rápido en milisegundos**: leer un objeto en Archive tarda milisegundos, no horas. Lo que cambia entre clases es la **tarifa mensual de almacenamiento**, los **cargos por recuperación de datos** y la **duración mínima de almacenamiento** (si borra o mueve un objeto antes de tiempo, paga los días restantes mínimos):

| Clase de almacenamiento | Duración mínima | Frecuencia de acceso prevista | Ejemplo del despacho |
|---|---|---|---|
| **Standard** | Ninguna | Acceso frecuente ("caliente") | Expedientes activos y activos web |
| **Nearline** | **30 días** | Aproximadamente una vez al mes o menos | Respaldos mensuales recientes |
| **Coldline** | **90 días** | Aproximadamente una vez por trimestre o menos | Expedientes cerrados (1 a 3 años) |
| **Archive** | **365 días** | Menos de una vez al año | Archivos legales (3 a 7 años) |

Las clases más frías cobran **menos por gigabyte almacenado** y **más por lectura o recuperación**. Colocar reportes consultados a diario en Archive **aumenta** la factura mensual cuando se acumulan los cargos de lectura.

### Object Lifecycle Management frente a Autoclass

Cloud Storage ofrece dos mecanismos automáticos para mover objetos entre clases con el paso del tiempo:

- **Object Lifecycle Management**: ejecuta reglas explícitas definidas por el administrador (por ejemplo, "mover a Coldline tras 365 días, a Archive tras 1,095 días y eliminar tras 2,555 días salvo retención legal"). Ideal cuando las políticas de retención y el descenso de acceso son predecibles.
- **Autoclass**: observa los patrones reales de acceso automáticamente, baja los objetos inactivos a niveles más fríos y devuelve los objetos consultados a Standard según las reglas de transición de Autoclass. Ideal para buckets mixtos e impredecibles donde ningún equipo puede anticipar qué carpetas quedarán inactivas.

## Verificar la clase de un objeto y la política del bucket con Google Cloud CLI

Antes de cambiar un bucket, consulte los metadatos del objeto y la configuración que determina las transiciones futuras. El proyecto ficticio `oca-law-review-2026` tiene dos buckets. `firm-case-files` aplica reglas explícitas de ciclo de vida. `firm-scans-misc` usa Autoclass porque el despacho consulta documentos digitalizados antiguos sin un patrón fijo.

Los comandos son de solo lectura. `--project` establece el contexto del proyecto en la CLI. La URI `gs://` identifica el bucket o el objeto. Con `--raw`, la salida sigue los campos de la API de Cloud Storage, como `storageClass`, `timeCreated` o `terminalStorageClass`. La salida abreviada del terminal es simulada.

Empiece por el archivo. Su clase actual es `COLDLINE` y se creó en junio de 2024. Compare esos datos con las reglas de 365 y 1095 días de `firm-case-files`. Para `firm-scans-misc`, examine `autoclass` por separado. La clase predeterminada `STANDARD` del bucket se usa en la configuración de Autoclass. Cada objeto puede tener una clase distinta. Consultar los metadatos de un objeto deja su clase intacta.

```oca-lab
{
  "id": "cdl-l-2-2b-gcloud-storage-evidence",
  "type": "terminal",
  "title": "Inspeccione metadatos de objetos y buckets de Cloud Storage",
  "prompt": "Consulte la clase del objeto, la configuración de Autoclass y las reglas de ciclo de vida de los buckets simulados.",
  "promptText": "gcloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Proyecto simulado: oca-law-review-2026",
  "welcome": "Simulación de Google Cloud CLI. Los comandos son de solo lectura y los recursos son ficticios.",
  "helpText": "Use Hint para ver el comando exacto de la tarea en curso.",
  "trademark": "Google Cloud y Cloud Storage son marcas comerciales de Google LLC. OpenCert Academy es independiente.",
  "commands": {
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nbucket: firm-case-files\nname: closed/2024/appeal-0042/brief.pdf\nsize: '1048576'\ntimeCreated: '2024-06-15T09:30:00+00:00'\nstorageClass: COLDLINE",
    "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-scans-misc\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nautoclass:\n  enabled: true\n  terminalStorageClass: ARCHIVE\n  toggleTime: '2026-12-01T10:00:00+00:00'",
    "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw": "# SIMULATED, ABBREVIATED RAW API METADATA\nname: firm-case-files\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nlifecycle:\n  rule:\n  - action:\n      type: SetStorageClass\n      storageClass: COLDLINE\n    condition:\n      age: 365\n  - action:\n      type: SetStorageClass\n      storageClass: ARCHIVE\n    condition:\n      age: 1095",
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/missing.pdf --project=oca-law-review-2026 --raw": "# SIMULATED NEGATIVE PATH\nERROR: object not found (simulated HTTP 404; exact CLI diagnostics vary by SDK version).",
    "gcloud storage objects describe --help": "# SIMULATED HELP EXCERPT, based on the official command reference\ngcloud storage objects describe URL [--raw] [GCLOUD_WIDE_FLAG ...]\nDescribe a Cloud Storage object.\n--raw: Shows metadata in the format returned by the API instead of standardizing it."
  },
  "tasks": [
    {
      "id": "inspect-object-class",
      "prompt": "Inspeccione el archivo de la apelación de 2024. Registre storageClass y timeCreated del propio objeto.",
      "hint": "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+objects\\s+describe\\s+gs://firm-case-files/closed/2024/appeal-0042/brief\\.pdf\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "El objeto informa COLDLINE y una fecha de creación de junio de 2024. Use estos metadatos para confirmar la clase actual.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files",
          "why": "La configuración del bucket muestra su clase predeterminada y sus reglas. Use objects describe con la URI del archivo para ver su clase actual."
        },
        {
          "match": "missing\\.pdf",
          "why": "Esta ruta ficticia devuelve un 404 simulado. Verifique el nombre del archivo y pruebe la URI de brief.pdf."
        }
      ]
    },
    {
      "id": "inspect-autoclass",
      "prompt": "Inspeccione firm-scans-misc. Determine si Autoclass está activado y compruebe su terminalStorageClass.",
      "hint": "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-scans-misc\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Autoclass está activado y la clase terminal es ARCHIVE. STANDARD es la clase predeterminada del bucket.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+objects\\s+describe",
          "why": "Los metadatos de un objeto describen un solo archivo. Esta tarea requiere consultar la configuración de Autoclass del bucket."
        }
      ]
    },
    {
      "id": "inspect-lifecycle",
      "prompt": "Inspeccione firm-case-files. Compare las reglas SetStorageClass de 365 y 1095 días con la clase COLDLINE que observó en el archivo.",
      "hint": "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Las reglas pasan los objetos aptos a COLDLINE a los 365 días y a ARCHIVE a los 1095. El cambio contempla únicamente transiciones de clase."
    }
  ]
}
```

Google documenta los comandos [gcloud storage objects describe](https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES) y [gcloud storage buckets describe](https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES). Compare la [consulta del estado de Autoclass](https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status) con la [lectura de la configuración de ciclo de vida](https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket). En la salida normalizada, el segundo comando muestra el campo `lifecycle_config`. En el formato de la API, se llama `lifecycle`. Pruebe el comando de ayuda y la ruta inexistente para distinguir un problema de sintaxis de un nombre de objeto incorrecto.

## Tres caminos para migrar o modernizar bases de datos empresariales

| Ruta de migración | Esfuerzo de implementación | Operación posterior | Mejor escenario de negocio |
|---|---|---|---|
| **Lift and shift a VM** (Compute Engine) | Bajo | Cliente (SO, parches, respaldos) | Salida rápida de centro de datos o versión antigua sin soporte |
| **Servicio administrado, mismo motor** (Cloud SQL / AlloyDB) | Bajo a medio | Google Cloud (parches, HA, respaldos) | Cargas estándar MySQL, PostgreSQL o SQL Server |
| **Modernización a nuevo motor** (AlloyDB / Spanner) | Alto | Google Cloud | Eliminar licencias propietarias costosas o lograr escala global |

**Database Migration Service (DMS)** acelera ambos caminos administrados con **mínimo tiempo de inactividad**: copia una instantánea inicial y mantiene replicación continua (CDC) para que la base local siga sirviendo transacciones hasta una ventana breve de corte:

- **Migraciones homogéneas**: origen y destino comparten familia de motor (MySQL a Cloud SQL for MySQL, o PostgreSQL a Cloud SQL / AlloyDB for PostgreSQL). Menor riesgo y menos cambios de código.
- **Migraciones heterogéneas**: motores distintos (como Oracle antiguo hacia PostgreSQL en AlloyDB o Cloud SQL), con asistencia automatizada de conversión de esquemas y código apoyada por Gemini.

## Elegir ubicaciones de bucket junto con las clases de almacenamiento

La optimización combina **clase de almacenamiento** con **ubicación del bucket**. Los buckets **regionales** guardan datos redundantemente en una sola región (menor costo y mejor latencia junto a cómputo local como BigQuery o GKE). Los buckets **dual-region** replican de forma asíncrona entre dos regiones concretas. Compruebe que el intervalo de replicación y las regiones elegidas cumplen los requisitos de recuperación y residencia de datos. Los buckets **multi-region** distribuyen copias en áreas amplias (como UE o EE. UU.) para atender lectores distribuidos globalmente con confiabilidad. Elija siempre la ubicación más acotada que cumpla disponibilidad, latencia y residencia.

:::predict ¿Qué pasa con el costo si guarda en Archive los logs que un informe consulta a diario?
Es probable que suba. Archive cobra por recuperar datos y aplica un mínimo de 365 días. Compare el costo de almacenamiento con las lecturas y las eliminaciones antes de cambiar de clase. Use Standard para logs que se consultan con frecuencia.
:::

## Ejecución de la solicitud de cambio CR-2208 en el despacho

```text
CR-2208: Case-file storage optimization and billing DB migration

Part A: Cloud Storage optimization
  Bucket: firm-case-files (regional: europe-west2)
    Initial upload class: Standard
    Lifecycle rule 1: age 365 days   -> Coldline
    Lifecycle rule 2: age 1,095 days -> Archive
    Eliminación: fuera del cambio, pendiente de verificar cierres y retenciones
  Bucket: firm-scans-misc -> Autoclass enabled (unpredictable read patterns)

Part B: Billing database migration
  Source: Self-managed MySQL 8.0 on expiring office server
  Target: Cloud SQL for MySQL (regional High Availability enabled)
  Tool:   Database Migration Service (homogeneous continuous replication)
  Cutover: full copy -> continuous CDC sync -> verify reports ->
           brief write freeze Friday 18:00 -> promote replica -> update app DNS
  Indisponibilidad estimada: medir durante un ensayo de corte
```

## Ensayar el corte y medir el tiempo de inactividad

En proyectos con **Database Migration Service**, trate el corte como una ventana de cambio ensayada mediante cinco controles:

1. **Conectividad de red e IAM**: verifique enlaces privados (Cloud VPN, Interconnect o peering VPC) y cree cuentas de replicación con privilegio mínimo en el servidor origen.
2. **Carga inicial y retraso CDC**: deje que la replicación continua drene filas históricas mientras comprueba que el retraso caiga cerca de cero bajo tráfico pico.
3. **Pruebas funcionales de la aplicación**: apunte entornos de ensayo a un clon promovido para validar planes de consulta, latencia, codificaciones de caracteres y exportaciones nocturnas.
4. **Congelamiento breve y promoción**: detenga las escrituras en el origen MySQL y espere a que el retraso de replicación sea cero. Promueva el destino de Cloud SQL y conecte la aplicación con la nueva instancia primaria.
5. **Plan de reversión**: conserve temporalmente el origen en solo lectura. Una vez que el destino acepte escrituras, cualquier regreso requiere reconciliar o replicar esas escrituras. Ensaye cómo mantener la facturación consistente.

## Gobernanza de retención y retenciones legales

Mantenga la eliminación fuera del cambio. La política del despacho empieza cuando se cierra el caso. La condición `age` cuenta desde la creación del objeto. Compruebe la fecha de cierre registrada antes de proponer una regla de eliminación. Una [retención temporal de objeto](https://cloud.google.com/storage/docs/object-holds) protege un objeto concreto contra la eliminación o el reemplazo mientras esté activa. Revise las políticas de retención aplicables por separado. Compruebe los cambios de clase en una muestra de objetos y revise los cargos en Cloud Billing.

:::warning Archive ofrece lectura rápida, no es almacenamiento offline en cinta
A diferencia de bóvedas de cinta con horas de espera, **Cloud Storage Archive** responde en **milisegundos**. Su compromiso es exclusivamente económico: mayores tarifas de lectura y una **duración mínima de 365 días** penalizan lecturas frecuentes o borrados anticipados.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-2.2b
Memorice las duraciones mínimas exactas (**Standard**: ninguna, **Nearline**: 30 días, **Coldline**: 90 días, **Archive**: 365 días), distinga **Object Lifecycle Management** (por reglas) de **Autoclass** (automático por acceso) y asocie las rutas de migración junto con **Database Migration Service** (homogénea vs. heterogénea).
:::
