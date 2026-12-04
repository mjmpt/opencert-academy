---
id: saa-l-1.3
exam: saa-c03
lang: es
title: "Cifrado de datos en reposo: AWS KMS, políticas de clave y cifrado del almacenamiento"
summary: "Elija el cifrado y la gestión de claves adecuados para los datos en reposo, incluidos los tipos de clave de KMS, las políticas de clave, las concesiones y el cifrado en S3, EBS, RDS y DynamoDB."
---

## Escenario

Una empresa de pagos guarda registros relacionados con tarjetas en buckets de S3, volúmenes EBS, bases de datos RDS y tablas de DynamoDB. Un auditor hace tres preguntas: quién puede usar las claves de cifrado, si la empresa puede demostrar que una clave solo la usó una aplicación aprobada, y si la empresa puede desactivar bajo demanda el acceso a todos los datos de un cliente. La configuración actual depende de claves de cifrado por defecto que nadie gestiona.

## Lo que necesita saber
### Por qué cifrar en reposo y dónde están las claves

El cifrado en reposo protege los datos almacenados si los soportes o las copias de seguridad quedan expuestos. La pregunta de diseño es quién controla la clave. AWS KMS es el servicio gestionado para crear y controlar claves. Las claves de KMS nunca salen de KMS sin cifrar. Los servicios llaman a KMS para cifrar claves de datos pequeñas, y los datos en sí se cifran con esas claves de datos. Este patrón se llama **cifrado de sobre** (*envelope encryption*): una clave de datos cifra los datos, y una clave de KMS cifra la clave de datos. La clave de datos cifrada se guarda junto a los datos.

### Tipos de claves de KMS

| Tipo | Quién la gestiona | Rotación | Coste y control |
|---|---|---|---|
| Clave propiedad de AWS | AWS, compartida entre cuentas, invisible para usted | AWS decide | Sin cargo, sin control ni auditoría |
| Clave administrada por AWS (`aws/s3`, `aws/ebs` y similares) | AWS la crea en su cuenta | Rotación automática cada año | Visible, no puede editar su política |
| Clave administrada por el cliente | Usted | Rotación automática opcional (por defecto un año, configurable), o manual | Cargos mensuales y por solicitud, control total de la política |

Las claves son **simétricas** (AES-256-GCM, la opción por defecto y la que usan la mayoría de servicios) o **asimétricas** (RSA o ECC, para firmar o para cifrar fuera de AWS). El material de la clave puede generarlo KMS, importarse (material propio) o guardarse en un almacén de claves personalizado respaldado por CloudHSM. Las claves multirregión comparten el mismo ID de clave y el mismo material en varias Regiones, para la replicación entre Regiones y la recuperación ante desastres.

### Políticas de clave, concesiones e IAM

Cada clave de KMS tiene una **política de clave**, que es el control de acceso principal. Una política de clave que permite el principal raíz de la cuenta habilita también que las políticas de IAM concedan acceso a la clave. Sin esa instrucción, las políticas de IAM por sí solas no hacen nada con esa clave. El acceso es, por tanto, la combinación de la política de clave, las políticas de IAM y las **concesiones** (permisos temporales y programáticos que servicios como EBS y RDS crean cuando usan una clave en su nombre). Separe las funciones en la política de clave: los administradores de claves (crear, rotar, desactivar) no son necesariamente los usuarios de la clave (cifrar, descifrar, generar una clave de datos). Use condiciones como `kms:ViaService` para permitir una clave solo a través de S3 o EBS, y `kms:EncryptionContext` para vincular el uso a un contexto. Para el uso entre cuentas, la política de clave debe permitir la otra cuenta, y esa otra cuenta debe conceder acceso a sus principales en IAM.

Desactivar una clave o programar su eliminación (periodo de espera de 7 a 30 días) hace ilegibles todos los datos cifrados con ella. Esa es la respuesta de "destrucción criptográfica" (*crypto-shredding*) para la tercera pregunta del auditor, y también un riesgo si se hace por error.

### Cifrado en los principales servicios de almacenamiento

- **Amazon S3**: todos los objetos nuevos se cifran en reposo por defecto con **SSE-S3** (claves administradas por S3, AES-256). Alternativas: **SSE-KMS** (clave de KMS, con auditoría en CloudTrail y control por clave), **DSSE-KMS** (dos capas), **SSE-C** (clave proporcionada por el cliente en cada solicitud) y cifrado en el cliente. Las Bucket Keys reducen el coste de las solicitudes a KMS en SSE-KMS.
- **Amazon EBS**: el cifrado usa KMS y protege el volumen, sus instantáneas, los datos que circulan entre el volumen y la instancia, y los volúmenes creados a partir de instantáneas. Puede activar el cifrado por defecto a nivel de cuenta por Región. El cifrado no tiene un efecto notable en el rendimiento de los tipos de instancia actuales. Una instantánea sin cifrar se puede copiar en una cifrada.
- **Amazon RDS y Aurora**: el cifrado se elige en el momento de la creación. Las copias de seguridad, instantáneas, réplicas de lectura y registros de una instancia cifrada también se cifran. Para cifrar una base de datos existente sin cifrar, copia una instantánea con el cifrado activado y la restaura.
- **Amazon DynamoDB**: siempre se cifra en reposo. Puede elegir una clave propiedad de AWS (por defecto), una clave administrada por AWS o una clave administrada por el cliente.
- **Amazon EFS y FSx**: cifrado en reposo definido al crear el sistema de archivos, con claves de KMS.
- **CloudTrail, CloudWatch Logs, Secrets Manager, SQS, SNS y las variables de entorno de Lambda** admiten todos KMS.

