---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: es
title: "Fundamentos de alta disponibilidad: Regiones, zonas de disponibilidad, Route 53 y eliminación de puntos únicos de fallo"
summary: "Diseñe arquitecturas que sobrevivan a fallos de componentes y zonas de disponibilidad usando múltiples AZ, balanceo de carga, comprobaciones de estado y enrutamiento de Route 53."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un portal de reclamaciones perdió su única zona de disponibilidad
Una aseguradora ejecuta su portal y su base de datos MySQL en una sola instancia EC2. Un incidente eléctrico deja el portal fuera de línea durante cinco horas. El ticket de cambio pide al equipo permitir que los clientes sigan enviando reclamaciones si falla una sola zona de disponibilidad. El negocio exige un 99.95 por ciento de disponibilidad anual. Los tramitadores también necesitan saber con claridad si una reclamación enviada cerca de un fallo quedó registrada.
:::

## Siga la reclamación desde el navegador hasta el almacenamiento duradero

Una Región contiene varias zonas de disponibilidad (AZ). Una instancia EC2 y un volumen EBS de una sola AZ viven cada uno en una única AZ. Una subred pertenece a una sola AZ, de modo que elegir dos subredes de la misma AZ solo aporta dos rangos de red dentro del mismo límite de fallo. Un Application Load Balancer (ALB) y un grupo de EC2 Auto Scaling pueden abarcar subredes en distintas AZ. En la ruta de datos, una implementación de instancia de base de datos RDS Multi-AZ ofrece una copia en espera en otra AZ. Use el endpoint de la base de datos en lugar de guardar la dirección actual de la instancia. Guarde las cargas en una clase de almacenamiento de S3 adecuada que replique de forma redundante entre AZ. Para un servicio autoadministrado que dependa de almacenamiento en bloque, EBS también ofrece volúmenes Multi-AZ en configuraciones compatibles. Planifique la recuperación de cómputo y aplicación por separado de la conmutación por error del volumen.

El portal debe sobrevivir a nivel de una reclamación, incluida la carga de un documento y el registro correspondiente en la base de datos. Un cliente que pierde la respuesta HTTP tras la confirmación de la base de datos puede reintentarlo. Un ID de envío generado por el cliente permite a la aplicación consultar el primer intento en lugar de abrir una reclamación duplicada. El estado de sesión también debe sobrevivir a un cambio de destino. Si un navegador puede reconectarse a cualquier instancia, esa instancia debe encontrar la sesión existente en un almacén compartido o validarla a partir de la solicitud del cliente.

Busque dependencias fuera de la ruta obvia del navegador a la base de datos. Por ejemplo, el portal puede necesitar acceder a un servicio externo de verificación de direcciones. Con NAT gateways públicos zonales, dé a cada AZ su propio gateway y una ruta hacia el gateway local. Como alternativa, cuando el Regional NAT gateway encaje en el diseño, un único ID de gateway Regional puede ofrecer salida entre AZ. En modo automático, el gateway se expande a las AZ con carga de trabajo presente. La [guía de usuario de VPC](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) explica ambos modos y sus diseños de enrutamiento. Pruebe las llamadas salientes desde cada subred superviviente y tenga en cuenta cualquier lista de permitidos posterior de direcciones de origen.

## Reserve capacidad antes del fallo

Suponga que las pruebas de carga muestran un pico de 180 solicitudes por segundo para reclamaciones y que el equipo puede usar de forma segura 90 solicitudes por segundo desde los destinos en cada una de tres AZ. La flota suele manejar 60 solicitudes por segundo por AZ. Cuando una AZ deja de atender, las dos AZ sanas pueden manejar 90 cada una. Eso cubre exactamente el pico bajo esas suposiciones. Añada margen para tráfico desigual, un despliegue simultáneo y contención de conexiones en base de datos. Procure seguir atendiendo desde la capacidad sana existente mientras la AZ afectada deja de contribuir. Lanzar una nueva instancia podría tardar más de lo que la aplicación tolera.

Con un 99.95 por ciento de disponibilidad anual, el presupuesto ilustrativo es de unas 4 horas y 23 minutos en un año de 365 días. El incidente de cinco horas ya lo supera. Un cálculo aproximado para dependencias independientes en serie con un 99.99 por ciento en la capa web y un 99.95 por ciento en la base de datos da cerca de un 99.94 por ciento total. Esas cifras ilustran por qué mejorar una capa que rara vez falla aporta poco si la recuperación más lenta es la base de datos. Un acuerdo de nivel de servicio de producto se mide bajo sus propios términos. Para seguir el objetivo del portal, cuente transacciones exitosas de reclamación desde una sonda externa y telemetría de producción durante el periodo de medición definido.

