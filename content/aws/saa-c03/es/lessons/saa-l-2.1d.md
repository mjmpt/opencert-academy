---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: es
title: "Escalado y balanceo de carga: Auto Scaling, tipos de ELB y estrategias de escalado"
summary: "Elija una señal de escalado y un balanceador de carga, y verifique que la nueva capacidad llegue antes de que la venta de entradas la necesite."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief La demanda de entradas llega antes de que los nuevos servidores estén listos
Un sitio de venta de entradas para conciertos deja de responder al iniciar la venta. Su única instancia EC2 se satura. El ticket de publicación solicita varias instancias y capacidad suficiente antes de que lleguen los clientes. La misma empresa opera también un servicio de juegos TCP cuyos socios necesitan direcciones fijas. Los equipos deben elegir un balanceador de carga para cada carga de trabajo y probar el escalado frente a los tiempos de llegada.
:::

## Escale donde una nueva copia pueda aceptar trabajo

Aumentar el tamaño de una instancia ofrece más CPU o memoria a un solo servidor. Puede ayudar a una carga que requiere un único proceso o mayor espacio de memoria, pero mantiene la instancia como un único límite de fallo. Una capa web sin estado puede escalar horizontalmente añadiendo destinos en distintas AZ. Guarde las sesiones u otro estado en servicios compartidos si un usuario debe poder moverse entre destinos. Compruebe los sistemas posteriores antes de subir el tamaño máximo de la flota. Más instancias web pueden generar más conexiones concurrentes a la base de datos y llamadas al servicio de inventario de entradas.

Un grupo de EC2 Auto Scaling gestiona la cantidad de instancias entre sus capacidades mínima y máxima. Intenta alcanzar la capacidad deseada usando las subredes y la configuración de lanzamiento seleccionadas. Use una plantilla de lanzamiento (launch template) para definir la AMI, el tipo de instancia y la configuración. Asocie un grupo de destino para registrar instancias en el balanceador de carga y habilite las comprobaciones de estado adicionales adecuadas si el grupo debe reemplazar instancias que fallen las comprobaciones de ELB. Fijar la capacidad deseada en doce es una solicitud para llevar la flota a ese tamaño. Lanzar y preparar instancias lleva tiempo, y AWS puede encontrar restricciones como capacidad, cuotas y falta de direcciones en la subred.

| Necesidad | Política o acción | Qué medir |
|---|---|---|
| Mantener el tráfico por destino cerca de un nivel probado | Target tracking | Solicitudes por destino y éxito de solicitudes conforme llegan destinos |
| Añadir más capacidad ante infracciones de alarma mayores | Step scaling | Umbrales de alarma, tamaños de ajuste y tiempo de recuperación |
| Empezar a preparar una venta a una hora conocida | Scheduled scaling | Destinos listos antes de que lleguen los clientes |
| Preparar un patrón de carga recurrente basado en historial | Predictive scaling | Calidad del pronóstico, con controles dinámicos para demanda inesperada |

## Adapte el balanceador de carga al tráfico

Use un Application Load Balancer para un pago HTTP que enruta solicitudes por nombre de host o ruta. Puede reenviar solicitudes de pago y de inventario a grupos de destino distintos. Use un Network Load Balancer para tráfico de juegos TCP que requiera direcciones estables. Un NLB orientado a internet puede usar una dirección Elastic IP por cada AZ habilitada. Para un dispositivo de red virtual que requiera integración con Gateway Load Balancer, evalúe GWLB por separado del servicio de aplicación y TCP. Classic Load Balancer es una opción heredada para despliegues existentes.

El balanceo entre zonas (cross-zone load balancing) cambia qué destinos puede seleccionar un nodo individual del balanceador. Cuando está deshabilitado, ese nodo solo elige destinos registrados en su AZ. ALB habilita el balanceo entre zonas a nivel del balanceador, con ajustes de grupo de destino que pueden anularlo en grupos aplicables. En NLB, revise el ajuste y garantice disponibilidad y capacidad en cada AZ habilitada. En ambos diseños, pruebe el fallo de una AZ al nivel de tráfico que deberán soportar los destinos restantes. Use el nombre DNS normal del servicio en la prueba para que la ruta observada incluya DNS y caché.

## Aplique una política de recuento de solicitudes en un grupo de formación

El ejemplo 3 de la [guía de políticas de escalado de AWS CLI](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) usa `ALBRequestCountPerTarget` y deshabilita el escalado de reducción (scale-in) para esa política. Esta adaptación usa un objetivo de formación de 500 solicitudes por minuto por destino. Use una prueba de carga para determinar el valor adecuado para la aplicación real. Guarde el JSON como `ticket-target-tracking.json` y sustituya las partes de ejemplo del balanceador y grupo de destino en `ResourceLabel` por los sufijos ARN correspondientes de la misma asociación ALB existente.

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

