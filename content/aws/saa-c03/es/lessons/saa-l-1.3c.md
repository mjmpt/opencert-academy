---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: es
title: "Protección, gobernanza y recuperación de datos: controles de S3, Object Lock, Backup y cumplimiento"
summary: "Aplique controles de acceso, retención, clasificación, respaldo y replicación de datos para cumplir requisitos de cumplimiento y recuperación."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Escenario

Un banco regional debe conservar los registros de préstamos sin cambios durante siete años, demostrar que nadie incluidos los administradores los alteró, restaurar una base de datos a cualquier punto de los últimos 35 días tras una actualización errónea y mantener una copia de los datos críticos en una segunda Región. También necesita los informes de cumplimiento que AWS publica sobre sus propios controles para los auditores del banco. El diseño debe conectar las reglas de retención, el control de acceso y la recuperación.

## Lo que necesita saber

### Clasificación y gobernanza de datos

La gobernanza comienza sabiendo qué datos conserva. Clasifique los datos por sensibilidad (públicos, internos, confidenciales, regulados) y etiquételos para que las políticas puedan seguir esas etiquetas. Amazon Macie detecta datos sensibles en S3. El control de acceso basado en etiquetas (ABAC) permite que las políticas de IAM comparen una etiqueta de principal con una etiqueta de recurso. AWS Lake Formation añade permisos a nivel de columna y fila para lagos de datos. Las políticas de etiquetas de AWS Organizations mantienen la coherencia de las etiquetas. AWS Config y Security Hub comprueban que los buckets y volúmenes estén cifrados y no sean públicos.

### Controlar el acceso a los datos de S3

S3 ofrece varias capas que se evalúan juntas:

