---
id: saa-l-1.3c
exam: saa-c03
lang: es
title: "Protección de datos, gobierno y recuperación: controles de S3, Object Lock, Backup y cumplimiento"
summary: "Aplique controles de acceso, retención, clasificación, copias de seguridad y replicación a los datos para cumplir los requisitos de cumplimiento normativo y de recuperación."
---

## Escenario

Un banco regional debe conservar los registros de préstamos sin cambios durante siete años, demostrar que nadie, incluidos los administradores, los ha alterado, restaurar una base de datos a cualquier momento de los últimos 35 días tras una actualización errónea, y mantener una copia de los datos críticos en una segunda Región. También necesita los informes de cumplimiento que AWS publica sobre sus propios controles, para sus propios auditores. El diseño debe conectar las reglas de retención, el control de acceso y la recuperación.

## Lo que necesita saber
### Clasificación y gobierno de los datos

El gobierno empieza por saber qué datos tiene. Clasifique los datos por sensibilidad (público, interno, confidencial, regulado) y etiquételos con etiquetas (tags) para que las políticas puedan seguir las etiquetas. Amazon Macie encuentra datos sensibles en S3. El control de acceso basado en etiquetas (ABAC) permite que las políticas de IAM comparen una etiqueta del principal con una etiqueta del recurso. AWS Lake Formation añade permisos a nivel de columna y de fila para los data lakes. Las políticas de etiquetas de AWS Organizations mantienen las etiquetas coherentes. AWS Config y Security Hub comprueban que los buckets y los volúmenes estén cifrados y no sean públicos.

### Control de acceso a los datos de S3

S3 ofrece varias capas que se evalúan juntas:

