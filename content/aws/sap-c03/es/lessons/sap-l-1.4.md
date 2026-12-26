---
id: sap-l-1.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.4
lang: es
title: 'Diseño de arquitectura de red VPC: CIDR, subredes y enrutamiento'
summary: Una subred es pública solo cuando su tabla de rutas llega a un internet gateway. La asignación CIDR repetible por zona evita fallos de
  crecimiento y solape. Los NAT gateways son zonales, así que los niveles privados necesitan uno por zona usada. Los niveles de datos pertenecen
  a rutas sin ninguna vía a internet. Las tablas de rutas, no los nombres, deciden adónde va realmente el tráfico.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
  title: What is Amazon VPC (AWS)
  checked: 2026-12-10
  expect:
  - virtual private cloud
  - amazon vpc
- url: https://docs.aws.amazon.com/vpc/latest/userguide/configure-subnets.html
  title: Configure subnets (Amazon VPC)
  checked: 2026-12-10
  expect:
  - subnet
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
  title: NAT gateways (Amazon VPC)
  checked: 2026-12-10
  expect:
  - nat gateway
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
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
Una empresa lanza su primera VPC de producción con una subred grande en una Availability Zone. Una base de datos se ubica en la misma subred que los servidores web, una persona administradora abre SSH al mundo para llegar a una instancia, y una ejecución fallida posterior muestra que la base de datos nunca fue alcanzable desde el siguiente nivel. Usted necesita un diseño de VPC con espacio de direcciones planificado, subredes separadas por nivel y zona, y enrutamiento que exprese las rutas de tráfico previstas.
:::

## Lo que necesita saber

### Planificación de direcciones antes de construir nada

Un bloque CIDR de VPC define el rango IPv4 privado de la red virtual. Los diseños profesionales asignan un CIDR que deje espacio para crecer, como un /16 para una VPC de producción, y luego dividen rangos por Availability Zone y por nivel para que las subredes futuras nunca obliguen a renumerar. Dividir por zona mantiene el patrón repetible: cada zona recibe los mismos rangos por nivel, lo que vuelve uniformes plantillas y tablas de rutas. Si se planea conectividad híbrida o peering, los rangos elegidos no deben solapar rangos locales ni otras VPC, porque los CIDR solapados no pueden enrutarse entre sí. IPv6 puede asignarse junto a IPv4, y las decisiones de doble pila afectan security groups, listeners del balanceador y DNS, así que pertenecen al plan de direcciones y no a un interruptor posterior.

El tamaño de subred equilibra direcciones utilizables frente a desperdicio y crecimiento futuro. Una subred debe residir en una Availability Zone, y AWS reserva varias direcciones en cada subred para funciones de red, así que subredes muy pequeñas alojan menos hosts utilizables de lo que sugiere el cálculo CIDR. Pública y privada son propiedades del enrutamiento, no de la etiqueta de la subred: una subred pública enruta a un internet gateway, una privada no. El examen evalúa repetidamente este punto con una subred que tiene IP pública asignada a instancias pero sin ruta a un internet gateway. Los nombres deben seguir la verdad del enrutamiento, porque el personal operador confía en los nombres durante incidentes.

### Subredes por niveles entre Availability Zones

Un patrón estándar de tres niveles coloca un nivel público para balanceadores de carga y NAT gateways, un nivel de aplicación privado para servidores, y un nivel de datos privado para bases de datos, repetido en al menos dos Availability Zones. El balanceador de carga se ubica en subredes públicas para que clientes de internet puedan alcanzarlo. Las instancias de aplicación se ubican en subredes privadas sin ruta directa a internet, y llegan a internet en salida mediante NAT gateways colocados en subredes públicas. Las bases de datos se ubican en el nivel de datos sin ninguna ruta a internet, alcanzables solo desde el security group del nivel de aplicación. La colocación Multi AZ de cada nivel da al diseño su tolerancia al fallo de zona.

Las tablas de rutas son la aplicación de ese patrón. Cada subred se asocia a una tabla de rutas, la ruta local cubre el tráfico dentro de la VPC, y rutas adicionales envían el tráfico con destino a internet al internet gateway o a un NAT gateway en la misma zona. Las bases de datos y servidores de aplicación en la misma zona deben usar el NAT gateway de su propia zona, porque en caso contrario un fallo de zona obliga a tráfico entre zonas mediante un NAT superviviente y añade latencia y acoplamiento de fallo. Los servicios administrados deciden parte de la ubicación: un grupo de subredes de base de datos RDS selecciona subredes entre zonas, y un balanceador de carga exige al menos una subred por zona que sirve. La tarea de diseño consiste en dar a esos constructos administrados subredes correctas entre las que elegir.

### Gateways y las rutas que crean