- **Block Public Access** a nivel de cuenta y bucket prevalece sobre las ACL y políticas públicas. Habilítelo en todas las cuentas salvo que un bucket deba ser público.
- **Políticas de bucket** para acceso entre cuentas y condicional (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Object Ownership** ajustado a "bucket owner enforced" deshabilita las ACL para que las políticas sean el único control de acceso.
- **Access points** dan a cada aplicación su propio nombre y política para un bucket compartido.
- **URL prefirmadas** dan acceso por tiempo limitado a un objeto.
- **MFA Delete** (con versionado) exige MFA para eliminar versiones o cambiar el versionado.

### Retención e inmutabilidad

**S3 Versioning** conserva cada versión de un objeto, de modo que una sobrescritura o eliminación se puede deshacer. Una eliminación añade un marcador de eliminación en lugar de borrar los datos. **S3 Object Lock** ofrece protección de escritura única y lectura múltiple (WORM) y funciona en buckets con versionado. Tiene dos modos de retención:

| Modo | Quién puede quitar la protección antes del final | Uso típico |
|---|---|---|
| Governance | Usuarios con un permiso especial (`s3:BypassGovernanceRetention`) | Reglas internas de retención con una salida |
| Compliance | Nadie, incluido el usuario raíz. El periodo de retención no se puede acortar. | Regulaciones que exigen inmutabilidad |

Una **retención legal** (legal hold) es independiente de los periodos de retención. Impide la eliminación hasta que se retire y no tiene fecha de expiración. **S3 Glacier Vault Lock** ofrece un bloqueo similar para bóvedas de S3 Glacier. Las **reglas de ciclo de vida** de S3 pueden mover objetos y expirar versiones elegibles. Expirar una versión actual puede crear un marcador de eliminación. Las versiones protegidas siguen siendo recuperables por ID de versión hasta que su retención y cualquier retención legal permitan eliminarlas.

### Copias de seguridad y replicación

**AWS Backup** es un servicio central de políticas de respaldo para muchos servicios: EC2 y EBS, RDS y Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway y otros. Un **plan de respaldo** define programación, ventana, ciclo de vida (transición a almacenamiento frío y expiración) y reglas de copia. Las copias van a una **bóveda de respaldo** (backup vault), que se puede bloquear con **Vault Lock** (WORM) y copiar entre Regiones y cuentas. Backup admite políticas de toda la organización y marcos de auditoría mediante **Backup Audit Manager**.

Las opciones nativas de cada servicio también importan:

- Las **copias automatizadas de RDS** permiten recuperación a un punto en el tiempo dentro del periodo de retención (1 a 35 días) y los **snapshots manuales** permanecen hasta eliminarse.
- Los **snapshots de EBS** son incrementales y se almacenan en S3 internamente. Amazon Data Lifecycle Manager los automatiza.
- **DynamoDB** ofrece copias bajo demanda y recuperación a un punto en el tiempo durante una ventana configurable de 1 a 35 días.
- **Replicación de S3**: Cross-Region Replication (CRR) y Same-Region Replication (SRR) copian nuevos objetos de forma asíncrona y requieren versionado en ambos buckets. Los objetos existentes se copian con Batch Replication. Replication Time Control añade un objetivo de 15 minutos para replicar la mayoría de los objetos.

### Cumplir requisitos de cumplimiento

AWS comparte la responsabilidad: AWS certifica la infraestructura y usted debe configurar su carga de trabajo. **AWS Artifact** es el portal para los informes de cumplimiento de AWS (SOC, PCI, ISO) y acuerdos. **AWS Audit Manager** recopila evidencia para sus propios controles. Los **paquetes de conformidad de Config** y los estándares de Security Hub comprueban la configuración. La selección de Región y las políticas de control de servicios que limitan Regiones ayudan con los requisitos de residencia de datos.

## Cómo funciona en la práctica

Diseño para el banco:

1. Habilite el versionado y Object Lock en un nuevo bucket de propósito general, o evalúe el procedimiento documentado para un bucket existente. Fije una retención predeterminada de siete años en modo Compliance.
2. Active Block Public Access, propiedad bucket-owner-enforced y SSE-KMS con una clave administrada por el cliente.
3. Configure CRR hacia un bucket en una segunda Región, con una clave réplica en esa Región.
4. Configure transiciones de ciclo de vida tras 90 días y defina por separado la expiración de versiones no actuales. Verifique que las versiones retenidas y retenciones legales sobrevivan a la política de ciclo de vida.
5. Use copia continua con retención de 35 días para la base de datos de origen compatible. Añada una regla de respaldo diario por snapshot y cópiela a una bóveda bloqueada en la Región de recuperación. Trate la copia como un punto de recuperación discreto.
6. Descargue los informes SOC y PCI de AWS desde AWS Artifact para los auditores y asigne los controles propios del banco en Audit Manager.

Adaptado del ejemplo `get-object-lock-configuration` de AWS CLI. Use un bucket de formación de propósito general con versionado que ya tenga Object Lock habilitado. Indique su ID de cuenta real. El comando muestra el valor predeterminado del bucket sin cambiar la retención ni acceder a objetos individuales.

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

Para la configuración del banco, espere `Enabled`, `COMPLIANCE` y `7`. Un campo predeterminado ausente significa que quien revisa debe investigar la regla del bucket. Verifique una versión individual de objeto por separado porque los ajustes explícitos a nivel de versión pueden prevalecer. Apruebe un cambio de aplicación solo tras verificar la regulación, probar con datos de corta duración y confirmar quién controla la clave de cifrado de la réplica durante todo el periodo de retención.

En un ensayo de recuperación, registre la marca de tiempo seleccionada, la hora real de finalización y la primera transacción válida conocida. Si el snapshot copiado es de las 01:00 y la actualización errónea ocurrió a las 14:00, use la copia continua de origen para restaurar a una hora válida anterior a las 14:00 cuando ese origen esté disponible. Si la Región de origen no está disponible, la copia de las 01:00 tiene un punto de recuperación distinto. Pruebe ambas rutas de recuperación y anote ambos resultados medidos.

## Errores frecuentes

- **Elegir el modo Governance cuando el regulador exige inmutabilidad.** El modo Compliance es el que nadie puede omitir.
- **Habilitar Object Lock después de crear el bucket sin planificar.** Requiere versionado y conviene planificarlo antes de cargar datos.
- **Esperar que la replicación copie eliminaciones u objetos existentes de forma automática.** Los objetos existentes requieren Batch Replication y los marcadores de eliminación no se replican por defecto.
- **Mantener las copias solo en la misma cuenta y Región.** Un compromiso de cuenta o evento regional afecta también a las copias. Copie entre cuentas y Regiones.
- **Confundir Artifact y Audit Manager.** Artifact entrega los informes de AWS. Audit Manager recopila su evidencia.
- **Depender de ACL.** Deshabilítelas con bucket owner enforced y use políticas.

## Enfoque del examen

- Elija los modos de Object Lock, retenciones legales y Vault Lock según los requisitos de retención.
- Combine versionado, MFA Delete y replicación para proteger contra eliminaciones.
- Elija AWS Backup para respaldos centrales basados en políticas y funciones nativas para recuperación a un punto en el tiempo.
- Use Artifact para documentos de cumplimiento de AWS y Macie, Config y Lake Formation para gobernanza.
- Diseñe copias entre Regiones y entre cuentas para recuperación.

## Resumen

- Clasifique y etiquete los datos y aplique luego el acceso con políticas, Block Public Access y etiquetas.
- El versionado protege contra sobrescritura y eliminación. Object Lock ofrece retención WORM en modo governance o compliance.
- AWS Backup centraliza planes de respaldo, bóvedas, copias entre Regiones y Vault Lock.
- La replicación de S3 requiere versionado y cubre objetos nuevos por defecto.
- RDS y DynamoDB ofrecen recuperación a un punto en el tiempo de hasta 35 días.
- Artifact aporta informes de cumplimiento de AWS y Audit Manager recopila evidencia de sus controles.
