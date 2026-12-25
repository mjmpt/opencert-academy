---
id: itil-l-1.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: es
title: "La cocreación de valor en la práctica"
summary: "Aplique la cocreación de valor al uso del servicio, la retroalimentación y las decisiones conjuntas de mejora."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Crisis anual de inscripción en beneficios
Cada año, durante la primera semana de inscripción en beneficios sociales, se disparan los defectos en deducciones de nómina. Los coordinadores de RR. HH. pegan listas desactualizadas desde hojas antiguas, los gerentes aprueban cambios de cobertura después de la hora de corte y los empleados reciben tres avisos ambiguos por correo electrónico, por lo que reenvían selecciones duplicadas por ansiedad. El proveedor de TI ajustó dos veces el rendimiento de la base de datos, pero la tasa de error apenas varió. Llevar la cocreación de valor a la práctica exige fijar un ritmo operativo conjunto con compromisos observables del consumidor, confirmaciones inequívocas y bucles rápidos de retroalimentación compartida.
:::

## Diseñar la práctica del consumidor dentro del servicio

La cocreación de valor fracasa cuando los deberes del consumidor permanecen informales («por favor envíen datos limpios con tiempo»). Las semanas de campaña intensas siempre regresan a ritmos escritos o viejas costumbres. Cuando los defectos de deducción en nómina alcanzan el 14 % durante la semana de inscripción, añadir capacidad de base de datos o presionar a Soporte de TI para cerrar tickets más rápido atiende un solo lado de la relación. Operativizar la cocreación exige volver las **responsabilidades del consumidor** tan concretas, calendarizadas y observables como los niveles de servicio del proveedor.

Observe por qué cada palanca de cocreación en la tabla siguiente cierra un modo concreto de fallo entre RR. HH., gerentes, empleados y TI:

| Palanca de cocreación | Acción concreta del proveedor | Acción concreta del consumidor | Fuga de valor evitada |
|---|---|---|---|
| **Ritmo de campaña acordado** | Publicar ventanas de congelación y dotar triaje de defectos en el mismo día | Hacer cumplir corte T-48h de datos y designar responsable previo de verificación en RR. HH. | Registros pegados erróneos y aprobaciones tardías que corrompen nóminas |
| **Confirmaciones fiables** | Mostrar un único estado final inequívoco, fecha de vigencia y ruta de corrección | Comunicar la regla oficial de confirmación a los empleados antes de abrir | Empleados ansiosos que envían duplicados y saturan Soporte |
| **Bucle rápido compartido** | Compartir desglose diario de causa raíz de defectos con RR. HH. | Ajustar recordatorios a gerentes y plantillas de entrada en la misma semana | Presentaciones trimestrales separadas que llegan meses después del error en nómina |
| **Métrica compartida de resultado** | Medir conjuntamente **inscripciones correctas a la primera** (no solo tickets de TI) | Asumir la parte de exactitud de datos en la misma métrica única | Optimización local donde TI cierra rápido mientras la exactitud sigue plana |

### Incorporar los compromisos del consumidor en el manual operativo

Las expectativas informales se evaporan bajo presión de campaña. Antes de abrir la inscripción, el propietario del servicio documenta tres compromisos explícitos del consumidor junto con los SLA técnicos:
1. **Puerta de comprobación previa a la carga**: El coordinador designado de RR. HH. ejecuta una validación automática de formato y elegibilidad 48 horas antes de abrir y resuelve identificadores de empleado ausentes antes de la importación por lotes.
2. **Ventana de aprobación gerencial**: Los gerentes de departamento completan las aprobaciones de cobertura antes de la marca temporal de congelación publicada, en lugar de enviar excepciones por correo tras el cierre.
3. **Regla de confirmación oficial única**: Las comunicaciones de RR. HH. instruyen a la plantilla a guiarse por el único comprobante final del portal y usar la vía publicada de edición si cambia una selección, eliminando reenvíos duplicados por ansiedad.

Cuando cualquiera de las partes omite un paso, el registro de defectos anota el punto exacto de traspaso (por ejemplo, aprobación tardía del gerente frente a texto confuso en pantalla) para corregir el mecanismo conjunto en lugar de repartir culpas tras el pago.

### Diagnosticar por qué las correcciones técnicas unilaterales se estancan en el 14 % de error

