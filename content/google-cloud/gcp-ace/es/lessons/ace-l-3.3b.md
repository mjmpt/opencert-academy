---
id: ace-l-3.3b
exam: gcp-ace
lang: es
title: "Operaciones de DNS y balanceadores de carga"
summary: "Opere balanceadores de carga y DNS: cambios de backends, ajuste de comprobaciones de estado, certificados, Cloud CDN, registro y fallos habituales."
---

## Escenario

Tras la publicación del viernes, los clientes ven errores 502 intermitentes en la tienda. El balanceador de carga muestra un grupo de backends como no saludable, un certificado está a punto de caducar, y el equipo de marketing trasladó el sitio a una IP nueva, pero algunos usuarios siguen llegando a la antigua. Tiene que leer el estado del balanceador, corregir la causa y gestionar los cambios de DNS sin tiempo de inactividad.

## Lo que necesita saber
### Leer el estado de salud del balanceador

Cada servicio de backend muestra cuántos backends están sanos. Un backend se marca como **no saludable** cuando las sondas fallan más veces que el **umbral de no saludable**, y vuelve a estar sano tras suficientes respuestas correctas. Ajustes que puede afinar en una comprobación de estado:

| Ajuste | Significado |
|---|---|
| Intervalo de comprobación | Tiempo entre sondas desde cada sondeador |
| Tiempo de espera | Cuánto se espera una respuesta |
| Umbral de sano | Respuestas correctas consecutivas antes de marcar como sano |
| Umbral de no sano | Fallos consecutivos antes de marcar como no sano |
| Puerto y ruta de petición | Qué se sondea, idealmente un endpoint real de disponibilidad |

Las sondas llegan desde rangos de Google que el cortafuegos debe permitir. Si **todos** los backends están no saludables, un Application Load Balancer externo global devuelve 502 o 503. Si solo falla una zona, el tráfico se desplaza a los backends sanos según la configuración de capacidad.

El **drenaje de conexiones** (en los servicios de backend) da a un backend retirado o no saludable tiempo para terminar las peticiones en curso, hasta un número de segundos. Evita errores durante las actualizaciones progresivas.

### Comportamiento de backends y capacidad

Los backends tienen un **modo de balanceo** (utilización, frecuencia o conexiones) y una **capacidad**. El tráfico se envía a la región más cercana con capacidad, y luego se derrama hacia otras. La **afinidad de sesión** mantiene a un cliente en un mismo backend cuando la aplicación lo necesita, a costa de una carga desigual. Un **tiempo de espera** en el servicio de backend controla cuánto espera el balanceador una respuesta, y las subidas o informes largos pueden necesitar un valor mayor.

### Certificados

Un **certificado gestionado por Google** se emite y se renueva automáticamente para los dominios que apuntan al balanceador, y tarda un tiempo en activarse después de que el DNS sea correcto. Un **certificado autogestionado** exija que suba archivos nuevos antes de que caduque. Use **Certificate Manager** para gestionar muchos certificados y casos con comodines. La monitorización puede avisar de los días que faltan para la caducidad.

### Cloud CDN y Cloud Armor

**Cloud CDN** almacena contenido en caché en los puntos de borde de Google para un servicio de backend o un bucket, controlado por modos de caché y cabeceras. **Cloud Armor** aplica reglas WAF y de DDoS, límites de frecuencia y reglas geográficas en el borde. Ambos se habilitan por servicio de backend.

### Operaciones de DNS

En Cloud DNS edite los **conjuntos de registros** dentro de una **zona gestionada**. El **TTL** (tiempo de vida) controla cuánto tiempo guardan los resolutores una respuesta en caché. Planifique los cambios: baje el TTL a 60 segundos un día antes del cambio, cambie el registro y suba el TTL después. Las **políticas de enrutamiento** permiten ponderar o geolocalizar las respuestas, y las **políticas de conmutación por error** apuntan a un respaldo cuando falla una comprobación de estado. Los cambios se aplican en **transacciones**, para que varios registros cambien juntos.

## Cómo funciona en la práctica

Encuentre qué backends no están sanos, y por qué:

```bash
gcloud compute backend-services get-health web-be --global
gcloud compute health-checks describe web-hc
gcloud compute firewall-rules list --filter="allowed.ports:8080" --format="table(name,sourceRanges.list(),targetTags.list())"
```

Si la salida muestra `UNHEALTHY` para cada instancia de un mismo MIG, compare la ruta de la sonda con lo que sirve la nueva versión. Una versión que cambió `/healthz` por `/health` lo explicaría. Corrija la comprobación de estado o la aplicación, y luego observe la recuperación:

```bash
gcloud compute health-checks update http web-hc --request-path=/health --unhealthy-threshold=3 --timeout=5s
gcloud compute backend-services update web-be --global --connection-draining-timeout=60
```

Compruebe el estado del certificado y la validación del dominio:

```bash
gcloud compute ssl-certificates describe web-cert --global --format="value(managed.status,managed.domainStatus)"
```

Un estado `PROVISIONING` durante mucho tiempo suele significar que el registro DNS todavía no apunta a la IP del balanceador. Corrija el DNS y espere.

