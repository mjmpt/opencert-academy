---
id: sap-l-4.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: es
title: 'Diseño de estrategias de migración con marcos de AWS: MAP, las 7 R y evaluación de preparación'
summary: MAP estructura evaluación, movilización y migración con puertas financiadas. Los patrones van de retirar y rehost a refactor por aplicación.
  El mapeo de dependencias decide el orden de olas. Una ola piloto prueba la maquinaria antes de escalar. Retirar aplicaciones es la migración
  más barata.
origin: ai-draft
sources:
- url: https://aws.amazon.com/migration-acceleration-program/
  title: AWS Migration Acceleration Program (AWS)
  checked: 2026-12-10
  expect:
  - migration acceleration program
- url: https://docs.aws.amazon.com/aws-certification/latest/solutions-architect-professional-03/solutions-architect-professional-03.html
  title: AWS Certified Solutions Architect Professional (SAP-C03) exam guide (AWS)
  checked: 2026-12-10
  expect:
  - aws certified solutions architect
  - sap-c03
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un minorista con 80 aplicaciones planea salir de su centro de datos en dieciocho meses. El equipo del programa tiene una hoja de cálculo de servidores, ningún patrón de migración acordado, y entusiasmo por reescribir todo a la vez. Finanzas quiere un plan por fases con financiación ligada a hitos. Usted necesita una estrategia de migración construida sobre evaluación, selección de patrones por aplicación y una movilización financiada que pruebe olas antes de comprometer el entorno.
:::

## Lo que necesita saber

### Evaluación y caso de negocio antes del movimiento

AWS Migration Acceleration Program, o MAP, estructura migraciones grandes mediante fases de evaluar, movilizar y migrar con financiación y apoyo de asociados ligados al progreso. La evaluación descubre el entorno: aplicaciones, dependencias, volúmenes de datos, restricciones de licencias, ancho de banda de red y preparación operativa. Los datos de descubrimiento de aplicaciones alimentan el mapeo de dependencias para que la planificación de olas respete la realidad de integración en lugar de listas de servidores. El caso de negocio cuantifica el coste total, el coste evitado de centro de datos, la reducción de riesgo y el coste del retraso, fijando el sobre de financiación de la migración. Los huecos de preparación en habilidades, madurez de landing zone y herramientas operativas se puntúan pronto, porque una ola de migración que aterriza en una landing zone no preparada crea un nuevo legado en la nube.

La salida de la evaluación es una vista de cartera donde cada aplicación tiene responsable, criticidad, lista de dependencias, gravedad de datos, ámbito de cumplimiento y patrón candidato de migración. Las aplicaciones ordenadas por dependencia y preparación de negocio forman olas que realmente pueden ejecutarse. La infraestructura compartida como autenticación, supervisión y copia de seguridad debe aterrizar primero, porque las olas de carga dependen de ella. El examen espera que MAP se describa como un programa por fases con evidencia de evaluación y puertas de financiación, no como una compra de herramientas. Un plan que empieza con replicación de servidores antes del descubrimiento y la preparación de landing zone ha saltado las fases que evitan fallos de ola.

La gobernanza del programa en torno a financiación estilo MAP merece atención porque el dinero de migración moldea el comportamiento. La financiación liberada contra integridad de la evaluación y evidencia de ola piloto premia el rigor de descubrimiento, mientras la financiación liberada contra conteos de servidores movidos premia el lift and shift rápido de los servidores más fáciles y deja varadas aplicaciones difíciles para el plazo. Las métricas de ola informan por tanto sistemas de negocio aceptados por responsables, datos verificados y reversión probada, no instancias lanzadas. La preparación en habilidades se ubica junto a las puertas de financiación, porque un patrón de fábrica que solo entiende una persona ingeniera se vuelve una dependencia de persona clave a escala de producción. Las contribuciones de asociados y proveedores bajo programas de aceleración ayudan con herramientas y evaluaciones, pero la responsabilidad de aceptación de ola permanece con responsables de aplicación que deben verificar la función en el destino. La calidad del descubrimiento de dependencias también decae durante programas largos cuando cambian los entornos origen, así que el refresco del descubrimiento precede a cada ola en lugar de tratar la evaluación inicial como verdad permanente. Los patrones de escenario de examen para migración se centran en estas mecánicas de programa, donde la respuesta ganadora secuencia evaluación, selección de patrones, prueba de movilización y olas con puertas bajo restricciones de plazo y financiación que una respuesta solo de herramientas ignora.

### Los patrones de migración, conocidos como las 7 R

