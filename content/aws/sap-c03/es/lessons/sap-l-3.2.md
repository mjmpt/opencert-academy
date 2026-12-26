---
id: sap-l-3.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.2
lang: es
title: 'Optimización de costes de transferencia de datos y de red: rutas de egress, NAT y endpoints'
summary: La ruta decide el precio más que el volumen por sí solo. Los gateway endpoints mantienen el tráfico a S3 fuera de rutas NAT e internet.
  NAT cobra por hora más por GB procesado. CloudFront convierte el egress repetido en aciertos de caché en el borde. Los flujos entre zonas y
  entre Regions llevan sus propios medidores de transferencia.
origin: ai-draft
sources:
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
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
  title: What is Amazon CloudFront (AWS)
  checked: 2026-12-10
  expect:
  - cloudfront
- url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
  title: What is AWS Global Accelerator (AWS)
  checked: 2026-12-10
  expect:
  - global accelerator
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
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
Una carga mueve 60 TB al mes desde S3 hacia clientes, los servidores web en subredes privadas descargan parches mediante NAT gateways, y finanzas ve cargos separados por transferencia regional, procesamiento NAT y egress a internet que nadie puede explicar. Un diseño bienintencionado enrutó todo el tráfico a S3 mediante NAT gateways en cada zona. Usted necesita un diseño de rutas de datos que envíe cada flujo por su ruta correcta más barata.
:::

## Lo que necesita saber

### Dónde surgen realmente los cargos por transferencia

Los cargos de AWS difieren por ruta. La transferencia de datos saliente a internet lleva precios de egress, y CloudFront puede reducir tanto el coste de egress del origen como la latencia para contenido distribuible. Las transferencias entre instancias EC2 en Availability Zones distintas en la misma Region llevan cargos entre zonas, así que niveles comunicativos divididos entre zonas pagan por tráfico que cruza zonas. La transferencia entre Regions lleva precios de egress regional por GB, así que la replicación y las copias de seguridad se cobran por distancia y volumen. El tráfico hacia servicios de AWS mediante VPC endpoints en la red de AWS evita rutas de egress a internet, y los gateway endpoints para S3 y DynamoDB no llevan cargo horario de endpoint dentro del modelo de tabla de rutas. La conectividad privada mediante NAT y Direct Connect cambia el tratamiento de egress para rutas híbridas en formas que el examen evalúa cuidadosamente.

El error del escenario es ignorancia de ruta: el tráfico a S3 desde subredes privadas enrutado mediante NAT gateways paga cargos horarios y de procesamiento NAT más un posible tratamiento de egress a internet, mientras un gateway VPC endpoint para S3 en la tabla de rutas mantiene ese tráfico en la red de AWS sin atravesar NAT. Los endpoints de interfaz cuestan por hora más procesamiento por GB, así que se justifican por necesidades de privacidad y política en lugar de como ahorro general para servicios que tienen gateway endpoints. Las respuestas de coste deben nombrar la ruta de cada flujo: origen, destino, entrada de tabla de rutas, gateway o endpoint atravesado, y medidor aplicado.

La calidad del inventario de flujos decide si los rediseños de transferencia se sostienen. VPC Flow Logs muestrea conversaciones de red y puede consultarse por subred, NAT gateway y destino, mientras los informes de coste valoran las rutas resultantes por medidor, y unir ambas vistas distingue rutas accidentales caras del volumen legítimo de egress. Los logs de acceso a servidores de S3 y los informes de distribución de CloudFront completan el cuadro para rutas de servicio de objetos, mostrando tasas de acierto de caché que explican si el egress cayó porque el contenido se movió al borde o porque cayó la demanda. El análisis estacional evita que un mes tranquilo valide un rediseño que un mes de pico castigará, así que los cambios de ruta se miden en un ciclo representativo de tráfico incluido el lote de fin de mes. Las llamadas comunicativas entre zonas merecen atención particular porque rara vez aparecen como una partida nombrada que la ingeniería reconozca, pero se acumulan dentro de cargos de transferencia entre zonas proporcionales a volumen de llamadas y carga útil. Los cambios de ubicación que colocan niveles por zona, o agrupan llamadas para reducir viajes de ida y vuelta, atacan ese medidor directamente. El hábito profesional es una revisión trimestral de flujos donde las principales rutas de transferencia por coste se nombran, se valoran y se justifican por requisito o se rediseñan, con alarmas sobre los medidores que se mueven primero cuando las rutas regresan.

### NAT gateways y arquitectura de egress

