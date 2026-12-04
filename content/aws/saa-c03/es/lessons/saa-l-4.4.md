---
id: saa-l-4.4
exam: saa-c03
lang: es
title: "Redes optimizadas en coste: puertas de enlace NAT, endpoints de VPC, transferencia de datos y CloudFront"
summary: "Cómo la transferencia de datos y los servicios de red impulsan el coste en AWS, y cómo reducirlo con endpoints de puerta de enlace e interfaz de VPC, el diseño de puertas de enlace NAT, la caché de CloudFront, mantener el tráfico en una AZ o Región, y la conexión híbrida adecuada."
---

## Escenario

Una empresa de análisis de datos ve una partida grande llamada "EC2-Other" en su factura. Cost Explorer muestra que la mayor parte es procesamiento de datos de puertas de enlace NAT y transferencia de datos. Las subredes privadas de tres zonas de disponibilidad envían terabytes de datos a S3 a través de puertas de enlace NAT cada día, los servidores de una AZ se comunican mucho con una base de datos de otra AZ, y los clientes descargan informes directamente desde un bucket de S3 en una sola Región. El arquitecto debe reducir los cargos de red sin exponer las instancias privadas a internet.

## Lo que necesita saber
### Dónde va el dinero de la red

- La **transferencia de datos hacia internet** se cobra por GB, con tramos.
- La **transferencia entre AZ** dentro de una Región se cobra en ambos sentidos para muchos servicios.
- La **transferencia entre Regiones** se cobra cuando los datos cruzan Regiones.
- La **puerta de enlace NAT** cobra una tarifa horaria por puerta de enlace más una tarifa **por GB procesado** por todo el tráfico que pasa por ella.
- Los **endpoints de interfaz de VPC** (PrivateLink) cobran por hora y por AZ, más por GB.
- La **VPN** y **Direct Connect** tienen tarifas por puerto o por conexión, más los cargos por transferencia de datos.
- La transferencia de datos **hacia** AWS desde internet es, en general, gratuita.

### Cómo reducir los costes

Los **endpoints de puerta de enlace de VPC** para **Amazon S3** y **DynamoDB** envían el tráfico de las subredes privadas directamente a estos servicios, sin puerta de enlace NAT, y **no tienen ningún cargo adicional**. A menudo es el ahorro individual más grande para cargas privadas con mucho volumen de datos.

Los **endpoints de interfaz** llegan de forma privada a muchos otros servicios de AWS. Cuestan dinero, pero pueden ser más baratos que el procesamiento NAT en volúmenes altos, y mejoran la seguridad.

**Diseño de las puertas de enlace NAT**: una puerta de enlace NAT por AZ evita los cargos entre AZ y da resiliencia por zona; enviar todas las AZ por una única puerta de enlace NAT ahorra las tarifas horarias, pero añade cargos entre AZ y un punto único de fallo. Elija según el volumen de tráfico y las necesidades de disponibilidad.

**Mantener el tráfico local**: coloca los componentes con mucha comunicación en la misma AZ cuando el diseño de disponibilidad lo permita, usa balanceo de carga consciente de las AZ, y evita las llamadas entre Regiones en las rutas críticas.

**Amazon CloudFront** almacena el contenido en ubicaciones de borde cercanas a los usuarios. La transferencia de datos desde los orígenes de AWS hacia CloudFront no tiene cargo, y el precio de la transferencia de salida de CloudFront suele ser menor que servir directamente desde S3 o EC2, mientras que la caché reduce la carga sobre el origen. Las **clases de precio de CloudFront** limitan las ubicaciones de borde que se usan para reducir el coste.

La **compresión** y los formatos eficientes reducen los bytes transferidos. **S3 Transfer Acceleration** acelera las subidas pero añade coste; úselo solo cuando haga falta.

**Conectividad híbrida**: Site-to-Site VPN es barata para empezar; **Direct Connect** tiene un precio de transferencia de salida por GB más bajo y un rendimiento constante para volúmenes grandes y estables.

### Comparación

| Ruta | Comportamiento del coste | Alternativa más barata |
|---|---|---|
| EC2 privada hacia S3 a través de NAT | Tarifa horaria de NAT + procesamiento por GB | Endpoint de puerta de enlace de S3 (sin cargo adicional) |
| EC2 privada hacia otras APIs de AWS a través de NAT | NAT por GB | Endpoints de interfaz para volúmenes altos |
| App en la AZ a hacia BD en la AZ b | Entre AZ por GB en ambos sentidos | Ubicación en la misma AZ para el tráfico de lectura cuando sea posible |
| Usuarios que descargan directamente de S3 | Transferencia de datos de salida a internet | CloudFront delante de S3 |
| Gran transferencia estable local por VPN | Tarifas de transferencia por internet | Direct Connect |

### Encontrar los cargos