Observe qué ocurre cuando una organización responde a los defectos de inscripción exclusivamente dentro de Ingeniería de TI. Los ingenieros amplían réplicas de lectura en base de datos, acortan tiempos de espera de API e imponen un SLA de cierre de tickets de 4 horas. La latencia del servidor cae de 450 a 120 milisegundos. Sin embargo, los errores de deducción en la primera semana siguen estancados en el 14 %. ¿Por qué? Porque servidores más rápidos procesan más deprisa hojas desactualizadas, y cierres de ticket más rápidos premian a los agentes por marcar duplicados como «Resuelto (duplicado)» sin corregir el aviso confuso de confirmación que empujó al empleado a pulsar enviar tres veces.

La cocreación auténtica rompe ese bloqueo alineando cuatro elementos entre ambas organizaciones:
- **Calendario compartido y disciplina de congelación**: TI publica la ventana de corte de lotes mientras RR. HH. asigna un coordinador que ejecuta la verificación previa 48 horas antes para que las filas corruptas no entren a la cola de nóminas.
- **Retroalimentación inequívoca en el punto de acción**: El portal sustituye tres correos contradictorios por una única insignia de confirmación con marca temporal mostrando el ciclo efectivo de nómina y un enlace único para editar la selección.
- **Propiedad conjunta de causa raíz**: En lugar de separar tickets técnicos de quejas de datos en RR. HH., ambos equipos etiquetan cada defecto bajo una taxonomía única (fila origen antigua, firma tardía de gerente, estado confuso de interfaz o fallo de cálculo).
- **Métrica única de resultado conjunto**: Tanto el propietario del servicio de TI como el director de campaña de RR. HH. rinden cuentas sobre **inscripciones correctas a la primera** en la reunión semanal, evitando que nadie declare éxito mientras la plantilla sigue sufriendo errores en nómina.

## Laboratorio interactivo de decisión: convertir la cocreación en ritmo operativo

