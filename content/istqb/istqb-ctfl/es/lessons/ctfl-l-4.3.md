---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: es
title: "Pruebas de caja blanca: cobertura de sentencias, cobertura de ramas y valor práctico"
summary: "Explica las pruebas de sentencias y las pruebas de ramas mediante grafos de flujo de control, demuestra por qué el 100% de cobertura de ramas garantiza el 100% de cobertura de sentencias (y no a la inversa), analiza las fortalezas y puntos ciegos de las pruebas de caja blanca y practica alcanzar cobertura total de ramas en Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un panel de facturación mostrando 100% de líneas en verde justo antes de una caída fiscal
Un equipo de ingeniería SaaS exige un 100% de cobertura de líneas en CI antes de fusionar pull requests. Un desarrollador escribe una función auxiliar que inicializa `tax_rate = 0`, verifica `if is_taxable:` para obtener la tasa estatal (sin rama `else`) y divide por `net_amount`. Una prueba unitaria pasa `is_taxable = True` y `net_amount = 100`, poniendo todas las líneas ejecutables en verde con 100% de cobertura de sentencias. Cuando una organización sin fines de lucro exenta de impuestos envía un pedido, la rama implícita `False` nunca ejecutada filtra un defecto de redondeo sin controlar directamente a producción.
:::

## Pruebas de sentencias y cobertura de sentencias (FL-4.3.1)

Las técnicas de prueba de caja blanca (también llamadas técnicas basadas en la estructura) analizan la **estructura interna** del código en lugar de depender únicamente de especificaciones externas. En CTFL v4.0, dos técnicas basadas en código sustentan el nivel básico: **pruebas de sentencias** y **pruebas de ramas**. (Los dominios críticos para la seguridad y especializados añaden criterios más estrictos como MC/DC o cobertura de redes neuronales, que quedan fuera del alcance del nivel Foundation).

En las **pruebas de sentencias**, los **elementos de cobertura** son las **sentencias ejecutables** dentro del objeto de prueba (las declaraciones, comentarios y líneas en blanco no son sentencias ejecutables). La cobertura mide cuántas de esas sentencias se ejecutaron al menos una vez durante las pruebas:

```text
Cobertura de sentencias (%) = (Sentencias ejecutables ejercitadas / Total de sentencias ejecutables) * 100
```

Cuando un conjunto de pruebas alcanza **100% de cobertura de sentencias**, cada sentencia ejecutable se ha ejecutado al menos una vez. Si una línea contiene un error incondicional de sintaxis o lógica que siempre falla al alcanzarse, ejecutarla expone el defecto.

### Qué sigue pasando por alto un 100% de cobertura de sentencias

Alcanzar el 100% de cobertura de sentencias resulta útil, pero nunca garantiza código libre de defectos por dos razones críticas:

1. **Defectos dependientes de los datos**: Una línea como `ratio = total / count` se ejecuta limpiamente durante una prueba con `count = 4`, dando 100% de cobertura de sentencias mientras oculta un error de división por cero cuando `count = 0`.
2. **Resultados de decisión sin probar**: Siempre que una sentencia `if` carece de un bloque `else`, una sola prueba que haga que la condición sea `True` ejecuta cada línea de la función sin **probar nunca qué ocurre cuando la condición es `False`**.

:::predict Considera una función de tres líneas: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Si una prueba llama a la función con `amount = 20`, ¿cuál es su cobertura de sentencias?
**100% de cobertura de sentencias.** Todas las líneas ejecutables se ejecutan cuando `amount = 20`. Sin embargo, la ruta implícita `False` (cuando `amount >= 50`) no se ejercitó en absoluto, dejando la mitad de la lógica de decisión condicional completamente sin probar.
:::

## Pruebas de ramas y cobertura de ramas (FL-4.3.2)

Para modelar con rigor los resultados de decisión, los testers de caja blanca representan el código como un **grafo de flujo de control (CFG)**, donde los nodos representan bloques básicos de sentencias y las aristas dirigidas representan posibles transferencias de control.

Una **rama** es una **transferencia de control entre dos nodos** en el grafo de flujo de control. Las ramas presentan dos formas:

