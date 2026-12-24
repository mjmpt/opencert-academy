---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: es
title: "Infraestructura global de AWS: Regiones, zonas de disponibilidad y ubicaciones de borde"
summary: "Cómo está distribuida AWS por el mundo, cómo elegir una Región, cómo las zonas de disponibilidad dan alta disponibilidad, y cuándo encajan las ubicaciones de borde, Local Zones, Wavelength u Outposts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Decisión de infraestructura para un banco en línea alemán
Un banco digital alemán está desplegando su portal de clientes en AWS con tres requisitos estrictos: los registros de clientes deben permanecer dentro de la UE, el portal debe sobrevivir al incendio de un centro de datos sin intervención manual y los clientes en Brasil deben dejar de esperar varios segundos a que carguen las imágenes estáticas y los folletos públicos. Elegir la **Región**, el diseño **Multi-AZ** y la entrega en **ubicaciones de borde** adecuados responde a los tres requisitos sin incumplir la residencia de datos en la UE.
:::

## Seleccionar una Región de AWS en orden de prioridad

Una **Región de AWS** (como Europa Fráncfort, `eu-central-1`) es un grupo geográfico aislado de centros de datos. Una Región es un límite geográfico para muchos recursos, pero no suponga que todos los servicios o planos de control de AWS tienen el mismo comportamiento de residencia. Compruebe el servicio, la función y los ajustes de replicación que manejan los datos en el diseño. Evalúe las Regiones candidatas en cuatro pasos exactos:

1. **Cumplimiento y residencia de datos (primer filtro)**: los mandatos legales o normativos (como la residencia en la UE) eliminan de inmediato las Regiones no elegibles.
2. **Proximidad y latencia**: elija la Región elegible más cercana a la mayoría de sus usuarios.
3. **Disponibilidad de servicios y funciones**: verifique que todos los servicios de AWS y las familias EC2 necesarias ya estén disponibles en esa Región.
4. **Precios**: compare las tarifas unitarias regionales una vez satisfechos el cumplimiento, la latencia y la disponibilidad de servicios.

## Zonas de disponibilidad frente a ubicaciones de borde, Local Zones, Wavelength y Outposts

| Capa de infraestructura | Qué es físicamente | Propósito principal | Caso de uso bancario o empresarial |
|---|---|---|---|
| **Zona de disponibilidad (AZ)** | Uno o más centros de datos independientes dentro de una Región con energía, refrigeración y red privada de baja latencia independientes | **Alta disponibilidad** dentro de una Región mediante el despliegue en **dos o más AZ** | Ejecutar EC2 Auto Scaling y RDS Multi-AZ en `eu-central-1a/1b/1c` para sobrevivir al incendio de un centro de datos |
| **Ubicación de borde (Edge Location)** | Red global de sedes de caché y borde en muchas más ciudades que Regiones | Da soporte a **Amazon CloudFront** (CDN), **Route 53** y **AWS Global Accelerator** | Almacenar en caché imágenes y scripts públicos cerca de los usuarios en Brasil mientras los datos de cuenta de la UE sin caché permanecen en Fráncfort |
| **AWS Local Zones** | Cómputo y almacenamiento de AWS colocados directamente en grandes áreas metropolitanas | Latencia de un solo dígito en milisegundos para cargas multimedia, juegos o tiempo real en una ciudad | Negociación o renderizado de baja latencia en una ciudad metropolitana concreta |
| **AWS Wavelength** | Infraestructura de AWS integrada dentro de **redes 5G de operadores de telecomunicaciones** | Latencia ultrabaja para dispositivos móviles y conectados por 5G | Vehículos conectados 5G en tiempo real o realidad aumentada móvil |
| **AWS Outposts** | Bastidores o servidores administrados por AWS instalados **dentro de su propio centro de datos local** | Procesamiento y residencia de datos locales con las API y servicios nativos de AWS | Sistemas de fábrica u hospital que deben permanecer físicamente en las instalaciones propias |

Los nombres de AZ y los ID de AZ cumplen fines distintos. En algunas Regiones heredadas y contextos de cuenta, un nombre lógico como `us-east-1a` puede asignarse a una zona física distinta según la cuenta; un ID de AZ como `use1-az1` identifica la misma zona física en todas las cuentas. La regla de asignación actual depende de la Región y de la fecha de creación de la cuenta, como se describe más abajo:

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## Comparar resiliencia Single-AZ, Multi-AZ y Multi-Región

