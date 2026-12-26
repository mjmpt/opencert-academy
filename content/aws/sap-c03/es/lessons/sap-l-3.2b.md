---
id: sap-l-3.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.2
lang: es
title: 'Patrones de arquitectura de costes de red: egress centralizado, inspección y ubicación de endpoints'
summary: La centralización general cobra a cada flujo por una inspección que pocos necesitan. Los gateway endpoints son la ruta correcta y barata
  para S3 y DynamoDB. Los endpoints de interfaz cuestan por hora por zona más procesamiento. La clasificación de flujos es la habilidad central
  de arquitectura de costes de red. La atribución de costes prueba si las reglas de diseño sobrevivieron al contacto con el uso.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/tgw/how-transit-gateways-work.html
  title: How AWS Transit Gateway works (Amazon VPC)
  checked: 2026-12-10
  expect:
  - transit gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
  title: AWS PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - privatelink
- url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
  title: AWS WAF (AWS)
  checked: 2026-12-10
  expect:
  - aws waf
  - firewall manager
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un grupo regulado fuerza cada egress de VPC mediante un cortafuegos en una cuenta central. La latencia y el coste de procesamiento NAT suben, los equipos de desarrollo se quejan de que descargas aprobadas de paquetes atraviesan tres zonas, y una revisión posterior halla que el tráfico a S3 también hacía horquilla por la ruta de inspección. Usted necesita un diseño de costes de red que mantenga la inspección obligatoria donde la política la exige y deje de pagar peajes de tránsito por tráfico que debe permanecer local o en rutas de servicios de AWS.
:::

## Lo que necesita saber

### Compromisos del egress centralizado

La inspección centralizada con un centro transit gateway y cortafuegos o NAT en una VPC de servicios compartidos da un solo punto de política, registro consistente y auditoría más simple. Los costes son procesamiento de datos del transit gateway, cargos horarios y de procesamiento NAT concentrados en zonas que sirven muchos spokes, transferencia entre zonas cuando el tráfico spoke hace horquilla a una zona distante de inspección, y latencia por saltos añadidos y procesamiento de appliances. El modo appliance en adjuntos de transit gateway mantiene el tráfico de retorno por el mismo appliance con estado, lo que la corrección exige y la latencia paga. Estos costes escalan con el volumen, así que un diseño central barato para tráfico de plano de control puede volverse la partida de red más grande para tráfico de plano de datos.

La pregunta de diseño es qué flujos realmente requieren inspección central. El egress a internet desde cargas de producción, las rutas administrativas y las descargas no fiables normalmente sí. El tráfico a servicios de AWS mediante endpoints no necesita inspección de internet. El tráfico entre niveles intra VPC no necesita salir a un cortafuegos. La replicación entre destinos conocidos de AWS por el backbone sigue su propia política. Segmentar flujos por destino antes de enrutarlos es la habilidad de arquitectura de costes, y convierte una ruta central general en inspección dirigida con rutas locales preservadas para todo lo demás.

La arquitectura de inspección también interactúa con dominios de fallo en formas que las revisiones de coste pierden. Un clúster central de cortafuegos dimensionado para egress normal puede volverse el cuello de botella durante una evacuación de zona cuando las zonas supervivientes hacen horquilla de tráfico adicional mediante él, convirtiendo un evento de zona en un evento de capacidad de inspección. Dimensionar rutas de inspección para carga superviviente pertenece al mismo análisis de margen que la capacidad de cómputo. Los errores de diseño de tablas de rutas son el riesgo más silencioso, donde una ruta más específica envía tráfico de endpoint por el centro pese a la ruta prevista de endpoint, y la factura revela el error semanas después. La verificación continua mediante flow logs etiquetados por resultado de ruta, más alarmas de coste por VPC sobre procesamiento transit y NAT, captura regresiones de ruta mientras aún son defectos de configuración en lugar de hallazgos de auditoría. DNS añade una tercera capa, porque las reglas de resolver que envían nombres de servicios de AWS por DNS local pueden tanto filtrar consultas como eludir rutas de endpoint. El diseño maduro de costes de red verifica por tanto rutas empíricamente, alarma sobre medidores de ruta por VPC, y revisa la capacidad de inspección bajo escenarios supervivientes, tratando el plano de datos como un sistema gobernado en lugar de un diagrama estático.

### La ubicación de endpoints como diseño de coste y política

Los VPC endpoints de interfaz cobran por hora por endpoint por zona más procesamiento de datos por GB, así que colocarlos en cada zona de cada VPC por defecto añade un peaje fijo en todo el entorno. Los gateway endpoints para S3 y DynamoDB evitan ese patrón con entradas de tabla de rutas y son el valor por defecto correcto para esos dos servicios. Los servicios de endpoint PrivateLink para aplicaciones internas siguen la economía proveedor consumidor donde el proveedor financia las interfaces de red del endpoint. Las políticas de endpoint pueden restringir a qué principales y recursos puede llegar un endpoint dado, lo que es un beneficio de política que a veces justifica el coste del endpoint de interfaz para servicios sensibles como KMS, STS y rutas de control de S3.

La ubicación sigue la localidad del tráfico. Un endpoint de interfaz en una sola zona sirve en privado a instancias en esa zona, mientras clientes en otras zonas lo alcanzan entre zonas o mediante sus propios endpoints según el diseño de DNS y enrutamiento. Duplicar endpoints por zona compra localidad y tolerancia al fallo de zona a coste horario. Centralizar endpoints en una VPC de servicios compartidos alcanzada mediante un transit gateway reduce el conteo de endpoints y concentra cargos de procesamiento, con implicaciones de latencia y enrutamiento transitivo. El examen espera que las personas candidatas comparen peajes de endpoint frente a procesamiento NAT y egress a internet para los flujos reales, en lugar de colocar endpoints en todas partes o en ninguna por principio.

