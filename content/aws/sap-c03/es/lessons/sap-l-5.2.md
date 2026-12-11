---
id: sap-l-5.2
exam: sap-c03
lang: es
title: "Diseño de canalizaciones CI/CD: etapas, estrategias de despliegue y reversión"
summary: "['CI construye procedencia; CD promueve el artefacto probado.', 'Blue green intercambia entornos completos; canary desplaza porcentajes medidos.', 'Las rutas de reversión difieren por estrategia y deben diseñarse.', 'Las alarmas, no los temporizadores, deben guiar la progresión canary.', 'El diseño de esquema decide si la reversión es real.']"
---

## Escenario

Las liberaciones son cargas manuales a servidores los viernes por la tarde. Las construcciones ocurren en un portátil de desarrollo, la reversión significa restaurar la copia de la semana pasada del sistema de archivos del servidor, y una liberación mala llegó a cada cliente a la vez. Usted necesita un diseño de canalización con construcción y pruebas automáticas, estrategias de despliegue por etapas y reversión medida que vuelvan la liberación rutinaria y reversible.

## Lo que necesita saber

### Etapas de canalización desde el commit hasta producción

Una canalización de integración y entrega continuas automatiza la ruta desde el commit origen hasta el despliegue en producción. AWS CodePipeline orquesta etapas como origen, construcción con CodeBuild, prueba, despliegue en staging, aprobación y despliegue en producción, con acciones que invocan despliegues de Lambda, CodeDeploy, ECS, EC2 y CloudFormation. CodeBuild ejecuta especificaciones de construcción que compilan, prueban y empaquetan artefactos en CodeArtifact o S3 con identificadores de versión. La infraestructura se despliega con la misma disciplina de canalización que el código de aplicación, así que una liberación es una unidad revisada de commit que cubre ambos. Las acciones de aprobación manual colocan una puerta humana donde el riesgo de negocio lo exige, como migraciones de bases de datos en producción, sin devolver todo el proceso a cargas manuales.

Los detalles de diseño de canalización deciden la fiabilidad. La inmutabilidad de artefactos significa que la construcción probada es la construcción promovida, con la promoción moviendo el mismo artefacto entre entornos en lugar de reconstruir por entorno. El cacheo en construcciones, la ejecución paralela de pruebas y las variables de entorno limitadas por etapa controlan la velocidad. Las notificaciones ante fallos de etapa, el historial de despliegues y el linaje de artefactos responden qué corre en producción y qué commit lo produjo. La carga manual del viernes falla cada una de estas propiedades: procedencia de construcción, promoción probada, despliegue por etapas y reversión están indefinidas.

La observabilidad de canalización es lo que vuelve segura la velocidad de entrega en lugar de simplemente rápida. Los marcadores de despliegue dibujados en paneles de CloudWatch correlacionan cambios de error y latencia con liberaciones en minutos, y el historial de ejecución de canalización vincula un artefacto de producción con commit, log de construcción y aprobaciones para auditoría. El análisis de fallos distingue fallos de construcción, fallos de prueba, fallos de despliegue y fallos de prueba de humo tras el despliegue, cada uno con responsables y correcciones distintas, mientras una sola etapa roja en una canalización monolítica envía cada fallo a la misma cola. Los criterios de promoción entre entornos deben ser explícitos por etapa, como tasas de aprobación de pruebas en staging, resultados de pruebas de humo, tiempo de remojo para canaries y registros de aprobación para producción. Las políticas de retención de artefactos mantienen desplegables candidatas a reversión durante una ventana definida sin acaparar almacenamiento, y la configuración específica de entorno se inyecta en tiempo de despliegue en lugar de hornearse en artefactos por entorno. El problema de liberación del viernes en el escenario fue en última instancia un problema de observabilidad, porque nadie podía ver qué cambio causó qué síntoma. Las canalizaciones que emiten estas señales como salidas de primera clase permiten a personas operadoras responder preguntas de liberación durante incidentes en lugar de reconstruirlas desde el historial de chat.

### Estrategias de despliegue y desplazamiento de tráfico

CodeDeploy admite configuraciones de despliegue que desplazan tráfico gradualmente o al instante entre instancias, contenedores o versiones Lambda, con hooks de ciclo de vida que ejecutan validación antes y después de que se mueva el tráfico. El despliegue blue green ejecuta la versión nueva junto a la vieja e intercambia tráfico en un punto elegido, lo que encaja en aplicaciones que necesitan separación completa de entornos para comparar o reversión instantánea por cambio de tráfico. El despliegue canary desplaza primero un porcentaje pequeño, observa señales de error y latencia, luego progresa. El despliegue rodante sustituye instancias progresivamente con el balanceador absorbiendo la mezcla. Cada estrategia equilibra duración de despliegue frente a tiempo de exposición para una liberación defectuosa.