| Patrón | Sobrevive a | Encaje habitual |
|---|---|---|
| **Single-AZ** | Solo al reinicio de un único proceso | Entornos de desarrollo o prueba de bajo costo |
| **Multi-AZ** | Incendio completo o corte de energía de un centro de datos o una AZ | **Estándar en producción** (Auto Scaling y RDS Multi-AZ) |
| **Multi-Región** | Evento poco frecuente de toda una Región; también reduce la latencia global de los usuarios | Aplicaciones globales críticas dispuestas a financiar replicación y conmutación entre Regiones |

:::predict Prevé antes de comprobar: un hospital debe mantener telemetría sensible de pacientes físicamente dentro de su propio edificio mientras sigue aprovisionando EC2 y EBS con las API estándar de AWS. Al mismo tiempo, una startup de telecomunicaciones necesita latencia ultrabaja dentro de la red 5G de un operador móvil. ¿Qué dos extensiones de infraestructura de AWS encajan?
**1. AWS Outposts** (hardware administrado por AWS instalado directamente en el propio centro de datos del hospital). **2. AWS Wavelength** (cómputo y almacenamiento de AWS integrados dentro de las redes 5G de los operadores de telecomunicaciones).
:::

:::warning Trampas del examen sobre infraestructura global
- **Elegir una Región por el precio más bajo antes de comprobar el cumplimiento**: el **cumplimiento y la residencia de datos** siempre van primero.
- **Confundir las zonas de disponibilidad con las ubicaciones de borde**: las cargas de trabajo se ejecutan en **AZ** dentro de una Región; las **ubicaciones de borde** almacenan en caché y aceleran el tráfico (CloudFront, Route 53, Global Accelerator).
- **Mezclar Local Zones, Wavelength y Outposts**: **Local Zones** son grandes áreas metropolitanas; **Wavelength** es el borde de redes 5G de operadores; **Outposts** son bastidores dentro de su propio centro de datos.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.2)
- Ordene los cuatro **factores de selección de Región**: **Cumplimiento/residencia -> Latencia -> Disponibilidad de servicios -> Precios**.
- Recuerde que **Multi-AZ** (2 o más zonas de disponibilidad con energía y red independientes) es el diseño estándar de alta disponibilidad dentro de una Región.
- Asocie con precisión la infraestructura de borde e híbrida: **CloudFront Edge Locations** (caché CDN), **Local Zones** (un solo dígito en ms en áreas metropolitanas), **Wavelength** (redes 5G de telecomunicaciones) y **Outposts** (bastidores de AWS en su propio centro de datos).
:::


## Convierta una solicitud de ubicación en evidencia

Para el portal bancario, la decisión comienza con el requisito de residencia de los datos de clientes. Elabore una lista corta de Regiones candidatas solo con aquellas que apruebe el responsable legal. Luego compruebe si la familia EC2 necesaria, las opciones de base de datos, los servicios de seguridad y las funciones de soporte están disponibles en cada candidata. Compare la latencia desde las poblaciones reales de clientes únicamente entre las Regiones elegibles. El precio es una comparación final, no una forma de omitir una regla de residencia. Que una Región esté geográficamente cerca no demuestra que la función del servicio o la capacidad de instancias requerida esté disponible allí.

Registre el código exacto de la Región en el ticket de arquitectura, por ejemplo `eu-central-1`, en lugar de usar solo el nombre comercial de la ciudad. Confirme dónde se almacenarán las copias de seguridad, los registros, las exportaciones de soporte y las réplicas entre Regiones. Un diseño que mantiene la base de datos principal en Fráncfort pero replica las copias de seguridad en otra Región puede no cumplir la restricción original. Tanto la documentación del servicio como el destino configurado importan. La decisión de Región debe incluir al propietario de los datos, los destinos permitidos, los servicios requeridos, la evidencia de latencia y la estimación de precios.

## Use ID de AZ cuando varias cuentas deban compartir ubicación física

