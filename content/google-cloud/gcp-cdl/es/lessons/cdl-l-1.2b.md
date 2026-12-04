---
id: cdl-l-1.2b
exam: gcp-cdl
lang: es
title: "La red global de Google: direcciones IP, DNS, latencia, ancho de banda, regiones, zonas y ubicaciones perimetrales"
summary: "Las palabras de redes que usa el examen y cómo las regiones, zonas y ubicaciones perimetrales de Google Cloud trabajan juntas para dar velocidad y disponibilidad."
---

## Escenario

Una tienda en línea con sede en Brasil empieza a vender en Portugal y España. Los clientes europeos se quejan de que las páginas de productos tardan cuatro segundos en cargar. La cola de soporte se llena de tickets durante una venta de temporada, y el gerente de operaciones abre un incidente: "Sitio lento para clientes de la UE. Además, ¿qué pasa si el centro de datos que aloja la tienda se cae durante la venta?"

Para responder, el gerente necesita las palabras básicas de redes y una imagen clara de cómo está construida la red de Google Cloud: regiones, zonas y ubicaciones perimetrales.

## Lo que necesita saber
### Direcciones IP

Una **dirección IP** es una etiqueta numérica que identifica un dispositivo o servicio en una red, para que el tráfico sepa adónde ir. Las direcciones IPv4 se ven como `203.0.113.10`. Las direcciones IPv6 son más largas y ofrecen muchas más direcciones.

En Google Cloud hay dos tipos que importan para el examen:

- **Direcciones IP internas (privadas)**: se usan dentro de una red VPC. Los recursos se comunican por ellas sin cruzar internet.
- **Direcciones IP externas (públicas)**: son accesibles desde internet. Un balanceador de cargas web recibe una para que los clientes lleguen a la tienda.

Las direcciones pueden ser **efímeras** (asignadas durante la vida de un recurso) o **estáticas** (reservadas y conservadas hasta que las liberes).

### DNS

El **Domain Name System (DNS)** traduce nombres fáciles de recordar como `shop.example.com` a direcciones IP. Sin DNS, los clientes tendrían que escribir números. **Cloud DNS** es el servicio de DNS autoritativo y administrado de Google Cloud. Crea **zonas administradas** que guardan los registros de sus dominios, y Google responde las consultas DNS desde su red global.

### Latencia y ancho de banda

- La **latencia** es el tiempo que tarda una solicitud en ir del origen al destino y volver, normalmente medido en milisegundos. La distancia es un factor importante. Una solicitud de Lisboa a un servidor en São Paulo cruza un océano y regresa.
- El **ancho de banda** es cuántos datos puede transportar un enlace por segundo, como 1 Gbps. Un tubo ancho no ayuda si cada solicitud debe viajar muy lejos. Por eso la queja europea es sobre todo un problema de latencia.

Una comparación simple: el ancho de banda es el número de carriles de una autopista; la latencia es cuánto dura el viaje.

### Regiones y zonas

Google Cloud agrupa sus centros de datos en **regiones** y **zonas**.

- Una **región** es una ubicación geográfica específica, como `europe-southwest1` (Madrid) o `southamerica-east1` (São Paulo).
- Una **zona** es un área de implementación dentro de una región, como `europe-southwest1-a`. Las zonas de una región están aisladas entre sí, para que la falla de una no afecte a las demás, y están conectadas por enlaces rápidos.

Los recursos tienen un alcance. Una VM y su disco son **zonales**. Algunos recursos son **regionales**, repartidos entre zonas, como un grupo regional de instancias administrado. Algunos son **multirregionales** o **globales**, como los buckets de Cloud Storage en una ubicación multirregional o un balanceador de cargas externo global.

La documentación de Google da la regla de diseño: para sobrevivir a la pérdida de una zona, usa recursos regionales o reparte entre zonas; para sobrevivir a la pérdida de una región entera, replica los datos en otra región o usa servicios multirregionales, y sé capaz de levantar la aplicación en otro lugar.

### Ubicaciones perimetrales y la red global

