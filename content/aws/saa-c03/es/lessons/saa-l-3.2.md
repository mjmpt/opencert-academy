---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: es
title: "Cómputo de alto rendimiento: tipos de instancia EC2, grupos de ubicación y escalado elástico"
summary: "Identifique el recurso limitante, compare tipos de instancia EC2 y valide la ubicación y el escalado frente al rendimiento medido."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres equipos reportan distintos cuellos de botella en EC2
Un laboratorio de investigación usa la misma familia de propósito general para tres trabajos. Una comparación en memoria alcanza un pico de 600 GiB. Una simulación de 64 nodos pasa gran parte del tiempo intercambiando datos entre rangos. Un portal de estado permanece tranquilo de noche y recibe ráfagas durante el horario de oficina. El ticket de capacidad pide una instancia candidata y una comparación repetible para cada carga.
:::

## Clasifique el cuello de botella con una ejecución representativa

Para el análisis limitado por memoria, siga el uso pico de memoria, el intercambio (swap) y el tiempo de ejecución. Una entrada de 600 GiB puede crecer o reducirse en memoria, así que mida el conjunto de trabajo real con el proceso real. Deje margen para el sistema operativo, procesos paralelos y crecimiento. Más vCPU por sí solas no garantizan que los datos quepan. Para la simulación, mida por separado el cómputo y la espera de comunicación. Un nodo más rápido puede quedar bloqueado en el mismo intercambio de mensajes. Compare la eficiencia al añadir procesos paralelos.

El portal tiene otra restricción. Mida latencia p95 y tasa de solicitudes en ráfagas. Compare picos intermitentes de CPU con carga sostenida que podría agotar créditos de CPU. Si la lentitud viene de reconectar a una base de datos o esperar una API posterior, ampliar la flota web puede aumentar la presión sobre esa dependencia.

| Cuello de botella medido | Categoría de instancia a evaluar | Comprobar antes de comprometerse |
|---|---|---|
| Codificación o analítica intensiva en CPU | Optimizada para cómputo, como familia C | Tiempo con el mismo tamaño de entrada y vCPU utilizables |
| Gran conjunto de trabajo en memoria | Optimizada para memoria, como R o X | Memoria residente, swap y espacio para el SO |
| Espacio temporal local de alto rendimiento | Optimizada para almacenamiento con instance store | Recuperación de aplicación cuando desaparecen los datos locales |
| Inferencia intensiva en GPU o acelerador | Cómputo acelerado, como Inf2 para inferencia adecuada | Compatibilidad de modelo y entorno, rendimiento y latencia |
| CPU media baja con ráfagas breves | Rendimiento ampliable (burstable), como familia T | Saldo de créditos, línea base y cargos excedentes |
| Simulación paralela estrechamente acoplada | EC2 apta para HPC con soporte de red adecuado | Tiempo de comunicación entre nodos y disponibilidad de ubicación |

Un tipo de instancia EC2 refleja familia, generación, atributos y tamaño. Compare arquitecturas de CPU antes de mover una imagen: no suponga que un binario x86 funcione sin cambios en AWS Graviton (Arm). Pruebe la compilación y ejecute pruebas equivalentes. Por ejemplo, la [página de instancias Inf2 de AWS](https://aws.amazon.com/ec2/instance-types/inf2/) describe AWS Inferentia2 para inferencia incluido resumen de texto. Mida latencia y rendimiento con las mismas longitudes de entrada y salida.

## Inspeccione las capacidades documentadas de instancia

El [Ejemplo 1 describe-instance-types de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples) consulta un tipo específico. Esta adaptación de solo lectura compara dos tamaños R7i para el laboratorio. Use un perfil con permiso de descripción y la Región prevista.

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

La salida proyecta las capacidades documentadas por AWS. La [especificación R7i](https://aws.amazon.com/ec2/instance-types/r7i/) muestra memoria en GiB; multiplique por 1024 para comparar con MiB de la CLI.

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

La opción de 256 GiB no puede albergar los 600 GiB medidos. La opción de 768 GiB deja 168 GiB para otros usos en ese pico. Compruebe picos de memoria bajo concurrencia de producción y compare el costo por ejecución completada. Que exista una especificación no garantiza capacidad en la AZ deseada. Verifique la oferta del tipo, la cuota y la capacidad disponible. Use la misma entrada y compruebe el mismo resultado en ambas pruebas para comparar cantidades equivalentes de trabajo.

## Elija la ubicación según comunicación y límites de fallo

Un grupo de ubicación en clúster (cluster placement group) ayuda a nodos estrechamente acoplados colocándolos en un segmento de red de alto ancho de banda dentro de una AZ. Elastic Fabric Adapter (EFA) ofrece transporte de baja latencia para aplicaciones y bibliotecas HPC compatibles. Compruebe compatibilidad antes de elegirlo y preserve puntos de control fuera del límite de fallo de la AZ.

Compare la aceleración frente a la capacidad solicitada. Si la simulación tarda 80 minutos en 32 nodos y 50 minutos en 64 nodos, duplicar nodos mejora el tiempo por un factor de 1,6, pero consume 3200 minutos-nodo frente a 2560. Añada tiempos de inicio y carga de datos. Si una tercera ejecución con EFA reduce el tiempo de comunicación, regístrelo por separado.

Un grupo en dispersión (spread placement group) ubica instancias en bastidores distintos. El límite actual para dispersión a nivel de rack en una Región es siete instancias en ejecución por AZ y grupo. Un grupo de partición separa bastidores entre particiones para dominios de fallo distintos en sistemas distribuidos. Colocar dos réplicas en la misma partición anularía esa ventaja. Use múltiples AZ cuando el servicio necesite sobrevivir a la pérdida de una AZ completa.

## Pruebe la respuesta del portal ante un pico

Las instancias ampliables usan créditos de CPU para superar su línea base. En modo Standard, agotar créditos limita el rendimiento a la línea base. En modo Unlimited, el uso sostenido sobre la línea base puede generar cargos excedentes. Revise métricas de créditos junto con latencia y carga diaria. Una carga alta sostenida puede encajar mejor en instancias de propósito general u optimizadas para cómputo.

Para un pico predecible en horario de oficina, programe un aumento de capacidad antes de la apertura y combine target tracking con una métrica que refleje la demanda al crecer la flota. Revise recomendaciones de AWS Compute Optimizer como dato adicional, pero rechace reducciones si el periodo observado omite un pico estacional o métricas de memoria.

En el registro de publicación, guarde tipo anterior y nuevo, arquitectura CPU, versión de software, imagen, tamaño de prueba y carga pico. Vuelva a ejecutar las mismas consultas en ambas configuraciones y use la latencia y una solicitud completada como criterios de aceptación. Si el cambio de arquitectura o del entorno de ejecución rompe una dependencia, vuelva a la versión anterior de la plantilla de lanzamiento.

:::exam-lens Distinga especificación, ubicación y elasticidad
Use el cuello de botella medido para elegir la categoría de instancia. Use grupos de ubicación e interfaz de red adecuada para restricciones de comunicación o aislamiento. Use capacidad elástica para demanda variable. Compare candidatos en la Región prevista y verifique con los mismos datos tras el cambio.
:::
