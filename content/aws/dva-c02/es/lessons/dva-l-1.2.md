---
id: dva-l-1.2
exam: dva-c02
lang: es
title: "Configurar funciones de AWS Lambda"
summary: "Manejador, runtime, memoria, tiempo límite, variables de entorno, capas, versiones y alias, extensiones y roles de ejecución, con los límites documentados."
---

## Escenario

Un desarrollador despliega una nueva función de redimensionado de imágenes. Funciona con una imagen de prueba de 3 MB, luego agota el tiempo con una foto de 40 MB, lee la base de datos equivocada en el entorno de pruebas porque la cadena de conexión está escrita en el código, y falla con "acceso denegado" al escribir el resultado en S3. En una revisión de código recorre cada ajuste que tiene una función Lambda, y cuál de ellos resuelve cada síntoma.

## Lo que necesita saber
### Las piezas de una función

Una función de AWS Lambda es su código más su configuración. Los ajustes principales:

- **Runtime**: el entorno de lenguaje, por ejemplo Python, Node.js, Java, .NET, Ruby o un runtime personalizado. Elija una versión compatible y actual.
- **Manejador (handler)**: el punto de entrada que llama Lambda, escrito como archivo y función, por ejemplo `app.handler` (archivo `app.py`, función `handler`). Una cadena de manejador incorrecta produce un error de "no se puede importar el módulo" o "manejador no encontrado".
- **Arquitectura**: `x86_64` o `arm64`. Arm (Graviton) suele ser más barato por unidad de trabajo si sus dependencias lo admiten.
- **Memoria**: de 128 MB a 10,240 MB en pasos de 1 MB. Lambda asigna potencia de CPU en proporción a la memoria, y una función con 1,769 MB tiene el equivalente a un vCPU. Aumentar la memoria por sí solo no garantiza más ancho de banda de red.
- **Tiempo límite (timeout)**: cuánto tiempo puede ejecutarse una invocación. La página de cuotas indica un máximo de 1,800 segundos (30 minutos) por invocación de una Lambda Event Function bajo demanda. El valor predeterminado de una función nueva es corto (3 segundos en la consola), por eso los trabajos largos fallan hasta que lo sube. Configúrelo solo tan alto como sea necesario. Un límite le protege de pagar por una llamada bloqueada.
- **Almacenamiento efímero (`/tmp`)**: 512 MB por defecto, configurable hasta 10,240 MB. Es local a un entorno de ejecución, no se comparte ni es duradero.
- **Rol de ejecución**: el rol de IAM que asume la función. Le da los permisos para llamar a servicios de AWS. También necesita permiso para escribir registros en CloudWatch Logs, que proporciona la política básica de ejecución.
- **Política basada en recursos**: controla **quién puede invocar** la función (por ejemplo S3 o API Gateway). No la confunda con el rol de ejecución, que controla **qué puede hacer** la función.

### Variables de entorno

Las variables de entorno guardan configuración separada del código: el nombre de una tabla, un nivel de registro, el nombre de una etapa. En conjunto están limitadas a 4 KB por función. Lambda las cifra en reposo con una clave administrada por AWS de forma predeterminada, y puede elegir una **clave KMS administrada por el cliente** para tener más control. Para secretos como las contraseñas, una variable de entorno no es el mejor lugar, porque cualquiera con acceso de lectura a la configuración puede verla. Guarde los secretos en AWS Secrets Manager o en SSM Parameter Store y recupérelos al arrancar (consulte las lecciones de seguridad). Leer la configuración del entorno permite que el mismo paquete se ejecute en desarrollo, pruebas y producción.

### Paquete de despliegue: ZIP o imagen de contenedor

Despliega el código como un **archivo .zip** (50 MB comprimido si se sube directamente, 250 MB descomprimido incluidas las capas) o como una **imagen de contenedor** de Amazon ECR (hasta 10 GB). Use una imagen para dependencias grandes, como bibliotecas de aprendizaje automático, o cuando su equipo ya construye contenedores. Los archivos zip más grandes pasan por S3.

### Capas

Una **capa** es un archivo zip con bibliotecas, un runtime personalizado u otros archivos que adjuntas a funciones. Se extrae en `/opt`. Una función puede usar hasta cinco capas. Las capas mantienen pequeño el paquete de la función, permiten que muchas funciones compartan una misma dependencia y le dejan actualizar una biblioteca en un solo lugar. Cada versión de función apunta a una **versión** concreta de la capa, así que adjuntar una nueva versión de capa requiere una nueva configuración de función.

### Versiones y alias

Cada función tiene `$LATEST`, que puede editar. **Publicar una versión** toma una instantánea inmutable del código y la configuración, con un número (1, 2, 3). Un **alias** es un puntero con nombre a una versión, como `prod` o `staging`. Las fuentes de eventos y los llamadores usan el ARN del alias, así que promueve una versión moviendo el alias sin cambiar ningún llamador. Un alias puede repartir el tráfico entre dos versiones mediante **pesos**, por ejemplo 90% a la versión 5 y 10% a la versión 6, lo que le da un despliegue canario.

### Extensiones

Las **extensiones de Lambda** se ejecutan junto a su función en el mismo entorno para integrar herramientas de monitoreo, seguridad o configuración, por ejemplo una capa que envía telemetría o guarda en caché secretos. Se inician en la fase de inicialización y pueden ejecutarse durante la invocación y después de ella.

### Disparadores y destinos

