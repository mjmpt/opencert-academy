---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: es
title: "El modelo de responsabilidad compartida de AWS: seguridad de la nube, seguridad en la nube"
summary: "Qué protege AWS, qué protege el cliente, cómo se mueve la línea entre Amazon EC2, Amazon RDS, AWS Lambda y Amazon S3, y qué controles son compartidos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Inicio de auditoría de seguridad fintech
Una empresa revisa controles para EC2, RDS, Lambda y S3. El auditor separa seguridad de la nube, operada por AWS, de seguridad en la nube, que depende del cliente y varía según el servicio.
:::

## Escenario

Un auditor que revisa una startup de tecnología financiera (fintech) hace tres preguntas en la reunión de inicio. ¿Quién parchea el sistema operativo de sus servidores web en EC2? ¿Quién parchea el motor de base de datos detrás de su instancia de Amazon RDS? ¿Quién decide si el bucket de S3 con los estados de cuenta de los clientes es público? El responsable de seguridad de la startup tiene una semana para enviar respuestas por escrito, y el auditor ha dejado claro que "AWS se encarga de la seguridad" no es una respuesta. El responsable necesita trazar la línea entre AWS y la startup para cada servicio que usa la empresa.

## Lo que necesita saber
### Dos lados de un mismo modelo

AWS divide la seguridad y el cumplimiento en dos partes:

- **AWS es responsable de la seguridad de la nube.** Eso cubre la infraestructura que ejecuta todos los servicios de AWS: las instalaciones, los servidores físicos, la red, la capa de virtualización y el software que ejecuta las partes administradas de cada servicio.
- **El cliente es responsable de la seguridad en la nube.** Eso cubre lo que pone en AWS y cómo lo configura: sus datos, la configuración de identidad y acceso, los sistemas operativos que administra, las reglas de red, el código de la aplicación y las decisiones de cifrado.

El modelo reduce el trabajo del cliente, porque AWS asume las capas físicas y de infraestructura. No elimina el trabajo del cliente. Un bucket mal configurado es un problema del cliente aunque funcione sobre hardware de AWS.

### Lo que cubre AWS

- **Seguridad física** de los centros de datos: control de acceso, vigilancia, cámaras, controles ambientales.
- **Hardware e infraestructura**: servidores, dispositivos de almacenamiento, equipos de red, y su mantenimiento y desecho.
- **Infraestructura global**: Regiones, zonas de disponibilidad y ubicaciones de borde.
- **Capa de virtualización**: el hipervisor que separa las instancias de un cliente de las de otro.
- **Software de los servicios administrados**: por ejemplo, el parcheo del motor de base de datos en Amazon RDS o el entorno de ejecución en AWS Lambda.

### Lo que cubre el cliente

- **Datos del cliente**: qué se almacena, quién puede leerlo y si está cifrado.
- **Administración de identidades y accesos**: usuarios, roles, políticas, MFA.
- **Sistemas operativos invitados** y software de las instancias que administra, incluidos los parches.
- **Configuración de red y cortafuegos**: grupos de seguridad, ACL de red, rutas.
- **Decisiones de cifrado en el cliente y en el servidor**, y protección del tráfico de red.

### La línea se mueve según el servicio

Cuanto más administra AWS, más parte de la pila asume. El lado del cliente nunca llega a cero.

| Servicio | AWS se encarga de | El cliente se encarga de |
|---|---|---|
| **Amazon EC2** (infraestructura como servicio) | Host físico, hipervisor, red | Parches del sistema operativo invitado, software instalado, grupos de seguridad, IAM, datos |
| **Amazon RDS** (base de datos administrada) | Host, SO, parcheo del motor de base de datos, copias de seguridad automatizadas | Usuarios y permisos de la base de datos, acceso de red, configuración de cifrado, datos |
| **AWS Lambda** (sin servidor) | Servidores, SO, parcheo del entorno de ejecución, escalado | Código de la función, permisos de la función, los datos que maneja |
| **Amazon S3** (almacenamiento de objetos) | Infraestructura de almacenamiento, durabilidad | Políticas de bucket, configuración de Block Public Access, elección de cifrado, datos |

### Controles compartidos

Algunos controles tienen una parte de cada lado. AWS los llama controles compartidos:

