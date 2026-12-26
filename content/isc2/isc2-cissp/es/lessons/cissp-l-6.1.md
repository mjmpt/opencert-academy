---
id: cissp-l-6.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.1
lang: es
title: Diseñar y validar estrategias de evaluación, pruebas y auditoría
summary: 'Cómo planificar evaluaciones, pruebas y auditorías internas, externas y de terceros: objetivos, alcance, métodos, independencia, frecuencia
  y reglas de compromiso, para que las pruebas produzcan evidencias en las que los responsables puedan confiar.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/115/final
  title: SP 800-115, Technical Guide to Information Security Testing and Assessment (NIST)
  checked: 2026-11-25
  expect:
  - information security testing
- url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
  title: SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - assessing security and privacy controls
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
Una empresa de pagos realiza muchas pruebas de seguridad, pero nadie puede decir qué suma todo eso. El equipo de TI ejecuta un análisis de vulnerabilidades semanal. Cada año se contrata una prueba de penetración a la empresa más barata, con un alcance elegido la semana anterior. La auditoría interna revisa los controles de acceso cuando tiene tiempo. Un gran banco cliente exige ahora pruebas de que los controles de la empresa funcionan, y el consejo pregunta al CISO: "¿Qué probamos, por qué, con qué frecuencia y quién controla a los controladores?". El CISO debe diseñar una estrategia de evaluación, pruebas y auditoría que cubra las visiones interna, externa y de terceros, y que pueda validarse a su vez.
:::

## Lo que necesita saber
### Evaluación, prueba y auditoría

Estas palabras se solapan en el uso diario, pero las diferencias importan.

| Actividad | Finalidad | Resultado típico |
|---|---|---|
| Pruebe | Ejercitar un control o un sistema para ver cómo se comporta | Hallazgos técnicos, como puertos abiertos o fallos explotables |
| Evaluación | Determinar si los controles están implementados correctamente, funcionan como se pretende y cumplen los requisitos | Informe de evaluación con hallazgos y calificaciones de riesgo |
| Auditoría | Examen independiente frente a criterios definidos, como una norma, una política o un contrato | Dictamen o informe formal para la dirección, los reguladores o los clientes |

NIST SP 800-115 cubre los métodos de pruebas técnicas. NIST SP 800-53A describe cómo evaluar controles, con tres métodos: **examinar** (revisar documentos, configuraciones y registros), **entrevistar** (hablar con las personas que operan los controles) y **probar** (ejercitar el control y observar el resultado).

### Partir de los objetivos y del riesgo

Una estrategia empieza por preguntas, no por herramientas. ¿Qué riesgos importan más? ¿Qué normativas, contratos y estándares son aplicables? ¿Qué decisiones van a respaldar los resultados: un paso a producción, una autorización, un contrato con un cliente, un informe al consejo? Las respuestas determinan el alcance, la profundidad y la frecuencia. Los sistemas de alto riesgo, como el procesamiento de pagos, merecen pruebas más profundas y frecuentes que un sitio con el menú de una cafetería.

### Interna, externa y de terceros

| Tipo | Quién la realiza | Fortalezas | Límites |
|---|---|---|---|
| Interna | Personal propio de la organización (equipo de seguridad, auditoría interna) | Conoce el entorno; frecuente; más barata | Menos independiente; puede compartir puntos ciegos |
| Externa | Empresa externa contratada que trabaja para la organización | Capacidades y visión independientes; credibilidad | Coste; menos contexto; tiempo limitado |
| De terceros | Una parte independiente que evalúa para otra, como el auditor de un cliente, un organismo de certificación o un regulador | Máxima independencia para la parte que confía | El alcance lo fijan otros; los hallazgos pueden compartirse |

Muchas organizaciones combinan las tres: pruebas internas continuas, una prueba externa anual y auditorías de terceros para certificaciones o garantías a clientes. Evaluar a los **proveedores** forma parte de la misma estrategia: la empresa puede ser a su vez el tercero que audita a un proveedor.

### Ubicación: local, nube e híbrido

Las evaluaciones deben seguir a los sistemas. Los sistemas locales permiten pruebas directas. Los servicios en la nube siguen un modelo de **responsabilidad compartida**: el cliente prueba lo que controla (configuraciones, identidades, aplicaciones) y se apoya en los informes de auditoría del proveedor para el resto. Muchos proveedores publican reglas sobre lo que los clientes pueden probar sin pedir permiso. Los entornos híbridos necesitan ambas cosas, además de las conexiones entre ellos.

### Independencia y objetividad

El valor de un resultado depende de quién lo produjo. Las personas no deben auditar su propio trabajo. La auditoría interna suele informar al comité de auditoría del consejo, no al CIO, para proteger su independencia. Los evaluadores externos deben rotarse, o al menos variar su alcance, para que no se repitan los mismos puntos ciegos cada año.

### Reglas de compromiso

Toda prueba técnica necesita una autorización por escrito antes de empezar. Las reglas de compromiso establecen: el alcance (sistemas, direcciones, aplicaciones), las exclusiones, las ventanas de prueba, las técnicas permitidas (por ejemplo, sin denegación de servicio), el tratamiento de los datos, los contactos para emergencias y qué ocurre si los evaluadores encuentran pruebas de un ataque real. Probar sin permiso por escrito puede ser ilegal, aunque la intención sea buena.

### Frecuencia y desencadenantes

