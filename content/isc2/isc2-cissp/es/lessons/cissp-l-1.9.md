---
id: cissp-l-1.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.9
lang: es
title: 'Gestión de riesgos: identificación, evaluación, respuesta, controles y monitorización'
summary: Análisis de riesgos cualitativo y cuantitativo, ALE, respuestas al riesgo, tipos y madurez de los controles, y los marcos de riesgo que
  espera el examen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessment
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: SP 800-37 Rev. 2, Risk Management Framework (NIST)
  checked: 2026-11-23
  expect:
  - risk management framework
- url: https://csrc.nist.gov/glossary/term/residual_risk
  title: Residual risk, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - residual risk
- url: https://csrc.nist.gov/glossary/term/risk_register
  title: Risk register, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - risk register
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
Una distribuidora regional de energía está a punto de trasladar su plataforma de facturación de clientes a un proveedor de nube. El patrocinador del proyecto quiere una fecha de puesta en producción, el director financiero quiere conocer la exposición económica, el equipo de cumplimiento se preocupa por los datos personales y el responsable de operaciones se preocupa por las caídas del servicio. El comité de riesgos del consejo pide al responsable de seguridad una vista de una página: qué podría salir mal, cuán grave y cuán probable es, cuáles son las opciones, cuánto cuesta cada una y qué riesgo quedará. El responsable debe ejecutar un proceso de riesgo estructurado y no entregar una lista de temores.
:::

## Lo que necesita saber
### Vocabulario básico

| Término | Significado |
|---|---|
| Activo | Cualquier cosa con valor: datos, sistemas, personas, reputación |
| Amenaza | Una causa potencial de daño, como un grupo criminal, una inundación o un error |
| Vulnerabilidad | Una debilidad que una amenaza puede explotar |
| Probabilidad | Cuán probable es que una amenaza explote una vulnerabilidad |
| Impacto | La magnitud del daño si ocurre |
| Riesgo | La probabilidad combinada con el impacto para un activo y una amenaza concretos |
| Control (contramedida, salvaguarda) | Una medida que reduce el riesgo |
| Riesgo inherente | Riesgo antes de los controles |
| Riesgo residual | Riesgo que permanece después de los controles |
| Apetito de riesgo | La cantidad y el tipo de riesgo que la dirección está dispuesta a asumir |
| Tolerancia al riesgo | La variación aceptable alrededor del apetito para un objetivo concreto |
| Exposición | Estar sujeto a una pérdida por una amenaza |

El riesgo nunca llega a cero. El objetivo es reducirlo a un nivel que la dirección haya aceptado.

### El proceso de gestión de riesgos

Las normas NIST SP 800-37 y SP 800-30 describen un ciclo de vida que, en su forma, coincide con la ISO 31000.

1. **Enmarcar**: definir el alcance, el contexto, el apetito, los supuestos y los métodos.
2. **Identificar**: enumerar activos, amenazas y vulnerabilidades.
3. **Evaluar (analizar y valorar)**: estimar probabilidad e impacto, y ordenar los riesgos.
4. **Responder (tratar)**: elegir una respuesta para cada riesgo.
5. **Monitorizar y revisar**: seguir los cambios, el rendimiento de los controles y los nuevos riesgos.

El proceso se repite. Las nuevas amenazas, los sistemas y los planes de negocio cambian el panorama.

### Métodos de evaluación

- **Cualitativo**: puntuar la probabilidad y el impacto como bajo, medio y alto, o en una escala de 1 a 5, y representarlos en una matriz. Rápido y fácil de comunicar. Subjetivo.
- **Cuantitativo**: asignar valores monetarios y probabilidades, y luego calcular la pérdida esperada. Más preciso cuando hay datos. Necesita buenas entradas.
- **Semicuantitativo**: puntuaciones numéricas con rangos definidos.

Términos cuantitativos habituales:

| Término | Fórmula o significado |
|---|---|
| Valor del activo (AV) | Valor del activo |
| Factor de exposición (EF) | Porcentaje del activo perdido en un solo evento |
| Expectativa de pérdida única (SLE) | AV x EF |
| Tasa anualizada de ocurrencia (ARO) | Número esperado de eventos al año |
| Expectativa de pérdida anualizada (ALE) | SLE x ARO |
| Regla de coste-beneficio | Un control está justificado si el ALE antes menos el ALE después menos el coste anual del control es positivo |

