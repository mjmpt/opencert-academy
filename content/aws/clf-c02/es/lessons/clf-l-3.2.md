---
id: clf-l-3.2
exam: clf-c02
lang: es
title: "Infraestructura global de AWS: Regiones, zonas de disponibilidad y ubicaciones de borde"
summary: "Cómo está distribuida AWS por el mundo, cómo elegir una Región, cómo las zonas de disponibilidad dan alta disponibilidad, y cuándo encajan las ubicaciones de borde, Local Zones, Wavelength u Outposts."
---

## Escenario

Un banco en línea alemán planifica un nuevo portal de clientes en AWS. El equipo jurídico dice que los datos de los clientes deben permanecer en la Unión Europea. La junta quiere que el portal siga funcionando si un centro de datos sufre un incendio o un corte de energía. El equipo de marketing informa de que los clientes en Brasil, donde el banco tiene un pequeño negocio, esperan varios segundos para que carguen las imágenes y los extractos. El arquitecto tiene tres decisiones que documentar antes de la revisión de diseño: qué Región, cuántas zonas de disponibilidad y cómo acelerar el contenido para usuarios lejanos sin sacar los datos de la UE.

## Lo que necesita saber
### Regiones

Una **Región** es una ubicación física en el mundo donde AWS tiene un conjunto de centros de datos, como Europa (Fráncfort), código `eu-central-1`. Cada Región está diseñada para estar aislada de las demás, lo que limita el efecto de un fallo. Los datos que guarda en una Región se quedan allí, salvo que decida copiarlos o moverlos. La mayoría de los servicios son regionales: una instancia EC2, una base de datos RDS o una VPC viven en una sola Región.

### Cómo elegir una Región

La guía de AWS enumera cuatro factores principales. Recórralos en este orden:

1. **Cumplimiento y residencia de datos.** Las leyes, los reguladores o los contratos pueden exigir que los datos permanezcan en un país o zona. Este filtro va primero, porque elimina opciones.
2. **Latencia.** Elija una Región cerca de la mayoría de los usuarios.
3. **Disponibilidad de servicios y funciones.** Los servicios y funciones nuevos no llegan a todas las Regiones a la vez. Compruebe que lo que necesita exista allí.
4. **Precio.** El mismo servicio puede costar cantidades distintas en distintas Regiones.

### Zonas de disponibilidad

Una **zona de disponibilidad (Availability Zone, AZ)** es uno o más centros de datos independientes con energía, red y conectividad redundantes dentro de una Región. Cada Región tiene varias AZ. Están separadas físicamente, a menudo por muchos kilómetros, así que un incendio, una inundación o un corte de energía en una no afecta a las demás. Las AZ de una Región están conectadas con una red de alto ancho de banda y baja latencia, así que una aplicación puede ejecutarse a través de ellas como un solo sistema. Colocar copias de una aplicación en **dos o más AZ** es la forma estándar de conseguir alta disponibilidad.

Los nombres de AZ como `eu-central-1a` se asignan de forma distinta a zonas físicas en cada cuenta. AWS también publica **los ID de AZ**, como `euc1-az1`, que son iguales para todos.

### Ubicaciones de borde y Amazon CloudFront

Las **ubicaciones de borde (edge locations)** son sedes de AWS en muchas más ciudades de las que hay Regiones. **Amazon CloudFront**, la red de distribución de contenido (CDN), guarda en caché imágenes, vídeo, archivos y páginas web en las ubicaciones de borde para que los usuarios los reciban desde una sede cercana. Las solicitudes que no están en la caché vuelven al **origen**, como un bucket de S3 o un balanceador de carga en la Región del banco. Route 53 DNS y AWS Global Accelerator también usan la red de borde.

### Infraestructura más cerca de los usuarios o en instalaciones propias

| Opción | Qué es | Caso de uso |
|---|---|---|
| **AWS Local Zones** | Cómputo, almacenamiento y otros servicios de AWS ubicados en una gran área metropolitana cerca de los usuarios | Latencia de un solo dígito en milisegundos para medios, juegos o aplicaciones en tiempo real en esa ciudad |
| **AWS Wavelength** | Infraestructura de AWS dentro de las redes 5G de operadores de telecomunicaciones | Latencia ultrabaja para dispositivos móviles y conectados |
| **AWS Outposts** | Bastidores o servidores administrados por AWS instalados en su propio centro de datos | Cargas de trabajo que deben quedarse en instalaciones propias pero usan las API y los servicios de AWS |

