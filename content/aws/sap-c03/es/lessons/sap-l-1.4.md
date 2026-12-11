---
id: sap-l-1.4
exam: sap-c03
lang: es
title: "Diseño de arquitectura de red VPC: CIDR, subredes y enrutamiento"
summary: "['Una subred es pública solo cuando su tabla de rutas llega a un internet gateway.', 'La asignación CIDR repetible por zona evita fallos de crecimiento y solape.', 'Los NAT gateways son zonales, así que los niveles privados necesitan uno por zona usada.', 'Los niveles de datos pertenecen a rutas sin ninguna vía a internet.', 'Las tablas de rutas, no los nombres, deciden adónde va realmente el tráfico.']"
---

## Escenario

Una empresa lanza su primera VPC de producción con una subred grande en una Availability Zone. Una base de datos se ubica en la misma subred que los servidores web, una persona administradora abre SSH al mundo para llegar a una instancia, y una ejecución fallida posterior muestra que la base de datos nunca fue alcanzable desde el siguiente nivel. Usted necesita un diseño de VPC con espacio de direcciones planificado, subredes separadas por nivel y zona, y enrutamiento que exprese las rutas de tráfico previstas.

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

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Nombrar pública una subred porque las instancias reciben IP públicas, mientras su tabla de rutas no tiene ruta a internet gateway.
- Compartir un NAT gateway entre zonas, lo que añade un punto de fallo y coste de transferencia entre zonas.
- Elegir rangos de subred diminutos sin espacio de crecimiento, lo que obliga a renumerar al expandirse los niveles.
- Colocar la base de datos en la subred de aplicación porque el acceso directo parece conveniente.
- Dividir CIDR que solapan rangos locales, lo que bloquea después el enrutamiento híbrido.

## Enfoque del examen

- Planifique el espacio CIDR por zona y nivel antes de crear subredes, con espacio de crecimiento y sin solapes.
- Defina pública y privada por enrutamiento, y repita niveles en al menos dos Availability Zones.
- Dé a cada subred privada un NAT gateway en su propia zona para acceso en salida.
- Mantenga los niveles de datos sin rutas a internet y alcanzables solo desde el nivel de aplicación.
- Verifique diseños rastreando rutas y leyendo flow logs, no confiando en nombres de subred.

## Resumen

- Una subred es pública solo cuando su tabla de rutas llega a un internet gateway.
- La asignación CIDR repetible por zona evita fallos de crecimiento y solape.
- Los NAT gateways son zonales, así que los niveles privados necesitan uno por zona usada.
- Los niveles de datos pertenecen a rutas sin ninguna vía a internet.
- Las tablas de rutas, no los nombres, deciden adónde va realmente el tráfico.