Los NAT gateways dan a subredes privadas acceso saliente a internet para parcheo, repositorios de paquetes y API de terceros. Cobran por hora por gateway y por GB procesado, así que colocar un NAT gateway por zona habilita disponibilidad con coste predecible, mientras un solo NAT gateway compartido ahorra coste horario y añade un punto de fallo más cargos entre zonas. Los diseños centralizados de egress que fuerzan todas las zonas y cuentas mediante NAT en una VPC central simplifican inspección y política, pero concentran cargos de procesamiento y pueden hacer horquilla al tráfico de forma cara. El examen espera que las personas candidatas sopesen necesidades de inspección frente a coste de procesamiento y acoplamiento de fallo en lugar de centralizar por defecto.

Reducir el volumen procesado por NAT es a menudo mayor que optimizar el conteo horario. Las descargas de imágenes de contenedor, las actualizaciones de SO y las llamadas a API de terceros desde subredes privadas procesan todas mediante NAT. Cree espejos de repositorios dentro de la VPC, cachee descargas de paquetes, y use VPC endpoints para servicios de AWS para reducir el tráfico NAT. El egress a internet para descargas de clientes pertenece a CloudFront o a niveles públicos diseñados para ello, no empujado por accidente mediante rutas NAT privadas. Los egress only gateways IPv6 evitan cargos de procesamiento NAT para flujos salientes IPv6 en diseños de doble pila. Cada reducción es una decisión de ruta y ubicación visible en flow logs e informes de coste.

### Distribución de contenido y ubicación regional para coste de transferencia

Amazon CloudFront cachea contenido en ubicaciones de borde cerca de usuarias, las descargas al origen caen bruscamente, y el egress del origen desde S3 hacia CloudFront dentro del tratamiento de precios de AWS puede ser más barato que el egress directo a internet a cada cliente. Las respuestas dinámicas aún llegan al origen, así que CloudFront ayuda más en activos cacheables, multimedia y descargas de software. AWS Global Accelerator dirige el tráfico al backbone de AWS hacia endpoints elegidos, lo que mejora la latencia y puede cambiar rutas de transferencia, aunque es principalmente un mecanismo de rendimiento y disponibilidad en lugar de una herramienta pura de descuento de egress. Colocar cómputo y almacenamiento en la misma Region que usuarias y datos elimina la transferencia entre Regions de rutas calientes.

El diseño de replicación sigue la misma contabilidad. La replicación entre Regions para durabilidad y recuperación ante desastres paga egress sobre volumen replicado y almacenamiento en el destino, lo que es correcto cuando los objetivos de recuperación lo exigen y desperdiciador cuando una restauración de copia satisface el objetivo con menor coste recurrente. DataSync sobre Direct Connect trata la transferencia híbrida de forma distinta a la transferencia por internet, así que el diseño de movimiento híbrido masivo incluye la elección del enlace. La respuesta profesional de transferencia inventaría flujos, valora cada ruta, y rediseña primero las rutas accidentales caras: atravesar NAT para tráfico a servicios de AWS, la locuacidad entre zonas, descargas públicas sin caché y volúmenes de replicación más allá del requisito de recuperación.

## Cómo funciona en la práctica