Rehost levanta y desplaza la carga con cambio mínimo, adecuado para salidas urgentes y cargas cuyo valor es el servicio de negocio en lugar de la plataforma. Replatform hace optimizaciones dirigidas en la nube como mover una base de datos autogestionada a RDS manteniendo la arquitectura de aplicación. Repurchase pasa a un producto SaaS, terminando la operación del sistema actual. Refactor o rearchitect rediseña la aplicación para patrones nativos de la nube, con mayor coste y valor potencial. Retire apaga sistemas redundantes descubiertos durante la evaluación. Retain mantiene una carga en instalaciones locales por una razón definida como latencia o regulación, con una fecha de revisión. Relocate mueve infraestructura a nivel de hipervisor sin cambios en invitadas donde aplica el soporte de AWS VMware, y a veces se cuenta dentro de variantes de rehost en enumeraciones antiguas.

La selección de patrones es por aplicación y basada en evidencia. Una herramienta interna básica sin diferenciación es candidata a repurchase o retire. Un sistema estable de ingresos bajo un plazo de salida del centro de datos es candidato a rehost con optimización aplazada. Un sistema pesado en bases de datos con dolor de licencias es candidato a replatform. Un producto diferenciador que falla al escalar es el candidato a refactor donde la inversión retorna. Aplicar refactor a todo maximiza el riesgo y el retraso del programa, mientras rehostear todo deja varado el valor de optimización. La cartera profesional mezcla patrones deliberadamente y aplaza la optimización explícitamente donde rehost compra tiempo.

### Movilización y preparación para ejecutar olas

La movilización construye la maquinaria que usa cada ola: cuentas y barandillas de landing zone, conectividad de red, federación de identidad, herramientas de migración, runbooks de ola y equipos entrenados. Una pequeña ola piloto prueba la maquinaria de extremo a extremo, incluida reversión, observabilidad e informes de coste, antes de que escalen las olas de producción. Las fábricas de migración se forman para patrones repetibles, donde muchas aplicaciones similares se mueven mediante una canalización estandarizada con variación por aplicación tratada por configuración en lugar de proyectos a medida. La gobernanza sigue puertas de preparación de ola: despeje de dependencias, ensayo de migración de datos, ventana de corte, disparador de reversión y backlog de optimización tras la migración.

La financiación ligada a hitos estilo MAP libera inversión cuando las olas se prueban, lo que protege al programa de un compromiso big bang. La preparación operativa corre en paralelo: runbooks, guardias, copia de seguridad y supervisión para patrones en la nube se ensayan en la ola piloto para que las olas de producción hereden operaciones funcionales. El examen espera que las personas candidatas secuencien preparación, piloto, fábrica y olas, y nombren el patrón por aplicación de las 7 R con una justificación ligada a evidencia de plazo, diferenciación, licencia y dependencias.

## Cómo funciona en la práctica

Puntúe la cartera, asigne un patrón por aplicación y construya la landing zone antes de la primera ola. El bloque de comandos enumera tareas de herramientas de migración que la ola piloto usará para verificar la salud de la replicación.

```bash
aws datasync list-tasks --region us-east-1
aws dms describe-replication-tasks --region us-east-1
```

Paso 1: descubra aplicaciones, dependencias, volúmenes de datos y licencias, y registre criticidad, ámbito de cumplimiento y responsables. Identifique pronto candidatas a retire y repurchase porque reducen cada ola posterior.

Paso 2: asigne un patrón por aplicación de las 7 R con una justificación de un párrafo que referencie presión de plazo, diferenciación, coste de licencias y restricciones de dependencias. Secuencie olas por orden de dependencias con servicios compartidos primero.

Paso 3: movilice la landing zone, conectividad, identidad, copia de seguridad, supervisión y herramientas de fábrica de migración. Ejecute una ola piloto con una aplicación representativa por patrón principal y ensaye la reversión.

Paso 4: ejecute olas de producción mediante la fábrica, someta cada ola a puertas basadas en resultados de ensayo, y financie el programa contra hitos de ola con un backlog de optimización registrado para aplicaciones rehosteadas en lugar de perdido.

### Comparación

| Patrón | Elíjalo cuando | Nota de programa |
| --- | --- | --- |
| Rehost | El plazo de salida del centro de datos domina | Backlog de optimización registrado para después |
| Replatform | Hay claras victorias con servicios administrados dirigidos | La base de datos pasa a servicios estilo RDS o Aurora |
| Repurchase | Necesidad básica con un producto SaaS viable | Termina la operación del sistema actual |
| Refactor | Un producto diferenciador falla a patrones en la nube | Mayor inversión, por fases según porciones de valor |
| Retire o retain | Redundante o limitado por regulación | Retain lleva fecha de revisión, retire es reducción inmediata de ámbito |