:::predict Una flota de tres AZ necesita 180 solicitudes por segundo en pico. Cada AZ puede atender 75. ¿Puede perder una AZ en pico?
Las dos AZ supervivientes pueden atender un total combinado de 150 solicitudes por segundo. Aumente la capacidad preaprovisionada por AZ, reduzca la carga pico o permita un modo degradado definido que lleve la demanda dentro de la capacidad.
:::

## Inspeccione el grupo de destino durante el cambio

Adapte el primer [ejemplo target-health de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples) para un listener de reclamaciones en un entorno aislado. El comando es de solo lectura. Sustituya el ARN del grupo de destino del entorno aislado y use su Región. El número de cuenta y los identificadores son ilustrativos.

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

La salida simulada siguiente proyecta el ID de destino, el estado y el motivo según el esquema de respuesta. Los destinos saludables no tienen código de motivo. El segundo destino devolvió un código de respuesta fuera del selector de éxito configurado.

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

Si todos los destinos recién desplegados devuelven una redirección en la ruta de estado, compruebe si está sondeando el puerto y la ruta previstos y qué códigos acepta el selector. Confirme que la ruta pruebe la disponibilidad real para atender solicitudes. Sondee la transacción completa de reclamación por separado para que un fallo de base de datos siga siendo visible para los operadores. Si todos los destinos de un grupo resultan no saludables en las AZ habilitadas, ALB puede fallar en abierto (fail open) y enrutar hacia ellos. Por tanto, es posible ver solicitudes llegando a un destino no saludable durante un fallo general de la flota. Diagnostique los códigos de respuesta en vez de ampliar el selector solo para ver un panel en verde.

## Elija una decisión DNS para cada endpoint

Las comprobaciones de destino responden si un ALB debe enviar una solicitud a un backend concreto. Route 53 selecciona una respuesta DNS. Cuando un alias de Route 53 apunta a un ALB y habilita `EvaluateTargetHealth`, cada grupo de destino asociado con destinos registrados debe tener un destino saludable, y un grupo asociado sin destinos registrados se considera no saludable. Antes de asociar un grupo de destino durante un despliegue, revise las consecuencias sobre el alias de cualquier grupo vacío. Para un par de conmutación por error, mantenga un secundario saludable y pruebe su configuración de estado por separado de los destinos individuales del ALB.

Un resolutor recursivo puede seguir devolviendo una respuesta almacenada en caché después de que Route 53 cambie su elección. La aplicación también debe manejar reintentos y conexiones existentes. Mida tanto desde un cliente que usa su resolutor normal como con una consulta DNS nueva durante el ejercicio. Un endpoint de mantenimiento debe informar al cliente si se pueden aceptar reclamaciones. Una página saludable con ese mensaje reduce la confusión durante una interrupción regional, mientras que cumplir el objetivo de envío requiere una pila de recuperación operativa.

| Requisito DNS | Política de Route 53 | Decisión operativa |
|---|---|---|
| Usar un endpoint de respaldo cuando el principal deja de estar saludable | Failover | Verifique el comportamiento cuando falla el principal, incluido si también falla el secundario |
| Desviar una parte de las respuestas DNS durante un cambio | Weighted | Confirme las tasas reales de solicitudes porque la caché DNS separa pesos y volumen |
| Preferir la Región con menor latencia según la ubicación del usuario | Latency | Despliegue pilas de aplicación listas en las Regiones candidatas |
| Asignar usuarios a un endpoint por ubicación geográfica | Geolocation | Proporcione un registro predeterminado para ubicaciones sin coincidencia específica |

## Ejecute la prueba de aceptación de una AZ

Use un ejercicio aprobado en un entorno aislado para sacar de servicio los destinos de aplicación de una AZ. Registre destinos saludables por AZ, tasa de éxito de reclamaciones, tiempo de recuperación e identificadores de las reclamaciones de prueba. Compare resultados de carga y base de datos para cada reclamación aceptada. Incluya una llamada saliente de verificación para detectar dependencias de ruta que hayan sobrevivido a la revisión arquitectónica. Luego restaure la AZ y confirme que regresa la capacidad saludable antes de probar el siguiente fallo. La recuperación ante desastres regional requiere un ejercicio separado con sus propios criterios de aceptación.

:::exam-lens Ajuste el límite de despliegue a la interrupción
Varias instancias en una AZ mejoran la redundancia de instancias. Sobrevivir a la pérdida de una AZ exige capacidad lista y una ruta de datos superviviente en otra AZ. El estado del ALB controla la selección de destinos, mientras que el estado de Route 53 controla la selección DNS. Elija la política de enrutamiento y el mecanismo de recuperación para el fallo descrito en la pregunta.
:::
