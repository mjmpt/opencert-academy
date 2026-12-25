---
id: itil-l-1.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.4]
lang: es
title: "Valor y cocreación de valor"
summary: "Explique el valor, sus componentes y cómo proveedor y consumidor crean valor juntos."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión mensual de informes
Un equipo de analítica entregó un cuadro de mando de informes financieros que cumplía cada línea de la especificación original. Tres meses después, los responsables de departamento siguen exportando cifras en bruto a hojas de cálculo privadas, ajustan totales a mano y envían por correo electrónico cifras contradictorias al director financiero horas después del plazo. La construcción superó todas las pruebas técnicas, pero la organización apenas recibe valor. Su labor es diagnosticar por qué el cumplimiento de la especificación no produjo valor y cómo proveedor y consumidor cocrean o erosionan el valor durante el uso real.
:::

## El valor pondera el beneficio percibido frente al coste y al riesgo

En ITIL Foundation (Version 5), el **valor** es el beneficio, la utilidad y la importancia percibidos de algo, evaluados de forma continua frente al **coste**, el **riesgo**, la **experiencia** y la **sostenibilidad**. El valor nunca queda demostrado por una única salida técnica ni por el precio de una licencia:

| Componente del valor | Aportación del proveedor | Aportación del consumidor | Qué destruye el valor |
|---|---|---|---|
| **Beneficio (Resultado)** | Capacidades fiables, cálculos exactos y guía clara | Aplicar el cuadro de mando directamente a decisiones puntuales de dirección | Software correcto que aun así deja el informe directivo tarde y sin confianza |
| **Coste** | Construcción, licencias, alojamiento y capacidad continua de soporte | Tiempo del personal aprendiendo, introduciendo datos y sosteniendo hábitos | Licencias baratas anuladas por 25 horas al mes de conciliación manual oculta en hojas de cálculo |
| **Riesgo** | Control de defectos, seguridad, disponibilidad de datos y avisos de cambio | Envío puntual de datos origen, comprobaciones acordadas y reporte honesto de fallos | Entradas tardías o sin verificar que crean totales financieros contradictorios en dirección |

## El valor se cocrea durante el uso activo, no se entrega en un solo sentido

Antiguamente se hablaba de que TI «entregaba valor» como si el proveedor despachara una caja cerrada por un mostrador. La gestión moderna de servicios reconoce la **cocreación de valor**: el valor emerge únicamente cuando el **proveedor** y el **consumidor** cumplen ambos su papel durante el uso real del servicio.

- El **proveedor** aporta capacidades de plataforma fiables, reglas de cálculo transparentes, definiciones de datos documentadas y soporte ágil durante la semana de cierre.
- El **consumidor** aporta datos de entrada limpios y puntuales, sigue los procedimientos operativos acordados, asiste a comprobaciones breves de preparación e informa discrepancias en vez de rodearlas en silencio.

Si el equipo de analítica publica un cuadro de mando impecable mientras los responsables regionales envían asientos tardíos y se niegan a unificar definiciones, el valor se desploma. Igualmente, si los responsables envían datos exactos a tiempo mientras fórmulas opacas del panel obligan a recomprobar manualmente cada total, el valor también se desploma. Ambas partes participan en el resultado.

Observe cómo la cocreación transforma las revisiones de incidentes y mejora. En lugar de preguntar solo «¿cumplió TI la especificación?», la revisión mensual conjunta plantea tres preguntas operativas:
1. **¿Coincidieron las capacidades y guías del proveedor con el flujo real de cierre?** Compruebe si las reglas de redondeo al exportar y el linaje de fórmulas son visibles dentro del propio panel y no enterrados en notas técnicas de versión.
2. **¿Llegaron completos y en plazo los datos del consumidor?** Verifique si los responsables de departamento respetaron el corte de entrada T-2 y usaron códigos compartidos de centro de coste en lugar de enviar correcciones manuales tardías.
3. **¿Dónde se rompió la confianza entre ambas partes?** Cada hoja de cálculo privada exportada desde el panel marca el punto exacto donde falló la claridad del proveedor o la disciplina del consumidor.

## El valor caduca con el tiempo y no se demuestra por recuentos de acceso

El valor es dinámico, no estático. Una oferta que generó alto valor al lanzarse puede perderlo discretamente en un año conforme cambian reglas de negocio, exigencias normativas o hábitos de trabajo. Dos errores de medición distorsionan repetidamente las revisiones de valor:

1. **Tratar los casos de negocio del lanzamiento como hechos permanentes**: las necesidades de los usuarios evolucionan, las leyes cambian y la fiabilidad se degrada. El valor debe volver a contrastarse periódicamente frente a resultados, costes y riesgos actuales en lugar de asumirse según una presentación de hace dos años.
2. **Equiparar alto volumen de inicios de sesión con alto valor**: las herramientas corporativas obligatorias producen mucho tráfico incluso cuando el personal desconfía de ellas. Un volumen creciente de accesos acompañado de hojas de cálculo privadas paralelas indica **uso cautivo**, no creación saludable de valor.
3. **Ignorar el esfuerzo oculto del consumidor en el cálculo de costes**: las licencias de software y las facturas de nube aparecen con claridad en las facturas de TI, mientras que 25 horas mensuales de administrativos financieros tecleando y conciliando cifras quedan ocultas en nóminas departamentales. Una gobernanza fiel suma el esfuerzo del proveedor y del consumidor al juzgar el beneficio neto.