- **Block Public Access** a nivel de cuenta y de bucket anula las ACL y las políticas públicas. Actívelo en todas las cuentas salvo que un bucket deba ser público.
- **Políticas de bucket** para el acceso entre cuentas y condicional (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Propiedad de objetos** definida como "propietario del bucket obligatorio" desactiva las ACL, de modo que las políticas son el único control de acceso.
- **Puntos de acceso** dan a cada aplicación su propio nombre y su propia política para un bucket compartido.
- **URL prefirmadas** dan acceso limitado en el tiempo a un solo objeto.
- **MFA Delete** (con versionado) exige MFA para eliminar versiones o cambiar el versionado.

### Retención e inmutabilidad

El **versionado de S3** conserva todas las versiones de un objeto, de modo que una sobrescritura o un borrado pueden deshacerse. Un borrado añade un marcador de borrado en lugar de eliminar los datos. **S3 Object Lock** ofrece protección de escritura única y lectura múltiple (WORM) y funciona en buckets con versionado. Tiene dos modos de retención:

| Modo | Quién puede quitar la protección antes del final | Uso habitual |
|---|---|---|
| Gobernanza | Usuarios con un permiso especial (`s3:BypassGovernanceRetention`) | Reglas de retención internas con una salida |
| Cumplimiento | Nadie, ni siquiera el usuario raíz. El periodo de retención no se puede acortar. | Normativas que exigen inmutabilidad |

Una **retención legal** (*legal hold*) es independiente de los periodos de retención. Impide el borrado hasta que se quite, y no tiene fecha de caducidad. **S3 Glacier Vault Lock** ofrece un bloqueo similar para los vaults de S3 Glacier. Las **reglas de ciclo de vida** de S3 mueven y caducan objetos, de modo que los datos se borran cuando termina el periodo de retención.

### Copias de seguridad y replicación

**AWS Backup** es un servicio central para la política de copias de seguridad de muchos servicios: EC2 y EBS, RDS y Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway y otros. Un **plan de copias de seguridad** define la programación, la ventana, el ciclo de vida (transición a almacenamiento frío y caducidad) y las reglas de copia. Las copias se guardan en un **almacén de copias de seguridad** (*backup vault*), que puede bloquearse con **Vault Lock** (WORM) y puede copiarse entre Regiones y entre cuentas. AWS Backup admite políticas para toda la organización y marcos de auditoría mediante **Backup Audit Manager**.

Las opciones nativas de cada servicio también importan:

- Las **copias automáticas de RDS** ofrecen recuperación a un punto en el tiempo dentro del periodo de retención (de 1 a 35 días), y las **instantáneas manuales** se conservan hasta que se borran.
- Las **instantáneas de EBS** son incrementales y se almacenan en S3 por debajo. Amazon Data Lifecycle Manager las automatiza.
- **DynamoDB** tiene copias bajo demanda y recuperación a un punto en el tiempo de los últimos 35 días.
- **Replicación de S3**: la replicación entre Regiones (CRR) y la replicación en la misma Región (SRR) copian los objetos nuevos de forma asíncrona y necesitan versionado en ambos buckets. Los objetos existentes se copian con la replicación por lotes (Batch Replication). Replication Time Control añade un objetivo de 15 minutos para la replicación de la mayoría de los objetos.

### Cumplir los requisitos de cumplimiento

AWS comparte la responsabilidad: AWS certifica la infraestructura, y usted debe configurar su carga de trabajo. **AWS Artifact** es el portal de los informes de cumplimiento de AWS (SOC, PCI, ISO) y de los acuerdos. **AWS Audit Manager** recopila pruebas para sus propios controles. Los **conformance packs de Config** y los estándares de Security Hub comprueban la configuración. La selección de Región y las políticas de control de servicios que limitan las Regiones ayudan a cumplir los requisitos de residencia de datos.

## Cómo funciona en la práctica

Diseño para el banco:

1. Cree un bucket con versionado y Object Lock activados desde su creación. Defina una retención por defecto de siete años en modo de cumplimiento.
2. Active Block Public Access, la propiedad "propietario del bucket obligatorio" y SSE-KMS con una clave administrada por el cliente.
3. Configure CRR hacia un bucket en una segunda Región, con una clave de réplica en esa Región.
4. Añada una regla de ciclo de vida que mueva los objetos a S3 Glacier Flexible Retrieval a los 90 días y que caduque las versiones actuales cuando termine el periodo de retención.
5. Cree un plan de AWS Backup para la base de datos RDS: copia diaria con retención de 35 días, una copia a un vault de otra Región y un vault bloqueado.
6. Descargue de AWS Artifact los informes SOC y PCI de AWS para los auditores, y asocie los controles propios del banco en Audit Manager.

La retención por defecto puede definirse desde la CLI:

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

Restauración a un punto en el tiempo anterior a la actualización errónea:

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## Errores comunes

- **Elegir el modo de gobernanza cuando el regulador exige inmutabilidad.** El modo de cumplimiento es el que nadie puede saltarse.
- **Activar Object Lock después de crear el bucket sin planificarlo.** Requiere versionado, y debe planificarlo antes de cargar datos.
- **Esperar que la replicación copie los borrados o los objetos existentes de forma automática.** Los objetos existentes necesitan Batch Replication, y los marcadores de borrado no se replican por defecto.
- **Guardar las copias de seguridad solo en la misma cuenta y Región.** Un compromiso de la cuenta o un suceso regional también se lleva las copias. Copie entre cuentas y entre Regiones.
- **Confundir Artifact con Audit Manager.** Artifact ofrece los informes de AWS. Audit Manager reúne sus pruebas.
- **Depender de las ACL.** Desactívelas con el propietario del bucket obligatorio y use políticas.

## Enfoque del examen

- Elija los modos de Object Lock, las retenciones legales y Vault Lock para los requisitos de retención.
- Combine versionado, MFA Delete y replicación para protegerse frente al borrado.
- Elija AWS Backup para copias de seguridad centrales basadas en políticas, y las funciones nativas para la recuperación a un punto en el tiempo.
- Use Artifact para los documentos de cumplimiento de AWS, y Macie, Config y Lake Formation para el gobierno.
- Diseñe copias entre Regiones y entre cuentas para la recuperación.

## Resumen

- Clasifique y etiquete los datos, y después exija el acceso con políticas, Block Public Access y etiquetas.
- El versionado protege frente a la sobrescritura y el borrado. Object Lock da retención WORM en modo de gobernanza o de cumplimiento.
- AWS Backup centraliza planes de copia, vaults, copias entre Regiones y Vault Lock.
- La replicación de S3 necesita versionado y cubre los objetos nuevos por defecto.
- RDS y DynamoDB ofrecen recuperación a un punto en el tiempo, de hasta 35 días.
- Artifact proporciona los informes de cumplimiento de AWS, y Audit Manager reúne las pruebas de sus controles.
