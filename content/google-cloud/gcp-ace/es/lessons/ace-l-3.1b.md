---
id: ace-l-3.1b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.1]
lang: es
title: "Gestionar VM: instantáneas, imágenes, redimensionado y parcheo"
summary: "Haga copias de seguridad y restaure discos con instantáneas e imágenes, redimensione VM y discos, y mantenga los sistemas operativos parcheados con VM Manager."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/disks/snapshots
    title: "Disk snapshots (Google Cloud)"
    checked: 2026-11-23
    expect: ["snapshot", "schedule"]
  - url: https://cloud.google.com/compute/docs/images
    title: "Images (Google Cloud)"
    checked: 2026-11-23
    expect: ["image"]
  - url: https://cloud.google.com/compute/docs/os-patch-management
    title: "OS patch management (Google Cloud)"
    checked: 2026-11-23
    expect: ["patch", "vm manager"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Una VM que aloja una herramienta de informes heredada se quedó sin espacio en disco el lunes, y el miércoles una actualización defectuosa corrompió su configuración. Nadie tenía copia de seguridad. El equipo de seguridad además quiere que cada VM Linux se parchee mensualmente con un informe. Usted configura el redimensionado, las instantáneas programadas, una imagen de referencia y el parcheo automatizado.
:::

## Instantáneas, imágenes y parches de VM
### Instantáneas

Una **instantánea** es una copia de un disco en un momento concreto. La primera instantánea copia el disco completo, y las siguientes guardan solo los cambios desde la anterior, así que una cadena cuesta menos que copias completas. Las instantáneas son recursos globales, se guardan en una ubicación de Cloud Storage que elige (multirregional o regional) y pueden restaurar un disco en cualquier zona. Los tipos incluyen las instantáneas estándar y las de **archivo** (más baratas, se conservan al menos 90 días), y las **instantáneas instantáneas**, que son muy rápidas y se quedan en la zona, buenas para una reversión rápida pero no para recuperación ante desastres.

Una **programación de instantáneas** es una política de recursos asociada a discos. Define la frecuencia, la hora de inicio y la **retención** (por ejemplo, conservar 14 días), de modo que las instantáneas antiguas se eliminan automáticamente. Las instantáneas son consistentes ante fallos, salvo que ponga en reposo el sistema de archivos o la aplicación antes de tomarlas. En las bases de datos, usa el método de copia de seguridad propio del motor o un enfoque de instantánea consistente a nivel de aplicación.

### Imágenes e imágenes de máquina

Una **imagen** es una plantilla de disco de arranque. Cree una imagen personalizada a partir de un disco, una instantánea u otra imagen, colóquela en una **familia de imágenes** y la usa para VM nuevas y para plantillas. Una **imagen de referencia** tiene el sistema operativo endurecido y los agentes instalados, para que cada VM nueva arranque igual. Una **imagen de máquina** captura la configuración completa de la VM y todos sus discos, útil para clonar o respaldar una VM completa. Use los estados de obsolescencia para retirar una imagen antigua de forma segura y seguir permitiendo a quien ya la usa.

### Redimensionado

| Acción | Tiempo de inactividad | Notas |
|---|---|---|
| Aumentar el tamaño del disco | Ninguno | Después amplía la partición y el sistema de archivos dentro del sistema invitado |
| Reducir el tamaño del disco | No compatible | Crea un disco más pequeño y copia los datos |
| Cambiar el tipo de máquina | La VM debe estar detenida | Detener, cambiar, iniciar |
| Añadir vCPU o memoria con un tipo personalizado | La VM debe estar detenida | Mismo procedimiento |
| Mover la VM a otra zona | Requiere detenerla, mediante instantánea o un comando de traslado | Plánelo como un cambio |

### Gestión de parches con VM Manager

**VM Manager** incluye **OS Patch Management**. El **agente de OS Config** se ejecuta en cada VM, y una **implementación de parches** programa las actualizaciones en las VM seleccionadas por zona, etiqueta o nombre. Puede ejecutar trabajos de parcheo puntuales o implementaciones recurrentes, definir el comportamiento de reinicio, añadir scripts previos y posteriores al parcheo, y obtener un informe de cumplimiento. Se admiten Windows y Linux. VM Manager necesita que la API de OS Config esté habilitada y los metadatos `enable-osconfig=TRUE` en el proyecto o en las VM.

## Respaldar, redimensionar y parchear VMs

Redimensione el disco completo sin detener la VM:

```bash
gcloud compute disks resize reporting-disk --zone=europe-west4-a --size=200GB
gcloud compute ssh reporting-1 --zone=europe-west4-a --tunnel-through-iap --command="sudo growpart /dev/sda 1 && sudo resize2fs /dev/sda1"
```

Cree una programación de instantáneas para que la pérdida del miércoles no vuelva a repetirse, y asóciela:

```bash
gcloud compute resource-policies create snapshot-schedule daily-14d \
  --region=europe-west4 --max-retention-days=14 \
  --start-time=01:00 --daily-schedule --on-source-disk-delete=keep-auto-snapshots \
  --storage-location=eu

gcloud compute disks add-resource-policies reporting-disk --zone=europe-west4-a \
  --resource-policies=daily-14d
```

Haga una instantánea manual antes de los cambios arriesgados y restaúrela en un disco nuevo si el cambio falla:

```bash
gcloud compute disks snapshot reporting-disk --zone=europe-west4-a --snapshot-names=before-upgrade
gcloud compute disks create reporting-disk-restored --zone=europe-west4-a --source-snapshot=before-upgrade
```

Para sustituir el disco de arranque de una VM, deténgala, desconecte el disco de arranque antiguo, conecte el disco restaurado como arranque e inicie la VM. Cree una imagen de referencia a partir de una VM preparada:

```bash
gcloud compute instances stop golden-vm --zone=europe-west4-a
gcloud compute images create web-golden-2026-11 --source-disk=golden-vm --source-disk-zone=europe-west4-a \
  --family=web-golden --storage-location=eu
```

Parchee cada VM con la etiqueta `env=prod` el primer domingo de cada mes a las 03:00, reiniciando si hace falta:

```bash
gcloud compute os-config patch-deployments create monthly-linux \
  --file=patch-deployment.yaml
```

```yaml
instanceFilter:
  groupLabels:
    - labels: { env: prod }
patchConfig:
  rebootConfig: DEFAULT
  apt: { type: DIST }
recurringSchedule:
  timeZone: { id: Europe/Amsterdam }
  timeOfDay: { hours: 3 }
  monthly:
    weekDayOfMonth: { weekOrdinal: 1, dayOfWeek: SUNDAY }
duration: 7200s
rollout:
  mode: ZONE_BY_ZONE
  disruptionBudget: { percentage: 20 }
```

El despliegue `ZONE_BY_ZONE` con un presupuesto de interrupción parchea una zona cada vez y limita cuántas VM están caídas a la vez, lo que evita repetir el corte por reinicios simultáneos.

### Comparar las herramientas de protección

| Herramienta | Protege frente a | Restaura |
|---|---|---|
| Programación de instantáneas | Corrupción, borrado de datos | Un disco a un momento concreto |
| Imagen de máquina | Pérdida de la definición completa de la VM | La VM con sus discos |
| Imagen personalizada | Construcciones lentas o inconsistentes | VM nuevas idénticas |
| Disco persistente regional | Fallo de zona | Conmutación automática, no a un momento concreto |

### Un calendario de mantenimiento que funciona

Combine las herramientas en una rutina. Las programaciones de instantáneas se ejecutan a diario y conservan 14 días. Una imagen de referencia se reconstruye cada mes, después del parcheo, y una plantilla de instancia nueva apunta a la nueva familia de imágenes, de modo que las actualizaciones progresivas del MIG entregan VM parcheadas sin parchear en caliente. Las VM de larga duración, como el servidor de informes, se parchean en su sitio con VM Manager. Haga un simulacro de restauración cada trimestre: cree un disco a partir de la instantánea de anoche, conéctelo a una VM de prueba y compruebe que la aplicación arranca. Una copia de seguridad que nunca se ha restaurado es una esperanza, no un control.

Los costes se acumulan en silencio. Las instantáneas de muchos discos grandes con retención larga son una partida habitual, y las instantáneas huérfanas de discos eliminados permanecen a menos que la programación se creara con el comportamiento `delete-auto-snapshots` para la eliminación del disco de origen. Revise cada mes la lista de instantáneas por antigüedad, etiquete las instantáneas por propietario y fije la retención a lo que exige la política, no a lo que parece seguro.

## Puntos críticos operativos

- **Confiar en un disco regional como copia de seguridad.** Replica las escrituras, incluida la corrupción. Las instantáneas dan recuperación a un momento concreto.
- **Olvidar ampliar el sistema de archivos.** El disco es más grande, pero el sistema operativo sigue mostrando el tamaño antiguo.
- **Instantáneas sin retención.** El almacenamiento crece sin límite y el coste lo sigue.
- **Tratar una instantánea como consistente a nivel de aplicación.** Vacíe o ponga en reposo las bases de datos antes.
- **Parchear todas las VM a la vez.** Use despliegues zona por zona con un presupuesto de interrupción.
- **Eliminar una imagen que todavía referencian plantillas.** Las VM nuevas no se pueden crear.

:::warning No se puede reducir el tamaño de un disco persistente directamente
Puede **ampliar** en línea un disco persistente de Compute Engine sin tiempo de inactividad y después extender el sistema de archivos invitado, pero no puede reducir directamente un disco existente. Para reducirlo, cree un disco más pequeño, copie los datos necesarios, verifique su integridad y cambie el punto de montaje de forma ordenada.
:::

:::predict Un equipo debe aplicar parches a 40 VM Linux de dos proyectos cada domingo por la noche, con seguimiento automático previo al parche y oleadas controladas. ¿Qué capacidad integrada de Compute Engine puede ayudar?
**VM Manager** (OS Patch Management) programa despliegues de parches en grupos de VM etiquetadas, usa presupuestos de interrupción y registra el cumplimiento de parches en la consola.
:::

:::exam-lens Qué evalúa el examen
- Elija instantáneas, imágenes o imágenes de máquina según la necesidad de recuperación o de clonado.
- Configure una programación de instantáneas con retención.
- Redimensione discos y tipos de máquina y sepa cuáles requieren tiempo de inactividad.
- Use implementaciones de parches de VM Manager con etiquetas y límites de despliegue.
- Sabe que los discos pueden crecer pero no reducirse.
:::
