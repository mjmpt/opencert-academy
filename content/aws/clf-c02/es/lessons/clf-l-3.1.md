---
id: clf-l-3.1
exam: clf-c02
lang: es
title: "Formas de desplegar y operar en AWS: consola, CLI, SDK, CloudFormation y conectividad"
summary: "Cómo acceden las personas y los programas a AWS, por qué la infraestructura como código supera a los clics puntuales, los modelos de despliegue en la nube, híbrido y en instalaciones propias, y las opciones para conectar una sede con AWS."
---

## Escenario

Una empresa de logística construyó su primer entorno de AWS haciendo clics en la consola. Seis meses después, nadie sabe por qué existe una tercera subred, y reconstruir el entorno de pruebas después de un error tardó dos semanas. Los almacenes también necesitan un enlace privado y estable con AWS para el sistema de inventario, que hoy funciona por internet público y se cae en las horas de mayor carga. El líder del equipo recibe dos tickets en el mismo sprint: "Haga que los entornos sean repetibles" y "Decida cómo se conectan los almacenes con AWS".

## Lo que necesita saber
### Formas de acceder a AWS

Todas las formas de trabajar con AWS terminan en el mismo lugar: llamadas a las API de AWS. Las herramientas difieren en quién las usa y en lo repetible que es el resultado.

| Método | Qué es | Ideal para |
|---|---|---|
| **AWS Management Console** | Interfaz web en el navegador | Aprender, tareas puntuales, paneles, revisiones visuales |
| **Aplicación móvil de la consola de AWS** | App para el teléfono | Revisar alarmas y recursos desde cualquier lugar |
| **AWS CLI** | Herramienta de línea de comandos para Windows, macOS y Linux | Scripts y comandos repetibles desde una terminal |
| **AWS CloudShell** | Terminal en el navegador con la CLI ya autenticada | Comandos rápidos sin instalar nada |
| **AWS SDK** | Bibliotecas para Python, Java, JavaScript, .NET, Go y otros | Aplicaciones que llaman a AWS desde el código |
| **Infraestructura como código** | Plantillas o código que describen los recursos | Entornos repetibles bajo control de versiones |

### Operaciones puntuales o procesos repetibles

El examen le pide distinguir estos casos. Una tarea puntual, como revisar una factura o una alarma, encaja en la consola. Todo lo que va a volver a hacer, como construir un entorno o aplicar un parche a 50 servidores, debe escribirse como script o describirse como código. Los procesos repetibles reducen el error humano, hacen que los cambios se puedan revisar y permiten reconstruir rápido.

### Infraestructura como código con AWS CloudFormation

**AWS CloudFormation** le permite crear una **plantilla (template)**, en YAML o JSON, que describe los recursos de AWS que quiere. CloudFormation los crea como una **pila (stack)**, en el orden correcto, y calcula las dependencias. Actualizar la plantilla y la pila cambia los recursos; borrar la pila los elimina. La misma plantilla construye pruebas y producción de forma idéntica, y los cambios pasan por revisión de código. Los **conjuntos de cambios (change sets)** muestran qué cambiará una actualización antes de aplicarla. El **AWS Cloud Development Kit (AWS CDK)** permite a los desarrolladores escribir la misma infraestructura en un lenguaje de programación, y genera plantillas de CloudFormation.

### Modelos de despliegue

El documento técnico de resumen de AWS describe tres modelos de despliegue en la nube:

| Modelo | Qué significa | Ejemplo |
|---|---|---|
| **Nube** | Todas las partes de la aplicación se ejecutan en la nube | Una aplicación nueva de una startup construida solo con servicios de AWS |
| **Híbrido** | Recursos en la nube conectados a sistemas existentes en instalaciones propias | Almacenes en instalaciones propias, aplicación de inventario en AWS |
| **En instalaciones propias (nube privada)** | Recursos en su propio centro de datos, usando virtualización y herramientas de gestión | Una nube privada para un regulador que prohíbe la nube pública |