Un internet gateway se adjunta a la VPC y sirve subredes públicas, permitiendo que instancias con direcciones públicas se comuniquen con internet en ambas direcciones. Un NAT gateway sirve subredes privadas con acceso a internet solo en salida para parcheo y descargas de paquetes, traduciendo direcciones para que las respuestas regresen sin exponer la instancia en entrada. Los NAT gateways son recursos zonales con una elastic IP, así que alta disponibilidad significa uno por zona en uso. Los egress only internet gateways sirven subredes privadas solo IPv6 con conexiones en salida. Los virtual private gateways y transit gateways adjuntan rutas híbridas y entre VPC, tratadas en lecciones posteriores, mientras los VPC endpoints ofrecen rutas privadas a servicios de AWS sin atravesar ningún gateway.

El fallo y el coste siguen al diseño de gateways. Un único NAT gateway compartido por todas las zonas ahorra coste horario y crea un único punto de fallo más cargos por transferencia entre zonas. Un único internet gateway es un constructo a nivel de VPC y no es un punto de fallo de zona de la misma manera. Los errores de tablas de rutas son silenciosos: una ruta ausente produce tiempos agotados sin mensaje de error, así que los diseños deben verificarse con inspección de tablas de rutas y flow logs en lugar de suponerse por los nombres. El examen espera que las personas candidatas rastreen un paquete desde una subred privada mediante su tabla de rutas hasta su destino y detecten una ruta que apunta a un gateway en la zona equivocada o a un destino eliminado.

## Cómo funciona en la práctica

Construya el patrón de VPC zona por zona. El bloque de comandos crea la VPC, una subred pública y una privada, la adjunción del internet gateway, y la asociación de tabla de rutas pública.

```bash
aws ec2 create-vpc --cidr-block 10.40.0.0/16 --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.1.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-subnet --vpc-id vpc-0123456789abcdef0 --cidr-block 10.40.11.0/24 --availability-zone us-east-1a --region us-east-1
aws ec2 create-internet-gateway --region us-east-1
aws ec2 attach-internet-gateway --vpc-id vpc-0123456789abcdef0 --internet-gateway-id igw-0123456789abcdef0 --region us-east-1
```

Paso 1: reserve un /16 para producción y divida un bloque estilo /20 por zona con rangos por nivel dentro, dejando rangos libres para niveles futuros. Registre el plan donde cada cambio de red lo referencia, porque las solicitudes de subredes improvisadas son el origen de los solapes.

Paso 2: cree subredes públicas, de aplicación y de datos en dos zonas siguiendo el plan dividido. Cree una tabla de rutas por nivel y zona. Las tablas públicas enrutan 0.0.0.0/0 al internet gateway. Las tablas privadas enrutan 0.0.0.0/0 al NAT gateway de su propia zona. El nivel de datos no tiene ruta por defecto.

Paso 3: coloque NAT gateways en la subred pública de cada zona, coloque el balanceador de carga entre las subredes públicas, instancias de aplicación entre las subredes de aplicación, y el grupo de subredes de base de datos entre las subredes de datos. Retire cualquier ruta directa a internet de los niveles de aplicación y datos.

Paso 4: verifique rastreando. Desde una instancia de aplicación, confirme que la salida a internet funciona mediante el NAT de su zona, que el inicio en entrada falla, y que la base de datos es alcanzable en su puerto solo desde el security group de aplicación. Active VPC Flow Logs durante la verificación para que la evidencia sea un registro, no un recuerdo.

### Comparación

| Tipo de subred | Ruta por defecto | Ocupantes típicos |
| --- | --- | --- |
| Pública | 0.0.0.0/0 al internet gateway | Balanceadores de carga, NAT gateways, bastion hosts |
| Aplicación privada | 0.0.0.0/0 al NAT gateway en la misma zona | Servidores de aplicación y trabajadores |
| Datos privada | Sin ruta por defecto | Bases de datos, cachés y almacenes de datos |
| Pública solo por nombre | Sin ruta a internet gateway | Un error de diseño: las instancias no tienen ruta a internet |
| Aislada | Sin ruta a internet ni NAT | Niveles de datos sensibles con acceso solo mediante endpoints |

### Revisión guiada: rastrea la ruta y el permiso como controles separados

El incidente combina un defecto de topología con un defecto de control de acceso. Una base de datos en la misma subred que los servidores web carece de un límite claro entre capas, y una regla SSH pública expone una vía administrativa aunque se pretendiera que la instancia fuera privada. Rediseña primero el plan de direcciones, reserva rangos que no se solapen para cada capa y zona de disponibilidad, y registra la asignación para evitar solapamientos accidentales en el futuro. Asigna tablas de rutas distintas a las subredes públicas del balanceador, las subredes privadas de aplicaciones y las subredes aisladas de datos. Una capa de aplicaciones privada puede usar una puerta de enlace NAT en la misma zona para las actualizaciones salientes necesarias sin aceptar nuevas conexiones entrantes desde Internet; una subred de datos no necesita una ruta predeterminada. Por separado, usa referencias a grupos de seguridad para que el puerto de la base de datos acepte tráfico solo del grupo de aplicaciones. Sigue las rutas previstas desde cada capa y verifica tanto los flujos permitidos como los denegados. Una ruta puede hacer que un destino sea accesible, pero no sustituye una regla de grupo de seguridad; de igual modo, un grupo de seguridad restrictivo no puede crear una ruta inexistente. Documenta ambos controles y sus evidencias en el registro del cambio.

