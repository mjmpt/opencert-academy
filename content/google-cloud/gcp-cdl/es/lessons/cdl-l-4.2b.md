---
id: cdl-l-4.2b
exam: gcp-cdl
lang: es
title: "Desarrollo moderno de aplicaciones y productos para entornos híbridos o multinube"
summary: "Por qué los microservicios y los servicios administrados aceleran las entregas y reducen costos, y qué productos de Google Cloud funcionan en entornos híbridos y multinube (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
---

## Escenario

Un banco europeo publica su app de banca móvil cuatro veces al año. Cada lanzamiento es un solo paquete grande, así que una corrección pequeña espera meses y un error puede bloquearlo todo. El banco también guarda los datos centrales de sus clientes en sus propios centros de datos por una norma nacional, y un negocio de tarjetas adquirido hace poco almacena sus datos en otro proveedor de nube. La nota de estrategia del CTO dice: "Publicar cada semana, mantener los datos sensibles donde deben estar y analizar los datos de todos nuestros entornos sin copiarlos de un lado a otro."

## Lo que necesita saber
### El valor de negocio del desarrollo moderno de aplicaciones

La guía del examen enumera los beneficios del desarrollo moderno de aplicaciones. Cada uno corresponde a un resultado de negocio.

- **Arquitecturas flexibles como los microservicios**: la app se divide en servicios pequeños (cuentas, pagos, notificaciones) que los equipos cambian y publican de forma independiente. Una corrección en notificaciones ya no espera al equipo de pagos.
- **Despliegue acelerado mediante servicios administrados**: los equipos usan bases de datos administradas, plataformas serverless y pipelines de CI/CD en lugar de construir y operar los suyos. Menos configuración, lanzamientos más rápidos.
- **Optimización de costos**: pagar lo que usa cada servicio, escalar cada parte por separado y evitar comprar capacidad para el pico.
- **Mayor escalabilidad y resiliencia**: un servicio con mucha carga escala sin escalar toda la app; un servicio que falla no tumba a los demás.
- **Mejor eficiencia operativa**: la automatización, los contenedores estándar y las plataformas administradas reducen el trabajo manual y los errores.

| Enfoque tradicional | Enfoque moderno | Efecto en el negocio |
|---|---|---|
| Un lanzamiento grande por trimestre | Lanzamientos pequeños y frecuentes por servicio | Llegada más rápida al mercado |
| Servidores y bases de datos propios | Servicios administrados y serverless | Menos trabajo de operación |
| Escalar toda la app para el pico | Escalar cada servicio según la demanda | Menor costo |
| Una falla detiene todo | Fallas aisladas por servicio | Mayor disponibilidad |

### Por qué importan los productos híbridos y multinube

Muchas organizaciones no pueden poner todo en una sola nube pública. Las normas pueden exigir que algunos datos se queden en las instalaciones propias. Las fusiones traen otras nubes. Algunos equipos prefieren un servicio de otro proveedor. Google Cloud ofrece productos diseñados para funcionar en todos estos entornos, de modo que la organización puede usar un solo conjunto de herramientas y habilidades en todas partes.

### Productos que menciona el examen

- **GKE Enterprise**: extiende GKE para que las organizaciones administren clústeres de Kubernetes de forma coherente en Google Cloud, en las instalaciones propias y en otras nubes, con políticas, seguridad y administración de flotas centralizadas. El banco puede ejecutar los mismos servicios en contenedores en su centro de datos y en Google Cloud.
- **AlloyDB Omni**: una edición descargable de AlloyDB, compatible con PostgreSQL, que se ejecuta en cualquier lugar: en las instalaciones propias, en el edge, en otras nubes o en una laptop. Encaja con un PostgreSQL escalable y de alto rendimiento que debe ejecutarse en las instalaciones propias por motivos regulatorios o de soberanía de datos. La base de datos central de clientes del banco puede usarlo dentro de su propio centro de datos.
- **BigQuery Omni**: permite usar BigQuery para analizar datos almacenados en Amazon S3 o Azure Blob Storage, sin moverlos antes a Google Cloud. Los datos del negocio de tarjetas se quedan en su proveedor actual, y los analistas los consultan con el mismo SQL de BigQuery.
- **Cloud SQL**: MySQL, PostgreSQL y SQL Server administrados. Como ejecuta motores estándar, las aplicaciones y los datos pueden moverse entre entornos, y las aplicaciones en configuraciones híbridas pueden conectarse a él mediante conectividad privada.
- **Looker**: se conecta a muchas bases de datos SQL y warehouses, en Google Cloud y en otras nubes, y pone encima un único modelo semántico gobernado. Los usuarios de negocio ven métricas coherentes sin importar dónde estén los datos.

