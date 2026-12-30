---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: es
title: "Partición de equivalencia y análisis de valores límite (2 valores y 3 valores)"
summary: "Particiona entradas y salidas en clases de equivalencia disjuntas, calcula la cobertura de EP y de cada elección (Each Choice) y deriva pruebas de análisis de valores límite de 2 y 3 valores con cálculos de cobertura resueltos."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un error de desplazamiento en uno en un cupón con pedido mínimo
Un servicio minorista de caja otorga un descuento por fidelidad del 10% para totales enteros de pedido desde `$10` hasta `$50` inclusive. Los pedidos inferiores a `$10` no reciben descuento y los superiores a `$50` califican para otro nivel. Un desarrollador escribe accidentalmente `if total < 50:` en lugar de `if total <= 50:`. Una prueba rápida de humo con `$25` pasa, pero cada cliente que pide exactamente `$50` recibe el nivel equivocado. La partición de equivalencia agrupa los rangos de manera sistemática y el análisis de valores límite apunta directamente a los bordes donde se esconden los errores por desplazamiento en uno (off-by-one).
:::

## Fundamentos de la partición de equivalencia (FL-4.2.1)

La **partición de equivalencia (EP)** divide los datos en subconjuntos llamados **particiones de equivalencia** con base en la expectativa de que el objeto de prueba trate a todos los miembros de una partición de la misma manera. Si probar un valor representativo expone un defecto, cualquier otro valor de la misma partición debería exponer ese mismo defecto. Probar un valor por partición proporciona por lo tanto una cobertura amplia con mínima duplicación.

Las particiones pueden describir casi cualquier elemento de datos: entradas de usuario, salidas, parámetros de configuración, estados internos, intervalos de tiempo o campos de API. Pueden ser:

- **Continuas o discretas** (rangos de temperatura frente a cantidades enteras)
- **Ordenadas o no ordenadas** (edades numéricas frente a códigos de método de pago como `CARD`, `BANK`, `CASH`)
- **Finitas o infinitas** (códigos de estado HTTP válidos frente a todos los enteros mayores que `100`)

Dos reglas matemáticas rigen una partición válida: las particiones deben ser **no vacías** y **nunca superponerse**. Cada valor del dominio pertenece exactamente a una partición.

### Particiones válidas frente a inválidas

- **Particiones válidas**: contienen valores que la especificación espera que el software acepte y procese con normalidad.
- **Particiones inválidas**: contienen valores que deben rechazarse, ignorarse o manejarse mediante rutas de error (o valores sin procesamiento definido en la especificación). Los equipos deben acordar explícitamente cómo definen qué es válido e inválido en cada funcionalidad, porque una organización puede tratar el cero como inválido para un campo de cantidad mientras otra lo trata como una acción válida para vaciar el carrito.

### Ejemplo práctico de EP: cantidad entera de pedido (1 a 100)

Supón que una API de almacén acepta un entero `quantity` entre `1` y `100` inclusive. Los pedidos de `1` a `10` pagan envío estándar, los pedidos de `11` a `100` reciben envío por volumen y los valores fuera de `1..100` se rechazan.

| ID de partición | Rango / valores | Validez | Comportamiento esperado | Valor representativo de ejemplo |
|---|---|---|---|---|
| **P1** | `< 1` (p. ej., `0`, `-5`) | Inválida | Devolver `400 Bad Request` | `0` |
| **P2** | `1` a `10` | Válida | Aceptar con envío estándar | `5` |
| **P3** | `11` a `100` | Válida | Aceptar con envío por volumen | `42` |
| **P4** | `> 100` (p. ej., `101`, `500`) | Inválida | Devolver `400 Bad Request` | `150` |

Observa que debes mantener las **particiones inválidas separadas** en lugar de agrupar `< 1` y `> 100` en una sola clase inválida genérica. Probar únicamente `0` nunca confirmaría que exista la validación de rechazo del límite superior.

### Medición de la cobertura de EP y la cobertura de cada elección (Each Choice)

En EP, cada partición identificada (tanto válida como inválida) es un **elemento de cobertura**:

```text
Cobertura EP (%) = (Número de particiones ejercitadas / Número total de particiones identificadas) * 100
```

Si un conjunto de pruebas ejercita `5` y `42` de la tabla anterior (cubriendo P2 y P3, omitiendo P1 y P4), la cobertura EP es `2 / 4 * 100 = 50%`. Alcanzar el **100% de cobertura EP** requiere ejercitar cada partición válida y cada partición inválida al menos una vez.

