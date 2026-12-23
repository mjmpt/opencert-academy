---
id: saa-l-3.2
exam: saa-c03
lang: es
title: "Cómputo de alto rendimiento: tipos de instancia de EC2, grupos de ubicación y escalado elástico"
summary: "Seleccione familias, tamaños y funciones de instancias EC2 que encajen con la carga de trabajo, y diseñe cómputo elástico con Auto Scaling."
---

## Escenario

Un laboratorio de genómica ejecuta tres tipos de trabajos en EC2: un análisis en memoria muy exigente sobre conjuntos de datos de 600 GB, una simulación fuertemente acoplada en 64 nodos que intercambian mensajes constantemente, y un portal web que solo se llena en horario de oficina. Cada trabajo se ejecuta ahora en el mismo tipo de instancia de propósito general, y la simulación es lenta por la latencia de red entre nodos. Le piden elegir los tipos de instancia y las funciones para cada uno.

## Lo que necesita saber
### Familias de instancias de EC2

El nombre de un tipo de instancia codifica la familia, la generación, los atributos y el tamaño, por ejemplo `m7g.xlarge`: familia `m`, generación 7, atributo `g` (procesador Graviton), tamaño `xlarge`. Las familias se agrupan por finalidad:

| Categoría | Familias (ejemplos) | Punto fuerte | Uso |
|---|---|---|---|
| Propósito general | M, T | Equilibrio entre CPU, memoria y red. La familia T es de ráfagas con créditos de CPU | Servidores web, bases de datos pequeñas, desarrollo y pruebas |
| Optimizadas para cómputo | C | Mucha CPU por cada unidad de memoria | Procesamiento por lotes, codificación de medios, modelado científico, servidores de juegos |
| Optimizadas para memoria | R, X, z | Mucha memoria por vCPU | Bases de datos y cachés en memoria, analítica a gran escala |
| Optimizadas para almacenamiento | I, D, H | NVMe local rápido o HDD denso, IOPS altas | NoSQL, almacenes de datos, sistemas de archivos distribuidos |
| Cómputo acelerado | P, G, Inf, Trn, F | GPU, AWS Inferentia y Trainium, FPGA | Entrenamiento e inferencia de aprendizaje automático, gráficos |
| Computación de alto rendimiento | Hpc | Ajustadas para HPC fuertemente acoplado | Simulaciones, CFD |

Opciones de procesador: Intel, AMD y **AWS Graviton** (Arm), que a menudo ofrece mejor relación precio-rendimiento en cargas Linux que admiten Arm. Los sufijos de letra indican funciones: `a` AMD, `g` Graviton, `i` Intel, `d` disco local, `n` red mejorada, `e` memoria o almacenamiento extra.

El **sistema Nitro** descarga la virtualización en hardware dedicado, lo que da un rendimiento casi de metal desnudo, red mejorada y optimización para EBS. La **red mejorada** (ENA) y el **Elastic Fabric Adapter (EFA)** proporcionan un gran rendimiento y baja latencia, y EFA admite el *OS-bypass* para MPI y aprendizaje automático.

### Instancias de ráfagas

Las instancias de la familia T acumulan créditos de CPU cuando están inactivas y los gastan bajo carga. Encajan con cargas irregulares y de media baja, como el portal. Si se agotan los créditos, el rendimiento baja al nivel base (o, en modo ilimitado, paga el excedente). Una carga de trabajo constantemente activa debe usar M o C.

### Grupos de ubicación

Los grupos de ubicación influyen en dónde se ejecutan las instancias en el hardware:

| Estrategia | Efecto | Uso |
|---|---|---|
| Cluster | Agrupa las instancias muy cerca en una AZ, red de gran rendimiento y baja latencia | HPC fuertemente acoplado, simulaciones |
| Spread | Cada instancia en hardware distinto, hasta siete por AZ y grupo | Unas pocas instancias críticas que no deben fallar juntas |
| Partition | Grupos de instancias en particiones con bastidores de hardware separados | Grandes almacenes distribuidos como Hadoop, Cassandra, Kafka |

Para la simulación de 64 nodos, un grupo de ubicación de tipo cluster con instancias compatibles con EFA en una AZ da la latencia más baja. La contrapartida: todos los nodos comparten AZ y hardware, así que úselo para trabajos que puedan relanzarse.

### Ajustar los recursos a la demanda

Dimensione a partir de mediciones, no de suposiciones. Use las métricas de CloudWatch (CPU, memoria mediante el agente, red), las recomendaciones de AWS Compute Optimizer y las pruebas de carga. Un trabajo limitado por memoria no se acelerará con más vCPU. Un trabajo limitado por CPU no se beneficiará de instancias optimizadas para memoria.

### Escalado elástico

