---
id: itil-l-4.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.2]
lang: es
title: "Los siete principios rectores"
summary: "Explicar los siete principios rectores y cómo interactúan en la toma de decisiones."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Guiding Principles", "make better decisions"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de automatización de conciliación de facturas
Un centro de servicios compartidos financieros planea automatizar la conciliación de facturas de proveedores. En la reunión inicial, operaciones invoca "enfocarse en el valor" para exigir rapidez inmediata, el personal administrativo invoca "mantenerlo sencillo y práctico" para defender aprobaciones manuales heredadas y auditoría interna insiste en que nada avance sin evidencia transparente. Cuando los equipos usan los principios rectores de ITIL como eslóganes aislados, las decisiones se bloquean. Una gestión eficaz aplica los **siete principios rectores** en conjunto como un sistema interactivo.
:::

## Los siete principios rectores de ITIL en acción

Cada principio rector es una recomendación universal que orienta las decisiones con independencia del tamaño de la organización, la pila tecnológica o la estructura de gobernanza. Conozca con exactitud los siete nombres y vincule cada uno con conductas observables concretas:

| Principio rector | Conducta observable en la práctica | Aplicación en la conciliación de facturas |
|---|---|---|
| **1. Enfocarse en el valor** | Vincular directa o indirectamente cada actividad con los resultados, costes, riesgos y experiencia del consumidor | Definir la mejora en tiempo de ciclo y reducción de errores aceptada por auditoría, no el número bruto de automatizaciones |
| **2. Empezar donde se está** | Medir y observar directamente la realidad actual antes de reconstruir desde cero; reutilizar lo que funciona | Inventariar las comprobaciones vigentes, las tasas de excepción y el conocimiento del personal antes de rediseñar |
| **3. Progresar iterativamente con retroalimentación** | Dividir cambios grandes en incrementos pequeños y verificables, adaptando según la respuesta real | Probar la conciliación automatizada en una familia de proveedores de bajo riesgo antes del despliegue general |
| **4. Colaborar y promover la visibilidad** | Implicar pronto a los grupos afectados y publicar abiertamente el trabajo real, los cuellos de botella y los indicadores | Compartir semanalmente la precisión del piloto y las tendencias de excepciones con finanzas, auditoría y proveedores |
| **5. Pensar y trabajar holísticamente** | Considerar cómo interactúan personas, procesos, tecnología y socios en todo el flujo | Contemplar juntos los picos de cierre mensual, los retrasos de pago a proveedores y las pistas de auditoría |
| **6. Mantenerlo sencillo y práctico** | Utilizar el número mínimo de pasos necesario para lograr el resultado; suprimir lo que no aporta valor | Eliminar sellos de aprobación manuales redundantes conservando los controles legales obligatorios |
| **7. Optimizar y automatizar** | Simplificar y estabilizar primero el flujo de trabajo y automatizar después las tareas repetitivas bien comprendidas | Automatizar reglas probadas de baja excepción solo tras limpiar el desorden manual |

## Secuenciar los principios en lugar de citar eslóganes aislados

Las decisiones reales rara vez dependen de un único principio. Aplicar un principio sin los demás provoca fallos previsibles:
- **Automatizar sin simplificar** (**Optimizar y automatizar** sin **Mantenerlo sencillo y práctico**) ejecuta un proceso roto más deprisa y multiplica las excepciones erróneas.
- **Simplificar sin verificar la realidad** (**Mantenerlo sencillo y práctico** sin **Empezar donde se está**) elimina por accidente un control manual que existía por una norma fiscal o legal vinculante.
- **Iterar sin visibilidad** (**Progresar iterativamente** sin **Colaborar y promover la visibilidad**) alarma a auditores y socios que observan cambios rápidos sin evidencia compartida.

Encabece el análisis con el principio que responde al riesgo principal del escenario y utilice los otros seis como salvaguardas. Observe cómo cada salvaguarda corrige una decisión estrecha en el proyecto de conciliación de facturas:
- Cuando operaciones exige despliegue inmediato bajo **Enfocarse en el valor**, **Empezar donde se está** obliga a medir primero la tasa actual del 35 % de excepciones manuales para no codificar errores ocultos de códigos fiscales.
- Cuando los administrativos defienden las 19 firmas heredadas bajo **Mantenerlo sencillo y práctico** ("no cambien nuestra rutina"), **Colaborar y promover la visibilidad** reúne a auditoría interna y contabilidad ante una misma pizarra para separar los controles legales obligatorios de las costumbres históricas.
- Cuando ingeniería propone construir una única gran entrega durante seis meses, **Progresar iterativamente con retroalimentación** divide el despliegue comenzando por una sola familia de proveedores de bajo riesgo, demostrando precisión real en dos semanas antes de ampliar el alcance.
- Cuando los ingenieros escriben scripts RPA directamente sobre aprobaciones caóticas por correo electrónico, **Pensar y trabajar holísticamente** junto con **Optimizar y automatizar** exige estandarizar los formatos entrantes de facturas y suprimir pasos redundantes antes de programar automatización.

## Integrar los principios en las rutinas diarias