Algunas pruebas se ejecutan de forma continua (análisis de vulnerabilidades, comprobaciones de cumplimiento de configuración), otras de forma periódica (pruebas de penetración anuales, revisiones de acceso trimestrales) y otras por desencadenantes: un cambio importante, un sistema nuevo, una fusión o un incidente grave.

### Validar la estrategia

La estrategia también debe comprobarse. Preguntas que hay que hacer: ¿las pruebas cubren todos los sistemas de alto riesgo? ¿Se corrigen los hallazgos a tiempo? ¿Las distintas pruebas se confirman entre sí? ¿Los resultados llegan a quienes toman las decisiones? La auditoría interna o una persona revisora externa puede evaluar el programa de pruebas como cualquier otro control.

## Cómo funciona en la práctica

### El plan de pruebas de la empresa de pagos

```text
Activo / área                Método                          Quién           Frecuencia
Sistemas expuestos a Internet Análisis de vulnerabilidades    Interno          Semanal
                              autenticado
Aplicación de pagos          Prueba de penetración (app + API) Empresa externa  Anual + gran versión
Configuración de la nube     Comprobaciones de postura        Herramienta      Continua
                              frente a la línea base           interna
Controles de acceso          Evaluación de controles          Auditoría        Semestral
                              (examinar, entrevistar, probar)  interna
Todo el entorno de controles Examen SOC 2 Tipo II             Auditor          Anual
                                                             independiente
Proveedores clave            Revisión de informes SOC y        Riesgo de        Anual
                              cuestionarios                    proveedores
Respuesta a incidentes       Ejercicio de mesa (tabletop)      Interno          Semestral
```

### Reglas de compromiso para la prueba anual

```text
Alcance: aplicación de pagos (staging similar a producción), API públicas, dos frontales web de producción
Fuera de alcance: conexión con el procesador de tarjetas, denegación de servicio, ingeniería social
Ventana: de 20:00 a 06:00, hora local, días laborables
Contactos: CISO (principal), NOC (24x7), responsable de la prueba (proveedor)
Condición de parada: pruebas de compromiso real -> parar, llamar al CISO, conservar las pruebas
Datos: no se extraen datos de tarjetas; capturas de pantalla censuradas; informe cifrado
Autorización: firmada por el CIO y el propietario del sistema antes del inicio
```

### Informar al consejo

El CISO informa de la cobertura (qué sistemas de alto riesgo se probaron), de las tendencias (hallazgos por gravedad a lo largo del tiempo) y del rendimiento de la corrección (porcentaje corregido dentro del plazo), no de recuentos brutos del escáner.

:::predict Una persona evaluadora externa pide incluir en una prueba programada un procesador de pagos de producción, pero las reglas de actuación firmadas excluyen esa conexión. ¿Qué debería hacer quien dirige la prueba?
Mantenga el procesador fuera del alcance y detenga cualquier actividad que pudiera alcanzarlo. Las reglas firmadas definen el límite autorizado, y una solicitud de la persona evaluadora no modifica esa autorización. Quien dirige la prueba debe contactar al patrocinador de la empresa y a la persona responsable del sistema, documentar el cambio de alcance solicitado y obtener la aprobación por escrito de las autoridades requeridas antes de iniciar cualquier trabajo revisado. La aprobación debe especificar los sistemas, los métodos permitidos, la ventana, los contactos, el manejo de datos y las condiciones para detener la actividad. Si no se puede obtener la aprobación antes de la ventana programada, continúe únicamente con los sistemas aprobados que están dentro del alcance o reprograme el trabajo afectado. Si hay dudas sobre el tráfico observado, avise a la persona responsable del procesador por el canal acordado. Conserve las notas de la prueba para que el informe distinga una exclusión prevista de un control que sí se probó. Esto protege la disponibilidad del servicio y hace defendible la evidencia. Después de la evaluación, compare la actividad real con el alcance autorizado y registre cualquier desviación para que la gerencia la revise.
:::

:::warning Errores comunes
- **Hacer pruebas sin objetivos.** Las herramientas y los proveedores elegidos primero producen resultados que nadie necesita.
- **Empezar una prueba sin autorización por escrito.** Se arriesgan problemas legales y caídas del servicio.
- **Permitir que las personas auditen su propio trabajo.** La independencia es lo que da peso a los resultados de la auditoría.
- **Repetir el mismo alcance cada año.** Los atacantes no respetan el alcance del año anterior.
- **Ignorar la nube y los proveedores.** La responsabilidad compartida y los informes de proveedores deben formar parte del plan.
- **Medir la actividad en lugar de los resultados.** El número de escaneos dice poco; el tiempo de corrección dice más.
:::

:::exam-lens Enfoque del examen
- Distingue pruebas, evaluaciones y auditorías.
- Elija una evaluación interna, externa o de terceros para una necesidad concreta.
- Describa los métodos de examinar, entrevistar y probar.
- Enumere el contenido de las reglas de compromiso y explique por qué importa la autorización por escrito.
- Explique cómo validar que una estrategia de evaluación funciona.
:::

## Resumen

- Empiece por los riesgos, las obligaciones y las decisiones; después elija el alcance, la profundidad y la frecuencia.
- Las evaluaciones internas, externas y de terceros ofrecen distinta independencia y profundidad.
- NIST SP 800-53A evalúa los controles mediante examen, entrevista y prueba.
- Las pruebas en la nube siguen la responsabilidad compartida y las reglas del proveedor.
- Las reglas de compromiso y la autorización por escrito van antes de cualquier prueba técnica.
- El propio programa de pruebas necesita revisión: cobertura, puntualidad e informes.
