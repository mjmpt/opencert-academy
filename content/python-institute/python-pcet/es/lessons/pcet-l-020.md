---
id: pcet-l-020
exam: python-pcet
exam_version: PCET-30-01
objective_ids:
- python-pcet-4.4
lang: es
title: Medir la cobertura de sentencias y ramas
summary: Use las mediciones de cobertura para encontrar rutas no probadas e interpretar los límites de los porcentajes informados.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/trace.html
  title: trace, Trace or track Python statement execution
  checked: '2026-12-13'
  expect:
  - The trace module allows you to trace program execution, generate annotated statement coverage listings
  - popular third-party coverage tool that provides HTML output along with advanced features such as branch coverage
- url: https://docs.python.org/3/library/unittest.html
  title: unittest, Unit testing framework
  checked: '2026-12-13'
  expect:
  - TestCase
  - Test discovery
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
Un pequeño servicio de facturación tiene pruebas para la creación correcta de facturas. Durante una ventana de cambios se detectó un defecto cuando un cliente no tenía ningún plan activo, aunque el informe de pruebas mostraba una cobertura alta. El equipo debe comprender qué midió el informe de cobertura, identificar la ruta de decisión que falta y agregar pruebas que ejerciten el riesgo sin tratar un porcentaje como prueba de corrección.
:::

## Lo que necesita saber

### Las pruebas de caja blanca examinan la estructura interna

Las pruebas de caja blanca usan el conocimiento de la implementación de un programa para diseñar o evaluar pruebas. Un evaluador puede inspeccionar sentencias, condiciones, ramas, bucles y rutas de excepción. La medición de cobertura es una forma de ver qué partes ejecutables se ejecutaron durante una suite de pruebas. Ayuda a detectar código no visitado, pero no determina si una aserción comprobó el resultado correcto.

Coverage.py ejecuta código Python mientras se ejecuta un comando de prueba y registra qué partes del programa medido se ejecutaron. Su medición predeterminada es la cobertura de líneas o sentencias. Un informe compara las sentencias medidas con las que no se ejecutaron. La medición de ramas agrega información sobre las alternativas del flujo de control, como los resultados verdadero y falso de una condición. Estas mediciones responden preguntas distintas, por lo que el informe debe indicar cuál se habilitó.

### La cobertura de sentencias tiene límites

Suponga que una función devuelve un descuento solo cuando una cuenta está activa. Una prueba que pasa una cuenta activa ejecuta la condición y la sentencia de retorno. La prueba puede alcanzar la cobertura de sentencias de esa función sin comprobar nunca el resultado para una cuenta inactiva. La cobertura de sentencias registra la ejecución, no si se consideraron todos los resultados posibles de cada decisión.

La cobertura de ramas ayuda a revelar esta brecha al hacer un seguimiento de las alternativas del flujo de control. Aun así, no demuestra que los valores esperados, los mensajes de error o los efectos secundarios sean correctos. Una prueba puede ejecutar ambos lados de una rama e incluir una aserción débil que acepte un resultado incorrecto. Revise la intención de la prueba y el comportamiento esperado junto con el informe.

La cobertura también tiene un denominador. Si la configuración del código fuente medido es incorrecta, los archivos generados o irrelevantes pueden inflar el total, mientras que se pueden excluir módulos importantes. Empiece por confirmar qué archivos mide la herramienta. Después revise las ubicaciones de líneas o ramas faltantes y decida si cada una representa un comportamiento significativo, código inactivo o una exclusión deliberada que está documentada.

### Use la cobertura para orientar el diseño de pruebas

Una línea no cubierta es una pregunta para quien realiza las pruebas, no una instrucción para escribir una prueba a cualquier costo. Determine qué entrada llega a ese código y qué comportamiento debería producirse. Si se trata de una ruta de error significativa, agregue una prueba que compruebe el resultado observable. Si el código está obsoleto, elimínelo de forma segura. Si se trata de código defensivo inalcanzable, documente el motivo y evalúe si corresponde incluirlo en el diseño.

