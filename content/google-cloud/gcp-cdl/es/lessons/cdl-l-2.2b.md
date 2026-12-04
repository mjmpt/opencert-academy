---
id: cdl-l-2.2b
exam: gcp-cdl
lang: es
title: "Clases de Cloud Storage, Autoclass y migración de bases de datos a Google Cloud"
summary: "Cómo Standard, Nearline, Coldline y Archive equilibran el precio de almacenamiento con el acceso, qué hace Autoclass y las formas de migrar o modernizar una base de datos existente."
---

## Escenario

Un despacho de abogados guarda cada expediente durante al menos siete años. Los abogados abren expedientes nuevos todos los días. Los expedientes de casos cerrados se abren unas pocas veces al año por apelaciones. Los de más de tres años casi nunca se tocan, pero hay que conservarlos. El despacho también ejecuta su sistema de facturación en un servidor MySQL autogestionado en su oficina, y la garantía del servidor termina el próximo trimestre. El gerente de TI tiene dos tickets: "Reducir la factura de almacenamiento sin perder nada" y "Sacar la facturación del servidor viejo con el menor tiempo de inactividad posible."

## Lo que necesita saber
### Clases de almacenamiento en Cloud Storage

Cada objeto en Cloud Storage tiene una **clase de almacenamiento**. Todas las clases tienen la misma durabilidad alta y el mismo acceso de baja latencia: lee un objeto en Archive tan rápido como uno en Standard. Lo que cambia es el modelo de precios y el objetivo de disponibilidad.

- **Standard**: sin duración mínima de almacenamiento y sin cargo por recuperación. Ideal para datos "calientes" que se leen a menudo, como expedientes activos, contenido de sitios web o datos en análisis.
- **Nearline**: precio de almacenamiento más bajo, un cargo por recuperación y una **duración mínima de almacenamiento de 30 días**. Para datos que se leen más o menos una vez al mes o menos, como copias de seguridad recientes.
- **Coldline**: más bajo aún, costo de recuperación mayor y una **duración mínima de almacenamiento de 90 días**. Para datos que se leen más o menos una vez por trimestre, como copias de recuperación ante desastres.
- **Archive**: el precio de almacenamiento más bajo, el costo de acceso más alto y una **duración mínima de almacenamiento de 365 días**. Para datos que se guardan por motivos legales o de largo plazo y se leen menos de una vez al año.

La duración mínima significa que usted paga al menos esa cantidad de días aunque borre o mueva el objeto antes.

| Clase | Duración mínima de almacenamiento | Acceso típico | Ejemplo |
|---|---|---|---|
| Standard | Ninguna | Frecuente | Expedientes activos |
| Nearline | 30 días | Más o menos mensual | Copias de seguridad del mes pasado |
| Coldline | 90 días | Más o menos trimestral | Expedientes de casos cerrados |
| Archive | 365 días | Menos de una vez al año | Archivos guardados por retención legal |

### El equilibrio de costos

Las clases más frías cuestan menos para almacenar y más para leer. Poner en Archive datos que se leen a menudo cuesta más, no menos, por los cargos de recuperación y de operaciones. La clase correcta depende de cuántas veces se leen los datos en realidad.

### Reglas de ciclo de vida y Autoclass

Puede fijar la clase por objeto o dejar que lo hagan reglas:

- **Object Lifecycle Management** aplica reglas que usted escribe, como "pasar a Coldline después de 365 días" o "borrar después de siete años".
- **Autoclass** deja que Cloud Storage administre la clase por usted. Mueve con el tiempo los objetos que no se acceden a clases más frías, y devuelve un objeto a Standard cuando se lee. Encaja con buckets cuyos patrones de acceso son desconocidos o mixtos.

Use reglas de ciclo de vida cuando conoce el patrón y tiene una política de retención. Use Autoclass cuando no conoce el patrón y quiere que Google optimice por usted.

### Formas de mover una base de datos

La guía del examen pregunta cómo una organización puede **migrar o modernizar** una base de datos. Hay tres caminos habituales:

1. **Lift and shift a una VM**: instalar el mismo motor de base de datos en Compute Engine. Es lo más rápido, pero usted sigue aplicando parches y haciendo copias de seguridad.
2. **Pasar a un servicio administrado con el mismo motor**: por ejemplo, de MySQL a Cloud SQL for MySQL, o de PostgreSQL a AlloyDB o Cloud SQL for PostgreSQL. Google se encarga de la operación; la aplicación casi no cambia.
3. **Modernizar a otra base de datos**: por ejemplo, de una base de datos comercial a AlloyDB compatible con PostgreSQL, o a Spanner para escala global. Más trabajo, más beneficio a largo plazo.

