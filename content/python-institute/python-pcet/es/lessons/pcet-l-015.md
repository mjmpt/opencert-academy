---
id: pcet-l-015
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-3.5
lang: es
title: Lea la cobertura como evidencia sobre las rutas probadas
summary: Use la cobertura de sentencias para encontrar código no ejecutado y luego evalúe si las pruebas cubren decisiones y riesgos significativos.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/trace.html
  title: trace module documentation
  checked: '2026-12-13'
  expect:
  - generate annotated statement coverage listings
- url: https://docs.python.org/3/library/unittest.html
  title: unittest documentation
  checked: '2026-12-13'
  expect:
  - test case is the individual unit of testing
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
Un pequeño minorista en línea está preparando una versión de su servicio de pedidos en Python. El informe de compilación indica que la cobertura de sentencias es del 92 por ciento, pero recientemente se escapó un defecto en los reembolsos. La persona responsable de la versión debe identificar qué indica esa cifra, qué omite y qué pruebas adicionales pueden reducir el riesgo concreto.
:::

## Lo que necesita saber

### La cobertura mide la ejecución

La cobertura de código registra qué partes de un programa se ejecutaron mientras se llevaba a cabo un conjunto determinado de pruebas. Es una observación sobre esas ejecuciones de prueba, no una medida directa de la corrección. Una línea puede ejecutarse sin que se compruebe nunca su resultado. Una prueba puede hacer una afirmación incorrecta y aun así recorrer todas las líneas. Por lo tanto, una cobertura alta no demuestra que el programa cumpla sus requisitos ni que sus pruebas detecten un defecto.

La cobertura de sentencias pregunta si se ejecutaron las sentencias ejecutables. El módulo `trace` de la biblioteca estándar de Python puede generar listados anotados de cobertura de sentencias. Una línea marcada como ejecutada se alcanzó durante la ejecución medida. Una línea sin ejecuciones registradas invita a investigar: quizá falta un caso de prueba, quizá el código está obsoleto o quizá la línea está restringida intencionalmente a una condición operativa poco frecuente.

El porcentaje de cobertura depende de la herramienta de medición y de su denominador. Una herramienta puede informar sobre sentencias ejecutables, mientras que otra puede incluir ramas o aplicar filtros a los archivos. Antes de comparar cifras, confirme la herramienta, el comando, la selección de código fuente, las exclusiones y el conjunto de pruebas. Un informe del paquete de la aplicación no se puede comparar de forma justa con otro que incluya archivos generados y utilidades de prueba.

### La ejecución no equivale a una comprobación sólida

Suponga que una prueba llama a `calculate_refund()` y solo comprueba que la llamada no genere una excepción. La función puede ejecutar todas sus líneas y aun así devolver una cantidad incorrecta. Una prueba útil comprueba un resultado importante, como el reembolso exacto de un pedido que cumple los requisitos y el rechazo definido para uno que no los cumple. La cobertura muestra dónde se ejecutó el código; las aserciones muestran qué comportamiento espera la prueba.

La cobertura de líneas también oculta lagunas en las decisiones. Considere una condición con dos resultados posibles. Una prueba puede ejecutar la condición y la ruta aceptada, y dejar sin tocar la ruta rechazada. La sentencia que contiene la condición está cubierta, por lo que un informe que solo mida líneas puede parecer tranquilizador. Añada una entrada para cada resultado significativo. Si la herramienta seleccionada admite cobertura de ramas, use ese informe para hacer visibles los resultados no visitados. La documentación de `trace`, integrado en Python, describe la cobertura de sentencias, así que no afirme que ese informe mide las ramas por sí solo.

La cobertura es más útil como guía de navegación. Un resultado bajo puede señalar código sin tocar que gestiona dinero, controles de acceso o conversión de datos. Revise la región no cubierta, compárela con los requisitos y los modos de fallo, y añada pruebas para los comportamientos importantes. No escriba una prueba sin sentido solo para que el informe aparezca en verde. Si una línea es inalcanzable por diseño, documente el motivo y considere si el código debe conservarse.

### Use un denominador que permita tomar una decisión

El equipo debe acordar qué módulos de producción son importantes y qué archivos quedan fuera de la medición. Los archivos de prueba, los clientes generados, las instantáneas de migración y el código de terceros pueden distorsionar la cifra si se mezclan en el denominador de la aplicación. Las exclusiones deben ser explícitas y estables. Quitar de la medición módulos difíciles solo para aumentar el porcentaje hace que la cifra sea menos útil para quienes revisan el código.

La cobertura de un módulo modificado puede ayudar a quien revisa el código a detectar código recién añadido sin ejecución de pruebas. La cobertura de todo el proyecto ofrece una visión más amplia, pero puede ocultar una rama nueva de riesgo dentro de una base de código grande y madura. Haga seguimiento de ambas cifras solo si el equipo sabe qué incluye cada una. Una tendencia es significativa cuando el comando, la selección de archivos, el entorno y el conjunto de pruebas siguen siendo comparables.

La cobertura no clasifica la importancia comercial del código. Una función auxiliar de formato sin cubrir puede ser inocua, mientras que una sola rama de autorización sin cubrir puede ser crítica. Combine el informe con el alcance del cambio, el impacto, la probabilidad y el costo del fallo. Luego pregunte si las pruebas propuestas fallarían en presencia del defecto que teme. Esta pregunta convierte un porcentaje en una conversación sobre el diseño de pruebas.