El siguiente comando crea o actualiza la política en un entorno aislado. Use un grupo que ya tenga asociado el grupo de destino. Conserve un registro de limpieza o reversión para la política si el grupo se comparte con otro ejercicio.

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` identifica el balanceador de carga y su grupo de destino. Un recuento total de solicitudes no puede bajar simplemente porque el grupo duplicó su tamaño. Las solicitudes por destino sí pueden bajar cuando el grupo añade destinos mientras la demanda total permanece igual, lo que hace adecuada la métrica para target tracking cuando el trabajo por solicitud es razonablemente uniforme. Si algunas solicitudes son baratas y un pequeño conjunto realiza búsquedas costosas de asientos, compare cómo se correlacionan las métricas con la latencia antes de elegir una. Para procesos de cola, la antigüedad del trabajo más antiguo mide la espera del usuario mientras que una métrica como trabajos pendientes por proceso activo refleja la presión de escalado.

Compare el valor objetivo con una estimación de capacidad. Con una tasa constante de 6,000 solicitudes por minuto y doce destinos saludables igualmente cargados, el promedio es de 500 solicitudes por minuto por destino. Si tres destinos quedan no disponibles, los nueve restantes reciben unas 667 solicitudes por minuto cada uno bajo las mismas suposiciones simplificadoras. Elegir un objetivo de doce cubre el caso promedio normal. Si el caso debe sobrevivir al fallo simultáneo de tres destinos manteniendo cada superviviente cerca de 500, aprovisione al menos quince antes del fallo. Verifique la estimación frente a la distribución observada entre AZ y la latencia de los endpoints más activos.

## Mida la preparación antes y después del pico

Este recorrido ilustra un ensayo de venta basado en target tracking y escalado programado de EC2 Auto Scaling. Muestra un cambio de capacidad previo a la venta seguido de una respuesta a la demanda real.

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "Llegue a la hora de venta con destinos listos",
  "caption": "Línea de tiempo simulada usando las guías de escalado programado y target tracking de AWS Auto Scaling.",
  "trademark": "Amazon EC2 y AWS son marcas comerciales de Amazon.com, Inc. o de sus filiales. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {"id": "schedule", "label": "Programar", "sub": "08:30 UTC"},
    {"id": "ready", "label": "Verificar destinos saludables", "sub": "08:37 UTC"},
    {"id": "sale", "label": "Inicia la venta", "sub": "09:00 UTC"},
    {"id": "drain", "label": "Drenar tras la venta", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "Aumente la capacidad planificada", "note": "La acción programada eleva la capacidad mínima y deseada antes del pico conocido.", "activeNodes": ["schedule"]},
    {"label": "Verifique la preparación del tráfico", "note": "El equipo confirma que los destinos preparados atienden una compra sintética y revisa la capacidad en las AZ.", "activeNodes": ["ready"]},
    {"label": "Siga la demanda real", "note": "La métrica de solicitudes puede activar un escalado de salida adicional hasta el límite configurado del grupo.", "activeNodes": ["sale"]},
    {"label": "Restaure la línea base con cuidado", "note": "La política de ejemplo solo escala hacia afuera. Reduzca el mínimo programado y aplique la reducción planificada cuando baje la demanda.", "activeNodes": ["drain"]}
  ]
}
```

Un destino puede pasar su comprobación de estado antes de completar todas sus actividades de inicio. Mida el tiempo desde el lanzamiento hasta un rendimiento estable y ajuste el calentamiento predeterminado de instancia (default instance warmup) en consecuencia. Los periodos de gracia y de calentamiento cubren aspectos distintos. El periodo de gracia de comprobación de estado protege a una nueva instancia de un reemplazo prematuro tras entrar en servicio. El calentamiento influye en cómo el escalado dinámico incorpora nuevas instancias y puede proteger contra una reducción prematura. Confirme que los destinos estén saludables y que la compra se mantenga dentro de su presupuesto de latencia durante la transición.

Cuando termine el pico, verifique que el plan de reducción preserve el trabajo activo. Un retardo de anulación de registro en el grupo de destino da tiempo a que termine el tráfico en curso. Revise las conexiones largas y cualquier operación en segundo plano que pertenezca al servidor. Como la política de ejemplo deshabilita el scale-in, el equipo necesita un plan separado de reducción de capacidad tras el evento. Cambiar el mínimo más tarde permite reducir, pero no obliga por sí solo a la flota actual a volver a ese mínimo. Registre quién o qué establecerá la nueva capacidad deseada y asista a las comprobaciones posteriores a la venta.

En el registro del ensayo, incluya la capacidad deseada solicitada, el número de destinos saludables registrados y el resultado de una transacción de entrada completada. Estas observaciones distinguen un lanzamiento retrasado de un destino de aplicación no saludable y de un servicio posterior de inventario saturado. Captúrelas en las mismas marcas de tiempo durante el escalado de salida y tras la reducción planificada. Cambie un ajuste de escalado cada vez para que la siguiente ejecución muestre si mejoró el intervalo de preparación o la respuesta al cliente.

:::exam-lens Elija una señal de escalado, un modelo de tiempo y un protocolo
Una programación prepara un evento conocido. Target tracking se ajusta a la demanda observada por unidad de capacidad. Seleccione ALB para enrutamiento HTTP y NLB para el requisito TCP con direcciones estáticas indicado. Verifique destinos utilizables, capacidad en AZ supervivientes y una solicitud de cliente completada antes de concluir que el diseño resolvió el incidente.
:::