:::predict La primera VPC tiene una subred en una sola zona de disponibilidad, la base de datos comparte esa subred con los servidores web y SSH está abierto desde 0.0.0.0/0. ¿Qué debe establecer el diseño de reemplazo?
Planifica rangos de capas que no se solapen en al menos dos zonas de disponibilidad, coloca el balanceador en subredes públicas, las aplicaciones en subredes privadas y los datos en subredes aisladas. Limita el tráfico entrante a la base de datos al grupo de seguridad de aplicaciones y elimina el acceso SSH público; verifica por separado las rutas y el comportamiento de los grupos de seguridad.
:::

```oca-lab
{
  "id": "sap-c03-tiered-vpc-route-review",
  "type": "branch",
  "title": "Repara las capas de la VPC de producción y verifica sus rutas",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Una VPC de producción tiene una sola subred, la base de datos está junto a los servidores web y SSH está abierto al mundo. ¿Cuál es el primer plan de cambio?",
      "choices": [
        {
          "label": "Traslada la base de datos a una subred nueva en la misma zona y deja implícito el plan de direcciones existente.",
          "verdict": "avoid",
          "outcome": "La base de datos queda algo más separada, pero siguen sin resolverse el diseño de una sola zona y los rangos no documentados.",
          "explain": "Un traslado parcial de subred no satisface la resiliencia multizona indicada ni evita solapamientos futuros. Registra la asignación de direcciones y el plan de capas antes del despliegue."
        },
        {
          "label": "Asigna rangos que no se solapen a las capas pública, de aplicaciones y de datos en varias zonas de disponibilidad, y luego asigna tablas de rutas por capa.",
          "verdict": "best",
          "outcome": "El cambio comienza con un diseño resiliente explícito y asigna a cada capa una política de rutas que se puede revisar.",
          "explain": "La planificación de direcciones y la separación por capas establecen la topología antes de trasladar rutas y cargas de trabajo. Las zonas separadas atienden el fallo de una sola zona del diseño actual.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Después de construir el diseño por capas, la aplicación debe acceder a la base de datos y debe fallar cualquier inicio de conexión directo desde Internet. ¿Qué evidencias deben cerrar el cambio?",
      "choices": [
        {
          "label": "Confirma que la base de datos no tenga una IP pública y declárala aislada sin revisar las rutas ni los grupos de seguridad.",
          "verdict": "avoid",
          "outcome": "La ausencia de una dirección pública por sí sola no demuestra que la base de datos sea inaccesible desde fuentes no previstas de la VPC.",
          "explain": "El ticket exige verificar una ruta exclusiva para la aplicación. Inspecciona las tablas de rutas y las reglas de entrada del grupo de seguridad de la base de datos; luego prueba los flujos permitidos y denegados."
        },
        {
          "label": "Rastrea las tablas de rutas y prueba la entrada a la base de datos desde el grupo de seguridad de aplicaciones; luego confirma que se denieguen los inicios de conexión públicos y el acceso directo a la base de datos.",
          "verdict": "best",
          "outcome": "La revisión demuestra la ruta prevista y los límites que deben seguir cerrados.",
          "explain": "Las tablas de rutas determinan las rutas, mientras que los grupos de seguridad controlan el tráfico permitido. Prueba ambos por separado para no confundir una ruta accesible con una autorización."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Nombrar pública una subred porque las instancias reciben IP públicas, mientras su tabla de rutas no tiene ruta a internet gateway.
- Compartir un NAT gateway entre zonas, lo que añade un punto de fallo y coste de transferencia entre zonas.
- Elegir rangos de subred diminutos sin espacio de crecimiento, lo que obliga a renumerar al expandirse los niveles.
- Colocar la base de datos en la subred de aplicación porque el acceso directo parece conveniente.
- Dividir CIDR que solapan rangos locales, lo que bloquea después el enrutamiento híbrido.
:::

:::exam-lens Enfoque del examen
- Planifique el espacio CIDR por zona y nivel antes de crear subredes, con espacio de crecimiento y sin solapes.
- Defina pública y privada por enrutamiento, y repita niveles en al menos dos Availability Zones.
- Dé a cada subred privada un NAT gateway en su propia zona para acceso en salida.
- Mantenga los niveles de datos sin rutas a internet y alcanzables solo desde el nivel de aplicación.
- Verifique diseños rastreando rutas y leyendo flow logs, no confiando en nombres de subred.
:::

## Resumen

- Una subred es pública solo cuando su tabla de rutas llega a un internet gateway.
- La asignación CIDR repetible por zona evita fallos de crecimiento y solape.
- Los NAT gateways son zonales, así que los niveles privados necesitan uno por zona usada.
- Los niveles de datos pertenecen a rutas sin ninguna vía a internet.
- Las tablas de rutas, no los nombres, deciden adónde va realmente el tráfico.