Cuando una funcionalidad tiene **múltiples parámetros independientes** (por ejemplo, `quantity` con 4 particiones y `region` con 3 particiones), el criterio combinado más sencillo es la **cobertura de cada elección (Each Choice)**. La cobertura de cada elección requiere que cada partición de cada conjunto de parámetros aparezca en al menos un caso de prueba. En el ejemplo anterior, **4 casos de prueba** bastan para alcanzar el 100% de cobertura de cada elección (repitiendo un valor de región en el cuarto caso) en lugar de todos los `4 * 3 = 12` pares. Each Choice **no** verifica combinaciones de parámetros; utiliza tablas de decisión o enfoques por pares cuando las interacciones conllevan riesgo.

:::predict Un formulario de reserva de boletos acepta un número de pasajeros de 1 a 6 inclusive (enteros) y la clase de asiento `Economy`, `Business` o `First`. ¿Cuántos casos de prueba **como mínimo** logran un 100% de cobertura de cada elección (Each Choice) cubriendo cantidades válidas e inválidas?
El número de pasajeros tiene **3 particiones**: inválida inferior (`< 1`), válida (`1..6`) e inválida superior (`> 6`). La clase de asiento tiene **3 particiones válidas** (más 1 partición inválida si se permiten códigos inválidos). Ignorando una clase inválida, **3 casos de prueba** cubren en paralelo las 3 particiones de pasajeros y las 3 clases de asiento, por ejemplo: `(0, Economy)`, `(3, Business)` y `(8, First)`. Ten en cuenta que en la práctica conviene evitar combinar dos entradas inválidas en un mismo caso de prueba si la primera validación oculta la segunda.
:::

## Análisis de valores límite (FL-4.2.2)

El **análisis de valores límite (BVA)** concentra los datos de prueba en los bordes de las particiones de equivalencia porque los desarrolladores suelen colocar mal los operadores relacionales (`<` en lugar de `<=`, `>` en lugar de `>=`), cometer errores de indexación desplazada en uno u omitir comprobaciones de límite por completo.

BVA se aplica **únicamente a particiones ordenadas** (donde los elementos tienen una secuencia significativa tal que, si dos valores pertenecen a una partición, todo valor entre ellos también pertenece a esa partición). Puedes aplicar BVA en totales numéricos, edades, longitudes de cadena y fechas de calendario, pero **no** en conjuntos no ordenados como códigos de país o colores.

### BVA de 2 valores frente a BVA de 3 valores

CTFL v4.0 define dos variantes de BVA que difieren en qué elementos de cobertura pertenecen a cada límite:

| Aspecto | BVA de 2 valores | BVA de 3 valores |
|---|---|---|
| **Elementos de cobertura por límite** | **2 elementos**: el propio valor límite y su **vecino más cercano** en la partición adyacente | **3 elementos**: el valor límite más **ambos** vecinos inmediatos (uno dentro y otro fuera) |
| **¿Incluye elementos no límite?** | No (cada elemento se ubica exactamente en el borde de una partición) | Sí (incluye un vecino interior junto a cada límite) |
| **Rigor** | Estándar; menor cantidad de pruebas | Mayor; detecta mutaciones relacionales que BVA de 2 valores pasa por alto |
| **Fórmula de cobertura** | `(Elementos de 2 valores ejercitados / Total de elementos de 2 valores) * 100` | `(Elementos de 3 valores ejercitados / Total de elementos de 3 valores) * 100` |

### Cálculo resuelto: rango entero `[10, 50]`

Considera un umbral entero para un código promocional donde los valores `< 10` son inválidos/no elegibles, de `10` a `50` inclusive son elegibles y `> 50` quedan fuera del nivel promocional. El límite mínimo de la partición válida es `10` y el límite máximo es `50`.

Enumeremos cada elemento de cobertura con cuidado:

| Punto límite | Elementos de cobertura BVA de 2 valores | Elementos de cobertura BVA de 3 valores |
|---|---|---|
| Borde inferior (`10`, inválido adyacente `9`) | `9`, `10` | `9`, `10`, `11` |
| Borde superior (`50`, inválido adyacente `51`) | `50`, `51` | `49`, `50`, `51` |
| **Total de elementos únicos de cobertura** | **4 elementos**: `{9, 10, 50, 51}` | **6 elementos**: `{9, 10, 11, 49, 50, 51}` |

Ahora calculemos puntuaciones de cobertura de ejemplo:

- Supón que un conjunto de pruebas ejecuta `{10, 25, 50}`.
  - Bajo **BVA de 2 valores**: los elementos ejercitados son `{10, 50}` (`25` no es un elemento límite). Cobertura = `2 / 4 * 100 = 50%`.
  - Bajo **BVA de 3 valores**: los elementos ejercitados son `{10, 50}` (`25` no es límite ni vecino). Cobertura = `2 / 6 * 100 = 33.3%`.
- Supón que un conjunto de pruebas ejecuta `{9, 10, 50, 51}`.
  - Bajo **BVA de 2 valores**: `4 / 4 * 100 = 100%`.
  - Bajo **BVA de 3 valores**: `4 / 6 * 100 = 66.7%` (faltan `11` y `49`).

