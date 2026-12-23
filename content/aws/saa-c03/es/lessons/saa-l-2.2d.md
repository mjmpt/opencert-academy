---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: es
title: "Infraestructura inmutable, automatización, cuotas y monitoreo para la confiabilidad"
summary: "Publique una flota reproducible y verifique el reemplazo, la capacidad de la Región en espera y el estado de la aplicación."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nadie puede reproducir la flota de pagos de producción
Los ingenieros parchearon tres servidores de pago por separado y los dejaron con versiones distintas de librerías. Una publicación tarda dos horas en revertirse porque el equipo debe reconstruir versiones antiguas de paquetes. En otro ejercicio, la Región en espera no puede lanzar la flota de reemplazo planificada. El próximo cambio debe demostrar un despliegue repetible, capacidad alcanzable en espera y una alarma de pago que detecte impacto en clientes.
:::

## Haga las instancias reemplazables y registre el cambio

Construya una Amazon Machine Image (AMI) desde una receta versionada, pruébela y registre su ID de imagen y manifiesto de compilación. EC2 Image Builder puede gestionar la compilación. Para un grupo de Auto Scaling, apunte una versión numerada de launch template a esa AMI. Separe la configuración de aplicación y los datos duraderos de la imagen de instancia. Un reemplazo debe descubrir la configuración correcta del entorno sin heredar una edición local olvidada. Un launch template sano anterior y su AMI permiten reconstruir esa publicación. Un cambio de esquema de base de datos necesita su propio plan de reversión porque reemplazar instancias de aplicación no revierte transacciones ni cambios de esquema.

Coloque la red, el balanceador, el grupo y las alarmas en CloudFormation para que los revisores comparen la pila declarada con la solicitud de cambio. Use un change set para ver si un recurso se añade, modifica, elimina o requiere reemplazo antes de ejecutar la actualización. El reemplazo de una base de datos o componente de red merece una comprobación operativa aparte sobre interrupción y manejo de datos. Un change set previsualiza cambios. La actualización aún puede fallar si un recurso no puede crearse o el servicio rechaza un cambio. Revise los eventos de pila y la salud de la aplicación durante la ejecución.

Use la detección de desviaciones (drift detection) para identificar propiedades de recursos compatibles que difieren de los valores esperados. Defina explícitamente las propiedades relevantes y verifique la cobertura de cada recurso. Un estado `NOT_CHECKED` indica que la comprobación no estableció la configuración actual de ese recurso. Los paquetes del sistema operativo son una capa distinta. Compare la versión o manifiesto real de la instancia con la imagen aprobada. Tras una corrección manual de emergencia, actualice la definición fuente y compile un reemplazo para conservar el cambio aprobado en la siguiente publicación.

## Establezca una condición de parada para el reemplazo

Un instance refresh de EC2 Auto Scaling reemplaza instancias en serie. Una configuración deseada puede fijar una nueva versión de launch template. Los porcentajes mínimo y máximo saludable gobiernan cuánta capacidad mantiene o añade el reemplazo. El calentamiento de instancia (instance warmup) da tiempo a un nuevo destino para estabilizarse antes de continuar. Elíjalo según observaciones como registro, inicio de aplicación y carga de caché. Asocie una alarma significativa de CloudWatch y verifique que reciba datos recientes. La reversión automática requiere una configuración deseada compatible y una versión de launch template admitida. El [procedimiento de instance refresh](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) describe la configuración y requisitos previos.

Por ejemplo, el equipo tiene diez destinos y puede atender el pico de forma segura con nueve cuando los nueve están calientes. Un porcentaje mínimo saludable de 90 representa nueve de diez a este tamaño. Eso no deja capacidad de reserva en el pico indicado si falla otra instancia durante el cambio. Planifique una ventana de menor riesgo o aprovisione margen antes. Compruebe cómo afecta el porcentaje máximo saludable a los lanzamientos extra y si la subred dispone de direcciones. Pruebe una nueva versión en un pequeño conjunto de instancias y compare una solicitud de pago representativa antes de avanzar.

Mantenga separados el estado de destino del ALB y la alarma de negocio. El estado de destino decide si un destino concreto debe recibir nuevas solicitudes. Un canario de pago decide si un cliente externo puede iniciar sesión, añadir un artículo de formación y registrar su pedido. Una ruta de estado exitosa con pagos fallidos señala una dependencia o comportamiento que la comprobación básica no ejercita. Use una identidad de prueba dedicada y datos de entorno aislado para evitar pedidos reales.