Establezca prioridades según el riesgo. Una rama no probada que rechaza cambios de facturación no autorizados es más importante que un auxiliar de formato de depuración de uso poco frecuente. La cobertura puede mostrar por dónde no pasaron las pruebas, pero el análisis de riesgos le indica al equipo qué brechas importan primero. Mantenga las pruebas enfocadas para que un fallo identifique el comportamiento que cambió.

### Interprete los porcentajes con cuidado

Un porcentaje alto no es un certificado de calidad. Puede coexistir con expectativas incorrectas, casos límite faltantes, integraciones no probadas o aserciones que solo comprueban que no se produjo una excepción. Un porcentaje más bajo no significa automáticamente que la suite de pruebas sea inútil. La ubicación y las consecuencias del comportamiento no cubierto importan más que una sola cifra agregada.

La cobertura tampoco sustituye a las pruebas de caja negra. El diseño de pruebas de caja blanca deriva casos de las estructuras internas. Las técnicas de caja negra derivan casos del comportamiento especificado y de las particiones de entrada, sin depender de las rutas del código. Una suite sólida puede usar ambas: los requisitos identifican el comportamiento esperado, mientras que la revisión de cobertura ayuda a localizar decisiones de implementación no visitadas.

### Mantenga la medición reproducible

Ejecute la suite de pruebas con cobertura usando el mismo intérprete y el mismo comando de prueba que se usan durante el desarrollo. Coverage.py permite invocar un script o módulo mediante `coverage run`, incluido `coverage run -m unittest`. Luego inspeccione el informe y, cuando sea necesario, genere HTML anotado para ver las ubicaciones no cubiertas en contexto. Registre el comando y la configuración para que otro ingeniero pueda reproducir el resultado.

No compare porcentajes de ejecuciones incompatibles. Un cambio en la selección del código fuente, el subconjunto de pruebas, la configuración de ramas o la exclusión de archivos generados modifica la medición. Cuando un informe muestre una caída, primero confirme que se ejecutaron las mismas pruebas con la misma configuración de medición. Luego inspeccione las nuevas brechas en lugar de intentar restaurar mecánicamente el número anterior.

## Cómo funciona en la práctica

La función de facturación tiene una rama para una cuenta sin plan. La suite inicial solo comprueba una cuenta de pago.

```python
def amount_due(account, subtotal):
    if not account["active"]:
        raise ValueError("account is inactive")
    if account["plan"] == "partner":
        return subtotal * 0.9
    return subtotal
```

Ejecute las pruebas y mida tanto las sentencias como las ramas con Coverage.py instalado en el entorno del proyecto:

```console
python3 -m coverage run --branch -m unittest
python3 -m coverage report -m
python3 -m coverage html
```

La prueba inicial puede ejecutar la ruta de la cuenta activa y la comparación con el socio, pero deja sin probar la ruta de excepción para cuentas inactivas y el retorno del plan estándar. Las ubicaciones faltantes del informe remiten al código fuente. Agregue pruebas enfocadas para cada regla de negocio en lugar de crear entradas únicamente para aumentar el total.

```python
import unittest
from billing import amount_due

class AmountDueTests(unittest.TestCase):
    def test_partner_account_receives_discount(self):
        account = {"active": True, "plan": "partner"}
        self.assertEqual(amount_due(account, 100), 90)

    def test_standard_account_pays_subtotal(self):
        account = {"active": True, "plan": "standard"}
        self.assertEqual(amount_due(account, 100), 100)

    def test_inactive_account_is_rejected(self):
        account = {"active": False, "plan": "standard"}
        with self.assertRaisesRegex(ValueError, "account is inactive"):
            amount_due(account, 100)
```

Ahora las pruebas cubren la condición que genera la excepción, el resultado con descuento y el resultado ordinario. Las aserciones comprueban el comportamiento, no solo la ejecución. Si cambia un requisito de negocio, revise estos valores esperados con respecto a ese requisito antes de modificar la implementación.

