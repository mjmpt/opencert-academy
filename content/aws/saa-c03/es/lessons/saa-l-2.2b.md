---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: es
title: "Estrategias de recuperación ante desastres: RPO, RTO y los cuatro patrones de DR"
summary: "Elija una estrategia y verifique su punto de recuperación y su tiempo de restauración durante un ejercicio Regional."

sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El servicio de citas tiene una hora para recuperarse
Un grupo hospitalario gestiona sus citas en Fráncfort. Para una interrupción Regional, el hospital fija un objetivo de punto de recuperación de cinco minutos y un objetivo de tiempo de recuperación de una hora. La copia de seguridad se realiza cada noche y se queda en Fráncfort. El responsable debe seleccionar una estrategia, verificar una cita restaurada de principio a fin e informar a recepción cuándo se pueden aceptar nuevas citas.
:::

## Defina los dos tiempos antes de diseñar el entorno

El objetivo de punto de recuperación (RPO) es la pérdida de datos tolerable, medida en tiempo anterior a la interrupción. Si la interrupción simulada comienza a las 14:00 UTC, el objetivo de cinco minutos exige recuperar los cambios realizados hasta las 13:55 como mínimo. Un registro creado a las 13:57 en la base recuperada sirve como prueba si las transacciones anteriores también están intactas. Introduzca registros de prueba en orden. Compruebe el último punto recuperable y busque huecos. Incluya los detalles de las citas y los eventos relacionados que se necesiten para finalizarlas.

El objetivo de tiempo de recuperación (RTO) es el intervalo admisible entre la interrupción y la restauración de un nivel de servicio acordado. La medición empieza a las 14:00 en este ejemplo, aunque el operador solo vea la alarma a las 14:06. El intervalo abarca la detección, la decisión, la preparación de recursos, las pruebas de la aplicación y la reanudación del servicio desde la perspectiva del cliente. Registre cuándo se completa por primera vez el flujo de citas acordado desde la Región de recuperación y con la carga exigida. Que la base de datos esté disponible representa un paso del proceso.

Documente el alcance de cada objetivo. Tal vez se puedan aplazar los recordatorios durante medio día y aun así tener solo una hora para restaurar la gestión de citas. La cola de recordatorios tiene su propio requisito de recuperación y procedimiento de reprocesamiento. El equipo también necesita una definición de infraestructura, la imagen de la aplicación, la configuración de identidad y el runbook accesibles desde el entorno de recuperación.

## Decida qué debe estar en funcionamiento

El [documento técnico de AWS sobre recuperación de desastres](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) compara cuatro estrategias. El RTO y el RPO reales dependen de la carga de trabajo. Use mediciones de los ejercicios para determinar si el diseño alcanza los objetivos.

| Estrategia | Disponible antes del incidente | Pasos para atender a los usuarios |
|---|---|---|
| Copia de seguridad y restauración | Datos recuperables y medios para recrear el entorno | Restaure los datos, despliegue el entorno y pruebe la aplicación antes de dirigir usuarios |
| Pilot light | Datos replicados e infraestructura básica para recibirlos | Despliegue o inicie los componentes de la aplicación, haga accesibles los datos recuperados y amplíe la capacidad |
| Warm standby | Entorno completo en funcionamiento con capacidad reducida | Adapte el acceso a los datos al escenario de recuperación y amplíe la capacidad hasta la demanda de producción |
| Activo-activo en varios sitios | Varios sitios atienden tráfico de producción | Redirija capacidad y tráfico según el diseño de escritura y consistencia |

Un pilot light deja componentes de la aplicación por activar antes de que el sitio pueda procesar solicitudes. Un warm standby ya puede procesarlas con una capacidad reducida. En una base de datos con un único writer, el sitio secundario puede hacer lecturas y comprobaciones mientras el writer sigue en la Región primaria. Compruebe cómo estará disponible la ruta de escritura requerida. Si una réplica debe promocionarse antes de aceptar citas, mida el tiempo de ese paso. En activo-activo, el diseño debe asignar la responsabilidad de las escrituras o usar una capa de datos que admita la concurrencia de la aplicación. Distribuir tráfico entre dos Regiones por sí solo no resuelve los cambios simultáneos de una misma cita.

Compare el coste del entorno en espera con los tiempos medidos del pilot light. Si en un ejercicio con datos replicados el equipo tarda veinte minutos en preparar la capacidad, mida también el resto del flujo. Diez minutos de decisión, diez de recuperación de datos y veinte de pruebas de cliente dejan el ejercicio justo en una hora. Incorpore esos tiempos al runbook y asigne un responsable a cada decisión. Si la activación del pilot light es lenta o irregular en varios ensayos, evalúe mantener un entorno de capacidad reducida en funcionamiento.