Los grupos de Auto Scaling, vistos antes, añaden y quitan capacidad. Para el rendimiento, elija métricas que muestren la saturación antes de que la noten los usuarios: CPU media, número de solicitudes por destino, E/S de red, o métricas personalizadas como la profundidad de la cola y la latencia. El **escalado predictivo** prepara la capacidad antes de los picos cíclicos. Los **pools calientes** acortan el arranque. Los **grupos de instancias mixtas** diversifican entre tipos de instancia y grupos de capacidad para mejorar la probabilidad de encontrar capacidad. AWS Auto Scaling (la función de planes de escalado) puede coordinar el escalado de varios recursos, y Application Auto Scaling gestiona ECS, DynamoDB y otros.

### Otras funciones de rendimiento

- **La hibernación** guarda la RAM en EBS y reanuda rápido, útil para aplicaciones de arranque lento.
- Para un modelo que resume texto, pruebe las instancias **EC2 Inf2**. Usan chips AWS Inferentia2 para acelerar la inferencia. Compare la latencia con la misma tasa de solicitudes.
- **Dedicated Hosts y Dedicated Instances** atienden necesidades de licencias y cumplimiento, no de rendimiento.
- **Nitro Enclaves** aíslan el procesamiento sensible.
- **Reservas de capacidad** garantizan capacidad en una AZ.

## Cómo funciona en la práctica

Corrección del laboratorio de genómica:

1. Análisis en memoria: pase de `m6i.4xlarge` a una instancia `r7i.24xlarge`. Mida con el agente de CloudWatch: el uso de memoria era del 95 por ciento mientras la CPU estaba al 20 por ciento, lo que muestra un cuello de botella de memoria. Compruebe que sus 768 GiB dejan margen sobre los 600 GB de datos en memoria.
2. Simulación: cree un grupo de ubicación de tipo cluster y lance 64 instancias `hpc7a` o `c7gn` con EFA en una sola AZ. Use FSx para Lustre para los datos compartidos.
3. Portal: use instancias `t4g.medium` (Graviton, de ráfagas) en un grupo de Auto Scaling con una acción programada que suba la capacidad mínima a las 07:30 y un seguimiento de destino sobre la CPU del 45 por ciento.
4. Revise las recomendaciones de Compute Optimizer cada mes.

```bash
aws ec2 create-placement-group --group-name sim-cluster --strategy cluster
aws ec2 run-instances --image-id ami-0abc1234 --instance-type hpc7a.96xlarge --count 64 \
  --placement GroupName=sim-cluster --network-interfaces DeviceIndex=0,InterfaceType=efa,SubnetId=subnet-0abc1234
```

Compruebe los detalles de la instancia antes de lanzar con:

```bash
aws ec2 describe-instance-types --instance-types r7i.24xlarge --query "InstanceTypes[].[VCpuInfo.DefaultVCpus,MemoryInfo.SizeInMiB]"
```

Mida el resultado después de cualquier cambio de tipo de instancia o de política de escalado, con la misma prueba de carga que antes, para saber que la mejora es real.

## Errores comunes

- **Elegir solo por el número de vCPU.** La memoria, la red y los límites de almacenamiento deciden muchos resultados.
- **Ejecutar cargas constantes en instancias de ráfagas.** Los créditos se agotan.
- **Colocar un cluster sin plan de reintento.** Un error de capacidad en una AZ detiene el lanzamiento. Lance todas las instancias juntas y tenga una alternativa.
- **Repartir nodos sensibles a la latencia entre AZ.** La latencia y el coste entre AZ perjudican a los trabajos fuertemente acoplados.
- **Ignorar Graviton.** Muchas cargas Linux funcionan más baratas y más rápido en él tras recompilar o cambiar la imagen base.
- **No recopilar métricas de memoria.** EC2 no informa de la memoria a CloudWatch por defecto. Instale el agente.

## Enfoque del examen

- Elija la familia de instancias según el cuello de botella de la carga: cómputo, memoria, almacenamiento o aceleradores.
- Elija el tipo de grupo de ubicación según la latencia, el aislamiento de fallos o los sistemas distribuidos grandes.
- Use EFA y la red mejorada para HPC y aprendizaje automático.
- Decida cuándo encajan las instancias de ráfagas.
- Elija métricas y políticas de escalado que coincidan con los patrones de demanda.

## Resumen

- Las familias de instancias se orientan a necesidades de cómputo, memoria, almacenamiento, aceleradores y HPC. Graviton ofrece relación precio-rendimiento.
- Las instancias T de ráfagas encajan con cargas irregulares de media baja.
- Los grupos de ubicación cluster, spread y partition controlan la latencia y los dominios de fallo.
- Dimensione según métricas y Compute Optimizer.
- El Auto Scaling con la métrica adecuada mantiene el rendimiento estable cuando cambia la demanda.
- EFA y Nitro proporcionan la red para HPC y ML.
