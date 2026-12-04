---
id: ace-l-3.1
exam: gcp-ace
lang: es
title: "Grupos de instancias gestionados, plantillas y autoescalado"
summary: "Gestione flotas de VM sin estado con plantillas de instancia y grupos de instancias gestionados, configure el autoescalado y la autorreparación, y despliegue actualizaciones."
---

## Escenario

Las VM web de la tienda se crearon a mano. Durante la última campaña, dos de ellas se quedaron sin CPU mientras las demás estaban ociosas, una se cayó y permaneció apagada durante una hora, y un parche tumbó el sitio porque todas las VM se reiniciaron a la vez. Las sustituyes por un grupo de instancias gestionado que escala según la carga, reemplaza las VM no saludables y actualiza unas pocas cada vez.

## Lo que necesita saber
### Plantillas de instancia

Una **plantilla de instancia** es una definición inmutable de una VM: tipo de máquina, imagen de arranque, discos, red, etiquetas, cuenta de servicio, metadatos y script de inicio. No edita una plantilla. Para cambiar una flota, cree una plantilla nueva y apunte el grupo a ella. Las plantillas son recursos globales, salvo que las restrinja a una región.

### Grupos de instancias gestionados (MIG)

Un **grupo de instancias gestionado** crea y mantiene VM idénticas a partir de una plantilla. Un MIG le ofrece:

- **Autoescalado** que cambia el número de VM según la carga.
- **Autorreparación** que recrea las VM que fallan una comprobación de estado de la aplicación.
- **Distribución regional (multizona)** para que la pérdida de una zona deje capacidad en las demás zonas.
- **Actualizaciones progresivas** que reemplazan las VM poco a poco, con control de cuántas se añaden o quedan no disponibles a la vez.
- **Integración con balanceadores de carga** como backend.

Un **grupo de instancias no gestionado** es solo un conjunto de VM que añade usted, sin ninguna de estas funciones. Use MIG para flotas sin estado. Un **MIG con estado** conserva por cada VM los discos, las IP o los metadatos elegidos al recrearla, lo que encaja con algunas bases de datos y aplicaciones heredadas.

### Señales de autoescalado

| Señal | Uso |
|---|---|
| Objetivo de utilización de CPU | Cómputo general, lo más sencillo |
| Capacidad de servicio del balanceador de carga | Escalar con el volumen de peticiones |
| Métrica de Cloud Monitoring (por instancia o por grupo) | Profundidad de cola, carga personalizada |
| Programaciones | Picos diarios o semanales conocidos |

El autoescalador usa un **objetivo** (por ejemplo, 60 por ciento de CPU), un número **mínimo** y **máximo** de instancias y un **periodo de enfriamiento** que indica cuánto tarda una VM nueva en inicializarse antes de que sus métricas cuenten. La reducción de escala puede frenarse con un **control de reducción** para evitar oscilaciones. Fijar el mínimo en 2 o más en un grupo regional mantiene la disponibilidad.

### Autorreparación

Una **comprobación de estado de autorreparación** es independiente de la del balanceador de carga, y debe comprobar la aplicación (por ejemplo `/healthz`), no solo que el puerto esté abierto. Un **retardo inicial** da a las VM nuevas tiempo para arrancar antes de que cuenten las comprobaciones, y debe superar el tiempo real de arranque e inicialización. Si es demasiado corto, un servicio de arranque lento se mata en bucle.

### Actualizaciones progresivas

Una **actualización progresiva** mueve un MIG a una plantilla nueva. Elija:

| Ajuste | Significado |
|---|---|
| `maxSurge` | VM extra permitidas por encima del objetivo durante la actualización |
| `maxUnavailable` | VM que pueden estar caídas a la vez |
| Tipo de actualización | `proactive` (reemplaza ahora) u `opportunistic` (se aplica al recrear las VM) |
| Acción mínima | `replace` o `restart` |

Una **actualización canario** usa dos plantillas con un tamaño objetivo para la nueva, de modo que solo una parte de las VM recibe primero la versión nueva.

## Cómo funciona en la práctica

Cree la plantilla, con un script de inicio que instala la aplicación y sin IP externa:

```bash
gcloud compute instance-templates create web-tpl-v1 \
  --machine-type=e2-standard-2 \
  --image-family=debian-12 --image-project=debian-cloud \
  --subnet=app-eu4 --region=europe-west4 --no-address \
  --service-account=web-sa@ecom-web-prod-4821.iam.gserviceaccount.com --scopes=cloud-platform \
  --tags=web --labels=env=prod,team=ecommerce \
  --metadata-from-file=startup-script=install-web.sh
```

Cree un MIG regional en tres zonas con autorreparación, y luego añada el autoescalado:

