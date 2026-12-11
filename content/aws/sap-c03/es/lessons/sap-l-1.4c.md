---
id: sap-l-1.4c
exam: sap-c03
lang: es
title: "Conectividad a escala: Transit Gateway, PrivateLink y diseño hub and spoke"
summary: "['Transit Gateway es un router central con tablas de rutas segmentadas.', 'El peering conecta solo pares y nunca enruta de forma transitiva.', 'PrivateLink ofrece acceso privado proveedor consumidor mediante endpoints.', 'Los gateway endpoints sirven S3 y DynamoDB mediante tablas de rutas.', 'El diseño de tablas de rutas decide quién puede llegar a quién en una red central.']"
---

## Escenario

Un grupo crece a 40 VPC en tres cuentas. La ingeniería añade conexiones de peering entre VPC a mano hasta que nadie puede dibujar la red, algunos pares de VPC no pueden comunicarse porque el peering no es transitivo, y una base de datos compartida de informes debe ser alcanzable desde cada VPC sin exponerla en público. Usted necesita un diseño central que escale, segmente cuentas y ofrezca acceso privado a servicios desde muchas redes.

## Lo que necesita saber

### Transit Gateway como router central regional

AWS Transit Gateway es un router virtual regional que adjunta VPC, conexiones VPN, Direct Connect gateways y adjuntos Connect, y enruta entre ellos usando tablas de rutas de transit gateway. Cada adjunto se asocia a una tabla de rutas, y las rutas pueden propagarse desde tablas de rutas de VPC o añadirse de forma estática. Varias tablas de rutas crean segmentación similar a tablas virtuales de enrutamiento, así que los adjuntos de producción pueden aislarse de los adjuntos de desarrollo en el mismo centro. Un solo centro sustituye la malla de conexiones de peering, cada spoke necesita un adjunto, y los cambios de rutas ocurren en un lugar. Los adjuntos funcionan entre cuentas cuando el gateway se comparte mediante AWS Resource Access Manager, que es como una cuenta central de red sirve cuentas de carga.

Transit Gateway no está libre de trabajo de diseño. El comportamiento ECMP y MTU, el modo appliance para inspección simétrica mediante appliances con estado, y el alcance de propagación de rutas deben diseñarse en lugar de aceptarse por defecto. Las rutas se propagan solo donde se pretende, y una tabla de rutas por defecto que conecta todo con todo recrea redes planas con una etiqueta de centro. El peering entre Regions conecta transit gateways en Regions distintas sobre el backbone de AWS. El examen contrasta este modelo central con el peering: el peering es un enlace directo entre pares sin enrutamiento transitivo, mientras un transit gateway ofrece enrutamiento central transitivo con gobernanza central de rutas.

### Límites del peering de VPC y cuándo el peering aún encaja

Una conexión de peering de VPC une dos VPC para que sus instancias se comuniquen por direcciones privadas como si estuvieran en una sola red. Cada lado gestiona sus rutas, existe solo una conexión de peering por par, y no hay transitividad: una VPC A con peering a una VPC central no puede llegar a una tercera VPC mediante ese centro a menos que la tercera tenga peering separado. Las rutas de borde como internet gateways y NAT en una VPC con peering no se admiten por el enlace de peering. El peering aún encaja en un número pequeño de pares estables, como dos VPC de un mismo equipo con una necesidad directa de tráfico y sin requisito de gobernanza central.

El modo de fallo en el escenario es gobernanza a escala. Cuarenta VPC implican cientos de pares posibles, las tablas de rutas en cada VPC deben mantenerse a mano, y las sorpresas no transitivas aparecen durante incidentes. Ese es el punto en que un transit gateway justifica su coste y su complejidad de tablas de rutas. Una respuesta correcta de examen nombra los factores decisivos: número de VPC, necesidad de enrutamiento transitivo, requisito de segmentación, y quién es dueño de los cambios de rutas. Elegir peering para un entorno grande porque es más simple por enlace ignora el crecimiento cuadrático de enlaces y ediciones de rutas.

### PrivateLink para acceso privado a servicios desde muchas redes

PrivateLink expone un servicio tras un servicio de endpoint de VPC respaldado por interfaces de red elásticas en subredes del proveedor, y los consumidores crean VPC endpoints de interfaz en sus propias VPC dirigidos a ese servicio. El tráfico permanece en el backbone de AWS entre consumidor y proveedor sin atravesar internet, direcciones IP públicas ni rutas NAT. El mismo mecanismo sirve servicios de AWS y servicios de terceros, incluido un servicio compartido de contabilidad o una aplicación interna basada en balanceador que un proveedor SaaS antepone mediante PrivateLink. Las políticas de endpoint y los security groups en las interfaces del endpoint controlan qué principales y puertos pueden conectar.