### Respuestas al riesgo

| Respuesta | Idea | Ejemplo |
|---|---|---|
| Mitigar (reducir) | Aplicar controles para bajar la probabilidad o el impacto | Añadir MFA, parchear, segmentar |
| Transferir (compartir) | Trasladar el impacto económico a otra parte | Seguro ciberriesgo, cláusulas contractuales, externalización con responsabilidad |
| Evitar | Detener la actividad que crea el riesgo | Cancelar un proyecto, no almacenar datos de tarjetas |
| Aceptar | Convivir a sabiendas con el riesgo dentro del apetito | Aceptación documentada por el propietario del riesgo |
| Rechazar o ignorar | Fingir que el riesgo no existe | No es una respuesta aceptable |

Transferir traslada el impacto económico, pero no la responsabilidad ni el deber legal. Un seguro no elimina el deber de proteger los datos personales.

### Tipos y funciones de los controles

Por naturaleza: administrativos (política, formación), técnicos (cifrado, cortafuegos) y físicos (cerraduras, vallas). Por función: preventivos, detectivos, correctivos, de recuperación, disuasorios y compensatorios. Un control compensatorio sustituye a un control que no se puede aplicar, como una monitorización adicional para un sistema heredado.

### Seleccionar controles

Considere la eficacia, el coste, el impacto en las operaciones y los usuarios, la facilidad de mantenimiento, la compatibilidad con los controles existentes y las necesidades regulatorias. Compruebe que el control cierra la brecha identificada y no solo marca una casilla de una lista. Pruebe los controles tras implantarlos y registre el riesgo residual que resulta.

### Gobernanza del riesgo

Un **registro de riesgos** recoge cada riesgo, su propietario, su calificación, la respuesta, las fechas límite y el estado. Los **propietarios del riesgo** son directivos del negocio que aceptan o financian los tratamientos. La alta dirección aprueba el riesgo residual por encima de los umbrales acordados. Los **indicadores clave de riesgo** dan una alerta temprana cuando un riesgo sube. El informe de riesgos se presenta a un comité según un calendario.

### Marcos de trabajo

NIST SP 800-37 (Marco de gestión de riesgos), SP 800-30 (guía de evaluación), ISO/IEC 27005, ISO 31000, FAIR para el análisis cuantitativo y OCTAVE para evaluaciones dirigidas por la organización ayudan a estructurar el trabajo. Usar cualquiera de ellos de forma coherente importa más que cuál se elija.

## Cómo funciona en la práctica

### Evaluar la migración de la facturación

1. Enmarcar: el alcance es la plataforma de facturación y sus datos. Declaración de apetito: no perder más de cuatro horas de facturación y no divulgar sin autorización datos personales de clientes.
2. Identificar: los activos son la base de datos de clientes (800.000 registros) y el servicio de facturación. Las amenazas incluyen la caída del proveedor, la mala configuración y el robo de credenciales. Las vulnerabilidades incluyen una configuración de identidad débil y la falta de un plan de salida probado.
3. Evaluar un escenario de forma cuantitativa.

```
Escenario:        La mala configuración de un almacenamiento expone datos de clientes
Valor del activo: Base de datos de clientes, coste total estimado de la brecha 6.000.000
Factor de exposición: 0,25 (exposición parcial, según el alcance del almacenamiento)
SLE = 6.000.000 x 0,25 = 1.500.000
ARO = 0,2 (un evento cada cinco años sin controles adicionales)
ALE = 1.500.000 x 0,2 = 300.000 al año

Control: escaneo automatizado de configuración, políticas como código, revisión de accesos
Coste anual: 60.000
Nuevo ARO = 0,04
Nuevo ALE = 1.500.000 x 0,04 = 60.000
Beneficio anual = 300.000 - 60.000 = 240.000
Valor neto = 240.000 - 60.000 = 180.000 (el control está justificado)
```

Los números son ejemplos. En el trabajo real, las entradas proceden de datos, del historial de pérdidas y del juicio de expertos, y debe declarar la incertidumbre.