- **Ramas incondicionales**: Flujo secuencial de un bloque al siguiente sin ninguna decisión involucrada.
- **Ramas condicionales**: Transferencias regidas por el resultado de una decisión, tales como:
  - Resultados `True` y `False` de una decisión `if ... then` o `if ... else`
  - Brazos `case` individuales (y `default`) de un bloque `switch`/`match`
  - Decisiones de **entrar/continuar** un bucle frente a **salir** de un bucle

En las **pruebas de ramas**, los **elementos de cobertura** son las **ramas** en el grafo de flujo de control:

```text
Cobertura de ramas (%) = (Ramas ejercitadas / Total de ramas) * 100
```

Cuando un conjunto de pruebas alcanza **100% de cobertura de ramas**, cada transferencia de control incondicional y condicional se ha ejecutado al menos una vez.

### Por qué el 100% de cobertura de ramas implica el 100% de cobertura de sentencias

Las preguntas del examen evalúan frecuentemente la relación matemática de **subsunción** entre estas dos métricas:

> **El 100% de cobertura de ramas garantiza el 100% de cobertura de sentencias, pero el 100% de cobertura de sentencias NO garantiza el 100% de cobertura de ramas.**

La razón se deriva directamente de la estructura del flujo de control. Cada sentencia ejecutable alcanzable reside dentro de un nodo del CFG al que se llega mediante al menos una rama. Si tus pruebas recorren **todas las ramas**, inevitablemente entran en **todos los nodos** y por lo tanto ejecutan **todas las sentencias alcanzables**. Lo inverso falla siempre que una condicional omite un cuerpo `else` (una rama vacía no contiene sentencias adicionales que activar, por lo que la cobertura de sentencias llega al 100% mientras que la cobertura de ramas se estanca en el 50%).

### Ejemplo resuelto comparando cobertura de sentencias y de ramas

Observa esta pequeña función de descuento con dos sentencias `if` independientes (sin bloques `else`):

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Cuenta los resultados condicionales de decisión:
- Decisión **D1** (`amount >= 100`): rama `D1_T` (hacia S3) y rama `D1_F` (omitiendo S3 directamente hacia S4).
- Decisión **D2** (`is_member`): rama `D2_T` (hacia S5) y rama `D2_F` (omitiendo S5 directamente hacia S6).
- Total de ramas condicionales: **4** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Entradas del caso de prueba | Sentencias ejercitadas (de 6) | Cobertura de sentencias | Ramas ejercitadas (de 4) | Cobertura de ramas |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 combinados** | S1 hasta S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Observa con qué claridad la matriz demuestra ambas reglas:
- **1 caso de prueba** (`TC1`) basta para el **100% de cobertura de sentencias**.
- **2 casos de prueba** (`TC1` + `TC2`) son el **mínimo** necesario para el **100% de cobertura de ramas**.
- Incluso con un 100% de cobertura de ramas, **combinaciones de rutas** específicas (como `(120, False)` y `(80, True)`) siguen sin ejercitarse. Por eso las pruebas de ramas no pueden detectar todos los errores que requieren una secuencia específica de múltiples ramas.

### Resumen de cobertura de sentencias frente a cobertura de ramas

| Dimensión | Cobertura de sentencias | Cobertura de ramas |
|---|---|---|
| **Elemento de cobertura** | Sentencias ejecutables | Transferencias de flujo de control (condicionales + incondicionales) |
| **¿Se prueba el `else` implícito vacío?** | No | Sí |
| **¿Subsume a la otra?** | No (más débil) | Sí (100% de ramas implica 100% de sentencias) |
| **¿Detecta fallos dependientes de datos (p. ej., `/ 0`)?** | No garantizado | No garantizado |
| **¿Garantiza todas las combinaciones de rutas?** | No | No |
| **Herramientas comunes** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Laboratorio interactivo de Python: alcanzar 100% de cobertura de ramas