AWS Elastic Disaster Recovery replica los datos de los servidores continuamente hacia un área de preparación y permite iniciar instancias de recuperación. Resulta apropiado si la unidad que se debe recuperar es un servidor. Mida las dependencias de la infraestructura recuperada, incluido el acceso a servicios compartidos y el camino del tráfico. AWS Backup puede automatizar las copias planificadas y las operaciones compatibles de copia o restauración. La replicación conserva copias recientes y también puede propagar una eliminación involuntaria. Los puntos de recuperación permiten revisar y volver a un estado anterior.

## Consulte el registro de la restauración y pruebe la aplicación

Las [pruebas de restauración de AWS Backup](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) pueden programar restauraciones desde puntos de recuperación para recursos compatibles. Registran los trabajos y sus tiempos de finalización. Puede informar por separado el resultado de una validación de los datos restaurados. Consulte un trabajo de prueba existente en la Región correspondiente de un entorno aislado. El comando de lectura se basa en la [referencia de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html) y selecciona algunos campos del resultado. Sustituya el identificador de ejemplo.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

Registre los tiempos de creación y finalización del trabajo y consulte el estado de validación si se envió un resultado. Efectúe estas comprobaciones antes de que cierre el periodo de validación y se puedan eliminar los recursos de prueba. Utilice datos sintéticos. Compruebe que los registros esperados existen y que la aplicación de citas puede abrirlos. Cree y lea una cita desechable si el recurso de prueba permite esa operación. Registre la hora del último dato recuperado y la hora a la que completó la cita.

Si el trabajo se completó y la validación falló, compruebe la selección de datos, la configuración de la aplicación y los servicios de los que depende. Si falló el trabajo de restauración antes de cualquier prueba de la aplicación, recoja su mensaje de error y revise los requisitos del recurso y el punto de recuperación antes de intentarlo de nuevo.

## Calcule el resultado del ejercicio Regional

La simulación aplica los patrones de AWS al caso del hospital. Las horas son observaciones ficticias del ensayo. Mida la recuperación de su propio entorno para conocer su comportamiento.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "Mida los dos objetivos de recuperación",
  "caption": "Simulación de un ensayo hospitalario basada en el documento técnico de AWS sobre recuperación de desastres.",
  "trademark": "AWS es una marca comercial de Amazon.com, Inc. o de sus filiales. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "outage",
      "label": "Interrupción",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "Verificar el punto de recuperación",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "Abrir el endpoint de recuperación",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "Completar una cita desde el cliente",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "Inicie la medición del RTO",
      "note": "La interrupción comienza a las 14:00 UTC. Incluya en la medición el tiempo de detección y aprobación.",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "Mida los datos recuperados",
      "note": "El punto de recuperación verificado es las 13:56 UTC. Los cuatro minutos de diferencia cumplen el RPO de cinco minutos.",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "Compruebe el endpoint de recuperación",
      "note": "A las 14:46 UTC, el equipo verifica una escritura en la Región de recuperación y habilita el cambio de tráfico.",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "Mida la restauración del servicio",
      "note": "A las 14:52 UTC, la sonda externa completa una cita con el nivel de servicio acordado. El RTO de 52 minutos cumple el objetivo de una hora.",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

Antes de transferir el tráfico, compruebe el punto de recuperación, el endpoint de escritura y las dependencias disponibles. Ensaye el cambio de Route 53 con un cliente que utilice el resolvedor DNS habitual. Algunos clientes podrían seguir usando una respuesta anterior en caché. Defina cómo impedir escrituras en el antiguo entorno primario tras la interrupción y conciliar las escrituras ya aceptadas antes de devolverle el tráfico. Compruebe capacidad, cuotas Regionales y controles de acceso aplicables al entorno de recuperación.

Si otro ejercicio restaura el servicio en 43 minutos con un punto de recuperación a las 13:52, cumple el RTO de una hora y rebasa el RPO de cinco minutos en tres minutos. Investigue el intervalo entre la última copia disponible y la interrupción. Ampliar la capacidad de la capa web puede acelerar el servicio. Para reducir la pérdida de datos, revise su captura y recuperación.

:::exam-lens Relacione los costes y la recuperación con los requisitos
Si la pregunta permite horas para volver a desplegar un entorno, compare la frecuencia de los puntos de recuperación con la pérdida admitida. Si el servicio debe volver antes, identifique qué partes ya funcionan y cuáles necesitan iniciarse o ampliarse. Mida los datos recuperados y una operación del cliente con sus respectivos objetivos.
:::