```text
Diagnóstico del valor de los informes (registro compartido de proveedor y consumidor):
- Resultado esperado: un paquete mensual fiable para el comité, entregado según lo previsto
- Acciones del proveedor: publicar la trazabilidad de las fórmulas, corregir el redondeo de exportación y reforzar el soporte durante la semana de cierre
- Acciones del consumidor: aplicar el límite de entrada T-2 y retirar las hojas de cálculo privadas de ajustes
- Prueba de valor: ningún total contradictorio ni paquete paralelo de hojas de cálculo durante 2 ciclos
```

### Cerrar la brecha de valor en la revisión mensual de informes

Para pasar del simple cumplimiento de especificaciones al valor verificado, el propietario del servicio de analítica y el director financiero ejecutan un reajuste conjunto de dos ciclos anotado en el diagnóstico anterior:

- **Semana 1 (Transparencia y corrección de redondeos)**: El proveedor de analítica publica el linaje de fórmulas pulsable junto a cada métrica del consejo y corrige el desajuste de redondeo en la exportación CSV que antes provocaba ediciones manuales. Cada indicador muestra ahora su tabla origen de mayor, marca temporal de refresco y regla de redondeo directamente en la descripción emergente para que los gerentes dejen de dudar del origen de un subtotal.
- **Semana 2 (Disciplina de entradas)**: Finanzas hace cumplir el corte T-2 entre los responsables regionales y señala de forma visible los asientos tardíos para que la falta de datos origen nunca se confunda con un defecto del panel. Un analista financiero designado verifica las reglas de mapeo de centros de coste antes de abrir la semana de cierre, asegurando códigos normalizados en lugar de texto libre.
- **Puntos de control de Mes 1 y Mes 2**: Ambas partes comparan los totales del paquete final frente a las cifras oficiales del libro mayor y verifican el retiro de las hojas de cálculo paralelas de ajuste. El proveedor registra además tiempos de respuesta de soporte durante el cierre mientras Finanzas mide las horas ahorradas de conciliación manual. Solo tras dos cierres limpios consecutivos sin conciliación manual informa el propietario del restablecimiento del valor.

### Diferenciar opciones similares del examen en itil-1.4

Las preguntas sobre valor y cocreación suelen contraponer la entrega unidireccional tradicional de TI frente a la responsabilidad compartida moderna. Utilice estos criterios para descartar distractores:
- Descarte opciones que afirmen que el trabajo del proveedor termina cuando el software coincide con la especificación funcional inicial; el valor se juzga por resultados del consumidor durante el uso vivo.
- Descarte opciones que empleen totales de acceso, vistas de página o ahorros brutos de licencia como prueba aislada de valor sin ponderar retrabajo manual, riesgo y experiencia.
- Prefiera opciones que emparejen **acciones explícitas del proveedor** con **responsabilidades explícitas del consumidor** bajo un objetivo de resultado compartido.

:::predict Anticipe antes de comprobar: una nueva herramienta de gastos muestra un 98 % de adopción de inicios de sesión y redujo el gasto en licencias un 15 %, pero los administrativos financieros dedican ahora 40 horas extra al mes a corregir recibos mal clasificados porque los empleados encuentran confusas las pantallas de categorías. ¿Ha aumentado claramente el valor total?
**No.** Un menor coste de licencia y la adopción obligatoria son solo métricas parciales. Al ponderar el coste oculto de retrabajo manual del consumidor, el retraso en aprobaciones y la mala experiencia frente al ahorro de licencia, el valor neto probablemente haya bajado hasta que mejoren tanto la guía del sistema como la práctica del consumidor.
:::

:::warning Antipatrones frecuentes al evaluar el valor
- **Confundir cumplimiento de especificación con valor**: entregar cada función solicitada a tiempo genera valor nulo si los consumidores siguen sin fiarse del resultado.
- **Asignar el 100 % de responsabilidad al proveedor**: ignorar la calidad de entrada, plazos y hábitos de uso del consumidor rompe la cocreación.
- **Ocultar costes laborales del consumidor**: las correcciones manuales en hojas de cálculo son costes organizativos reales aunque no figuren en la factura de TI.
- **Celebrar métricas de uso obligatorio**: combine los recuentos de uso con puntualidad del resultado, tasas de error y eliminación de soluciones alternativas.
:::

:::exam-lens Puntos de control del objetivo itil-1.4 de ITIL Foundation (Version 5)
- Evalúe el **valor** ponderando el **beneficio/resultado** percibido frente a **coste**, **riesgo** y **experiencia** en ambos lados, proveedor y consumidor.
- Identifique explícitamente la **cocreación de valor**: busque aportaciones activas exigidas tanto al proveedor como al consumidor durante el uso real.
- Rechace las respuestas que tratan la entrega técnica del lanzamiento o los accesos brutos como prueba aislada de valor continuo.
:::
