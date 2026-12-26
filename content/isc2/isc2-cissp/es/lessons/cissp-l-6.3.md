---
id: cissp-l-6.3
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.3
lang: es
title: Recopilar datos de los procesos de seguridad
summary: 'Qué datos técnicos y administrativos demuestran que los procesos de seguridad funcionan: gestión de cuentas, revisión y aprobación por
  la dirección, KPI y KRI, verificación de copias de seguridad, datos de formación y concienciación, y datos de recuperación ante desastres y
  de continuidad del negocio.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/55/v1/final
  title: SP 800-55 Vol. 1, Measurement Guide for Information Security (NIST)
  checked: 2026-11-25
  expect:
  - measurement
- url: https://csrc.nist.gov/glossary/term/key_risk_indicator
  title: Key risk indicator (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - risk indicator
- url: https://csrc.nist.gov/pubs/sp/800/137/final
  title: SP 800-137, Information Security Continuous Monitoring (NIST)
  checked: 2026-11-25
  expect:
  - continuous monitoring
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
Un nuevo CISO de un grupo logístico hereda un informe mensual de seguridad de 40 páginas. En él aparecen el número de correos bloqueados, el número de reglas del cortafuegos y el número de actualizaciones del antivirus. El presidente del comité de auditoría hace tres preguntas a las que el informe no puede responder: "¿Se da de baja a las personas que se van a tiempo? ¿Podríamos restaurar nuestros sistemas si nos golpeara un ransomware esta noche? ¿El personal cae menos en el phishing que el año pasado?". El CISO decide rehacer el informe en torno a los datos de **procesos** de seguridad: las evidencias de que los controles funcionan, recopiladas según un calendario y convertidas en indicadores en los que los responsables puedan actuar.
:::

## Lo que necesita saber
### Por qué los datos de procesos

Las pruebas técnicas muestran debilidades en un momento concreto. Los datos de procesos muestran si las rutinas que mantienen segura a una organización se están ejecutando: se revisan las cuentas, se prueban las copias de seguridad, se forma a las personas y se ejercitan los planes. NIST SP 800-55 describe cómo construir medidas de seguridad, y NIST SP 800-137 describe la **monitorización continua de la seguridad de la información**, que mantiene estos datos fluyendo en lugar de recopilarlos una vez al año.

### Medidas, métricas e indicadores

- Una **medida** es un valor bruto: 37 bajas el mes pasado; 35 desactivadas en un día.
- Una **métrica** combina medidas en algo significativo: el 95 por ciento de las bajas desactivadas en un día.
- Un **indicador clave de rendimiento (KPI)** mide lo bien que un proceso funciona frente a un objetivo.
- Un **indicador clave de riesgo (KRI)** señala que el riesgo aumenta, idealmente antes de que se produzca una pérdida, como un número creciente de vulnerabilidades críticas que superan su fecha de corrección.

Los buenos indicadores están vinculados a objetivos, tienen un objetivo o umbral, tienen un responsable, se recopilan siempre de la misma manera y conducen a decisiones.

### Datos de gestión de cuentas

Datos que hay que recopilar: el tiempo desde la baja hasta la desactivación de la cuenta, el número de cuentas huérfanas, los resultados de las revisiones de acceso (cuántos derechos se retiraron), el número de cuentas privilegiadas y su tendencia, y las cuentas de servicio sin propietario. Estos datos muestran si los procesos de identidad funcionan.

### Revisión y aprobación por la dirección

Muchos controles dependen de que una persona apruebe algo: solicitudes de cambio, solicitudes de acceso, excepciones, aceptaciones de riesgo. Los datos de procesos muestran si las aprobaciones se producen antes de la acción, por la persona adecuada, y si las revisiones de la dirección (como las revisiones trimestrales de seguridad o de políticas) se llevaron a cabo y generaron decisiones.

### Datos de verificación de copias de seguridad

Una copia de seguridad que nunca se ha restaurado es una esperanza, no un control. Recopile: las tasas de éxito de los trabajos de copia, la fecha y el resultado de la última **restauración de prueba** de cada sistema crítico, los tiempos de restauración conseguidos frente al objetivo de tiempo de recuperación, y si existen copias sin conexión o inmutables y si se prueban.

### Datos de formación y concienciación

Recopile las tasas de finalización de la formación obligatoria, por departamento; los resultados de las simulaciones de phishing (tasa de clics y, más útil, tasa de notificación); el tiempo que tarda alguien en notificar un mensaje sospechoso; y la formación según el rol para administradores y desarrolladores. La finalización por sí sola muestra asistencia, no comportamiento, así que combínela con indicadores de conducta.

### Datos de recuperación ante desastres y de continuidad del negocio

Recopile: las fechas y los resultados de las pruebas de DR y de los ejercicios de continuidad del negocio (BC), los tiempos de recuperación conseguidos frente a los objetivos de tiempo de recuperación (RTO), la pérdida de datos frente a los objetivos de punto de recuperación (RPO), el número de acciones abiertas derivadas de los ejercicios, y lo actualizado que está cada plan (fecha de la última revisión, contactos verificados).

### Datos técnicos frente a administrativos

| Tipo de dato | Ejemplos | Fuente habitual |
|---|---|---|
| Técnico | Latencia de parches, antigüedad de las vulnerabilidades, resultados de trabajos de copia, cobertura de registros | Herramientas: escáneres, software de copias, SIEM |
| Administrativo | Finalización de formación, firmas de revisión, aprobaciones de excepciones, informes de ejercicios | Sistemas de flujo de trabajo, RR. HH., herramientas GRC, actas de reuniones |

Se necesitan ambos: las herramientas muestran lo que hacen los sistemas; los registros muestran lo que hacen las personas.

### Calidad e integridad de los datos

Los indicadores solo valen lo que valen los datos que los sustentan. Los datos de procesos deben proceder de sistemas de registro siempre que sea posible, no de hojas de cálculo que las personas rellenan a mano antes de una reunión. Cada indicador necesita una definición escrita: qué se cuenta, de qué fuente, en qué periodo y con qué exclusiones. Si la definición cambia, indíquelo en el informe para que un salto repentino no se confunda con un cambio real. Proteja también los datos: los registros y las evidencias utilizados deben guardarse donde las personas medidas no puedan modificarlos.

### De los datos a las decisiones

Cada indicador debe responder a la pregunta "¿y qué?". Cuando un indicador no alcanza su objetivo, el informe indica la causa, la acción y el responsable. Cuando un indicador se mantiene en verde durante mucho tiempo, considera subir el objetivo o sustituirlo por otro más útil. Una lista corta de indicadores que impulsen decisiones vale más que una lista larga que solo llena páginas.

### Monitorización continua en la práctica

NIST describe la monitorización continua como el mantenimiento de una conciencia permanente de la seguridad, las vulnerabilidades y las amenazas para respaldar las decisiones de riesgo. En la práctica, esto significa automatizar la recopilación siempre que sea posible, fijar una frecuencia para cada medida según la rapidez con que pueda cambiar, y revisar los resultados en reuniones fijas en las que alguien tenga autoridad para actuar.

## Cómo funciona en la práctica

### El nuevo panel para el comité de auditoría

```text
Indicador                                         Tipo  Objetivo    Este trimestre  Tendencia
Bajas desactivadas en 1 día laborable             KPI   >= 98%      91%             al alza
Cuentas huérfanas encontradas en la conciliación
mensual                                            KRI   0           6               a la baja
Vulnerabilidades críticas que superan el plazo
de corrección de 15 días                          KRI   <= 5        12              al alza (malo)
Sistemas críticos con restauración de prueba
correcta en los últimos 90 días                   KPI   100%        80%             plano
Peor tiempo de restauración conseguido frente
al RTO (4 h)                                      KPI   <= 4 h      7 h             n/a
Tasa de notificación en la simulación de phishing KPI   >= 60%      48%             al alza
Finalización de la formación obligatoria          KPI   >= 95%      97%             plano
Acciones abiertas de ejercicios de DR con más
de 60 días                                        KRI   0           3               a la baja
```

Cada elemento en rojo tiene un responsable y una fecha. El informe de 40 páginas se reduce a esta página y a breves anexos.

### Cómo se recopilan los datos

- La plataforma de identidad exporta automáticamente cada mes los datos de bajas y de conciliación.
- La herramienta de gestión de vulnerabilidades calcula a diario la antigüedad que supera el objetivo.
- El equipo de copias ejecuta restauraciones de prueba programadas y registra el resultado y la duración.
- La plataforma de concienciación aporta los datos de formación y de phishing.
- El coordinador de DR registra los resultados de los ejercicios y las acciones en la herramienta GRC.

### Convertir una fila del panel en una decisión

La exportación de identidades registra 44 bajas de personal durante el trimestre. La plataforma de cuentas indica que 39 se desactivaron en el plazo de un día hábil y que cinco se desactivaron más tarde. Antes de informar un porcentaje, la persona analista confirma que ambos sistemas usan la misma fecha de baja, que las cuentas de servicio se excluyen de forma uniforme y que el informe abarca el mismo trimestre. El resultado es 39 de 44 dentro del plazo, cerca del 89 por ciento. Esta cifra está por debajo de la meta indicada del 98 por ciento, por lo que la persona responsable revisa los cinco registros tardíos para encontrar una causa común. Tres tickets quedaron a la espera de la aprobación de un gerente después del aviso de RR. HH., y dos tenían registros de identidad desactualizados. El panel debe mostrar que no se alcanzó la meta y una medida correctiva con una persona responsable y una fecha límite. No debe mostrar el proceso en verde solo porque la mayoría de las cuentas se gestionó a tiempo. En el siguiente trimestre, la misma definición y los mismos sistemas de origen permitirán al comité determinar si la ruta de aprobación y la corrección de registros cambiaron el resultado.

:::predict La exportación trimestral de identidades muestra que 39 de 44 personas dadas de baja se desactivaron en un día hábil, frente a una meta del 98 por ciento. ¿Qué debe informar y solicitar el CISO?
Informe el resultado definido, cerca del 89 por ciento, como inferior a la meta. Valide los cinco registros tardíos, identifique sus causas y asigne medidas correctivas y una persona responsable. Mantenga visible el denominador, el período y la definición de las fuentes para poder comparar de forma coherente un informe posterior.
:::

```oca-lab
{
  "id": "cissp-63-process-measures-branch",
  "type": "branch",
  "title": "Interpretar un indicador de proceso de seguridad",
  "start": "source",
  "nodes": {
    "source": {
      "prompt": "El informe trimestral de identidades indica que 39 de 44 personas dadas de baja se desactivaron en un día hábil, frente a una meta del 98 por ciento. La exportación de origen y las fechas de baja corresponden al mismo trimestre. ¿Qué debe presentar el CISO?",
      "choices": [
        {
          "label": "Informe el resultado medido como inferior a la meta, revise los cinco registros tardíos y asigne una persona responsable de las medidas correctivas.",
          "verdict": "best",
          "outcome": "El panel muestra la brecha de control y una respuesta cuyo avance se puede seguir.",
          "explain": "La tasa observada es de cerca del 89 por ciento, inferior al umbral indicado. Revisar los casos tardíos puede revelar causas del proceso, y asignar una persona responsable permite actuar sobre el seguimiento.",
          "next": "followup"
        },
        {
          "label": "Marque el indicador en verde porque la mayoría de las cuentas se desactivó a tiempo y omita el denominador.",
          "verdict": "avoid",
          "outcome": "Se ocultan el incumplimiento de la meta y el alcance de la medición.",
          "explain": "Un resultado inferior a la meta publicada sigue siendo inferior a la meta. Al quitar el denominador, también se impide que quienes leen el informe evalúen la población y comparen períodos."
        }
      ]
    },
    "followup": {
      "prompt": "La revisión encuentra tres demoras por esperar la aprobación de un gerente y dos registros de RR. HH. desactualizados. ¿Cuál es el mejor paso siguiente para informar el resultado?",
      "choices": [
        {
          "label": "Sustituya el indicador por la finalización de la capacitación porque la tasa de identidades resulta incómoda.",
          "verdict": "avoid",
          "outcome": "El riesgo original del ciclo de vida de acceso deja de ser visible.",
          "explain": "Cambiar de tema no resuelve las demoras observadas. Mantenga definida la medición y siga los problemas de aprobación y de registros hasta resolverlos."
        },
        {
          "label": "Asigne personas responsables y fechas límite para la ruta de aprobación y la corrección de registros. Vuelva a calcular el resultado el próximo trimestre con la misma definición.",
          "verdict": "best",
          "outcome": "El comité puede evaluar si las medidas correctivas cambian el resultado.",
          "explain": "Las medidas concretas abordan ambas causas. Usar las mismas fuentes, período y definición del denominador conserva una tendencia significativa."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Informar de recuentos de actividad.** Los correos bloqueados y el número de reglas dicen poco sobre la eficacia de los controles.
- **Contar copias de seguridad sin restauraciones.** Solo las restauraciones de prueba demuestran la capacidad de recuperación.
- **Confiar solo en la finalización de la formación.** Mida la conducta, por ejemplo, las tasas de notificación.
- **Indicadores sin objetivos ni responsables.** Los números que nadie posee no cambian nada.
- **Cambiar la forma de recopilar los datos cada trimestre.** Las tendencias pierden su sentido.
- **Recopilar una vez al año.** La monitorización continua detecta antes las desviaciones.
:::

:::exam-lens Enfoque del examen
- Identifique los datos de procesos de gestión de cuentas, aprobaciones, copias de seguridad, formación y DR/BC.
- Distingue los KPI de los KRI y da ejemplos de cada uno.
- Explique por qué la verificación de copias de seguridad necesita restauraciones de prueba.
- Relacione los datos de procesos con la monitorización continua y con las decisiones de la dirección.
:::

## Resumen

- Los datos de procesos muestran si las rutinas de seguridad se ejecutan de verdad.
- Los KPI miden el rendimiento frente a objetivos; los KRI advierten de un riesgo creciente.
- La gestión de cuentas, las aprobaciones, las copias de seguridad, la formación y DR/BC producen cada una evidencias clave.
- Las restauraciones de prueba, no los registros de trabajos de copia, demuestran la capacidad de recuperación.
- Combine los datos técnicos de las herramientas con los datos administrativos de los registros.
- Informe de unos pocos indicadores con objetivos, responsables y tendencias.