La asignación de nombres de zona de disponibilidad tiene una excepción importante según la Región y la antigüedad de la cuenta. En las Regiones heredadas con asignación independiente, una cuenta creada antes de noviembre de 2025 puede asignar un nombre como `us-east-1a` a una zona física distinta de la de otra cuenta. En esas mismas Regiones, las cuentas creadas a partir de noviembre de 2025 reciben la misma asignación de nombres. Todas las demás Regiones usan una asignación uniforme. Por lo tanto, el ejemplo `eu-central-1a` del escenario bancario no demuestra que esa Región use la asignación heredada por cuenta.

Para la ubicación entre cuentas, prefiera el ID de AZ cuando deba coincidir la zona física en sí. `use1-az1` identifica la misma zona física para las cuentas que usan `us-east-1`, incluso cuando los nombres heredados específicos de cuenta difieren. La lista oficial identifica las Regiones con asignación independiente, entre ellas US East (N. Virginia), US West (N. California y Oregon), Europe (Ireland), Tokio, Singapur, Sídney, São Paulo y AWS GovCloud (US-West). Compruebe la Región y la fecha de creación de la cuenta antes de interpretar una letra de zona. La consulta de la CLI en esta lección devuelve tanto el `ZoneName` visible para la cuenta como el `ZoneId` estable, para que el revisor pueda registrar la asignación en lugar de deducirla.

Dos AZ ofrecen una oportunidad de diseño, no alta disponibilidad automática. La aplicación debe ejecutar capacidad independiente en cada zona, la capa de datos debe admitir el comportamiento de fallo previsto y las comprobaciones de estado deben retirar del tráfico cualquier destino no disponible. Una sola instancia EC2 en una única subred sigue siendo una dependencia de una sola AZ aunque la Región tenga tres zonas. Una base de datos Multi-AZ y un grupo de EC2 Auto Scaling resuelven partes distintas del diseño y ambos necesitan una ruta de recuperación probada.

## Elija la extensión de borde que coincida con el límite real de latencia

Un ticket de soporte desde Brasil indica que las imágenes públicas tardan en cargar mientras los datos de cuenta deben permanecer en la UE. Las ubicaciones de borde de CloudFront pueden almacenar en caché objetos estáticos públicos cerca de los usuarios mientras el origen permanece en una Región aprobada. No copie registros sensibles en una caché de borde solo para mejorar la entrega de imágenes. Si un renderizador de juegos necesita cómputo cerca de una ciudad concreta, evalúe una Local Zone y verifique la lista de servicios y la ruta de red. Si una aplicación móvil necesita latencia extremadamente baja desde un dispositivo 5G manteniendo el tráfico dentro de la red del operador, Wavelength puede encajar. Si un hospital necesita infraestructura administrada por AWS físicamente dentro de sus propias instalaciones para procesamiento o localidad de datos, Outposts es la extensión adecuada. Cada opción tiene distintas implicaciones de soporte de servicios, conectividad, disponibilidad y costo.

## Valide la ruta de red, no solo la ubicación seleccionada

Para un almacén híbrido, Site-to-Site VPN suele ser la ruta inicial más rápida porque usa un túnel IPsec sobre una conexión a internet existente. Si el requisito es un ancho de banda privado predecible, Direct Connect necesita un circuito aprovisionado y una ubicación de entrega. La VPN existente puede mantenerse como respaldo si la topología y el enrutamiento se diseñan y prueban para la conmutación por error. Una VPN no sobrevive a la pérdida del único enlace ISP que la transporta. Registre ambos sentidos de la ruta, la puerta de enlace y el equipo del cliente, y el puerto de aplicación que debe ser accesible. Para un empleado remoto individual, Client VPN es un patrón de acceso de usuario, no un sustituto para conectar toda la red de un almacén.

Una decisión de Región o zona solo se acepta cuando la evidencia coincide con el requisito: límite de residencia aprobado, disponibilidad de servicios, medición de latencia, ubicación en AZ y prueba de recuperación. Si la Región prevista carece de un servicio obligatorio, vuelva a la lista de candidatas aprobadas en lugar de mover datos sensibles en silencio. Si una zona falla, mida si la aplicación sigue siendo accesible y si la capa de datos acepta escrituras. Si falla un enlace de sede, verifique que la ruta alternativa realmente transporte el tráfico de la aplicación. El registro de arquitectura debe identificar quién es responsable de cada prueba y qué resultado bloquearía el lanzamiento.