:::predict La evaluación de cartera descubre una aplicación con una fecha límite para salir del centro de datos, dependencias ascendentes sin resolver y una prueba piloto de zona de aterrizaje que aún no ha probado la reversión. ¿Debe pasar a la próxima ola de producción?
Todavía no la incluya en una ola de producción. Actualice las pruebas de dependencias, complete en una prueba piloto representativa la zona de aterrizaje y la evidencia de reversión; después, seleccione y justifique el patrón de migración y condicione la ola a la aceptación del responsable.
:::

```oca-lab
{
  "id": "sap-l-4.1-branch",
  "type": "branch",
  "title": "Establecer la puerta de control de la ola de migración",
  "prompt": "Revise las pruebas en cada punto de decisión y elija la acción que corresponda.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La evaluación detecta una aplicación con dependencias sin resolver. La prueba piloto de la zona de aterrizaje no ha probado la reversión. ¿Debe avanzar a la migración de producción?",
      "choices": [
        {
          "label": "Inicie la replicación ahora porque la fecha límite de salida del centro de datos importa más que las pruebas de preparación de la ola.",
          "verdict": "avoid",
          "outcome": "La replicación comenzaría mientras las dependencias y la preparación para revertir siguen sin resolverse.",
          "explain": "Una fecha límite no reemplaza el descubrimiento de dependencias ni una prueba representativa de reversión; mantenga la carga de trabajo en espera hasta cumplir la puerta de control."
        },
        {
          "label": "Manténgala fuera de la ola de producción, actualice las dependencias y complete primero pruebas representativas del piloto y la reversión.",
          "verdict": "best",
          "outcome": "La aplicación queda fuera de la migración de producción hasta que se entiendan sus dependencias y su ruta de reversión.",
          "explain": "Actualice el mapa de dependencias y recopile resultados del piloto y la reversión antes de aprobar la ola de producción.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Después de que el piloto valida la zona de aterrizaje, el responsable confirma que la aplicación es estable y no hay motivo de diferenciación para rediseñarla, pero la fecha límite está cerca. ¿Qué propuesta de migración corresponde?",
      "choices": [
        {
          "label": "Realojarla con una lista documentada de optimizaciones posteriores a la migración y una puerta de aceptación del responsable.",
          "verdict": "best",
          "outcome": "El realojamiento corresponde a una aplicación estable sin necesidad actual de rediseño y con una fecha límite cercana, manteniendo las optimizaciones como trabajo de seguimiento registrado.",
          "explain": "Registre la lista de optimizaciones y la puerta de aceptación del responsable para que la rapidez de la migración no elimine el trabajo de mejora posterior."
        },
        {
          "label": "Refactorice la aplicación antes de migrar, pese a que no hay necesidad de diferenciación y la fecha límite está próxima.",
          "verdict": "avoid",
          "outcome": "Un rediseño innecesario añade alcance y tiempo sin pruebas de que ayude a cumplir la fecha límite cercana.",
          "explain": "Elija la refactorización cuando exista una razón de negocio o técnica; las pruebas indicadas favorecen una propuesta de realojamiento acotada."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Empezar la replicación de servidores antes de que existan descubrimiento, landing zone y planificación de dependencias de ola.
- Asignar refactor a cada aplicación porque cloud native suena moderno.
- Ignorar candidatas a retire, que reducen olas y necesidades de financiación gratis.
- Saltarse una ola piloto y escalar una fábrica no probada a aplicaciones de producción.
- Programar olas por orden de lista de servidores sin mapeo de dependencias.
:::

:::exam-lens Enfoque del examen
- Evalúe el entorno y construya el caso de negocio antes de que empiece el movimiento.
- Seleccione un patrón de migración por aplicación de las 7 R con evidencia.
- Movilice landing zone, habilidades y herramientas, luego pruébelo con una ola piloto.
- Ejecute olas repetibles mediante una fábrica de migración con puertas de preparación.
- Aplace explícitamente la optimización para cargas rehosteadas en lugar de perderla.
:::

## Resumen

- MAP estructura evaluación, movilización y migración con puertas financiadas.
- Los patrones van de retirar y rehost a refactor por aplicación.
- El mapeo de dependencias decide el orden de olas.
- Una ola piloto prueba la maquinaria antes de escalar.
- Retirar aplicaciones es la migración más barata.