La reversión es una ruta diseñada por estrategia. La reversión blue green redirige tráfico al entorno viejo inactivo. La reversión canary detiene la progresión y devuelve el porcentaje desplazado. La reversión rodante sustituye instancias de nuevo con el artefacto previo. Los alias Lambda y el enrutamiento ponderado dan reversión a nivel de aplicación para código de función, mientras las migraciones de bases de datos necesitan corrección hacia adelante o diseños compatibles hacia atrás porque la reversión de código no revierte el esquema. Las plataformas sin servidor y de contenedores integran controladores de despliegue que automatizan desplazamientos ponderados con reversión automática basada en alarmas de CloudWatch. El examen espera que las personas candidatas asignen la estrategia a necesidades de reversión y señales de observación en lugar de declarar blue green una respuesta universal.

### Seguridad y procedencia de canalización

Las credenciales de canalización son objetivos de alto valor, porque una canalización comprometida puede desplegar código arbitrario con roles de producción. Los roles de ejecución de canalización se limitan por etapa, las conexiones origen usan OAuth o un grant de conexión limitado con mínimo privilegio, y los artefactos se firman o al menos se verifican por hash entre etapas de construcción y despliegue. CodeArtifact ofrece un repositorio administrado de artefactos con políticas de dominio y repositorio para dependencias internas, reduciendo la exposición de cadena de suministro desde registros públicos. Las acciones de aprobación y la segregación entre roles de commit, aprobación e infraestructura impiden que una identidad haga todo. CloudTrail registra acciones de canalización y despliegue para auditoría.

La observabilidad de despliegues cierra el bucle. Las alarmas de despliegue sobre tasa de errores y latencia para la versión nueva disparan parada o reversión automática en estrategias canary. Las pruebas de humo corren contra tráfico canary antes de la progresión. Las notas de liberación y los marcadores de despliegue en paneles correlacionan incidentes con cambios, que es el hábito de excelencia operativa de volver visibles cambios pequeños reversibles. La respuesta profesional de CI/CD cubre por tanto procedencia de construcción, estrategias por etapas de tráfico con reversión medida, identidad limitada de canalización y progresión guiada por alarmas, no meramente la presencia de una herramienta de canalización.

## Cómo funciona en la práctica

Construya una vez con CodeBuild, promueva el mismo artefacto mediante staging a producción canary con CodeDeploy, y conecte reversión basada en alarmas. El bloque de comandos crea una forma de CodePipeline para el servicio.

```bash
aws codepipeline create-pipeline --pipeline file://pipeline.json --region us-east-1
```

Paso 1: mueva las construcciones a CodeBuild con una especificación de construcción que compile, pruebe y empaquete un artefacto versionado. Guarde el artefacto una vez y promueva ese artefacto idéntico entre entornos.

Paso 2: defina etapas de canalización para origen, construcción, despliegue en staging con pruebas de humo, aprobación manual de producción, y despliegue en producción usando una configuración canary que desplace primero un porcentaje pequeño.

Paso 3: adjunte alarmas de CloudWatch sobre tasa de errores y latencia para la versión canary para detener la progresión y revertir tráfico automáticamente, y registre el marcador de despliegue para correlación de incidentes.

Paso 4: limite roles de canalización y despliegue por etapa, firme o verifique por hash artefactos entre etapas, y ejecute un game day de reversión forzada para que la ruta de reversión esté probada antes de necesitarla en serio.

### Comparación

| Estrategia | Patrón de tráfico | Forma de reversión |
| --- | --- | --- |
| Blue green | Entorno nuevo junto al viejo, intercambio en un punto | Redirigir tráfico de vuelta al entorno viejo inactivo |
| Canary | Un porcentaje pequeño progresa según señales de salud | Detener la progresión y devolver el porcentaje desplazado |
| Rolling | Instancias sustituidas progresivamente tras el balanceador | Sustituir de nuevo con el artefacto previo |
| Alias Lambda ponderado | Enrutamiento por porcentaje entre versiones | Desplazar pesos de vuelta al instante |
| Carga manual big bang | Todo cambia para todas a la vez | Restauración de copia del sistema de archivos bajo presión |

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Reconstruir el artefacto por entorno para que producción ejecute bits no probados.
- Elegir blue green para una migración de base de datos cuyo cambio de esquema no puede revertirse por tráfico.
- Promover canaries sin umbrales de alarma, así la progresión es un temporizador en lugar de evidencia.
- Dar a la canalización un rol amplio de administradora compartido entre cada etapa.
- Liberar el viernes desde un portátil con reversión definida como restauración de copia del servidor.

## Enfoque del examen

- Construya una vez y promueva el artefacto idéntico entre etapas.
- Asigne la estrategia de despliegue a necesidades de reversión y observación.
- Someta la progresión a puertas de alarmas de error y latencia, con aprobación donde el riesgo exige.
- Limite la identidad de canalización por etapa y proteja el linaje de artefactos.
- Mantenga cambios de bases de datos compatibles hacia atrás para que la reversión de código siga siendo viable.

## Resumen

- CI construye procedencia; CD promueve el artefacto probado.
- Blue green intercambia entornos completos; canary desplaza porcentajes medidos.
- Las rutas de reversión difieren por estrategia y deben diseñarse.
- Las alarmas, no los temporizadores, deben guiar la progresión canary.
- El diseño de esquema decide si la reversión es real.