| Producto | Funciona en | Uso de negocio |
|---|---|---|
| GKE Enterprise | Google Cloud, instalaciones propias, otras nubes | Una sola forma de ejecutar y gobernar contenedores en todas partes |
| AlloyDB Omni | Donde pueda ejecutarlo | Rendimiento de PostgreSQL donde los datos deben quedarse |
| BigQuery Omni | Almacenamiento de AWS y Azure | Analizar los datos donde están, entre nubes |
| Cloud SQL | Motores estándar, conectividad híbrida | Bases de datos relacionales administradas y portables |
| Looker | Muchas bases de datos y nubes | Un solo conjunto de métricas gobernadas para todas las fuentes |

### Los contenedores como unidad portable

Los entornos híbridos y multinube funcionan mejor cuando la unidad de aplicación es portable. Una imagen de contenedor construida una vez se ejecuta igual en GKE en Google Cloud, en clústeres GKE en las instalaciones propias administrados como parte de GKE Enterprise y en Kubernetes en otros entornos. Eso reduce la cantidad de formas distintas en que los equipos deben construir, probar y desplegar. Combinado con estándares abiertos como SQL y PostgreSQL, también reduce la dependencia de un proveedor: el banco podría mover un servicio o una base de datos más adelante sin reescribirlo.

## Cómo funciona en la práctica

El equipo de arquitectura del CTO publica una imagen objetivo.

```text
Mobile app (microservices on GKE)
  accounts-svc       GKE in Google Cloud     weekly releases
  payments-svc       GKE in Google Cloud     scales on payday
  notifications-svc  Cloud Run               scales to zero at night
Core customer data (must stay in country, on premises)
  AlloyDB Omni in bank datacenter
  on-prem clusters managed as part of the same GKE Enterprise fleet
Card business (other cloud provider)
  data stays in its object storage
  BigQuery Omni queries it in place
Reporting
  Looker model over BigQuery, BigQuery Omni and AlloyDB
  one definition of "active customer" for all business units
```

### Qué cambia para el banco

Los lanzamientos pasan de trimestrales a semanales porque cada servicio se publica solo. La carga del día de pago escala solo el servicio de pagos. Los datos sensibles nunca salen del país, y aun así la misma plataforma de contenedores y las mismas políticas se aplican en las instalaciones propias y en la nube. Los analistas dejan de copiar archivos entre nubes; consultan los datos donde están.

### Vigilar la complejidad

Los entornos híbridos y multinube agregan trabajo de redes, identidad y habilidades. El banco financia un equipo de plataforma que se encarga de la flota de GKE Enterprise y de las políticas compartidas, para que los equipos de producto se concentren en las funciones.

## Errores comunes

- **Dividir en microservicios sin automatización.** Muchos servicios necesitan CI/CD, monitoreo y responsables claros, o le frenan.
- **Copiar datos entre nubes por costumbre.** BigQuery Omni los analiza donde están.
- **Suponer que los datos regulados no pueden usar bases de datos modernas.** AlloyDB Omni se ejecuta en las instalaciones propias.
- **Tratar lo híbrido como un caos temporal.** Con herramientas coherentes como GKE Enterprise, puede ser un diseño estable.
- **Olvidar la gobernanza entre fuentes.** El modelo semántico de Looker mantiene las métricas coherentes entre bases de datos y nubes.

## Enfoque del examen

- Describa el valor de negocio del desarrollo moderno de aplicaciones: microservicios, servicios administrados, costo, escala, resiliencia y eficiencia.
- Reconoce GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL y Looker como productos para uso híbrido y multinube.
- Relacione un requisito híbrido o multinube con el producto correcto.

## Resumen

- Los microservicios y los servicios administrados aceleran los lanzamientos y reducen el trabajo de operación.
- Cada servicio escala y falla por su cuenta, lo que ahorra costos y mejora la disponibilidad.
- GKE Enterprise administra Kubernetes de forma coherente en todos los entornos.
- AlloyDB Omni ejecuta AlloyDB compatible con PostgreSQL en cualquier lugar.
- BigQuery Omni analiza datos en AWS y Azure sin moverlos.
- Looker da una sola vista gobernada sobre muchas fuentes de datos.