### Otros servicios de claves

**AWS CloudHSM** le da módulos de seguridad de hardware dedicados y de un solo inquilino dentro de su VPC, que usted controla. Elíjalo cuando una normativa exija la custodia exclusiva de las claves. **AWS Encryption SDK** admite el cifrado de sobre en el cliente. Las cuotas de KMS importan a gran escala: tasas de solicitud altas contra una sola clave pueden sufrir limitaciones, otra razón para usar Bucket Keys de S3 o la caché de claves de datos.

## Cómo funciona en la práctica

Cómo corregir la empresa de pagos:

1. Cree una clave administrada por el cliente `payments-data` por entorno, con una política que separe administradores y usuarios, y active la rotación automática.
2. Use SSE-KMS para el bucket de S3 y configure el cifrado por defecto con esa clave. Añada una política de bucket que deniegue `PutObject` sin la cabecera de cifrado correcta.
3. Active el cifrado por defecto de EBS en cada Región y defina la clave por defecto.
4. Cree las nuevas bases de datos RDS cifradas restaurando copias cifradas de instantáneas.
5. Cree las tablas de DynamoDB con la clave administrada por el cliente.
6. Revise en CloudTrail los eventos `Decrypt` y `GenerateDataKey` por rol de aplicación.

Instrucciones de la política de clave para la separación de funciones:

```json
{
  "Sid": "AllowUseOfKeyViaS3AndEBS",
  "Effect": "Allow",
  "Principal": { "AWS": "arn:aws:iam::111122223333:role/payments-app" },
  "Action": ["kms:Encrypt", "kms:Decrypt", "kms:GenerateDataKey*", "kms:DescribeKey"],
  "Resource": "*",
  "Condition": { "StringEquals": { "kms:ViaService": ["s3.eu-west-1.amazonaws.com", "ec2.eu-west-1.amazonaws.com"] } }
}
```

Cifrar una instantánea de EBS existente desde la CLI:

```bash
aws ec2 copy-snapshot --source-region eu-west-1 --source-snapshot-id snap-0123456789abcdef0 \
  --encrypted --kms-key-id alias/payments-data
```

## Errores comunes

- **Suponer que un permiso de IAM basta para KMS.** La política de clave también debe permitir el acceso, directamente o habilitando las políticas de IAM.
- **Usar claves administradas por AWS cuando la auditoría exige control.** No puede editar su política ni desactivarlas.
- **Intentar cifrar una instancia RDS existente en su sitio.** Usa una copia de instantánea.
- **Eliminar una clave para ahorrar dinero.** Todos los datos bajo ella quedan irrecuperables tras el periodo de espera.
- **Compartir una instantánea cifrada con una clave administrada por AWS.** Otras cuentas no pueden usar esa clave. Use una clave administrada por el cliente.
- **Ignorar los costes y los límites de las solicitudes a KMS.** Las Bucket Keys y la caché los reducen.

## Enfoque del examen

- Elija el tipo de clave que encaje con los requisitos de control, auditoría y coste.
- Escriba o lea una política de clave, y explique la diferencia entre política de clave, política de IAM y concesiones.
- Seleccione las opciones de cifrado por servicio, incluidas las variantes SSE de S3, el cifrado por defecto de EBS y el cifrado de instantáneas de RDS.
- Reconoce CloudHSM para hardware dedicado y las claves multirregión para diseños entre Regiones.
- Use la desactivación o la eliminación de claves para cortar el acceso a los datos.

## Resumen

- KMS usa cifrado de sobre. Las claves nunca salen de KMS en texto plano.
- Las claves administradas por el cliente dan control, ajustes de rotación, políticas y auditoría mediante CloudTrail.
- La política de clave es el control principal. Las políticas de IAM y las concesiones se suman a ella.
- S3 cifra los objetos nuevos por defecto. EBS, RDS, EFS y DynamoDB admiten claves de KMS.
- Las bases de datos y los volúmenes existentes sin cifrar se cifran copiando instantáneas.
- CloudHSM ofrece módulos dedicados cuando la normativa lo exige.