- **Gestión de parches**: AWS parchea la infraestructura; usted parchea sus sistemas operativos invitados y sus aplicaciones.
- **Gestión de la configuración**: AWS configura sus dispositivos de infraestructura; usted configura sus sistemas operativos, bases de datos y aplicaciones.
- **Concienciación y formación**: AWS forma a sus empleados; usted forma a los suyos.

También existen los **controles heredados**, que el cliente recibe por completo de AWS, como los controles físicos y ambientales. El cliente no prueba las cerraduras de las puertas del centro de datos; confía en los informes de cumplimiento de AWS para eso.

### Siempre del cliente

Sea cual sea el servicio, tres cosas siguen siendo del cliente: los **datos**, quién tiene **acceso** a ellos, y la decisión de **cifrarlos** cuando el servicio ofrece esa opción. Es la forma más corta de recordar el modelo.

## Cómo funciona en la práctica


```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "Cómo cambia la seguridad DE la nube frente a la seguridad EN la nube entre servicios AWS",
  "caption": "Al pasar de Amazon EC2 a RDS, Lambda y S3, AWS administra más capas, pero los datos del cliente, el acceso de IAM y las decisiones de cifrado SIEMPRE siguen siendo responsabilidad del cliente.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    {
      "id": "ec2",
      "role": "Infraestructura (IaaS)",
      "label": "Amazon EC2"
    },
    {
      "id": "rds",
      "role": "Base de datos administrada",
      "label": "Amazon RDS"
    },
    {
      "id": "lam",
      "role": "Sin servidor",
      "label": "AWS Lambda"
    },
    {
      "id": "s3",
      "role": "Almacenamiento abstraído",
      "label": "Amazon S3"
    }
  ],
  "edges": [
    {
      "from": "ec2",
      "to": "rds",
      "label": "AWS administra el SO y el motor de BD"
    },
    {
      "from": "rds",
      "to": "lam",
      "label": "AWS administra el entorno de ejecución y el escalado"
    },
    {
      "from": "lam",
      "to": "s3",
      "label": "AWS administra la capa de almacenamiento"
    }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: el cliente aplica parches al SO invitado y configura Security Groups",
      "note": "AWS protege el centro de datos físico, el hardware anfitrión y el hipervisor. El cliente aplica parches al SO invitado Linux o Windows, configura Security Groups, administra IAM y cifra los datos.",
      "activeNodes": [
        "ec2"
      ],
      "states": {
        "ec2": "SO invitado = cliente"
      },
      "badge": "Mayor flexibilidad y mayor responsabilidad operativa del cliente"
    },
    {
      "label": "2. Amazon RDS: AWS aplica parches al SO anfitrión y al motor de BD dentro de tu ventana",
      "note": "AWS opera las actualizaciones del motor y las copias de seguridad automatizadas cuando están habilitadas. El cliente revisa la ventana de mantenimiento y la retención, prueba restauraciones y es responsable de usuarios de base de datos, Security Groups, cifrado y datos.",
      "activeNodes": [
        "ec2",
        "rds"
      ],
      "activeEdge": "ec2->rds",
      "states": {
        "rds": "Motor de BD = AWS"
      },
      "badge": "El cliente sigue siendo responsable de reglas de firewall, cifrado y usuarios de la BD"
    },
    {
      "label": "3. AWS Lambda: AWS mantiene la plataforma y los entornos administrados",
      "note": "AWS opera los hosts subyacentes. Esta función usa un entorno administrado en modo Auto. El responsable de una función basada en contenedores reconstruye y vuelve a desplegar una imagen actualizada. El código de aplicación, las dependencias, IAM y los datos siguen siendo responsabilidad del cliente.",
      "activeNodes": [
        "rds",
        "lam"
      ],
      "activeEdge": "rds->lam",
      "states": {
        "lam": "Código e IAM = cliente"
      },
      "badge": "No hay servidores que parchear, pero el código y los permisos de IAM siguen siendo tuyos"
    },
    {
      "label": "4. Amazon S3: el cliente es responsable de Bucket Policies, Block Public Access y los datos",
      "note": "AWS opera el almacenamiento y cifra los objetos nuevos en reposo. El cliente revisa S3 Block Public Access y las políticas del bucket, selecciona las claves AWS KMS necesarias y clasifica los datos.",
      "activeNodes": [
        "lam",
        "s3"
      ],
      "activeEdge": "lam->s3",
      "states": {
        "s3": "Datos y acceso = SIEMPRE cliente"
      },
      "badge": "Los datos, el acceso (IAM) y las decisiones de cifrado NUNCA pasan a AWS"
    }
  ]
}
```