PrivateLink resuelve el acceso proveedor consumidor, que es una forma distinta del enrutamiento central. Con PrivateLink, cada VPC consumidora crea su propio endpoint, el proveedor no enruta redes consumidoras, y los nombres DNS se resuelven a direcciones de endpoint en la VPC consumidora. Esto encaja en acceso SaaS, servicios internos compartidos ofrecidos a muchas VPC, y acceso regulado donde el tráfico nunca debe atravesar internet. Los gateway endpoints para Amazon S3 y DynamoDB son el mecanismo hermano más simple: una entrada de tabla de rutas envía el tráfico del servicio por el gateway endpoint dentro de la red de AWS, sin interfaces de red de endpoint ni el patrón de coste horario de endpoint de los endpoints de interfaz. Confundir gateway endpoints con interface endpoints, o cualquiera de ambos con enrutamiento transit, es una trampa estándar de examen.

## Cómo funciona en la práctica

Adjunte VPC spoke a un transit gateway de la cuenta de red con tablas de rutas segmentadas, y publique el servicio compartido de base de datos mediante PrivateLink para VPC consumidoras que no deben enrutar al centro. El bloque de comandos crea el adjunto VPC del transit gateway.

```bash
aws ec2 create-transit-gateway-vpc-attachment \
  --transit-gateway-id tgw-0123456789abcdef0 \
  --vpc-id vpc-0123456789abcdef0 \
  --subnet-ids subnet-111aaa,subnet-222bbb \
  --options ApplianceModeSupport=disable
```

Paso 1: cree el transit gateway en la cuenta de red y compártalo con cuentas de carga mediante Resource Access Manager. Decida primero la segmentación de tablas de rutas: tablas para producción, no producción y servicios compartidos, con asociaciones por adjunto y propagación solo donde el diseño pretende alcanzabilidad.

Paso 2: adjunte cada VPC spoke en al menos una subred por zona que sirve, ajuste el modo appliance deliberadamente donde la inspección exige enrutamiento simétrico, y añada las rutas spoke al transit gateway en cada tabla de rutas de VPC con los prefijos más específicos primero.

Paso 3: sustituya la malla manual de peering. Conserve una conexión de peering solo para una necesidad documentada de par directo, y retire rutas de peering obsoletas para que rutas viejas no puedan eludir la segmentación central.

Paso 4: publique el servicio compartido de base de datos como servicio de endpoint. Cree endpoints de interfaz en VPC consumidoras con políticas de endpoint limitadas a las cuentas consumidoras, y verifique desde una instancia consumidora que el servicio se resuelve en privado sin ninguna ruta a internet involucrada.

### Comparación

| Mecanismo | Topología | Elíjalo cuando |
| --- | --- | --- |
| Peering de VPC | Par directo, sin transitividad | Pocos pares estables de VPC con una necesidad directa |
| Transit Gateway | Centro y spokes con tablas de rutas | Muchas VPC necesitan enrutamiento transitivo segmentado |
| Endpoint de interfaz PrivateLink | Servicio del proveedor a muchas VPC consumidoras | Acceso privado SaaS o a servicio compartido sin enrutamiento |
| Gateway endpoint para S3 y DynamoDB | Entrada de tabla de rutas a dos servicios de AWS | El tráfico a S3 o DynamoDB debe permanecer fuera de rutas de internet |
| Adjunto Direct Connect o VPN | Redes locales se unen al centro | Sitios híbridos necesitan enrutamiento central como las VPC |

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Suponer que el peering es transitivo y enrutar tráfico spoke a spoke mediante una VPC central con peering.
- Colocar cada adjunto en una sola tabla de rutas por defecto del transit gateway, lo que conecta todo con todo.
- Construir endpoints de interfaz donde un gateway endpoint para S3 satisfaría el requisito con una entrada de ruta.
- Compartir un transit gateway sin segmentación de rutas entre cuentas de producción y no producción.
- Olvidar una subred por zona en un adjunto de transit gateway, lo que rompe la alcanzabilidad local por zona.

## Enfoque del examen

- Use Transit Gateway donde muchas VPC necesitan enrutamiento transitivo con segmentación central.
- Reserve el peering para un número pequeño de pares directos e indique su límite no transitivo.
- Use PrivateLink para ofrecer un servicio en privado a muchas VPC consumidoras sin enrutamiento central.
- Use gateway endpoints para el tráfico de servicios de S3 y DynamoDB dentro de tablas de rutas de VPC.
- Diseñe las tablas de rutas del transit gateway como la política de red, no como un añadido posterior.

## Resumen

- Transit Gateway es un router central con tablas de rutas segmentadas.
- El peering conecta solo pares y nunca enruta de forma transitiva.
- PrivateLink ofrece acceso privado proveedor consumidor mediante endpoints.
- Los gateway endpoints sirven S3 y DynamoDB mediante tablas de rutas.
- El diseño de tablas de rutas decide quién puede llegar a quién en una red central.