### Database Migration Service

**Database Migration Service** mueve bases de datos a Google Cloud con un tiempo de inactividad mínimo. Admite:

- **Migraciones homogéneas**: la misma familia de motor, como de MySQL a Cloud SQL for MySQL, o de PostgreSQL a AlloyDB for PostgreSQL.
- **Migraciones heterogéneas**: motores distintos, como de Oracle a PostgreSQL. Ayuda a convertir esquemas y código, con funciones de conversión impulsadas por Gemini.

Funciona copiando los datos existentes y luego replicando los cambios de forma continua, de modo que el origen sigue en línea hasta un corte breve.

| Camino | Esfuerzo | Operación después | Cuándo encaja |
|---|---|---|---|
| Base de datos en una VM | Bajo | La opera usted | Versión sin soporte, salida rápida del hardware |
| Mismo motor, administrado | Bajo a medio | La opera Google | MySQL, PostgreSQL, SQL Server estándar |
| Motor nuevo (modernizar) | Alto | La opera Google | Reducir costos de licencias, necesitar nueva escala o funciones |

## Cómo funciona en la práctica

El gerente de TI escribe los dos planes en una sola solicitud de cambio.

```text
CR-2208  Case files and billing database
Part A: storage
  Bucket: firm-case-files (region: europe-west2)
  New files: Standard
  Lifecycle rules:
    age 365 days   -> Coldline
    age 1095 days  -> Archive
    age 2555 days  -> delete (7-year retention), legal hold excluded
  Bucket: firm-scans-misc  -> Autoclass on (access pattern unknown)
Part B: billing database
  Source: MySQL 8.0 on office server
  Target: Cloud SQL for MySQL, high availability on
  Tool: Database Migration Service (homogeneous, continuous)
  Steps: full copy -> continuous replication -> test reports
         -> freeze writes 18:00 Friday -> promote -> repoint app
  Expected downtime: minutes during cutover
```

### Por qué estas elecciones

Los expedientes activos se quedan en Standard porque los abogados los abren todos los días. Después de un año, la mayoría de los expedientes dejan de usarse, así que Coldline ahorra dinero y sigue permitiendo leerlos al instante si llega una apelación. Después de tres años, Archive es el lugar más barato para cumplir la regla de retención. Un bucket de escaneos variados sin un patrón claro recibe Autoclass.

Para la facturación, el despacho mantiene MySQL, así que una migración homogénea a Cloud SQL es el camino de menor riesgo. Google asume las copias de seguridad, los parches y la conmutación por error. La cadena de conexión de la aplicación es el cambio principal.

### Revisar la factura

Al mes siguiente, el reporte de almacenamiento muestra la mayoría de los bytes en Coldline y Archive. El despacho también deja de pagar el contrato de soporte del servidor viejo. La opción de modernización (pasar la facturación a otro motor) queda anotada para una revisión posterior, no se hace ahora.

## Errores comunes

- **Suponer que Archive es lento de leer.** En Cloud Storage todas las clases tienen acceso de baja latencia; la diferencia es el precio y la duración mínima.
- **Ignorar las duraciones mínimas de almacenamiento.** Mover o borrar un objeto antes de tiempo igual cobra los días restantes.
- **Poner datos de lectura frecuente en una clase fría.** Los cargos de recuperación pueden costar más que lo ahorrado en almacenamiento.
- **Reescribir una base de datos cuando bastaría una migración administrada.** Empiece por el camino de menor riesgo que cumpla el objetivo.
- **Planear una interrupción larga para la migración.** La replicación continua permite que el origen siga en línea hasta un corte breve.

## Enfoque del examen

- Elija Standard, Nearline, Coldline o Archive según la frecuencia de acceso y la retención.
- Recuerde las duraciones mínimas de almacenamiento de 30, 90 y 365 días.
- Explique cuándo Autoclass es mejor que las reglas de ciclo de vida escritas a mano.
- Describa los caminos para migrar o modernizar una base de datos y qué hace Database Migration Service.

## Resumen

- Las clases de almacenamiento equilibran el precio de almacenamiento con el costo de acceso; la durabilidad es la misma.
- Nearline, Coldline y Archive tienen duraciones mínimas de 30, 90 y 365 días.
- Las reglas de ciclo de vida aplican políticas conocidas; Autoclass administra las clases automáticamente.
- Las bases de datos pueden ir a una VM, a un servicio administrado con el mismo motor o a un motor nuevo.
- Database Migration Service admite migraciones homogéneas y heterogéneas con un tiempo de inactividad mínimo.