```bash
aws s3control get-public-access-block --account-id 111122223333
```


El responsable de seguridad escribe las respuestas para el auditor como una matriz de responsabilidades.

### Responder las tres preguntas

1. **Parches del sistema operativo de EC2**: la startup. Use una línea base de parches automatizada y una ventana de cambios semanal, y guarde el informe como evidencia.
2. **Parches del motor de RDS**: AWS los aplica dentro de la ventana de mantenimiento que elige la startup. La parte de la startup es elegir la ventana y mantener la versión del motor con soporte.
3. **Acceso al bucket de S3**: la startup. Block Public Access está activado a nivel de cuenta, y la política del bucket solo permite lecturas desde el rol de aplicación de declaraciones.

### Comprobar la configuración de S3

La consola de S3 muestra Block Public Access a nivel de cuenta y de bucket. Desde la CLI, el responsable guarda la configuración de la cuenta en la carpeta de evidencias:

La salida muestra cuatro ajustes, todos en true. Activarlos es una decisión del cliente, que es el modelo de responsabilidad compartida en un solo comando.

### Usar evidencias de AWS para los controles de AWS

Para el lado de AWS de la matriz, el responsable descarga los informes de cumplimiento pertinentes de AWS Artifact y los adjunta. El auditor los acepta para los controles físicos y de infraestructura, que se heredan de AWS.

:::predict Prevé antes de comprobar: ¿quién aplica parches al sistema operativo Ubuntu de EC2 y quién aplica parches al motor PostgreSQL de RDS?
El cliente aplica parches al SO invitado de EC2. AWS administra parches del host y motor RDS dentro de la ventana aplicable; el cliente sigue siendo responsable de usuarios, datos y configuración de seguridad.
:::

:::warning Trampas del modelo de responsabilidad compartida
AWS opera infraestructura física. El cliente configura identidades, permisos, datos y controles. Aunque la responsabilidad cambia con servicios administrados, datos y acceso siguen siendo del cliente.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-2.1
Distingue seguridad DE la nube y EN la nube. Compara EC2, RDS, Lambda y S3, e identifica responsabilidades que permanecen siempre con el cliente.
:::

## Errores comunes

- **Pensar que AWS parchea los sistemas operativos invitados de EC2.** En EC2, el sistema operativo es suyo. AWS parchea solo el host y el hipervisor.
- **Pensar que un servicio administrado traslada la responsabilidad de los datos a AWS.** Los datos, el acceso y las decisiones de cifrado siguen siendo del cliente en todos los servicios.
- **Tratar el acceso público de S3 como un ajuste de AWS.** Las políticas de bucket y Block Public Access son configuración del cliente.
- **Olvidar los controles compartidos.** El parcheo, la configuración y la formación tienen cada uno una parte de AWS y una parte del cliente.
- **Suponer que la división es la misma para todos los servicios.** Cambia: EC2 le deja más a usted que RDS, y RDS más que Lambda.

## Enfoque del examen

- Asignar una tarea a AWS o al cliente, por ejemplo la seguridad física a AWS y las reglas del grupo de seguridad al cliente.
- Explicar cómo cambia la responsabilidad entre EC2, RDS, Lambda y S3.
- Reconocer controles compartidos como la gestión de parches y la gestión de la configuración.
- Saber que los datos del cliente, IAM y las decisiones de cifrado siempre permanecen con el cliente.
- Usar correctamente las frases seguridad de la nube y seguridad en la nube.

## Resumen

- AWS protege la nube: instalaciones, hardware, red, hipervisor y software de los servicios administrados.
- El cliente protege lo que pone en la nube: datos, identidades, configuración, sistema operativo invitado y código.
- Cuanto más administrado es el servicio, más asume AWS, pero nunca las decisiones sobre los datos del cliente ni sobre su acceso.
- La gestión de parches, la gestión de la configuración y la formación son controles compartidos.
- Los informes de cumplimiento de AWS Artifact cubren los controles que los clientes heredan de AWS.
