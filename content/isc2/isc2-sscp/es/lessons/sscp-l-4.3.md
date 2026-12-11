---
id: sscp-l-4.3
exam: isc2-sscp
lang: es
title: "Planificación de continuidad del negocio y recuperación ante desastres"
summary: "['La continuidad del negocio mantiene en marcha las funciones esenciales, mientras la recuperación ante desastres restaura los sistemas tras el daño.', 'Los objetivos de tiempo de recuperación y de punto de recuperación cuantifican qué rapidez y qué actualidad debe tener la recuperación.', 'Las copias de seguridad, la replicación y los sitios alternativos deben probarse con restauraciones reales, no suponerse.', 'Los planes asignan responsables, dependencias, deberes de comunicación y soluciones manuales provisionales.', 'Los ejercicios antes de los desastres revelan dependencias ausentes y listas de contactos obsoletas.']"
---

## Escenario

Una inundación cierra la oficina local de una empresa de reclamaciones durante una semana mientras el sistema telefónico y el servidor de archivos permanecen inalcanzables. El personal puede trabajar desde casa si los sistemas vuelven en un día laborable y no se pierden más de cuatro horas de transacciones, pero nadie registró esos objetivos antes de la inundación. La gerencia pregunta cuánto tiempo muerto es tolerable y qué tan recientes deben ser las copias, y la persona líder de TI solo puede ofrecer folletos de proveedores. Esta lección define objetivos de recuperación, estrategias de copia y contenidos de planes para que la próxima interrupción sea un procedimiento ensayado en lugar de una improvisación.

## Lo que necesita saber

### Continuidad frente a recuperación ante desastres

La planificación de continuidad del negocio mantiene en funcionamiento las funciones esenciales durante una interrupción, mediante soluciones provisionales y acuerdos alternativos, mientras la recuperación ante desastres restaura los sistemas, datos e instalaciones subyacentes tras el daño. Una empresa de reclamaciones podría aceptar reclamaciones nuevas por teléfono y formularios en papel durante la semana de inundación, lo cual es continuidad, y después restaurar servidores y redes, lo cual es recuperación. Los planes parten de un análisis de impacto en el negocio: qué procesos importan más, qué daño causa el retraso en horas y días, qué dependencias comparten y qué métodos manuales o alternativos cubren el hueco. Los objetivos de recuperación expresan después las cifras que el negocio debe financiar. El pensamiento de continuidad evita una mentalidad de todo o nada donde el personal espera ocioso hasta que vuelvan los servidores. También saca a la luz dependencias que TI suele pasar por alto, como una sola persona empleada que guarda credenciales de proveedores o un formulario en papel almacenado en la sala inundada. Los enunciados de examen señalan la continuidad con sitios alternativos, procedimientos manuales y lenguaje de función esencial, y la recuperación con lenguaje de restauración, reconstrucción y conmutación por error. Mantenga ambos planes enlazados pero distintos.

### Objetivos de tiempo de recuperación y de punto de recuperación

El objetivo de tiempo de recuperación, abreviado RTO, declara qué rapidez debe restaurarse un servicio tras una interrupción. El objetivo de punto de recuperación, abreviado RPO, declara cuánta pérdida de datos medida en tiempo es aceptable, es decir, que las copias o réplicas no deben ser más viejas que ese punto. Una empresa con RTO de un día laborable y RPO de cuatro horas necesita sistemas de vuelta al día siguiente y datos capturados al menos cada cuatro horas, lo cual apunta a replicación o copias frecuentes y a una vía de restauración probada. Los objetivos más estrictos cuestan más: un RPO cercano a cero implica replicación continua, un RTO cercano a cero implica sitios calientes en espera con conmutación automática. Los objetivos se fijan por servicio según el impacto, no de forma uniforme en todo el entorno. La nómina durante las ejecuciones de pago puede necesitar objetivos más estrictos que un navegador de archivo. Los cálculos y escenarios de examen usan RTO para la tolerancia al tiempo muerto y RPO para la tolerancia a la antigüedad de datos sin ambigüedad. Confundir ambos invierte el diseño: una restauración rápida de datos de una semana incumple un deber de RPO, y datos recientes en sistemas reconstruidos con lentitud incumplen un deber de RTO.

### Estrategias de copia, replicación y sitio

La capacidad de recuperación procede de copias y alternativos acordes con los objetivos. Las copias locales manejan la eliminación accidental y la corrupción con restauración rápida. Las copias fuera del sitio o en la nube sobreviven a la pérdida del edificio. La replicación a un sistema en espera reduce RPO y RTO pero puede replicar fielmente el cifrado de un ransomware o transacciones defectuosas, de modo que las copias inmutables y con separación física añaden una capa de seguridad. Las estrategias de sitio van desde sitios fríos que necesitan reconstrucción completa, a sitios tibios con infraestructura lista para cargar datos, a sitios calientes que espejan la producción para una conmutación casi instantánea. Las soluciones manuales, las instalaciones alternativas y la capacitación cruzada del personal cubren el lado humano. Las pruebas deciden la credibilidad. Las pruebas de restauración en entornos aislados demuestran que las copias son legibles, las dependencias están completas y los tiempos son realistas. Las copias no probadas son esperanzas con marcas temporales. Las respuestas de examen deben hacer corresponder el costo de la estrategia con RTO y RPO, proteger al menos una copia del desastre que se sobrevive e incluir evidencia de pruebas de restauración. Los folletos de proveedores que prometen recuperación sin pruebas no alcanzan ese estándar.