El híbrido es el modelo más común en empresas consolidadas, porque pocas mueven todo a la vez. No los confunda con los modelos de servicio IaaS, PaaS y SaaS, que describen cuánto gestiona el proveedor.

### Opciones de conectividad

| Opción | Qué es | Cuándo elegirla |
|---|---|---|
| **AWS Site-to-Site VPN** | Túneles IPsec cifrados por internet entre su red y AWS | Rápida de configurar, costo menor; el rendimiento depende de internet |
| **AWS Direct Connect** | Conexión de red privada dedicada desde su sede o un centro de colocación hasta AWS | Ancho de banda y latencia constantes, grandes volúmenes de datos, tráfico fuera de internet público |
| **AWS Client VPN** | VPN administrada para usuarios individuales en portátiles | Personal que trabaja a distancia y necesita recursos privados |

Muchas empresas combinan ambas: Direct Connect como vía principal y Site-to-Site VPN como respaldo. Direct Connect tarda más en configurarse, porque hay que aprovisionar una conexión física.

## Cómo funciona en la práctica

El líder del equipo responde al primer ticket con una plantilla de CloudFormation para la red. Una versión reducida:

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Red de pruebas para la aplicación de inventario
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Ahora cada subred existe por una razón que queda escrita. Desplegarla es un solo comando:

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

El mismo comando con otro nombre de pila y otro parámetro construye un segundo entorno idéntico. La reconstrucción de dos semanas pasa a durar unos minutos.

### Elegir la conexión de los almacenes

```text
Requisito                           VPN     Direct Connect
Operativa en dos semanas            sí      no (plazo del circuito)
Latencia estable en horas pico      no      sí
Tráfico fuera de internet público   no      sí
Costo                               menor   mayor
```

La decisión: empezar ya con Site-to-Site VPN para que los almacenes mejoren de inmediato, pedir Direct Connect para el almacén principal y mantener la VPN como respaldo cuando el circuito esté activo.

### Mantener las operaciones repetibles

El equipo también saca las tareas rutinarias de la consola. El parcheo se ejecuta desde AWS Systems Manager según un calendario, y el registro de cambios es el historial de plantillas en git.

## Errores comunes

- **Construir producción a mano en la consola.** Funciona una vez, pero nadie puede reconstruirla igual. Use CloudFormation para todo lo que vaya a necesitar otra vez.
- **Mezclar modelos de despliegue y modelos de servicio.** Nube, híbrido e instalaciones propias son modelos de despliegue. IaaS, PaaS y SaaS son modelos de servicio.
- **Pensar que Direct Connect va cifrado por defecto.** Es privada y dedicada; los equipos añaden cifrado, por ejemplo una VPN sobre ella, cuando lo necesitan.
- **Elegir Direct Connect cuando la fecha límite es la semana que viene.** Necesita un circuito físico; la VPN se despliega más rápido.
- **Olvidar que la consola, la CLI y los SDK usan las mismas API.** Los permisos se aplican igual sea cual sea la herramienta.

## Enfoque del examen

- Elegir la consola, la CLI, el SDK o la infraestructura como código para una tarea descrita.
- Distinguir las operaciones puntuales de los procesos repetibles, y preferir la automatización para estos últimos.
- Identificar los modelos de despliegue en la nube, híbrido y en instalaciones propias.
- Comparar Site-to-Site VPN, Direct Connect y Client VPN por velocidad de despliegue, consistencia y caso de uso.
- Reconocer las plantillas y pilas de CloudFormation como el servicio de AWS para la infraestructura como código.

## Resumen

- La consola, la CLI, CloudShell y los SDK llaman todos a las mismas API de AWS.
- El trabajo repetible pertenece a scripts o a la infraestructura como código, no a clics manuales.
- CloudFormation construye pilas a partir de plantillas; borrar la pila elimina los recursos.
- Nube, híbrido e instalaciones propias son los tres modelos de despliegue; el híbrido es común en empresas consolidadas.
- Site-to-Site VPN es rápida y va por internet; Direct Connect es un enlace privado dedicado.