## Cómo funciona en la práctica

Para un módulo pequeño, ejecute la herramienta de la biblioteca estándar desde la raíz del proyecto y guarde el informe en un directorio de salida dedicado:

```console
python -m trace --count --missing -C coverage-out tests/test_refund.py
```

La opción `--count` crea listados anotados. `--missing` marca las líneas que no se ejecutaron y `-C` determina dónde se guardan los archivos del informe. Este comando ejecuta el programa de prueba indicado. No decide si las aserciones son adecuadas, y un único archivo de prueba quizá no represente el conjunto completo de pruebas. Ejecute el mismo conjunto de pruebas previsto antes y después de un cambio al comparar resultados.

Considere este comportamiento y sus pruebas:

```python
def refund_cents(total_cents, returned):
    if total_cents < 0:
        raise ValueError("total must not be negative")
    if returned:
        return total_cents
    return 0
```

```python
import unittest
from refunds import refund_cents


class RefundTests(unittest.TestCase):
    def test_returned_order(self):
        self.assertEqual(refund_cents(2500, True), 2500)

    def test_kept_order(self):
        self.assertEqual(refund_cents(2500, False), 0)
```

Estas pruebas ejercitan los resultados normales de devolución y retención. No ejecutan la ruta de error para totales negativos. Añada una prueba específica que compruebe la excepción y luego examine de nuevo el informe:

```python
    def test_negative_total_is_rejected(self):
        with self.assertRaises(ValueError):
            refund_cents(-1, True)
```

Este ejemplo hace visible la diferencia. El ejecutor de pruebas informa si se produjeron los resultados esperados. El listado de cobertura muestra si se ejecutaron las sentencias correspondientes. Una revisión sólida comprueba ambas salidas y pregunta si los casos reflejan la regla comercial. Si cero es un total válido para un pedido, inclúyalo deliberadamente. Si los valores muy grandes plantean un riesgo de límite distinto, defina y pruebe esa regla en lugar de suponer que los valores habituales la representan.

### Compare las medidas antes de actuar

| Medida o señal | Qué puede mostrar | Qué no puede demostrar por sí sola |
|---|---|---|
| Cobertura de sentencias | Qué sentencias ejecutables se ejecutaron | Que las salidas se comprobaron correctamente |
| Cobertura de ramas | Qué resultados de decisiones se ejecutaron, cuando la herramienta lo admite | Que las reglas de decisión estén completas |
| Resultado de las aserciones de prueba | Si se cumplió una expectativa declarada para una entrada | Que se hayan probado todas las entradas pertinentes |
| Tendencia de cobertura | Si ejecuciones comparables ejercitan más o menos código | Si las pruebas nuevas son valiosas |

Cuando un informe disminuya, compruebe primero si cambió el conjunto de pruebas o los archivos medidos. Un módulo nuevo sin pruebas puede reducir un porcentaje, mientras que una exclusión más amplia puede aumentarlo sin mejorar la seguridad. Use el control de versiones para revisar tanto el código como la configuración de medición. Anote el comando utilizado en la guía del equipo para que otra persona encargada del mantenimiento pueda reproducir la cifra.

:::predict Las pruebas de reembolso ejecutan las ramas de devolución y retención y producen un 92 % de cobertura de instrucciones, pero ninguna aserción comprueba un total negativo. ¿Qué brecha de evidencia queda?

**Respuesta:** No se ha probado la ruta de total no válido. Añada un caso que compruebe `ValueError` para un total negativo; el 92 % de cobertura de instrucciones no comprueba ese contrato ni demuestra que los importes de reembolso sean correctos.
:::

:::warning Errores comunes
- **Tratar un porcentaje alto como prueba de calidad.** Inspeccione las aserciones y pregunte si un resultado incorrecto plausible haría fallar alguna prueba.
- **Confundir las líneas ejecutadas con los resultados de decisiones.** Añada casos para las rutas verdaderas y falsas importantes, y use informes de ramas cuando estén disponibles.
- **Comparar informes con denominadores distintos.** Registre la herramienta, los archivos, las exclusiones y el conjunto de pruebas antes de interpretar un cambio.
- **Probar solo la ruta ideal.** Incluya errores y límites que afecten a los reembolsos, los permisos o los datos almacenados.
- **Añadir pruebas únicamente para alcanzar un objetivo.** Elija casos basados en los requisitos y los riesgos, y luego use la cobertura para encontrar puntos ciegos restantes.
:::

:::exam-lens Enfoque del examen
- Explique la cobertura como una medida de la ejecución durante una ejecución de pruebas definida.
- Distinga la ejecución de sentencias de los resultados de ramas y del comportamiento comprobado.
- Interprete el código no cubierto como una señal para investigar, no como un veredicto automático de defecto.
- Identifique por qué el alcance estable y las exclusiones importan al comparar porcentajes.
:::

## Resumen

- La cobertura describe qué se ejecutó para un conjunto de pruebas y un alcance de medición determinados.
- El módulo `trace` puede generar listados anotados de cobertura de sentencias.
- Ejecutar una línea no demuestra que su salida se haya comprobado correctamente.
- Las ramas de decisión y los casos significativos en los límites requieren pruebas deliberadas.
- Use el código no cubierto para orientar la revisión de riesgos, no para perseguir un porcentaje aislado.