### Contenido del plan, roles y ejercicios

Un plan utilizable nombra la autoridad de activación, roles de incidente, árboles de comunicación, dependencias de sistemas en orden de restauración, contactos de proveedores, procedimientos de sitio alternativo, soluciones manuales y puntos de decisión para declarar el desastre. El orden de restauración importa: identidad, red, bases de datos y aplicaciones rara vez vuelven en una secuencia arbitraria sin ruptura. El personal necesita instrucciones para trabajar durante el hueco, incluidos mensajes a clientes que las autoridades regulatorias acepten. Los ejercicios van desde recorridos de mesa sobre escenarios clave hasta pruebas completas de restauración y simulacros de conmutación. Cada ejercicio actualiza listas de contactos, mapas de dependencias y tiempos. Los planes decaen cuando cambian proveedores, personal y sistemas, de modo que los disparadores de revisión incluyen proyectos importantes e incidentes. Tras un evento real, la recuperación se funde con las lecciones aprendidas del incidente, con cronologías comparadas contra los objetivos de RTO y RPO. Los enunciados de examen ponen a prueba si existen objetivos, responsables, orden de restauración y pruebas. Elija el plan que cuantifica objetivos, asigna una persona responsable capaz de declarar el desastre y demuestra la recuperación mediante ejercicio.

## Cómo funciona en la práctica

La empresa de reclamaciones fija objetivos por servicio y prueba una restauración contra ellos. El extracto siguiente muestra las cifras de plan adoptadas tras la inundación.

```text
Continuity objectives extract, claims firm
Claims intake service:
  RTO 1 business day, RPO 4 hours, manual phone intake bridges the gap
  Restore order: identity, network, claims database, intake application
Customer records database:
  RTO 2 business days, RPO 1 hour by replication to alternate site
  Immutable nightly copy kept offline separate from replication
Payroll system:
  RTO 3 days outside payment run, same day procedure during payment week
Test result this quarter:
  Intake restored to alternate site in 6 hours, data age 2 hours, test passed
  Contact tree reached every required role within 30 minutes
Plan owner declares disaster, next exercise is a full weekend failover test
```

Los objetivos impulsan ahora el gasto en lugar de los folletos. La admisión equilibra rapidez y frescura de datos con un puente manual, la replicación de registros protege el RPO más estricto y los objetivos de nómina cambian con el calendario comercial. La restauración probada importa más: seis horas y dos horas de antigüedad de datos son evidencia, mientras la promesa original del proveedor era marketing. El orden de restauración y una persona responsable nombrada para declarar retiran la improvisación de la próxima inundación. Para el examen, traduzca las historias de interrupción a RTO para el tiempo muerto y RPO para la antigüedad de datos, haga corresponder la estrategia de copia y sitio con esas cifras, proteja una copia del propio desastre y exija evidencia de ejercicio.

### Comparación

| Objetivo o estrategia | Significado | Consecuencia de diseño |
| --- | --- | --- |
| RTO | Tiempo máximo tolerable para restaurar el servicio | Espera más caliente y restauración más rápida cuando el RTO se reduce |
| RPO | Pérdida máxima tolerable de datos medida en tiempo | Replicación o copia más frecuente cuando el RPO se reduce |
| Solución manual provisional | La función esencial continúa sin sistemas | Admisión telefónica y formularios en papel durante el hueco |
| Copia inmutable | Copia que atacantes y accidentes no pueden alterar | Protección sin conexión frente a la propagación de ransomware |
| Prueba de restauración | Prueba de que los objetivos son alcanzables con dependencias | Evidencia cronometrada de simulacro antes del desastre |

El RTO gobierna el tiempo muerto, el RPO gobierna la antigüedad de datos. Las estrategias deben corresponder a ambas cifras y sobrevivir al desastre que planifican, probado mediante restauraciones cronometradas.

## Errores comunes

- Confundir la tolerancia al tiempo muerto del RTO con la tolerancia a la antigüedad de datos del RPO al fijar objetivos.
- Comprar replicación sin una copia inmutable, de modo que la corrupción se replica fielmente.
- Confiar en copias no probadas que fallan por dependencias ausentes durante la recuperación real.
- Escribir planes con objetivos pero sin persona responsable de declarar, orden de restauración ni contactos.
- Imponer un objetivo uniforme a cada servicio sin importar el impacto comercial.

## Enfoque del examen

- Separe las soluciones de continuidad para funciones esenciales de la restauración de sistemas.
- Fije el RTO para el tiempo muerto y el RPO para la antigüedad de datos por servicio a partir del análisis de impacto.
- Haga corresponder las estrategias de copia, replicación y sitio con los objetivos y el costo.
- Proteja al menos una copia de recuperación del desastre que se sobrevive.
- Demuestre los planes con ejercicios cronometrados de restauración, responsables y dependencias actualizadas.

## Resumen

- La continuidad del negocio mantiene en marcha las funciones esenciales, mientras la recuperación ante desastres restaura los sistemas tras el daño.
- Los objetivos de tiempo de recuperación y de punto de recuperación cuantifican qué rapidez y qué actualidad debe tener la recuperación.
- Las copias de seguridad, la replicación y los sitios alternativos deben probarse con restauraciones reales, no suponerse.
- Los planes asignan responsables, dependencias, deberes de comunicación y soluciones manuales provisionales.
- Los ejercicios antes de los desastres revelan dependencias ausentes y listas de contactos obsoletas.