## Lea la cuota aplicada en la Región en espera

El [ejemplo de Service Quotas de AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) usa `get-service-quota` con el código de cuota de EC2 Standard On-Demand. Ejecute esta adaptación de solo lectura en la cuenta y Región de recuperación. La Región de formación es Irlanda. Si usa otra categoría de instancia u opción de compra, busque la cuota pertinente antes de usar un código.

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

El siguiente ejemplo ilustra un resultado proyectado en entorno aislado. La cuota cuenta vCPU. El campo `Value` de la CLI es la cuota aplicada, mientras que el uso actual es una medición aparte.

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

Suponga que las instancias existentes consumen 40 vCPU y el ejercicio requiere ocho instancias adicionales de cuatro vCPU en esta categoría. El plan necesita 32 vCPU y la cuota restante es 24. Registre el déficit de ocho vCPU e incluya margen adicional para picos de reemplazo o una segunda carga. Un aumento aprobado de cuota cambia el uso permitido. Si el plan requiere capacidad EC2 garantizada en una AZ específica, evalúe una reserva de capacidad adecuada y verifique los atributos y capacidad por separado. Revise también restricciones relacionadas como IP libres en subred, cuotas de balanceador y capacidad de dependencias.

Repita la comprobación de cuota con la misma cuenta y Región justo antes del ejercicio. El entorno principal puede haber acumulado años de aumentos que no existen en un entorno de recuperación más nuevo. Si la publicación mantiene activos destinos antiguos y nuevos a la vez, incluya ambos conjuntos en el cálculo de capacidad pico. Registre el ID de solicitud de cualquier cambio de cuota previsto y mantenga el estado abierto hasta verificar el valor aplicado. Si su aplicación usa tanto Standard como otra categoría de instancias, calcule demanda y margen por separado.

## Trabaje desde la alarma hacia la dependencia

* Use métricas y alarmas de Amazon CloudWatch para detectar aumentos en errores de pago, latencia o falta de transacciones exitosas. Incluya las dimensiones que distinguen el servicio de producción y la Región.
* Use CloudWatch Logs Insights y trazas distribuidas para localizar la operación que genera retraso. La nueva instrumentación puede enviar trazas a AWS X-Ray con OpenTelemetry. Los SDK y el daemon de X-Ray entraron en modo de mantenimiento en febrero de 2026, de modo que la nueva instrumentación debe usar la ruta de migración compatible descrita por AWS.
* Use la actividad de API de AWS CloudTrail y los eventos de pila de CloudFormation para identificar cambios cercanos a la alarma. Use eventos de AWS Health para comprobar eventos de servicio de AWS relevantes o cambios programados de cuenta.
* Para limitaciones de cuota durante tráfico normal, use retroceso medido con jitter y limite el tiempo de reintento al plazo de negocio. Distribuya solicitudes independientes de trabajadores mediante una cola cuando la aplicación pueda procesarlas de forma asíncrona.

Una aplicación heredada que permite un solo servidor activo aún puede lanzar un reemplazo desde una imagen conocida con un grupo de Auto Scaling de tamaño uno. Espere un tiempo de lanzamiento y preparación. Las instancias EC2 compatibles también pueden usar recuperación automática ante un fallo de hardware subyacente. AWS distingue la recuperación automática simplificada de la recuperación configurada como acción de CloudWatch. Ambas atienden fallos a nivel de instancia. Recuperar una carga zonal tras perder la AZ aún exige capacidad y datos utilizables en otro lugar. Durante el simulacro, mida por separado el tiempo de alarma, el tiempo de reemplazo y el primer pago exitoso.

En el registro de publicación, guarde el ID de imagen, la versión del launch template, las marcas de tiempo y el ID del pedido sintético. Pruebe la reversión con ese registro en mano. Un instance refresh exitoso y una alarma sana son una evidencia más sólida cuando un pago real termina con éxito tras el reemplazo.

:::exam-lens Vincule cada herramienta con la evidencia que produce
Use un change set para inspeccionar cambios planificados de CloudFormation, drift detection para comparar propiedades desplegadas compatibles y una imagen repetible para reemplazar nodos de aplicación. Compruebe la cuota aplicada y el uso real en la Región de destino antes de un ejercicio de recuperación. Use una métrica de flujo de cliente para demostrar recuperación y evidencia de trazas o eventos para explicar el tiempo.
:::