4. Responder: mitigar el riesgo de mala configuración, transferir parte de la pérdida por caídas mediante créditos contractuales y seguro, evitar almacenar datos de tarjetas de pago usando un servicio de tokenización, y aceptar un pequeño riesgo residual de rendimiento degradado durante breves periodos.
5. Monitorizar: el registro de riesgos sigue a los propietarios y los plazos, y un indicador clave de riesgo cuenta cada semana los objetos de almacenamiento accesibles públicamente.

### Un resumen de una página para el consejo

| Riesgo | Calificación antes | Respuesta | Calificación después | Propietario | Decisión |
|---|---|---|---|---|---|
| Exposición de datos de clientes | Alta | Mitigar y transferir | Media | CIO | Aprobado |
| Caída del proveedor de más de 4 h | Alta | Mitigar (multizona), transferir (créditos del SLA) | Media | COO | Aprobado |
| Dificultad de salida | Media | Mitigar (exportación probada cada año) | Baja | CFO | Aprobado |
| Latencia para usuarios rurales | Baja | Aceptar | Baja | COO | Aceptado |

### Documentar una decisión de migración

La entrada del registro de riesgos identifica el servicio de facturación, el escenario de interrupción, los clientes afectados y la consecuencia operativa. La evaluación separa la exposición inherente de la exposición residual después de probar la reversión, el personal de recuperación y la supervisión. La evidencia incluye resultados de pruebas, dependencias del servicio y la persona responsable de cada tratamiento. Si el riesgo residual supera la tolerancia aprobada, la decisión de lanzamiento espera hasta que se aplique otro tratamiento o la tome formalmente la persona autorizada para asumir el riesgo. Un cronograma de proyecto no demuestra que el riesgo sea aceptable.

:::predict La migración de facturación tendría un gran impacto si se interrumpiera el servicio, pero una reversión probada y un plan de recuperación con personal reducen la probabilidad de una interrupción prolongada. ¿Qué debe incluir la decisión sobre el riesgo?
Registre el escenario de interrupción, su riesgo inherente, los controles y la evidencia; después, vuelva a evaluar el riesgo residual. Compare ese riesgo residual con la tolerancia aprobada y asigne una persona responsable. La persona patrocinadora del proyecto puede proponer un tratamiento, pero la aceptación corresponde a la autoridad de riesgos designada.
:::

:::warning Errores comunes
- **Confundir amenaza con riesgo.** Una amenaza es una fuente de daño. El riesgo incluye la probabilidad y el impacto sobre un activo concreto.
- **Hacer cálculos sin un valor de activo.** Las calificaciones deben vincularse con el impacto en el negocio.
- **Gastar más en el control que en la pérdida que evita.** Compare la reducción del ALE con el coste.
- **Tratar la aceptación como inacción.** Aceptar requiere un propietario del riesgo nombrado y un registro.
- **Pensar que el seguro elimina el riesgo.** Solo traslada el impacto económico.
- **Evaluar una sola vez.** El riesgo cambia con la tecnología, los proveedores y el panorama de amenazas.
:::

:::exam-lens Enfoque del examen
- Calcule el SLE, el ALE y el coste-beneficio a partir de un escenario corto.
- Elija entre mitigar, transferir, evitar y aceptar, y sepa quién puede aceptar el riesgo.
- Distingue riesgo inherente, residual, apetito y tolerancia.
- Identifique los tipos y funciones de los controles, incluidos los compensatorios.
- Siga el ciclo de enmarcar, identificar, evaluar, responder y monitorizar, y sepa que la alta dirección es dueña de las decisiones sobre el riesgo residual.
:::

## Resumen

- El riesgo es la probabilidad y el impacto sobre un activo, que se reduce pero nunca se elimina.
- Use métodos cualitativos, cuantitativos o mixtos que se ajusten a los datos disponibles.
- El ALE y el coste-beneficio dan una base racional para el gasto en controles.
- Las respuestas son mitigar, transferir, evitar o aceptar, cada una con un propietario claro.
- Los registros, los indicadores y las revisiones periódicas mantienen viva la evaluación.
- Los propietarios del negocio aceptan el riesgo residual. Seguridad asesora.