El siguiente script registra si ambas decisiones condicionales (`amount >= 100` y `is_member`) toman tanto su rama `True` como su rama `False`. Actualmente `cases` contiene solo un caso de prueba, lo que da **2 de 4 ramas (50%)**. Agrega un caso de prueba mínimo para que se ejecuten las **4 ramas (100%)**.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Alcanzar 100% de cobertura de ramas con entradas de prueba mínimas",
  "prompt": "Agrega un caso de prueba a la lista cases para que tanto amount >= 100 como is_member recorran las ramas True y False, imprimiendo: 4 100",
  "trademark": "ISTQB es una marca registrada del International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "hint": "Conserva [120, True] y agrega [80, False] a cases para que ambas decisiones condicionales ejecuten resultados True y False.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Elimina el comentario TODO después de agregar tu segundo caso de prueba a cases."
    }
  ],
  "tests": [
    {
      "name": "Alcanza 4 de 4 ramas (100%)",
      "expectOutput": "4 100",
      "okMsg": "Se ejercitaron las 4 ramas condicionales (100% de cobertura de ramas).",
      "failMsg": "Salida esperada '4 100'. Agrega un caso de prueba donde amount < 100 e is_member sea False."
    },
    {
      "name": "Usa la función hit_member",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Llama a hit_member(c[1]) en lugar de fijar covered = 4."
    }
  ]
}
```

## El valor más amplio y los límites de las pruebas de caja blanca (FL-4.3.3)

Las pruebas de caja blanca aportan tres ventajas claras de ingeniería que las pruebas de caja negra por sí solas no pueden proporcionar:

1. **Funcionan incluso cuando las especificaciones son débiles o están obsoletas**: Dado que las técnicas de caja blanca inspeccionan la implementación real, los testers pueden analizar ramas, bucles y manejadores de error incluso cuando los documentos de requisitos están desactualizados respecto al código.
2. **Medición objetiva de cobertura**: Ejecutar únicamente pruebas de caja negra no da visibilidad sobre cuánto código fuente se ejecutó realmente. Las herramientas de cobertura informan líneas y ramas concretas sin ejercitar, señalando directamente los puntos ciegos para que pruebas dirigidas aumenten la confianza.
3. **Aplicables estáticamente durante ejecuciones en seco (dry runs)**: Los equipos ni siquiera necesitan esperar compilaciones ejecutables. Revisar pseudocódigo, diagramas de flujo de diseño o código aún no listo para compilar mediante recorridos mentales en seco aplica razonamiento de caja blanca durante las pruebas estáticas.

Sin embargo, las pruebas de caja blanca tienen un punto ciego estructural importante: los **defectos de omisión**. Si un requisito dice *"aplica un recargo del 5% a pedidos internacionales"* y el desarrollador olvida escribir por completo esa sentencia `if`, las herramientas de cobertura de ramas informan 100% en verde sobre la funcionalidad faltante. Por eso las técnicas de caja blanca y caja negra siempre deben convivir dentro de una misma estrategia de prueba.

:::warning Perseguir el 100% de cobertura sin aserciones significativas crea una falsa seguridad
Una prueba que ejecuta cada rama sin verificar valores de retorno, excepciones o efectos secundarios logra un 100% de cobertura de ramas y un 0% de detección de defectos. Mide la cobertura de código para detectar **áreas no probadas**, nunca como sustituto de aserciones sólidas y comprobaciones de caja negra basadas en riesgos.
:::

:::exam-lens Comprobaciones de alto rendimiento en CTFL v4.0 para el Capítulo 4.3
- **La cobertura de ramas subsume la cobertura de sentencias**: 100% de ramas -> 100% de sentencias; 100% de sentencias **no** garantiza 100% de ramas.
- Recuerda los **defectos de omisión**: las pruebas de caja blanca inspeccionan lo que **existe** en el código, por lo que les cuesta detectar **requisitos completamente faltantes**.
- Recuerda el **uso estático**: el razonamiento de caja blanca se aplica a **ejecuciones en seco (dry runs)** de pseudocódigo o código aún no listo durante revisiones.
- En preguntas de número mínimo de casos de prueba sobre CFG, observa cuidadosamente si los bloques `if` son **secuenciales** (a menudo se combinan en 2 pruebas: todos `T` y todos `F`) o **anidados** (cuenta cada brazo de rama distinto).
:::