```bash
gcloud compute health-checks create http web-hc --port=8080 --request-path=/healthz \
  --check-interval=10s --unhealthy-threshold=3

gcloud compute instance-groups managed create web-mig --region=europe-west4 \
  --template=web-tpl-v1 --size=3 \
  --health-check=web-hc --initial-delay=180

gcloud compute instance-groups managed set-autoscaling web-mig --region=europe-west4 \
  --min-num-replicas=3 --max-num-replicas=20 \
  --target-cpu-utilization=0.6 --cool-down-period=120
```

Despliega una plantilla nueva al 25 por ciento primero (canario) y luego a todas las VM:

```bash
gcloud compute instance-templates create web-tpl-v2 --source-instance-template=web-tpl-v1 \
  --metadata-from-file=startup-script=install-web-v2.sh   # o recrear con nuevas marcas

gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v1 \
  --canary-version=template=web-tpl-v2,target-size=25% \
  --max-surge=3 --max-unavailable=0

# Tras comprobar las tasas de error y la latencia:
gcloud compute instance-groups managed rolling-action start-update web-mig --region=europe-west4 \
  --version=template=web-tpl-v2 --max-surge=3 --max-unavailable=0
```

Para revertir, inicie una actualización con la plantilla anterior. Siga el progreso:

```bash
gcloud compute instance-groups managed list-instances web-mig --region=europe-west4
gcloud compute instance-groups managed describe web-mig --region=europe-west4 --format="value(status.versionTarget)"
```

En Terraform usa `google_compute_instance_template` con `lifecycle { create_before_destroy = true }` y `google_compute_region_instance_group_manager` con los bloques `version` y `auto_healing_policies`.

### Rastrear el fallo de la campaña

La caída que permaneció una hora la detectaría ahora la comprobación de autorreparación en pocos ciclos de sondeo, y la VM se recrearía desde la plantilla. La carga desigual desaparece porque el balanceador reparte las peticiones y el autoescalador añade VM al 60 por ciento de CPU. El corte por el parche se evita con `max-unavailable=0` y `max-surge=3`, que añade VM nuevas antes de quitar las antiguas, así que la capacidad nunca baja.

### Dimensionar el grupo a partir de un requisito

Los ejercicios de examen y los diseños reales parten de números. Suponga que una VM atiende 200 peticiones por segundo con un 60 por ciento de CPU, el pico es de 3.000 peticiones por segundo, y el negocio necesita sobrevivir a la pérdida de una zona de tres. El pico necesita 15 VM. Si falla una zona, las otras dos deben soportar el pico, así que cada zona necesita 8 VM, 24 en total, o acepta un servicio degradado. Por eso el máximo del autoescalador debe contemplar el caso de pérdida de una zona, y por eso el mínimo de un grupo regional de tres zonas suele ser tres, una por zona. Un ajuste de **forma de distribución** controla si el grupo se reparte de manera uniforme o mantiene las VM en el menor número de zonas posible según la capacidad.

Decide también la **política de actualización** y el comportamiento de **redistribución de instancias**. Cuando una zona se recupera, un MIG regional puede redistribuir las VM para reequilibrar, lo que borra y recrea algunas brevemente. En aplicaciones con estado, desactiva la redistribución. Por último, empareja el MIG con un **puerto con nombre** para que el servicio de backend del balanceador sepa qué puerto usar, y etiqueta las VM para las reglas de cortafuegos que permiten los rangos de comprobación de estado.

## Errores comunes

- **Editar a mano una VM dentro de un MIG.** Los cambios se pierden cuando la VM se recrea. Cambie la plantilla.
- **Un retardo inicial corto en la autorreparación.** El grupo mata las VM que todavía se están arrancando.
- **Falta la regla de cortafuegos de la comprobación de estado.** Las sondas fallan y las VM sanas se recrean sin fin.
- **Autoescalar un servicio con estado.** La reducción de escala borra las VM y su estado local.
- **Poner un max-unavailable alto.** Una actualización progresiva elimina entonces demasiada capacidad.
- **Un MIG zonal para producción.** Una caída de zona lo tumba todo. Use un MIG regional.

## Enfoque del examen

- Explique las plantillas, los MIG, el autoescalado y la autorreparación, y cuándo usar cada uno.
- Elija una señal de autoescalado y los valores mínimo y máximo a partir de un requisito.
- Seleccione una estrategia de actualización progresiva que mantenga la capacidad o pruebe un canario.
- Identifique por qué la autorreparación recrea VM sanas.
- Elija MIG regionales para la disponibilidad.

## Resumen

- Las plantillas son inmutables; actualice una flota pasando a una plantilla nueva.
- Los MIG añaden autoescalado, autorreparación, distribución entre zonas y actualizaciones progresivas.
- Los autoescaladores usan un objetivo, un mínimo, un máximo y un periodo de enfriamiento.
- La autorreparación necesita una comprobación a nivel de aplicación y un retardo inicial realista.
- Use max-surge y max-unavailable para proteger la capacidad durante las actualizaciones.
- Prefiera grupos regionales detrás de un balanceador de carga para producción.