Unos principios impresos en un cartel no cambian nada. Modifican los resultados reales cuando se integran en las ceremonias operativas y de gobernanza ya existentes:
- **Revisiones de planificación**: preguntan *¿A qué resultado del consumidor sirve esto (**Enfocarse en el valor**) y qué activos o datos probados de la operación actual podemos reutilizar (**Empezar donde se está**)?*
- **Revisiones de diseño y arquitectura**: preguntan *¿Cómo afecta esto a los proveedores aguas arriba, al cierre mensual y a las pistas de auditoría (**Pensar y trabajar holísticamente**), y qué pasos manuales redundantes podemos retirar antes de automatizar (**Mantenerlo sencillo y práctico** seguido de **Optimizar y automatizar**)?*
- **Revisiones de sprint y publicación**: preguntan *¿Qué retroalimentación real llegó del último incremento pequeño y qué partes interesadas necesitan aún acceso abierto a las tendencias de excepciones (**Progresar iterativamente con retroalimentación** y **Colaborar y promover la visibilidad**)?*

### Ejecutar el piloto de conciliación de facturas con los siete principios

```text
Registro del piloto de conciliación de facturas (7 principios aplicados):
- Centrarse en el valor: objetivo = ciclo de pago a proveedores más corto y cero excepciones de auditoría
- Empezar donde estás: se observaron 19 pasos -> se mantienen 6 controles legales y se eliminan 7 aprobaciones redundantes
- Iterar y dar visibilidad: piloto de 1 categoría de proveedor durante 14 días; registro diario de excepciones disponible para auditoría
- Pensar y trabajar holísticamente + optimizar: estandarizar la recepción de PDF de proveedores antes de configurar las reglas de conciliación RPA
```

Al cabo de catorce días, el equipo de servicios compartidos financieros revisa junto con auditoría interna el número de excepciones y los minutos de trabajo ahorrados. Al haberse eliminado primero las aprobaciones redundantes y haberse estandarizado la recepción de facturas de proveedores, la automatización procesa con fiabilidad las coincidencias limpias mientras las discrepancias fiscales complejas siguen dirigiéndose a personal capacitado.

### Evitar el uso indebido de los principios bajo recortes presupuestarios e incidentes urgentes

Bajo presión trimestral de costes, los equipos suelen invocar **Mantenerlo sencillo y práctico** para saltarse revisiones entre pares, o citar **Progresar iterativamente con retroalimentación** para entregar flujos a medio probar sin formación al personal financiero. Esos atajos incumplen **Enfocarse en el valor** y **Pensar y trabajar holísticamente**, porque exportan horas ocultas de corrección de errores al personal receptor. Siempre que un equipo proponga suprimir un paso, compruebe antes si ese paso protege una pista de auditoría obligatoria, un control de seguridad del consumidor o un contrato de datos aguas arriba. La sencillez elimina el desperdicio, nunca los controles esenciales de riesgo.

### Diferenciar opciones similares del examen en itil-4.2

Los escenarios de examen sobre los siete principios rectores evalúan tanto el reconocimiento exacto del principio como su **secuenciación correcta**:
- Sitúe **Empezar donde se está** antes de rediseñar desde cero, y sitúe **Mantenerlo sencillo y práctico** junto con **Optimizar** estrictamente antes de **Automatizar**.
- Descarte opciones donde un equipo invoca un principio (como **Enfocarse en el valor** para ganar velocidad o **Optimizar y automatizar** para recortar gasto) con el fin de eludir controles legales esenciales, ignorar la realidad actual u ocultar el trabajo a las partes afectadas.
- Prefiera opciones que aplican **varios principios combinados** como salvaguardas mutuas en iteraciones pequeñas y visibles.

:::predict Anticipe antes de comprobar: un responsable de TI quiere desplegar de inmediato automatización robótica de procesos (RPA) sobre un proceso manual de aprobación de facturas de 19 pasos que presenta un 35 % de retrabajo y tres firmas gerenciales redundantes. ¿Qué dos principios rectores demuestran por qué automatizar de inmediato es la secuencia incorrecta?
**Mantenerlo sencillo y práctico** y **Optimizar y automatizar.** Primero debe **optimizar y simplificar** el flujo de trabajo (eliminando aprobaciones redundantes y estabilizando las causas de ese 35 % de retrabajo) antes de automatizar; automatizar un proceso defectuoso simplemente produce errores más deprisa.
:::

:::warning Errores habituales con los principios rectores
- **Tratar los principios como eslóganes enfrentados**: el absolutismo de un solo principio ignora las salvaguardas que aportan los otros seis.
- **Automatizar flujos de trabajo desordenados**: simplifique y estabilice siempre antes de introducir automatización.
- **Desechar controles que funcionan**: `Empezar donde se está` exige observar directamente lo que ya funciona (y por qué existen controles legales) antes de rediseñar.
- **Tratar los principios como guiones de ejecución**: los principios se sitúan en el nivel de orientación del sistema de valor; las actividades de la cadena de valor y las prácticas de gestión ejecutan el trabajo.
:::

:::exam-lens Puntos de decisión del objetivo itil-4.2 de ITIL Foundation (Version 5)
- Reconozca los **siete principios rectores** por su nombre exacto y relacione cada uno con conductas operativas concretas.
- Ordene **Mantenerlo sencillo y práctico** y **Optimizar** estrictamente antes de **Automatizar**.
- Busque respuestas que **combinen varios principios** (por ejemplo, iterar con retroalimentación visible partiendo de la realidad observada) en lugar de dejar que un principio anule a todos los demás.
:::