Use **Cost Explorer** agrupando por tipo de uso (busca `NatGateway-Bytes`, `DataTransfer-Regional-Bytes`, `DataTransfer-Out-Bytes`), los **registros de flujo de VPC** para ver qué orígenes y destinos generan el tráfico, y el **Informe de costes y uso** para el detalle.

## Cómo funciona en la práctica

```text
1. Cost Explorer: agrupar "EC2-Other" por tipo de uso
   -> NatGateway-Bytes 62%, DataTransfer-Regional-Bytes 21%
2. Registros de flujo de VPC y análisis: la mayoría de los bytes de NAT van a las listas de prefijos de S3
3. Crear un endpoint de puerta de enlace de S3; añadir rutas a las tablas de rutas privadas
   -> el procesamiento NAT baja de forma notable; el tráfico de S3 ya no se factura por NAT
4. Mantener una puerta de enlace NAT por AZ para el tráfico restante a internet (resiliencia, sin tráfico entre AZ)
5. Servidores de informes con mucha lectura: mover el tráfico de lectura a un lector de Aurora en la misma AZ
6. Descargas de clientes: distribución de CloudFront con origen S3 (control de acceso de origen),
   compresión activada, clase de precio que cubra las regiones de los clientes
7. Volver a revisar los costes a los 30 días
```

Crear el endpoint de puerta de enlace de S3 con la CLI:

```text
aws ec2 create-vpc-endpoint --vpc-id vpc-0abc --service-name com.amazonaws.eu-west-1.s3 \
  --vpc-endpoint-type Gateway --route-table-ids rtb-0a1 rtb-0b2 rtb-0c3
```

Las políticas de endpoint pueden restringir a qué buckets se puede llegar, lo que también mejora la seguridad.

### Diseñar para el coste desde el principio

Los costes de red son más fáciles de evitar que de eliminar. En los diseños nuevos, añada por defecto endpoints de puerta de enlace para S3 y DynamoDB, decida pronto qué tráfico debe cruzar AZ por resiliencia y cuál puede quedarse local, ponga CloudFront delante del contenido público, y estime la transferencia de datos en la calculadora de precios de AWS junto con el cómputo y el almacenamiento. Etiquete las puertas de enlace NAT y los endpoints por equipo para que sus costes sean visibles.

### Balanceadores de carga y direcciones IP

Elastic Load Balancing cobra por hora más unidades de capacidad según el tráfico, las conexiones y las reglas. Agrupar muchas aplicaciones pequeñas detrás de un único Application Load Balancer con reglas por host o por ruta puede ser más barato que un balanceador por aplicación. Las direcciones IPv4 públicas también tienen un cargo por hora, incluidas las IP elásticas asociadas o sin uso, así que libera las que no use y considera IPv6 donde los clientes lo admitan.

### Revisar los costes de red con regularidad

Los cargos de red cambian a medida que cambian las aplicaciones. Añada una revisión mensual de los tipos de uso de transferencia de datos más importantes en Cost Explorer, y defina una alerta de AWS Budgets sobre los costes de puertas de enlace NAT y de transferencia de datos para detectar pronto un crecimiento repentino. Cuando un servicio nuevo empieza a enviar volúmenes grandes entre AZ, Regiones o hacia internet, la alerta provoca una revisión de diseño antes de que el coste se convierta en costumbre.

## Errores comunes

- **Enviar el tráfico de S3 y DynamoDB a través de puertas de enlace NAT** en lugar de usar endpoints de puerta de enlace gratuitos.
- **Una única puerta de enlace NAT para todas las AZ**, que crea cargos entre AZ y un punto único de fallo.
- **Ignorar la transferencia entre AZ** en servicios con mucha comunicación.
- **Servir descargas grandes directamente desde S3 o EC2** en lugar de hacerlo a través de CloudFront.
- **No usar los registros de flujo** para averiguar quién genera el tráfico.

## Enfoque del examen

- Identifique los principales impulsores del coste de red: salida a internet, entre AZ, entre Regiones y procesamiento NAT.
- Use endpoints de puerta de enlace para S3 y DynamoDB, y endpoints de interfaz para los demás servicios.
- Diseñe puertas de enlace NAT por AZ y mantenga local el tráfico con mucha comunicación.
- Use CloudFront y Direct Connect para reducir los costes de transferencia cuando proceda.

## Resumen

- Las puertas de enlace NAT cobran por GB procesado; evite enviar por ellas el tráfico de S3 y DynamoDB.
- Los endpoints de puerta de enlace para S3 y DynamoDB no tienen cargo adicional.
- La transferencia entre AZ y entre Regiones suma mucho; mantenga local las rutas críticas.
- CloudFront reduce el coste de salida y la carga sobre el origen.
- Use los tipos de uso de Cost Explorer y los registros de flujo para encontrar el tráfico.
