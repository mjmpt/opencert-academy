---
id: ace-l-2.2
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: es
title: "Buckets de Cloud Storage, clases y control de acceso"
summary: "Cree buckets con la ubicación y la clase de almacenamiento adecuadas, y elija entre acceso uniforme a nivel de bucket, IAM y URL firmadas."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Google Cloud)"
    checked: 2026-11-23
    expect: ["standard", "nearline", "coldline", "archive"]
  - url: https://cloud.google.com/storage/docs/creating-buckets
    title: "Create buckets (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage buckets create"]
  - url: https://cloud.google.com/storage/docs/uniform-bucket-level-access
    title: "Uniform bucket-level access (Google Cloud)"
    checked: 2026-11-23
    expect: ["uniform bucket-level access"]
  - url: https://cloud.google.com/storage/docs/discover-object-storage-gcloud
    title: "Discover object storage with the gcloud CLI (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud storage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Una empresa de medios guarda fotos de productos que se leen todo el día, facturas mensuales que se leen poco y registros legales que deben conservarse durante años. Una agencia también necesita subir algunos archivos durante una semana sin tener una cuenta de Google. Usted elige las ubicaciones y las clases de almacenamiento, configura el acceso y da a la agencia una forma segura de subir los archivos.
:::

## Clases, ubicaciones y control de acceso
### Buckets y objetos

**Cloud Storage** guarda **objetos** (archivos más metadatos) dentro de **buckets**. Los nombres de los buckets son únicos a nivel global y no se pueden cambiar. No hay carpetas reales: una ruta como `2026/11/invoice.pdf` es solo parte del nombre del objeto, aunque la consola y las herramientas la muestren como carpetas. Los objetos son inmutables. Para cambiar uno escribe un objeto nuevo, por eso el versionado (lección 3.2) es una red de seguridad útil.

Un bucket tiene un **tipo de ubicación**:

| Tipo de ubicación | Ejemplo | Uso |
|---|---|---|
| Región | `europe-west4` | Datos cerca del cómputo, coste más bajo, necesidades de residencia de datos |
| Doble región | `eur4` (Países Bajos y Finlandia) | Mayor disponibilidad entre dos regiones, con elección de regiones o pares predefinidos |
| Multirregión | `EU`, `US` | Contenido servido en un continente, máxima disponibilidad |

La ubicación es permanente una vez creado el bucket. Para mover datos, los copie a un bucket nuevo.

### Clases de almacenamiento

Todas las clases usan la misma API y la misma latencia de acceso de milisegundos. Se diferencian en el precio por GB, en la duración mínima de almacenamiento y en los cargos de recuperación:

| Clase | Acceso previsto | Duración mínima de almacenamiento |
|---|---|---|
| Standard | Datos frecuentes, "calientes" | Ninguna |
| Nearline | Aproximadamente una vez al mes | 30 días |
| Coldline | Aproximadamente una vez al trimestre | 90 días |
| Archive | Menos de una vez al año | 365 días |

Las clases más frías cuestan menos almacenar y más leer, y borrar un objeto antes de tiempo sigue facturando el resto de la duración mínima. Un bucket tiene una **clase predeterminada**, y los objetos individuales pueden tener otra. **Autoclass** mueve los objetos entre clases automáticamente según cómo se acceda a ellos, lo que encaja con datos de patrón de acceso impredecible. Las **reglas de ciclo de vida** (lección 3.2) cambian la clase o eliminan según la antigüedad.

### Control de acceso

Existen dos sistemas. **IAM** concede roles a nivel de proyecto, bucket o carpeta gestionada. Las **ACL** son el sistema antiguo, por objeto. El **acceso uniforme a nivel de bucket** desactiva las ACL para que IAM sea el único sistema, que es el ajuste recomendado y más sencillo de auditar. Puede exigirse mediante una política de organización.

Roles habituales: `roles/storage.objectViewer` (leer objetos), `roles/storage.objectCreator` (solo crear), `roles/storage.objectUser` (leer, escribir y listar objetos) y `roles/storage.admin`. Hacer públicos los datos significa conceder un rol de lectura a `allUsers`, y la **prevención de acceso público** lo bloquea.

Para acceso temporal sin cuenta de Google use una **URL firmada**, que concede acceso limitado en el tiempo a un objeto usando los permisos de la identidad que firma. Un **documento de política firmado** admite subidas de formularios desde el navegador.

### Cifrado

Los datos se cifran en reposo por defecto con claves gestionadas por Google. Puede usar **claves de cifrado gestionadas por el cliente (CMEK)** de Cloud KMS cuando la política exige controlar la clave.

## Crear y asegurar un bucket de Cloud Storage

Cree tres buckets para los tres tipos de datos, con acceso uniforme y prevención de acceso público:

```bash
gcloud storage buckets create gs://retail-photos-prod --location=EU \
  --default-storage-class=STANDARD --uniform-bucket-level-access --public-access-prevention

gcloud storage buckets create gs://retail-invoices-prod --location=europe-west4 \
  --default-storage-class=NEARLINE --uniform-bucket-level-access

gcloud storage buckets create gs://retail-legal-prod --location=europe-west4 \
  --default-storage-class=ARCHIVE --uniform-bucket-level-access
```

Copie e inspeccione archivos con `gcloud storage`, que sustituye a la herramienta antigua `gsutil` en la mayoría de los casos:

