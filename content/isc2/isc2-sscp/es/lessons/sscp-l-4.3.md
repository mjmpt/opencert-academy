---
id: sscp-l-4.3
exam: isc2-sscp
exam_version: exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)
objective_ids:
- sscp-4.3
lang: es
title: Planificación de continuidad del negocio y recuperación ante desastres
summary: La continuidad del negocio mantiene en marcha las funciones esenciales, mientras la recuperación ante desastres restaura los sistemas
  tras el daño. Los objetivos de tiempo de recuperación y de punto de recuperación cuantifican qué rapidez y qué actualidad debe tener la recuperación.
  Las copias de seguridad, la replicación y los sitios alternativos deben probarse con restauraciones reales, no suponerse. Los planes asignan
  responsables, dependencias, deberes de comunicación y soluciones manuales provisionales. Los ejercicios antes de los desastres revelan dependencias
  ausentes y listas de contactos obsoletas.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/final
  title: NIST SP 800-34 Rev. 1, Contingency Planning Guide (NIST)
  checked: 2026-12-10
  expect:
  - Contingency Planning Guide for Federal Information Systems
- url: https://csrc.nist.gov/pubs/sp/800/184/final
  title: NIST SP 800-184, Guide for Cybersecurity Event Recovery (NIST)
  checked: 2026-12-10
  expect:
  - Guide for Cybersecurity Event Recovery
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
  title: NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)
  checked: 2026-12-10
  expect:
  - Security and Privacy Controls for Information Systems and Organizations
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
Una inundación cierra la oficina local de una empresa de reclamaciones durante una semana mientras el sistema telefónico y el servidor de archivos permanecen inalcanzables. El personal puede trabajar desde casa si los sistemas vuelven en un día laborable y no se pierden más de cuatro horas de transacciones, pero nadie registró esos objetivos antes de la inundación. La gerencia pregunta cuánto tiempo muerto es tolerable y qué tan recientes deben ser las copias, y la persona líder de TI solo puede ofrecer folletos de proveedores. Esta lección define objetivos de recuperación, estrategias de copia y contenidos de planes para que la próxima interrupción sea un procedimiento ensayado en lugar de una improvisación.
:::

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
Extracto de objetivos de continuidad, empresa de siniestros
Servicio de recepción de siniestros:
  RTO 1 día laborable, RPO 4 horas; la recepción manual por teléfono cubre la interrupción
  Orden de restauración: identidad, red, base de datos de siniestros y aplicación de recepción
Base de datos de registros de clientes:
  RTO 2 días laborables, RPO 1 hora mediante replicación a un sitio alternativo
  Copia nocturna inmutable mantenida sin conexión y separada de la replicación
Sistema de nómina:
  RTO 3 días fuera del ciclo de pago; procedimiento para el mismo día durante la semana de pagos
Resultado de la prueba de este trimestre:
  Recepción restaurada en el sitio alternativo en 6 horas; antigüedad de los datos: 2 horas; prueba aprobada
  La cadena de contactos llegó a todas las funciones requeridas en 30 minutos
El responsable del plan declara el desastre; el próximo ejercicio será una prueba completa de conmutación por error durante el fin de semana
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

:::predict Un ejercicio de recuperación termina en 80 minutos frente a un objetivo de tiempo de 90 minutos. Los datos utilizables más recientes tienen 45 minutos de antigüedad, frente a un objetivo de punto de recuperación de 15 minutos. ¿El servicio cumplió ambos objetivos?
El tiempo transcurrido de recuperación cumple el objetivo. La brecha de datos supera en 30 minutos la pérdida permitida. Revise por separado el intervalo de copias de seguridad o replicación y la disponibilidad de puntos de recuperación utilizables, sin confundirlos con la velocidad de reinicio.
:::

```oca-lab
{
  "id": "sscp-4.3-review",
  "type": "branch",
  "title": "Revise un ejercicio de recuperación",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La base de datos se abre en el minuto 40. Los usuarios solo pueden completar transacciones en el minuto 95. El objetivo del servicio es de 90 minutos. ¿Qué resultado debe informarse?",
      "choices": [
        {
          "label": "Informe un retraso de cinco minutos respecto del objetivo del servicio.",
          "verdict": "best",
          "outcome": "El resultado refleja la disponibilidad real para el uso.",
          "explain": "El ejercicio mide la recuperación del servicio hasta completar una transacción.",
          "next": "second"
        },
        {
          "label": "Informe un margen de 50 minutos basándose en el inicio de la base de datos.",
          "verdict": "avoid",
          "outcome": "El informe excluye el retraso de la aplicación.",
          "explain": "Una base de datos operativa es una dependencia del servicio."
        }
      ]
    },
    "second": {
      "prompt": "El registro del ejercicio muestra 35 minutos de espera por una aprobación de red. ¿Qué seguimiento sería más útil?",
      "choices": [
        {
          "label": "Asigne a una persona responsable que ensaye el proceso aprobado de recuperación de red.",
          "verdict": "best",
          "outcome": "La repetición de la prueba puede medir el retraso identificado.",
          "explain": "La cronología señala una dependencia de coordinación específica."
        },
        {
          "label": "Aumente la frecuencia de las copias de seguridad para reducir la espera de aprobación.",
          "verdict": "avoid",
          "outcome": "El retraso de aprobación continúa.",
          "explain": "Más puntos de recuperación atienden la pérdida de datos, pero no cambian el proceso de aprobación."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Confundir la tolerancia al tiempo muerto del RTO con la tolerancia a la antigüedad de datos del RPO al fijar objetivos.
- Comprar replicación sin una copia inmutable, de modo que la corrupción se replica fielmente.
- Confiar en copias no probadas que fallan por dependencias ausentes durante la recuperación real.
- Escribir planes con objetivos pero sin persona responsable de declarar, orden de restauración ni contactos.
- Imponer un objetivo uniforme a cada servicio sin importar el impacto comercial.
:::

:::exam-lens Enfoque del examen
- Separe las soluciones de continuidad para funciones esenciales de la restauración de sistemas.
- Fije el RTO para el tiempo muerto y el RPO para la antigüedad de datos por servicio a partir del análisis de impacto.
- Haga corresponder las estrategias de copia, replicación y sitio con los objetivos y el costo.
- Proteja al menos una copia de recuperación del desastre que se sobrevive.
- Demuestre los planes con ejercicios cronometrados de restauración, responsables y dependencias actualizadas.
:::

## Resumen

- La continuidad del negocio mantiene en marcha las funciones esenciales, mientras la recuperación ante desastres restaura los sistemas tras el daño.
- Los objetivos de tiempo de recuperación y de punto de recuperación cuantifican qué rapidez y qué actualidad debe tener la recuperación.
- Las copias de seguridad, la replicación y los sitios alternativos deben probarse con restauraciones reales, no suponerse.
- Los planes asignan responsables, dependencias, deberes de comunicación y soluciones manuales provisionales.
- Los ejercicios antes de los desastres revelan dependencias ausentes y listas de contactos obsoletas.
