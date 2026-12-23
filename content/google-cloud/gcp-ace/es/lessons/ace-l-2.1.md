---
id: ace-l-2.1
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.1]
lang: es
title: "Compute Engine: tipos de máquina, discos, imágenes y VM Spot"
summary: "Planifique y cree VM de Compute Engine: elija una familia de máquinas, el disco de arranque, la configuración de red, la cuenta de servicio y el modelo de aprovisionamiento."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances/create-start-instance
    title: "Create and start a Compute Engine instance (Google Cloud)"
    checked: 2026-11-23
    expect: ["gcloud compute instances create"]
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Compute Engine machine families and types (Google Cloud)"
    checked: 2026-11-23
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-23
    expect: ["spot"]
  - url: https://cloud.google.com/compute/docs/disks
    title: "Compute Engine disks (Google Cloud)"
    checked: 2026-11-23
    expect: ["persistent disk", "hyperdisk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Un equipo de finanzas necesita una VM Linux sin Windows para un lote nocturno de conciliación que dura unas tres horas, puede reiniciarse si se interrumpe y lee un conjunto de datos de 300 GB. Un segundo equipo necesita una VM pequeña y siempre encendida para una herramienta web interna que debe conservar su IP privada. Le piden elegir los tipos de máquina, los discos y las opciones de aprovisionamiento para cada uno, y crearlos desde la línea de comandos.
:::

## Fundamentos de Compute Engine y opciones de VM
### Compute Engine en un párrafo

**Compute Engine** ofrece máquinas virtuales sobre la infraestructura de Google. Una VM se crea en una **zona** (por ejemplo `europe-west4-a`) dentro de una **región**. Tiene un tipo de máquina que define las vCPU y la memoria, un disco de arranque, discos adicionales opcionales, una o más interfaces de red en una subred de VPC y una cuenta de servicio asociada. Paga mientras la VM está en ejecución (las VM detenidas no pagan cómputo, pero los discos y las direcciones reservadas sí tienen coste).

### Familias y tipos de máquina

Los tipos de máquina se agrupan según su finalidad:

| Familia | Uso típico | Notas |
|---|---|---|
| Uso general (E2, N2, N4, C3 y otras) | Servidores web, bases de datos pequeñas, desarrollo y pruebas | E2 está optimizada en coste; la serie N equilibra precio y rendimiento |
| Optimizadas para cómputo (C2, H3) | Computación de alto rendimiento, servidores de juegos | Alto rendimiento por núcleo |
| Optimizadas para memoria (serie M) | Bases de datos grandes en memoria | Proporciones de memoria por vCPU muy altas |
| Optimizadas para almacenamiento (Z3) | Cargas con gran volumen en SSD local | Almacenamiento local rápido |
| Optimizadas para aceleradores (serie A y G) | Cargas con GPU y entrenamiento | GPU asociadas |

Dentro de una familia elige un tipo **predefinido**, como `e2-standard-4`, o un **tipo de máquina personalizado** que define las vCPU y la memoria por separado cuando ningún tamaño predefinido encaja. Los tipos de máquina se pueden cambiar: detiene la VM, cambia el tipo y la vuelve a iniciar. No puede cambiar de familia en cualquier VM, así que revisa la nota de compatibilidad al planificar.

### Discos de arranque y otros discos

Una VM arranca desde un **disco de arranque** creado a partir de una **imagen**. Existen imágenes públicas para Debian, Ubuntu, Rocky, Windows Server y otras, agrupadas por **familia de imágenes** (por ejemplo `debian-12`), que siempre apunta a la imagen más reciente de esa familia. Las imágenes personalizadas capturan su propia configuración.

Los tipos de disco se eligen según rendimiento y coste: los tipos **Persistent Disk** (equilibrado, SSD, estándar) y los tipos **Hyperdisk** (para un rendimiento mayor y ajustable). El **SSD local** está conectado físicamente, es muy rápido y sus datos se pierden cuando la VM se detiene o se elimina, así que nunca lo use como única copia. Los discos persistentes regionales se replican de forma síncrona entre dos zonas de una región y admiten conmutación por error.

### Modelos de aprovisionamiento: estándar y Spot

Una VM **estándar** funciona hasta que la detiene. Una **VM Spot** usa capacidad sobrante con un descuento importante, pero Compute Engine puede **expropiarla** (detenerla o eliminarla) en cualquier momento con un aviso breve. No tiene un tiempo máximo de ejecución. Use Spot para trabajos por lotes tolerantes a fallos, como la conciliación nocturna si puede guardar puntos de control o reiniciarse. Nunca la use para una única instancia de un servicio que debe estar siempre disponible.

También puede elegir una **acción de terminación** para las VM Spot (detener o eliminar), de modo que una VM expropiada pueda reiniciarse después, y puede definir una **política de mantenimiento** para las VM estándar: migración en vivo o terminación.

### Red e identidad en la creación

Al crear la VM elija la red y la subred, si la VM recibe una **IP externa** y la **cuenta de servicio** que usa para llamar a las API de Google. Prefiera una cuenta de servicio gestionada por el usuario con solo los roles que necesita la carga de trabajo, en lugar de la cuenta de servicio predeterminada de Compute Engine, que históricamente tiene un rol de Editor muy amplio. Para las VM sin IP externa, el acceso saliente pasa por Cloud NAT (lección 2.3b) y el acceso de administración por el reenvío TCP de IAP.

## Aprovisionar una VM ajustada

Cree la VM de la herramienta web, siempre encendida, con una IP interna reservada y sin dirección externa:

```bash
gcloud compute addresses create web-tool-ip --region=europe-west4 \
  --subnet=app-subnet --addresses=10.20.0.10

gcloud compute instances create web-tool \
  --zone=europe-west4-a \
  --machine-type=e2-medium \
  --subnet=app-subnet \
  --private-network-ip=10.20.0.10 \
  --no-address \
  --image-family=debian-12 --image-project=debian-cloud \
  --boot-disk-size=20GB --boot-disk-type=pd-balanced \
  --service-account=web-tool-sa@ecom-web-dev-4822.iam.gserviceaccount.com \
  --scopes=cloud-platform \
  --labels=team=finance,env=dev
```

Cree la VM de lote como VM Spot con un disco de datos SSD más grande que sobrevive a la eliminación de la VM:

```bash
gcloud compute disks create recon-data --size=300GB --type=pd-ssd --zone=europe-west4-a

gcloud compute instances create recon-batch \
  --zone=europe-west4-a \
  --machine-type=n2-standard-8 \
  --provisioning-model=SPOT \
  --instance-termination-action=STOP \
  --disk=name=recon-data,mode=rw,auto-delete=no \
  --image-family=debian-12 --image-project=debian-cloud
```

`auto-delete=no` conserva el disco si se elimina la VM, lo que importa cuando la expropiación elimina la VM. Para un script de inicio que monta y procesa los datos en cada arranque, pase `--metadata-from-file=startup-script=run-batch.sh`.

Las mismas dos VM en Terraform:

```hcl
resource "google_compute_instance" "recon" {
  name         = "recon-batch"
  machine_type = "n2-standard-8"
  zone         = "europe-west4-a"
  scheduling {
    provisioning_model          = "SPOT"
    preemptible                 = true
    automatic_restart           = false
    instance_termination_action = "STOP"
  }
  boot_disk {
    initialize_params { image = "debian-cloud/debian-12" }
  }
  network_interface { subnetwork = "app-subnet" }
}
```

### Elegir rápidamente

| Situación | Elección |
|---|---|
| Herramienta web estable y pequeña | VM estándar E2 o N2, disco equilibrado |
| Lote interrumpible | VM Spot, diseño preparado para reinicios |
| Necesita una proporción de CPU y memoria poco habitual | Tipo de máquina personalizado |
| Debe sobrevivir a la pérdida de una zona | Disco persistente regional o un grupo de instancias gestionado entre zonas |
| Necesita espacio temporal muy rápido | SSD local, con una copia en otro sitio |

## Puntos críticos operativos

- **Poner un servicio crítico único en una VM Spot.** Puede expropiarse y no tiene tiempo máximo de ejecución. Para los servicios, use VM estándar o un grupo.
- **Dejar la cuenta de servicio predeterminada con ámbitos amplios.** Cree una cuenta dedicada y use el ámbito `cloud-platform`, con los roles de IAM limitando de verdad.
- **Guardar la única copia de los datos en SSD local.** No sobrevive a una detención. Trátelo como espacio temporal.
- **Elegir una zona sin comprobar la capacidad.** Una zona puede no tener un tipo de máquina. Pruebe en otra zona o reserve capacidad.
- **Olvidar que las VM detenidas siguen generando coste por los discos y las direcciones estáticas.** Elimine lo que no necesita.
- **Pensar en `latest` con las imágenes.** Una familia de imágenes avanza. Fije un nombre de imagen concreto cuando necesite compilaciones repetibles.

:::warning Las VM Spot pueden expropiarse con poco aviso
Las VM Spot ofrecen grandes descuentos frente a las VM estándar bajo demanda y resultan adecuadas para trabajos por lotes sin estado, ejecutores de CI y grupos de trabajadores tolerantes a fallos. No ejecute una base de datos de un solo nodo ni un servicio singleton con estado en una VM Spot, porque Google Cloud puede terminarla cuando necesite capacidad para otros usos.
:::

:::predict Un equipo necesita 8 vCPU y 64 GB de RAM en una sola VM de Compute Engine para una caché analítica en memoria, pero ningún tamaño estándar `e2-standard` coincide con esa proporción. ¿Qué opción evita pagar por núcleos que no se usan?
Use un **tipo de máquina personalizado** (por ejemplo, E2 o N2 personalizado) para asignar la proporción exacta de vCPU y memoria que requiere la carga. Así reduce el desperdicio sin forzar cambios en la aplicación.
:::

:::exam-lens Qué evalúa el examen
- Asocie una carga de trabajo con una familia de máquinas y decida entre tipos predefinidos y personalizados.
- Elija entre aprovisionamiento estándar y Spot según la tolerancia de la carga a las interrupciones.
- Elija los tipos de disco según la necesidad de rendimiento y durabilidad, y reconozca que el SSD local es efímero.
- Cree una VM con la red correcta, las etiquetas y una cuenta de servicio dedicada desde la CLI.
- Sabe que una VM no necesita IP externa cuando usa acceso privado y Cloud NAT.
:::