```bash
gcloud storage cp ./photos/*.jpg gs://retail-photos-prod/catalog/
gcloud storage ls --long gs://retail-photos-prod/catalog/
gcloud storage rsync ./photos gs://retail-photos-prod/catalog --recursive
gcloud storage objects describe gs://retail-photos-prod/catalog/shoe-001.jpg
```

Dé a la aplicación web acceso de lectura y al equipo de contenidos acceso de escritura, usando grupos y cuentas de servicio:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="serviceAccount:web-frontend-sa@ecom-web-prod-4821.iam.gserviceaccount.com" \
  --role="roles/storage.objectViewer"
gcloud storage buckets add-iam-policy-binding gs://retail-photos-prod \
  --member="group:content-team@retail.example" --role="roles/storage.objectUser"
```

Para la agencia, emita una URL firmada que permita una subida durante 7 días. Firmar necesita la identidad de una cuenta de servicio, con un archivo de clave o mediante suplantación:

```bash
gcloud storage sign-url gs://retail-photos-prod/agency/banner.png \
  --http-verb=PUT --duration=7d \
  --impersonate-service-account=signer-sa@ecom-web-prod-4821.iam.gserviceaccount.com
```

Una URL firmada no puede sobrevivir a los permisos de quien la firma, y la duración máxima es de siete días cuando firmas con una cuenta de servicio. Cualquiera que tenga la URL puede usarla, así que envíela por un canal privado.

En Terraform, un bucket es un recurso `google_storage_bucket`:

```hcl
resource "google_storage_bucket" "photos" {
  name                        = "retail-photos-prod"
  location                    = "EU"
  storage_class               = "STANDARD"
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"
}
```

### Elegir la clase

Para los tres tipos de datos: fotos de productos en Standard (se leen constantemente), facturas en Nearline o Coldline según la frecuencia con que finanzas las reabre, y registros legales en Archive con una política de retención (lección 3.2). Si no conoce el patrón, Autoclass deja que decida Google y evita los cargos por borrado anticipado de las clases que haya elegido mal.

### Otras formas de mover datos

| Herramienta | Uso |
|---|---|
| `gcloud storage cp` y `rsync` | Copias automatizadas desde servidores y estaciones de trabajo |
| Storage Transfer Service | Transferencias grandes programadas desde otras nubes o desde instalaciones locales |
| Transfer Appliance | Transferencia sin conexión de conjuntos de datos muy grandes |
| Subida desde la consola | Archivos ocasionales subidos a mano |

### Revisar el diseño de un bucket

Una revisión de diseño para la empresa de medios haría cinco preguntas, en este orden. ¿Dónde viven los usuarios y el cómputo, para que la ubicación esté cerca de ellos o dentro de la norma de residencia? ¿Con qué frecuencia se lee cada conjunto de datos, para que la clase coincida con el patrón de acceso? ¿Quién necesita qué acceso, para que los roles se asignen a grupos y cuentas de servicio y no a personas? ¿Qué debe sobrevivir a los errores, para que se active el versionado, la eliminación reversible o una política de retención (lección 3.2)? ¿Cómo llegarán los datos, para elegir la herramienta de transferencia correcta? Responder a estas preguntas por escrito antes de crear nada evita los dos cambios que después son imposibles: el nombre y la ubicación.

Considere la subida de la agencia. Una URL firmada para un solo objeto sirve para un archivo. Si la agencia tiene cincuenta archivos y no tiene cuenta de Google, un patrón mejor es un pequeño servicio de Cloud Run que compruebe quién es y emita una URL firmada por archivo, o un bucket dedicado con una clave de cuenta de servicio de corta duración emitida mediante suplantación. El examen suele premiar la respuesta más sencilla que evita crear cuentas o hacer público el bucket.

Aquí también cuenta el pensamiento sobre el coste. El almacenamiento se cobra por GB-mes, las operaciones como lecturas y escrituras cuestan por cada mil, y los datos que salen de Google Cloud hacia internet o hacia otro continente tienen un cargo de red. Un bucket en `EU` que sirve a una audiencia de Estados Unidos a través de una CDN costará más en salida de datos de lo que ahorra en almacenamiento, así que Cloud CDN o una ubicación más cercana pueden ser el mejor diseño. Leer datos desde cómputo en la misma región no tiene cargo de salida, otra razón más para mantener juntos los buckets y las cargas de trabajo.

## Puntos críticos operativos

- **Elegir la ubicación a ojo.** No se puede cambiar. Decida primero la residencia y la latencia.
- **Poner datos que se leen con frecuencia en Archive.** Los cargos de recuperación y las duraciones mínimas lo hacen caro.
- **Mezclar ACL e IAM.** Active el acceso uniforme a nivel de bucket y use solo IAM.
- **Hacer público un bucket para compartir un archivo.** Use una URL firmada o una ruta autenticada.
- **Tratar los prefijos como carpetas.** Renombrar una "carpeta" copia cada objeto que contiene.
- **Olvidar que los nombres de los buckets son globales.** Un nombre puede estar ocupado, y un nombre borrado puede no volver a estar disponible para usted de inmediato.

:::exam-lens Qué evalúa el examen
- Asocie un patrón de acceso a los datos con una clase de almacenamiento y un tipo de ubicación.
- Reconoce que el acceso uniforme a nivel de bucket elimina las ACL y que entonces deciden los roles de IAM.
- Concede acceso temporal con una URL firmada.
- Use los comandos de `gcloud storage` para crear, copiar, listar y cambiar IAM.
- Sabe que la ubicación y el nombre del bucket son inmutables.
:::