Google opera una red global privada de fibra que conecta sus regiones. Las **ubicaciones perimetrales** (puntos de presencia) son lugares donde la red de Google se encuentra con los proveedores de internet, cerca de los usuarios. El tráfico entra en la red de Google cerca del usuario y recorre la mayor parte del camino por la red troncal de Google en lugar de por la internet pública.

**Cloud CDN** usa estas ubicaciones perimetrales para almacenar en caché contenido, como imágenes de productos y hojas de estilo, cerca de los usuarios. Un cliente en Lisboa recibe las imágenes desde una caché perimetral cercana en lugar de desde São Paulo.

| Componente | Qué es | Qué le da |
|---|---|---|
| Región | Área geográfica con varias zonas | Elección de la ubicación de los datos, cercanía a los usuarios |
| Zona | Área de implementación aislada en una región | Aislamiento de fallas dentro de una región |
| Ubicación perimetral | Punto de entrada a la red cerca de los usuarios | Menor latencia, caché con Cloud CDN |
| Red global | Red troncal privada de Google | Rutas rápidas y constantes entre regiones |

## Cómo funciona en la práctica

El equipo de operaciones rediseña la tienda en cuatro pasos.

```text
1. DNS
   shop.example.com  A  ->  global external load balancer IP (static)
2. Load balancing
   Global external Application Load Balancer
     backend: managed instance group, southamerica-east1 (zones a, b, c)
     backend: managed instance group, europe-southwest1  (zones a, b, c)
   Users are sent to the closest healthy backend
3. Caching
   Cloud CDN on: product images, CSS, JS cached at edge locations
4. Data
   Product catalog replicated to both regions; orders in a multi-region database
```

### Verificar el resultado

Un cliente en Madrid ahora resuelve el nombre de la tienda a una sola dirección IP global. Su tráfico entra en la red de Google cerca de él, y el balanceador lo envía al backend de Madrid. Las imágenes vienen de la caché perimetral. El tiempo de carga baja porque desapareció el largo viaje de ida y vuelta por el océano.

### Verificar la resiliencia

Si falla una zona en Madrid, el grupo regional de instancias sigue funcionando en las otras dos zonas. Si toda la región de Madrid tiene un problema, el balanceador global envía a los usuarios europeos a São Paulo. Ven páginas más lentas, pero la venta continúa.

### Por qué importa al negocio

La tienda no compró centros de datos en Europa. Eligió una región en minutos. Ese es el valor de negocio que el examen quiere que conecte con la red: alcance global y alta disponibilidad sin construir instalaciones físicas.

## Errores comunes

- **Tratar el ancho de banda como la cura de la lentitud.** Si los usuarios están lejos, domina la latencia. Acerque el cómputo o use caché en el perímetro.
- **Ejecutar producción en una sola zona.** Una falla zonal detiene entonces el servicio. Reparte entre zonas para tener disponibilidad.
- **Confundir zona con región.** Una región contiene zonas; una zona no es una geografía aparte.
- **Olvidar las reglas de ubicación de datos.** Elegir una región también decide dónde se guardan los datos, lo que importa para la residencia y el cumplimiento.
- **Pensar que las ubicaciones perimetrales ejecutan toda la app.** Almacenan en caché y enrutan tráfico; la aplicación sigue corriendo en las regiones.

## Enfoque del examen

- Definir dirección IP, DNS, latencia y ancho de banda en términos de negocio.
- Explicar regiones, zonas y ubicaciones perimetrales y cómo trabajan juntas.
- Elegir varias zonas ante fallas zonales y varias regiones ante desastres regionales.
- Relacionar la red global de Google y la caché perimetral con menor latencia y alcance global.

## Resumen

- Una dirección IP identifica un recurso; el DNS asocia nombres con direcciones IP.
- La latencia es demora; el ancho de banda es capacidad. La distancia determina la latencia.
- Una región es un área geográfica; las zonas son áreas aisladas dentro de ella.
- Reparte entre zonas para alta disponibilidad; replica entre regiones para recuperación ante desastres.
- Las ubicaciones perimetrales acercan la red y las cachés de Google a los usuarios.