### Por qué BVA de 3 valores detecta errores que BVA de 2 valores pasa por alto

Supón que la especificación indica: *"Otorga el cupón cuando `amount <= 10`."*

Ahora supón que un desarrollador codifica accidentalmente: `if amount == 10:` en lugar de `if amount <= 10:`.

- **BVA de 2 valores** elige `10` (límite de `<= 10`) y `11` (vecino más cercano en `> 10`).
  - Entrada `10`: esperado otorgar, real otorgar (PASA).
  - Entrada `11`: esperado rechazar, real rechazar (PASA).
  - El defecto **escapa** por completo.
- **BVA de 3 valores** elige `9`, `10` y `11`.
  - Entrada `9`: esperado otorgar, real **rechazar** (FALLA: defecto detectado de inmediato).

Recuerda este escenario exacto: siempre que un operador incorrecto transforma una prueba de rango en una prueba de igualdad (o la desplaza en dos), BVA de 2 valores puede pasar a ciegas mientras que BVA de 3 valores detecta el vecino interior.

:::warning Vigila la precisión de los datos al calcular vecinos
El "vecino más cercano" depende del **incremento del tipo de datos**. Para dólares enteros, el vecino inferior a `10` es `9`. Para importes monetarios redondeados a dos decimales, el vecino más cercano por debajo de `10.00` es `9.99`, no `9.00`. Verifica siempre el tipo de datos y la precisión de la especificación antes de seleccionar valores límite.
:::

## Laboratorio interactivo de Python: generar conjuntos BVA de 2 y 3 valores

Corrige `bva_2(low, high)` y `bva_3(low, high)` a continuación para que devuelvan las listas exactas de elementos de cobertura de valores límite de 2 y 3 valores para la partición entera cerrada `[10, 50]`. Haz clic en **Run & Check** para probar tu código en el navegador.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Generar elementos de cobertura BVA de 2 y 3 valores",
  "prompt": "Corrige bva_2 y bva_3 para que devuelvan las listas ordenadas de 2 valores [9, 10, 50, 51] y de 3 valores [9, 10, 11, 49, 50, 51] para el rango entero cerrado [10, 50].",
  "trademark": "ISTQB es una marca registrada del International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "hint": "bva_2 devuelve [low-1, low, high, high+1]. bva_3 agrega los vecinos interiores low+1 y high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplaza ambos comentarios TODO y devuelve las listas completas de valores límite."
    }
  ],
  "tests": [
    {
      "name": "Imprime las listas exactas de BVA de 2 y 3 valores",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Tanto el conjunto BVA de 2 valores (4 elementos) como el de 3 valores (6 elementos) coinciden con [10, 50].",
      "failMsg": "Salida esperada:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Calcula los vecinos interiores de forma dinámica",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Usa low+1 y high-1 dentro de bva_3 en lugar de escribir números fijos."
    },
    {
      "name": "Sin lista de salida escrita de forma fija",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Deriva las listas a partir de los parámetros low y high en lugar de usar literales fijos."
    }
  ]
}
```

## Evitar el doble conteo de límites compartidos

Cuando dos particiones enteras **válidas** se tocan directamente (por ejemplo, `P1 = 1..10` y `P2 = 11..20`), sus valores límite se superponen en BVA de 3 valores:

- El límite máximo de `P1` (`10`) genera `{9, 10, 11}` bajo BVA de 3 valores.
- El límite mínimo de `P2` (`11`) genera `{10, 11, 12}` bajo BVA de 3 valores.
- El conjunto **único** de elementos de cobertura en la unión es `{9, 10, 11, 12}` (4 valores únicos, no 6).

Elimina siempre duplicados de los valores límite antes de calcular el denominador de un porcentaje de cobertura BVA, porque cada valor del espacio de entrada cuenta una sola vez como elemento de cobertura distinto.

:::exam-lens Comprobaciones rápidas de cálculo para CTFL v4.0 FL-4.2.1 y FL-4.2.2
- Cuenta **todas** las particiones válidas E inválidas en preguntas de cobertura EP y verifica si los valores indicados en el enunciado caen dentro de la misma partición (los duplicados cuentan una sola vez para la cobertura).
- Verifica **ordenado frente a no ordenado**: si el enunciado ofrece colores, nombres de sistemas operativos o métodos de pago, BVA **no** aplica.
- Para **BVA de 2 valores** frente a **BVA de 3 valores**, comprueba si el enunciado pide explícitamente "2 valores", "3 valores" o describe un defecto `if x == 10` que requiere el vecino interior (`9`).
- Verifica siempre la **precisión** (`1` para enteros, `0.01` para centavos, `0.1` para décimas) antes de calcular valores adyacentes.
:::