Corrija primero las tablas de rutas: gateway endpoints para S3 y DynamoDB, NAT zonal solo para egress verdadero a internet, y CloudFront para descargas de clientes. El bloque de comandos crea un gateway VPC endpoint para S3.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Gateway --service-name com.amazonaws.us-east-1.s3 --route-table-ids rtb-0123456789abcdef0 --region us-east-1
```

Paso 1: inventaríe flujos desde VPC Flow Logs e informes de coste por ruta: acceso a S3 desde subredes privadas, descargas de parches mediante NAT, descargas de clientes desde S3, llamadas entre niveles entre zonas, y replicación entre Regions. Valore cada ruta desde los medidores de la factura.

Paso 2: añada gateway endpoints para S3 y DynamoDB a tablas de rutas privadas y retire la ruta NAT que aún captura ese tráfico. Confirme que el acceso a S3 desde una instancia privada funciona con la ruta NAT retirada en una subred de prueba.

Paso 3: coloque descargas de cara al cliente tras CloudFront con S3 como origen y políticas de caché ajustadas a la mutabilidad de activos. Mantenga directas las rutas dinámicas de API y mida el egress de origen antes y después.

Paso 4: mantenga un NAT gateway por zona para egress verdadero, reduzca el volumen NAT con un espejo interno de paquetes, y alarme sobre GB procesados por NAT y sobre transferencia entre zonas para que las regresiones de ruta afloren en la factura en días.

### Comparación

| Flujo | Ruta accidental cara | Ruta consciente del coste |
| --- | --- | --- |
| Subred privada a S3 | Mediante procesamiento de NAT gateway | Gateway VPC endpoint en la tabla de rutas |
| Descargas de multimedia por clientes | Egress directo a internet desde S3 por solicitud | Caché de borde de CloudFront con origen S3 |
| Parcheo de servidores privados | Descargas completas repetidas mediante NAT | Espejo interno y ventanas programadas de actualización |
| Niveles comunicativos entre zonas | Transferencia entre zonas en cada llamada | Colocación local por zona o niveles consolidados |
| Copias de seguridad entre Regions | Replicación completa continua por defecto | Copias ajustadas a objetivos de recuperación |

:::predict Las instancias privadas obtienen repetidamente los mismos objetos de S3 mediante una gateway de NAT, y las descargas de archivos estáticos por los clientes generan transferencia repetida desde el origen. ¿Qué dos cambios de ruta responden a estas pruebas?
Dirija el acceso privado a S3 mediante un punto de enlace de gateway VPC de S3 para que esas solicitudes eviten la ruta de NAT. Coloque las descargas de clientes que se pueden almacenar en caché detrás de CloudFront con S3 como origen, y luego revise la tasa de aciertos de caché y los cargos de transferencia para confirmar el diseño.
:::

```oca-lab
{
  "id": "sap-l-3.2-branch",
  "type": "branch",
  "title": "Rastrear la ruta privada a S3",
  "prompt": "Revise las pruebas en cada punto de decisión y elija la acción que corresponda.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una subred privada obtiene objetos de S3 mediante NAT y la factura muestra muchos bytes procesados. ¿Qué diseño de ruta debería evaluar el arquitecto?",
      "choices": [
        {
          "label": "Use un endpoint de gateway de VPC de S3 en la tabla de rutas correspondiente y verifique la ruta de la aplicación y el volumen de NAT.",
          "verdict": "best",
          "outcome": "Las solicitudes de S3 pueden usar el endpoint de gateway en vez de la ruta de NAT, lo que responde a los bytes procesados medidos.",
          "explain": "Compruebe la asociación con la tabla de rutas y compare los bytes procesados por NAT después del cambio, confirmando que la aplicación siga leyendo sus objetos.",
          "next": "second"
        },
        {
          "label": "Añada capacidad a NAT para que el mismo tráfico de S3 continúe usando la ruta de salida pública.",
          "verdict": "avoid",
          "outcome": "Más capacidad de NAT mantiene las solicitudes de S3 en la misma ruta facturable.",
          "explain": "El problema es el tráfico repetido de S3 a través de NAT; añadir capacidad no elimina esa ruta ni sus cargos de procesamiento."
        }
      ]
    },
    "second": {
      "prompt": "Las descargas estáticas se sirven repetidamente desde S3 a clientes en varias ubicaciones. ¿Qué cambio de distribución debería medir el equipo?",
      "choices": [
        {
          "label": "Seguir sirviendo los archivos estáticos directamente desde S3 y esperar a que aumente más la transferencia desde el origen antes de cambiar la ruta de distribución.",
          "verdict": "avoid",
          "outcome": "Las descargas repetidas de clientes seguirían llegando al origen sin probar una ruta de caché.",
          "explain": "Para contenido servido repetidamente en varias ubicaciones, mida si el almacenamiento en caché en el borde reduce la transferencia desde el origen y mejora la entrega."
        },
        {
          "label": "Use CloudFront con S3 como origen y compruebe los aciertos de caché y la transferencia desde el origen después del despliegue.",
          "verdict": "best",
          "outcome": "El despliegue permite probar si los aciertos de caché en el borde reducen la transferencia repetida desde el origen S3.",
          "explain": "Compare la tasa de aciertos de caché y los bytes del origen para el contenido estático después de un despliegue acotado."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Enrutar tráfico a S3 mediante NAT gateways porque la ruta por defecto de la subred privada apunta allí.
- Crear endpoints de interfaz para S3 y DynamoDB donde los gateway endpoints bastan.
- Centralizar NAT para inspección sin valorar la concentración de procesamiento.
- Servir descargas cacheables directo desde el origen a clientes distantes en cada solicitud.
- Replicar continuamente entre Regions cuando copias programadas satisfacen el objetivo de recuperación.
:::

:::exam-lens Enfoque del examen
- Inventaríe cada flujo por ruta y medidor antes de rediseñar rutas.
- Use gateway endpoints para tráfico a S3 y DynamoDB desde subredes privadas.
- Use CloudFront para recortar el egress de origen en contenido distribuible.
- Mantenga NAT zonal para egress verdadero y reduzca su volumen procesado.
- Ajuste el volumen de replicación a objetivos de recuperación en lugar de máximos por defecto.
:::

## Resumen

- La ruta decide el precio más que el volumen por sí solo.
- Los gateway endpoints mantienen el tráfico a S3 fuera de rutas NAT e internet.
- NAT cobra por hora más por GB procesado.
- CloudFront convierte el egress repetido en aciertos de caché en el borde.
- Los flujos entre zonas y entre Regions llevan sus propios medidores de transferencia.
