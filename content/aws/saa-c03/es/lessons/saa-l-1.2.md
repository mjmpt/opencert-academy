---
id: saa-l-1.2
exam: saa-c03
lang: es
title: "Diseño seguro de VPC: subredes, grupos de seguridad, NACL, NAT y endpoints"
summary: "Diseñe arquitecturas de VPC con subredes públicas y privadas, grupos de seguridad, listas de control de acceso de red, puertas de enlace NAT y endpoints de VPC."
---

## Escenario

Una startup sanitaria ejecuta una aplicación web de tres capas: un sitio web público, una capa de aplicación y una base de datos PostgreSQL. Una prueba de penetración encontró que la subred de la base de datos tiene una ruta a la puerta de enlace de internet, que los servidores de aplicación tienen IP públicas y que las instancias llegan a S3 a través de internet público. Debe rediseñar la red para que solo el balanceador de carga sea accesible desde internet y para que el tráfico hacia los servicios de AWS se mantenga dentro de la red de AWS.

## Lo que necesita saber
### Bloques de construcción de una VPC

Una **VPC** es una red privada en una Región con un rango CIDR. Una **subred** vive en una zona de disponibilidad. Una subred es **pública** cuando su tabla de rutas tiene una ruta a una **puerta de enlace de internet** y las instancias tienen direcciones públicas. Una subred es **privada** cuando no tiene esa ruta. Una **tabla de rutas** decide adónde va el tráfico de cada destino: `local` para el rango de la VPC, `0.0.0.0/0` hacia la puerta de enlace de internet o hacia una puerta de enlace NAT, y rutas hacia peering, Transit Gateway o VPN. Gana la ruta más específica.

Un patrón habitual son tres capas en al menos dos zonas de disponibilidad: subredes públicas para balanceadores de carga y puertas de enlace NAT, subredes privadas de aplicación y subredes privadas de datos sin ninguna ruta a internet.

### Grupos de seguridad

Un grupo de seguridad es un cortafuegos virtual asociado a una interfaz de red (es decir, a una instancia, un balanceador de carga, una base de datos RDS o una función Lambda dentro de una VPC). Propiedades que debe conocer:

- Es **con estado** (*stateful*): si una solicitud entrante se permite, la respuesta saliente se permite sin importar las reglas de salida.
- Solo tiene reglas de **permiso**. No existen reglas de denegación.
- El valor por defecto de un grupo nuevo: sin reglas de entrada y con toda la salida permitida.
- Las reglas pueden referirse a otro grupo de seguridad como origen. Es la forma preferida de encadenar capas: el grupo de la base de datos permite el puerto 5432 desde el grupo de aplicación, no desde un rango de IP.
- Todas las reglas se evalúan juntas, y los cambios se aplican de inmediato.

### Listas de control de acceso de red (NACL)

Una NACL es un filtro sin estado (*stateless*) en el límite de la subred. Tiene reglas numeradas de **permiso y denegación** que se evalúan en orden, de la número más baja a la más alta, y gana la primera coincidencia. Como no tiene estado, el tráfico de retorno debe permitirse de forma explícita, incluidos los puertos efímeros (de 1024 a 65535 para muchos clientes). La NACL por defecto permite todo el tráfico. Use las NACL como una capa adicional de grano grueso, por ejemplo para denegar un rango CIDR conocido como malicioso, y confíe en los grupos de seguridad para el control fino.

| Característica | Grupo de seguridad | NACL |
|---|---|---|
| Nivel | Interfaz de red (instancia) | Subred |
| Estado | Con estado | Sin estado |
| Reglas | Solo permitir | Permitir y denegar |
| Evaluación | Todas las reglas juntas | En orden numérico, primera coincidencia |
| Se aplica a | Solo a los recursos a los que está asociado | Todos los recursos de la subred |

### Puertas de enlace NAT

Las instancias en subredes privadas necesitan a veces acceso saliente a internet para parches o APIs. Una **puerta de enlace NAT** en una subred pública les permite iniciar conexiones salientes mientras bloquea las conexiones entrantes desde internet. Es un recurso gestionado y de zona que escala automáticamente. Para tener resiliencia, cree una por zona de disponibilidad y dirija cada subred privada a la puerta de enlace NAT de su propia zona. Una puerta de enlace NAT puede ser pública (con una IP elástica) o privada (para traducir entre redes privadas). Para IPv6, una **puerta de enlace de internet solo de salida** ofrece acceso únicamente saliente.

### Endpoints de VPC

Un endpoint permite que los recursos de una VPC alcancen un servicio de AWS sin pasar por internet, por una puerta de enlace NAT ni por una VPN.