Traslade el sitio a una IP nueva con el mínimo impacto para los usuarios. Baje el TTL, cambie el registro en una sola transacción y verifique:

```bash
gcloud dns record-sets update shop.retail.example. --zone=retail-zone --type=A --ttl=60 --rrdatas=203.0.113.20
gcloud dns record-sets list --zone=retail-zone --name=shop.retail.example.
dig +short shop.retail.example @ns-cloud-a1.googledomains.com
```

Mantenga la IP antigua sirviendo tráfico hasta que el TTL antiguo haya caducado en todas partes, lo que explica a los usuarios que todavía llegan a la dirección antigua. Active el registro de peticiones en el servicio de backend para ver los códigos de respuesta y la latencia por petición:

```bash
gcloud compute backend-services update web-be --global --enable-logging --logging-sample-rate=0.5
```

Consulte los registros de los 502:

```bash
gcloud logging read 'resource.type="http_load_balancer" AND httpRequest.status=502' --limit=10 --format="value(timestamp,jsonPayload.statusDetails)"
```

El campo `statusDetails` indica el motivo, por ejemplo `backend_connection_closed_before_data_sent_to_client` o `failed_to_connect_to_backend`, que distingue un fallo de la aplicación de un problema de cortafuegos.

### Síntomas habituales

| Síntoma | Causa probable | Solución |
|---|---|---|
| 502 con todos los backends no sanos | La comprobación de estado falla o el cortafuegos bloquea las sondas | Revisar la ruta, el puerto y los rangos del cortafuegos |
| 502 tras un periodo inactivo | El backend cierra la conexión keep-alive antes que el balanceador | Subir el keep-alive del servidor por encima del tiempo de espera del balanceador |
| 404 desde el balanceador | El mapa de URL no tiene una regla que coincida | Corregir la regla de host o de ruta |
| Certificado atascado en aprovisionamiento | El DNS no apunta al balanceador | Actualizar el registro A |
| Los usuarios ven el sitio antiguo | DNS en caché | Esperar al TTL, bajarlo antes de los cambios |

### Comportamiento de capacidad y conmutación por error que conviene conocer

Un Application Load Balancer externo global envía cada petición al backend más cercano con capacidad libre, medida según el modo de balanceo que configuró. Si fija la utilización al 80 por ciento en un grupo de tres VM y falla una zona, la carga pasa a las zonas restantes hasta que alcanzan su capacidad configurada, y luego se derrama a otra región. Compruebe que los ajustes de capacidad permitan un fallo, o los clientes verán errores en un incidente que el diseño debería haber absorbido. La conmutación por error es automática cuando fallan las comprobaciones de estado, mientras que los **grupos de conmutación por error** de los balanceadores de paso directo internos le permiten designar backends de respaldo que reciben tráfico cuando el conjunto activo baja de un umbral.

En los Application Load Balancer internos, recuerda la subred solo-proxy y el ámbito regional. En los Network Load Balancer de paso directo, la IP del cliente se conserva y la respuesta sale directamente del backend, así que el backend debe aceptar el tráfico dirigido a la IP del balanceador, y las reglas de cortafuegos deben apuntar a los rangos reales de los clientes. Un ejercicio habitual de examen contrasta el caso del proxy, donde el backend ve la dirección del proxy y la IP real del cliente llega en la cabecera `X-Forwarded-For`, con el caso del paso directo.

## Errores comunes

- **Comprobación de estado en la página raíz que necesita una base de datos.** Un solo fallo de la base de datos retira todos los backends. Use una comprobación ligera.
- **Cambiar el DNS con un TTL largo.** Revertir el cambio tarda horas.
- **Sin registro en el servicio de backend.** Entonces adivina las causas de los 5xx.
- **Dejar caducar un certificado gestionado al quitar el registro DNS.** La renovación necesita que el dominio siga apuntando al balanceador.
- **Afinidad de sesión en todas partes.** Desequilibra la carga y oculta problemas de diseño con estado.
- **Quitar un backend de golpe.** Sin drenaje de conexiones, las peticiones en curso fallan.

## Enfoque del examen

- Diagnostique backends no sanos a partir de las comprobaciones de estado y las reglas de cortafuegos.
- Ajuste comprobaciones de estado, tiempos de espera y drenaje de conexiones.
- Entienda el aprovisionamiento de certificados gestionados y su dependencia del DNS.
- Planifique los cambios de DNS usando TTL.
- Lea los registros del balanceador para encontrar las causas de los 5xx.

## Resumen

- La salud de los backends sigue los resultados de las sondas; los rangos del cortafuegos deben permitir las sondas.
- El drenaje de conexiones y los umbrales razonables evitan errores durante los cambios.
- Los certificados gestionados dependen de un DNS correcto y se renuevan automáticamente.
- Baje los TTL antes de un traslado de DNS y mantenga vivo el destino antiguo hasta que caduquen las cachés.
- Active el registro en los servicios de backend para encontrar los motivos de error.
- Cloud CDN y Cloud Armor se asocian a los servicios de backend para caché y protección.