Un **disparador** es lo que invoca la función: API Gateway, S3, SQS, EventBridge, un flujo y muchos otros. Los **destinos** envían el resultado de una invocación asíncrona, éxito o fallo, a otro servicio (se explica en la lección de manejo de errores).

## Cómo funciona en la práctica

Corrija los tres síntomas del escenario.

1. **Tiempo límite y memoria.** Las fotos grandes necesitan CPU y tiempo. Suba la memoria (lo que también sube la CPU) y el tiempo límite, y luego mida. Configurar 2,048 MB y un tiempo límite de 60 segundos es un primer intento típico.
2. **Configuración por entorno.** Sustituya el nombre de la base de datos escrito en el código por una variable de entorno.
3. **Permiso.** Añade al **rol de ejecución** una instrucción que permita `s3:PutObject` en el prefijo del bucket de salida.

Con AWS CLI v2:

```bash
aws lambda update-function-configuration \
  --function-name image-resize \
  --memory-size 2048 --timeout 60 \
  --environment 'Variables={TABLE_NAME=thumbs-staging,LOG_LEVEL=INFO}'

aws lambda publish-version --function-name image-resize --description "resize v6"

aws lambda create-alias --function-name image-resize \
  --name prod --function-version 5

# envía el 10 por ciento del tráfico de prod a la versión 6
aws lambda update-alias --function-name image-resize --name prod \
  --function-version 5 \
  --routing-config 'AdditionalVersionWeights={"6"=0.1}'
```

La política añadida al rol:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::photo-uploads/*"
  },{
    "Effect": "Allow",
    "Action": ["s3:PutObject"],
    "Resource": "arn:aws:s3:::photo-thumbs/*"
  }]
}
```

En el código, lee el entorno una sola vez, fuera del manejador, para que un entorno ya activo lo reutilice:

```python
import os, boto3

TABLE = os.environ["TABLE_NAME"]           # se lee una vez por entorno
dynamodb = boto3.resource("dynamodb")      # clientes creados fuera del manejador
table = dynamodb.Table(TABLE)

def handler(event, context):
    # solo trabajo por invocación
    return {"remaining_ms": context.get_remaining_time_in_millis()}
```

El objeto `context` expone el nombre de la función, la versión, el id de la solicitud y `get_remaining_time_in_millis()`, que sirve para detener bucles largos antes de que llegue el tiempo límite. Después de promover la versión 6 al 100% del alias, revertir es una actualización de alias de una línea, y los llamadores no cambian.

### Ajustes de un vistazo

| Ajuste | Límite o valor predeterminado a recordar | Efecto |
|---|---|---|
| Memoria | 128 a 10,240 MB | La CPU aumenta con la memoria |
| Tiempo límite | Hasta 1,800 segundos | Invocación bajo demanda |
| Variables de entorno | 4 KB en total | Configuración, no un almacén de secretos |
| Capas | Hasta 5 por función | Dependencias compartidas en `/opt` |
| `/tmp` | 512 a 10,240 MB | No duradero, no compartido |
| Paquete zip | 50 MB comprimido, 250 MB descomprimido | Use S3 para subir archivos ZIP más grandes. El límite tras la descompresión se mantiene. |
| Imagen de contenedor | Hasta 10 GB | Se envía a ECR |

## Errores comunes

- **Confundir el rol de ejecución con la política de recursos.** Un "acceso denegado" al llamar a S3 desde la función es un problema del rol de ejecución. Un "acceso denegado" cuando S3 o API Gateway invocan la función es un problema de la política de recursos.
- **Poner secretos en variables de entorno sin protección.** Cualquiera con acceso a la configuración puede leerlos. Use un almacén de secretos.
- **Ajustar solo el tiempo límite.** Una función limitada por CPU sigue lenta con poca memoria. Suba la memoria para acelerarla, y el costo puede incluso bajar porque se ejecuta menos tiempo.
- **Apuntar los disparadores a `$LATEST`.** Cambia sin que lo note. Use una versión publicada o un alias.
- **Crear clientes del SDK dentro del manejador.** Paga la configuración en cada llamada. Créelos en el ámbito global.
- **Tratar `/tmp` como almacenamiento.** Desaparece con el entorno. Use S3, EFS o DynamoDB para datos duraderos.
- **Una capa compilada para el runtime o la arquitectura equivocados.** Una biblioteca nativa compilada para x86_64 falla en arm64.

## Enfoque del examen

- Elija qué ajuste resuelve un síntoma: memoria para la lentitud por CPU, tiempo límite para trabajos largos, manejador para errores de importación, rol de ejecución para el permiso de salida.
- Use variables de entorno para la configuración y conozca su límite de tamaño y la opción de KMS, y use un almacén de secretos para las credenciales.
- Use versiones y alias (con enrutamiento ponderado) para los despliegues y las reversiones.
- Elija entre paquete zip, capas e imagen de contenedor según los límites que decide cada opción.
- Entienda que los límites de cada ajuste de Lambda vienen de la página de cuotas, y que la CPU escala con la memoria.

## Resumen

- Una función es código más runtime, manejador, arquitectura, memoria, tiempo límite, rol, almacenamiento y variables de entorno.
- La memoria determina la CPU. El tiempo límite está acotado. Las variables de entorno suman 4 KB y pueden usar una clave KMS administrada por el cliente.
- Las capas comparten dependencias, hasta cinco por función, montadas en `/opt`.
- Las versiones son inmutables. Los alias apuntan a versiones y pueden repartir el tráfico por peso.
- El rol de ejecución define lo que puede hacer la función; la política basada en recursos define quién puede invocarla.