- Los **endpoints de puerta de enlace** admiten Amazon S3 y DynamoDB. Son destinos en las tablas de rutas, son gratuitos y puede restringirlos con una política de endpoint.
- Los **endpoints de interfaz** (AWS PrivateLink) crean interfaces de red elásticas con IP privadas en sus subredes para muchos servicios y para servicios publicados por otras cuentas o proveedores. Tienen cargos por hora y por datos, y están protegidos por grupos de seguridad.

Una política de bucket puede exigir que las solicitudes lleguen por un endpoint concreto con la condición `aws:SourceVpce`, lo que cierra el acceso desde cualquier otro lugar.

### Estrategia de segmentación

Coloque en subredes públicas solo lo que deba ser público, normalmente balanceadores de carga, puertas de enlace NAT y alternativas a bastiones. Prefiera Session Manager de AWS Systems Manager frente a SSH entrante, ya que no necesita ningún puerto abierto y registra las sesiones. Ponga las bases de datos en subredes sin ruta a internet. Use VPC o cuentas separadas para producción y no producción.

## Cómo funciona en la práctica

Diseño para la aplicación sanitaria, dos zonas de disponibilidad, VPC `10.0.0.0/16`:

| Capa de subred | CIDR | Ruta a internet |
|---|---|---|
| Pública (ALB, NAT) | 10.0.0.0/24, 10.0.1.0/24 | Puerta de enlace de internet |
| Aplicación (privada) | 10.0.10.0/24, 10.0.11.0/24 | Puerta de enlace NAT en la misma zona |
| Datos (privada) | 10.0.20.0/24, 10.0.21.0/24 | Ninguna |

Cadena de grupos de seguridad:

1. `sg-alb`: entrada 443 desde `0.0.0.0/0`.
2. `sg-app`: entrada 8080 solo desde `sg-alb`.
3. `sg-db`: entrada 5432 solo desde `sg-app`.

Cree un endpoint de puerta de enlace para S3 para que las instancias dejen de usar la puerta de enlace NAT para S3:

```bash
aws ec2 create-vpc-endpoint \
  --vpc-id vpc-0abc1234 \
  --service-name com.amazonaws.eu-west-1.s3 \
  --route-table-ids rtb-0app1 rtb-0app2
```

Después, verifique en la tabla de rutas que existe una ruta de lista de prefijos hacia `vpce-...`. Quite las IP públicas de la capa de aplicación, elimine la ruta a internet de las subredes de datos y vuelva a probar la aplicación. VPC Reachability Analyzer puede confirmar que no existe una ruta desde internet hasta la base de datos.

## Errores comunes

- **Abrir la base de datos a un CIDR en lugar de a un grupo de seguridad.** Las IP cambian, las referencias a grupos no.
- **Colocar una puerta de enlace NAT en una subred privada.** Debe estar en una subred pública con una ruta a la puerta de enlace de internet.
- **Una sola puerta de enlace NAT para todas las zonas.** Una caída de zona deja sin salida a las demás. Es más barato, pero más débil.
- **Olvidar los puertos efímeros en una NACL.** Las reglas sin estado necesitan reglas para el tráfico de retorno.
- **Usar endpoints de interfaz para S3 cuando basta un endpoint de puerta de enlace.** El endpoint de puerta de enlace es gratuito.
- **IP públicas en instancias de la capa privada.** Quedan expuestas cada vez que cambia una ruta o una regla.

## Enfoque del examen

- Decida qué es subred pública y qué privada, y dónde pertenece cada componente.
- Elija entre grupo de seguridad y NACL según el requisito (denegar un rango de IP concreto apunta a la NACL).
- Elija una puerta de enlace NAT para el acceso solo saliente y endpoints para mantener privado el tráfico de los servicios de AWS.
- Elija endpoints de puerta de enlace para S3 y DynamoDB, y endpoints de interfaz para los demás servicios y PrivateLink.
- Encadene grupos de seguridad por referencia entre capas.

## Resumen

- Una subred es pública solo cuando tiene ruta a una puerta de enlace de internet. Las capas de datos no deben tener ruta a internet.
- Los grupos de seguridad son listas de permisos con estado asociadas a interfaces. Las NACL son listas de permisos y denegaciones sin estado en las subredes.
- Las puertas de enlace NAT dan a las subredes privadas acceso saliente, una por zona para tener resiliencia.
- Los endpoints de puerta de enlace (S3, DynamoDB) son gratuitos. Los endpoints de interfaz usan PrivateLink.
- Referencie los grupos de seguridad entre sí para modelar las capas.
- Use Session Manager en lugar de abrir puertos de administración.