### Diseño de inspección que respeta clases de tráfico

Un patrón maduro clasifica el tráfico en clases con rutas distintas. El tráfico a servicios de AWS usa gateway endpoints o endpoints de interfaz dentro de la VPC y nunca toca NAT ni inspección por cortafuegos. El egress a internet desde producción usa NAT zonal con inspección central solo donde la clase de flujo lo exige, o endpoints de cortafuegos en cada zona donde la escala lo justifica. El tráfico este oeste entre niveles permanece dentro de los security groups de la VPC. El tráfico administrativo va por rutas de salto inspeccionadas. El tráfico híbrido usa adjuntos Direct Connect o VPN al transit gateway con tablas de rutas que segmentan cada clase.

Cloud WAN y la inspección basada en Gateway Load Balancer insertan appliances en rutas definidas, lo que ayuda cuando las funciones de inspección de terceros son obligatorias. Las reglas de cortafuegos DNS de Route 53 Resolver pueden bloquear dominios maliciosos conocidos antes de intentos de conexión, reduciendo intentos de egress barato. La observabilidad de costes verifica el diseño: GB procesados por NAT por subred, procesamiento del transit gateway, procesamiento de endpoints y volúmenes entre zonas se etiquetan o atribuyen cada uno para que las regresiones sean visibles por VPC. La respuesta profesional equilibra un requisito obligatorio de inspección frente a la clasificación de flujos, y prueba con datos de coste que solo los flujos que la política valora pagan el peaje de tránsito.

## Cómo funciona en la práctica

Clasifique flujos, mantenga el tráfico a servicios de AWS en endpoints, e inspeccione solo las clases de egress que la política exige. El bloque de comandos crea un endpoint de interfaz para un servicio sensible con una forma restrictiva de política.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Interface --service-name com.amazonaws.us-east-1.kms --subnet-ids subnet-111aaa,subnet-222bbb --security-group-ids sg-0123456789abcdef0 --region us-east-1
```

Paso 1: clasifique flujos por clase de destino: servicios de AWS, egress a internet, niveles intra VPC, sitios híbridos, rutas administrativas. Para cada clase registre la inspección requerida, la ruta permitida y el medidor que se cobrará.

Paso 2: mueva el tráfico a servicios de AWS a gateway endpoints para S3 y DynamoDB en todas partes, y a endpoints de interfaz solo para servicios cuya política o privacidad los exige, colocados por zona donde la latencia lo demanda.

Paso 3: mantenga NAT zonal para egress a internet, enrute el egress de producción por la ruta de inspección que exige el regulador, y retire el tráfico a S3 y DynamoDB de esa ruta por completo. Confirme con flow logs que las llamadas a S3 desde subredes privadas ya no golpean el NAT ni el cortafuegos.

Paso 4: instrumente GB procesados por NAT, procesamiento transit y procesamiento de endpoints por VPC con etiquetas de coste, alarme ante crecimiento, y revise la ruta central trimestralmente cuando clases de tráfico cambien con servicios nuevos.

### Comparación

| Clase de tráfico | Ruta recomendada | Razón de coste |
| --- | --- | --- |
| S3 y DynamoDB desde subredes privadas | Gateway VPC endpoint | Sin peaje horario de endpoint y sin procesamiento NAT |
| Rutas sensibles de control de servicios AWS | Endpoint de interfaz con política | Privacidad y política justifican hora más procesamiento |
| Egress de producción a internet | NAT zonal, inspeccionado donde se requiere | Paga procesamiento solo en la clase de egress |
| Tráfico este oeste entre niveles | Dentro de security groups de la VPC | Sin peaje de tránsito ni inspección |
| Replicación híbrida por línea arrendada | Adjunto Direct Connect | El tratamiento de transferencia difiere del egress a internet |

:::predict Una VPC central de inspección gestiona la mayor parte del tráfico saliente, pero la factura muestra mucho procesamiento de NAT y accesos repetidos a S3 desde cargas de trabajo privadas. ¿Qué debería evaluar primero el equipo de red?
Separe la salida a Internet necesaria del tráfico a servicios, cuantifique cada flujo y su ruta, y evalúe endpoints de gateway para S3 cuando corresponda. Mantenga la inspección para los flujos que la necesiten y compare la ruta de datos revisada y el volumen de procesamiento medido antes de cambiar el enrutamiento compartido.
:::

:::warning Errores comunes
- Forzar todo el tráfico, incluidas llamadas a servicios de AWS, por inspección central.
- Colocar endpoints de interfaz en cada zona de cada VPC sin una necesidad de flujo.
- Ahorrar coste horario NAT con un gateway compartido y pagar más en transferencia entre zonas.
- Inspeccionar tráfico a S3 mediante cortafuegos que añaden latencia y coste de procesamiento.
- Centralizar egress sin atribución de costes por VPC para probar qué flujo paga.
:::

:::exam-lens Enfoque del examen
- Clasifique flujos antes de elegir rutas e inspección.
- Mantenga el tráfico a servicios AWS en endpoints y fuera de rutas NAT.
- Pague peajes de endpoint de interfaz solo donde privacidad o política lo exigen.
- Inspeccione clases obligatorias de egress y deje en paz las clases locales.
- Atribuya procesamiento NAT, transit y de endpoints por VPC para revisión.
:::

## Resumen

- La centralización general cobra a cada flujo por una inspección que pocos necesitan.
- Los gateway endpoints son la ruta correcta y barata para S3 y DynamoDB.
- Los endpoints de interfaz cuestan por hora por zona más procesamiento.
- La clasificación de flujos es la habilidad central de arquitectura de costes de red.
- La atribución de costes prueba si las reglas de diseño sobrevivieron al contacto con el uso.