| Medición o revisión | Qué indica | Qué no demuestra |
|---|---|---|
| Cobertura de sentencias | Qué sentencias medidas se ejecutaron | Que sus resultados se hayan comprobado correctamente mediante aserciones |
| Cobertura de ramas | Qué alternativas de flujo de control registradas se ejecutaron | Que se hayan probado todas las entradas o combinaciones |
| Informe de líneas faltantes | Qué ubicaciones no se ejecutaron en esta ejecución | Que cada línea no cubierta sea un defecto |
| Revisión de riesgos | Qué brechas podrían causar un perjuicio significativo | Si la implementación se comporta correctamente |

### Diagnóstico resuelto: un porcentaje alto omite la rama de cuenta inactiva

Un informe de cobertura muestra un 92 por ciento de cobertura de instrucciones para `amount_due`, pero no se ejecutó la rama de excepción para una cuenta inactiva. El informe también muestra que se ejercitaron los resultados de planes partner y estándar. El porcentaje no decide; la rama sin cubrir controla si se puede facturar a una cuenta inactiva. Añada una prueba específica que espere `ValueError` para una cuenta inactiva y vuelva a ejecutar el mismo comando de pruebas con la misma configuración de cobertura. Conserve los casos partner y estándar porque ejercitan resultados distintos. Si la rama de excepción es intencionalmente inalcanzable según un invariante previo documentado, registre esa evidencia y revise si la rama corresponde. No añada una prueba débil solo para subir un porcentaje ni afirme que un porcentaje alto demuestra que la facturación sea correcta.

:::predict La cobertura informa un 92 por ciento de instrucciones para `amount_due`; se ejecutaron los planes partner y estándar, pero no la rama de excepción de cuenta inactiva. ¿Qué decisión de prueba se deriva del comportamiento no cubierto?
Añada un caso específico con una cuenta inactiva y afirme el `ValueError` documentado, porque esa rama protege una regla de facturación. Vuelva a ejecutar con la misma configuración de cobertura y conserve las demás pruebas de resultados. Trate el porcentaje como señal de evidencia, no como veredicto de calidad.
:::

:::warning Errores comunes
- Informar la cobertura de sentencias como si demostrara ambos resultados de cada condición. Habilite la medición de ramas e inspeccione las decisiones relevantes.
- Agregar pruebas que ejecuten código pero no incluyan aserciones significativas. Compruebe resultados, excepciones o efectos secundarios vinculados al requisito.
- Perseguir un porcentaje objetivo probando primero líneas triviales. Priorice el comportamiento no probado según su impacto y probabilidad.
- Comparar informes de selecciones de pruebas o alcances del código fuente distintos. Mantenga la coherencia de los comandos y la configuración de medición.
- Suponer que cada línea no cubierta necesita una prueba. Decida si representa un comportamiento significativo, código obsoleto o lógica defensiva justificada.
- Tratar la cobertura como sustituto de los casos basados en requisitos. Combine la información estructural con el diseño de pruebas de caja negra.
:::

:::exam-lens Enfoque del examen
- Distinga la cobertura de sentencias de la cobertura de ramas.
- Explique qué puede revelar un informe de cobertura y qué no puede establecer.
- Use las ubicaciones no cubiertas para identificar pruebas faltantes enfocadas en el comportamiento.
- Relacione el análisis de caja blanca con el comportamiento esperado de caja negra.
- Interprete un porcentaje en el contexto del alcance, el riesgo y la calidad de las aserciones.
:::

## Resumen

- La cobertura registra qué código medido se ejecutó durante una ejecución de pruebas.
- La cobertura de sentencias y la cobertura de ramas describen propiedades de ejecución distintas.
- Una ruta no cubierta invita a investigar el comportamiento esperado y el riesgo.
- Además de ejecutarse, las pruebas necesitan aserciones significativas.
- Los comandos reproducibles y el alcance del código fuente permiten comparar informes.
- La cobertura respalda la revisión, pero no demuestra la corrección.