Avance por dos decisiones consecutivas de gobernanza durante la revisión de inscripción para eliminar defectos recurrentes y reconstruir la confianza de los empleados.

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Operativizar la cocreación de valor durante la inscripción en beneficios",
  "prompt": "Tome dos decisiones consecutivas de gestión de servicio para pasar de ajustes técnicos unilaterales a cocreación eficaz entre proveedor y consumidor.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Paso 1: Tras dos meses de ajuste de servidores en TI, los errores de inscripción en la primera semana siguen en el 14 %. Los registros muestran que la mitad proviene de cargas desactualizadas de RR. HH. y aprobaciones tardías, y la otra mitad de pantallas confusas de confirmación. ¿Qué debe proponer el propietario del servicio?",
      "choices": [
        {
          "label": "Establecer un ritmo operativo conjunto de campaña: cortes escritos de entrada en RR. HH. con verificador designado, confirmaciones finales reescritas y una revisión semanal compartida que mida inscripciones correctas a la primera",
          "outcome": "Ritmo verdadero de cocreación conjunta",
          "verdict": "best",
          "explain": "La cocreación de valor exige aportaciones observables de proveedor y consumidor gobernadas por una métrica compartida de resultado y un bucle rápido de retroalimentación.",
          "next": "s2"
        },
        {
          "label": "Pedir a Ingeniería de TI añadir más capacidad de servidor y endurecer el SLA de cierre de tickets de TI de 8 horas a 4 horas",
          "outcome": "Optimización local unilateral",
          "verdict": "avoid",
          "explain": "Servidores más rápidos y cierres de ticket más veloces no evitan cargas desactualizadas ni confirmaciones confusas; la exactitud de inscripción seguirá estancada."
        }
      ]
    },
    "s2": {
      "prompt": "Paso 2: Durante la semana de campaña, un desarrollador sugiere quitar el paso resumen de confirmación final para ahorrar 90 segundos en el procesamiento por lotes nocturno, aunque el personal dejará de ver con claridad qué envío es definitivo. ¿Cómo debe decidir el propietario del servicio?",
      "choices": [
        {
          "label": "Aprobar la eliminación para maximizar el rendimiento del procesamiento interno por lotes",
          "outcome": "Erosiona la confianza del consumidor y dispara trabajo duplicado",
          "verdict": "avoid",
          "explain": "La confianza es un componente central del valor percibido. Confirmaciones ambiguas durante semanas sensibles de nómina provocan reenvíos duplicados y llamadas a Soporte."
        },
        {
          "label": "Mantener visible el estado final inequívoco para los empleados y comprobar si bajan los envíos duplicados",
          "outcome": "Protege la confianza en el punto de uso",
          "verdict": "best",
          "explain": "En momentos críticos, un estado final claro y fiable protege el valor percibido y evita tickets duplicados mucho más que ahorrar 90 segundos en un proceso de fondo."
        }
      ]
    }
  }
}
```

## Interpretar soluciones alternativas y señales de confianza

Cada solución alternativa es un mapa diagnóstico de dónde se filtró la cocreación. Cuando los coordinadores de RR. HH. guardan listas paralelas de respaldo o los empleados llaman a su administrativo de nóminas habitual para preguntar «¿llegó realmente mi cambio?», la ruta oficial ha fallado en utilidad, claridad o confianza. Tomar esas llamadas por impaciencia del usuario ignora la prueba objetiva: las personas actúan de manera racional cuando tres avisos ambiguos por correo dejan dudas sobre qué deducción aparecerá en la nómina.

Celebre una breve **reunión semanal de defectos** durante los ciclos de alto volumen en lugar de esperar a un comité directivo trimestral. Analizar juntos las causas principales permite al proveedor aclarar una pantalla mientras el consumidor corrige un hábito de entrada esa misma semana, demostrando que ambas partes aprenden del uso vivo.

### Cerrar el bucle de retroalimentación en cinco días laborables

Durante la semana de campaña, el propietario del servicio de TI y el responsable de campaña de RR. HH. revisan un resumen diario compacto con tres cifras: **tasa de inscripción correcta a la primera**, **número de envíos duplicados** y **excepciones por carga tardía**. El día dos, si 40 envíos duplicados apuntan a una etiqueta confusa de tramo de cobertura, TI actualiza de noche el texto de la pantalla de confirmación mientras RR. HH. envía a la mañana siguiente una nota aclaratoria dirigida a los gerentes afectados.

```text
Registro operativo de cocreación de inscripciones (control de la semana 1):
- Resultado compartido: las inscripciones correctas al primer intento pasaron de 86% a 97%
- Corrección del proveedor: distintivo único de confirmación final y fecha efectiva visibles antes del día 3
- Corrección del consumidor: la comprobación previa de RR. HH. en T-48h detectó 22 filas obsoletas antes de importarlas
- Indicador de confianza: los reenvíos duplicados de empleados bajaron un 70%
- Próxima revisión: retrospectiva posterior a la campaña dentro de los 5 días laborables tras el cierre
```

Tras cerrar la inscripción, ambos equipos celebran una retrospectiva de 30 minutos en un plazo de cinco días laborables mientras los hechos están frescos, fijando las comprobaciones previas y plantillas validadas en el manual anual estándar.

### Diferenciar opciones similares del examen en itil-1.4b

Los escenarios sobre cocreación práctica suelen tentar a los candidatos con ajustes técnicos rápidos o metas internas más estrictas de tickets. Aplique tres pruebas para escoger la mejor opción:
- Descarte opciones donde el proveedor de TI optimice únicamente velocidad de servidor o SLA de cierre de tickets sin abordar calidad de datos del consumidor, aprobaciones o claridad de confirmación.
- Prefiera opciones que establezcan **compromisos observables del consumidor** (verificadores designados, horas de corte, comunicación clara) unidos a **bucles rápidos y conjuntos de retroalimentación**.
- Favorezca respuestas que midan el éxito con una **métrica compartida de resultado** bajo propiedad conjunta de proveedor y consumidor frente a indicadores departamentales separados.

:::predict Anticipe antes de comprobar: ¿por qué medir la velocidad de resolución de tickets de TI por separado de la exactitud de datos de RR. HH. mantiene estancados año tras año los errores de inscripción?
Porque métricas separadas de actividad recompensan a cada grupo por optimizar su propio silo (TI cierra tickets más deprisa; RR. HH. termina cargas en fecha) sin exponer cómo interactúan los traspasos, aprobaciones tardías y confirmaciones confusas. Una única **métrica compartida de resultado** (inscripciones correctas a la primera) obliga a ambos lados a corregir juntos las causas raíz.
:::

:::exam-lens Puntos de control prácticos del objetivo itil-1.4 de ITIL Foundation (Version 5)
- Traduzca la cocreación de valor en **acciones observables del consumidor** (cortes, verificadores, aprobaciones) emparejadas con acciones del proveedor (confirmaciones claras, triaje ágil de defectos).
- Favorezca **bucles cortos y compartidos de retroalimentación** gobernados por una sola medida conjunta de resultado frente a informes departamentales separados y lentos.
- Trate las **soluciones alternativas** y la **erosión de confianza** (estados finales ambiguos) como retroalimentación accionable de diseño y no como culpa del usuario.
:::