### Patrones de alta disponibilidad

| Patrón | Protege contra | Costo y esfuerzo |
|---|---|---|
| **Una sola AZ** | Nada más allá de que falle una instancia | El más bajo; sirve para pruebas |
| **Multi-AZ** | El fallo de un centro de datos o de una zona | Moderado; el valor por defecto en producción |
| **Multi-Región** | Un evento que afecta a toda una Región; también atiende a usuarios de otros continentes | El más alto; hace falta diseñar la replicación de datos y la conmutación |

## Cómo funciona en la práctica

El arquitecto escribe el registro de decisiones de infraestructura.

```text
Registro de decisión: infraestructura del portal de clientes

Región:            eu-central-1 (Fráncfort)
  Motivo:          residencia de datos en la UE (legal), cerca de la mayoría de los clientes,
                   todos los servicios necesarios disponibles
Disponibilidad:    Multi-AZ, tres AZ
  Capa web:        grupo de Auto Scaling en eu-central-1a, 1b, 1c
  Base de datos:   Amazon RDS Multi-AZ, respaldo en una segunda AZ
Entrega de contenido: Amazon CloudFront delante del portal
  En caché:        imágenes, scripts, PDF públicos
  Sin caché:       datos de la cuenta (servidos desde Fráncfort, cifrados)
No elegido:        Multi-Región (costo; revisar si el regulador lo exige)
```

### Comprobar las zonas de la Región

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

La tabla muestra el nombre y el ID de cada zona. El arquitecto usa los ID en el diseño para que otros equipos puedan identificar las mismas zonas físicas.

### Poner a prueba el diseño frente a la pregunta de la junta

Si un centro de datos de una AZ falla, el balanceador de carga deja de enviar tráfico a las instancias de allí, Auto Scaling lanza reemplazos en las AZ restantes, y RDS conmuta al respaldo. Los clientes pueden notar una breve pausa durante la conmutación de la base de datos, y después el portal sigue funcionando.

### Arreglar las imágenes lentas en Brasil

CloudFront sirve las imágenes en caché desde una ubicación de borde en Sudamérica. La primera solicitud en una ciudad va a Fráncfort; las siguientes llegan desde el borde. Los datos de los clientes no se guardan en caché y se quedan en la UE, así que el requisito legal se cumple mientras desaparece el problema de carga lenta.

## Errores comunes

- **Elegir una Región por latencia antes que por cumplimiento.** Las reglas de residencia de datos van primero; eliminan opciones.
- **Confundir las zonas de disponibilidad con las ubicaciones de borde.** Las AZ ejecutan sus cargas de trabajo dentro de una Región. Las ubicaciones de borde guardan contenido en caché y ejecutan servicios de borde.
- **Pensar que una sola AZ basta para producción.** Una sola AZ es un punto único de fallo a nivel de centro de datos.
- **Suponer que cada servicio existe en cada Región.** Compruebe la disponibilidad antes de comprometerse.
- **Elegir Outposts para baja latencia en una ciudad.** Outposts lleva AWS a su centro de datos; Local Zones lleva AWS cerca de un área metropolitana.

## Enfoque del examen

- Describir las Regiones, las zonas de disponibilidad y las ubicaciones de borde y cómo se relacionan.
- Elegir una Región usando cumplimiento, latencia, disponibilidad de servicios y precio.
- Explicar cómo varias AZ dan alta disponibilidad y cuándo se justifica multi-Región.
- Saber que CloudFront usa ubicaciones de borde para guardar contenido en caché cerca de los usuarios.
- Relacionar Local Zones, Wavelength y Outposts con sus casos de uso.

## Resumen

- Una Región es un área geográfica aislada con varias zonas de disponibilidad.
- Las zonas de disponibilidad son grupos de centros de datos separados, con su propia energía y red, conectados por redes rápidas.
- Elija una Región primero por cumplimiento, luego por latencia, disponibilidad de servicios y precio.
- Ejecute producción en al menos dos AZ; use multi-Región para eventos a nivel de Región o usuarios globales.
- Las ubicaciones de borde de CloudFront guardan contenido cerca de los usuarios; Local Zones, Wavelength y Outposts acercan AWS a donde se necesita.
