---
id: jse-l-2.3b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.3]
lang: es
title: "Conversión implícita y valores truthy y falsy"
summary: "Cómo JavaScript convierte valores por su cuenta en aritmética, uniones de cadenas, comparaciones y condiciones, y las reglas sobre el signo más frente al menos, la igualdad débil y los valores truthy y falsy."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Addition
    title: "Addition (+) (MDN)"
    checked: 2026-12-06
    expect: ["concatenat"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Equality
    title: "Equality (==) (MDN)"
    checked: 2026-12-06
    expect: ["=="]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Truthy
    title: "Truthy (MDN glossary)"
    checked: 2026-12-06
    expect: ["truthy"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Falsy
    title: "Falsy (MDN glossary)"
    checked: 2026-12-06
    expect: ["falsy", "0n"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de código: total `1015` en factura y `cartCount == '0'`
Dos fallos sutiles aparecen en el mismo sprint. En la página de pago, el total "precio + impuesto" imprime `1015` en vez de `25`. En una solicitud de cambios, un revisor señala `if (cartCount == '0')` como frágil aunque hoy pasen las pruebas. Ambos problemas proceden de la **conversión implícita** (coerción de tipos): JavaScript convierte operandos en silencio para ajustarlos al operador sin lanzar ningún error.
:::

## Cómo funciona la conversión implícita

Cuando un operador o una condición espera un tipo y recibe otro, JavaScript aplica las reglas automáticas de conversión de ECMAScript en lugar de lanzar un error de tipo. Dominar estas reglas le permite leer código existente con precisión y detectar errores ocultos de coerción antes de que lleguen a producción.

```oca-walkthrough
{
  "id": "jse-l-2-3b-coercion-flow",
  "mode": "flow",
  "platform": "Reglas de coerción ECMAScript",
  "title": "Cómo decide JavaScript a qué tipo convertir un operando",
  "caption": "Siga las tres rutas principales de coerción: el signo más binario, el resto de operadores aritméticos y las condiciones booleanas.",
  "trademark": "Diagrama de ejecución ilustrativo. JavaScript es una marca registrada de Oracle Corporation. ECMAScript es un estándar de Ecma International.",
  "nodes": [
    { "id": "op", "role": "Expresión", "label": "Operador / contexto" },
    { "id": "str", "role": "Regla A", "label": "+ con cadena -> concatenar" },
    { "id": "num", "role": "Regla B", "label": "- * / % ** -> ToNumber" },
    { "id": "bool", "role": "Regla C", "label": "if / while / ! -> ToBoolean" }
  ],
  "edges": [
    { "from": "op", "to": "str", "label": "algún lado es texto" },
    { "from": "op", "to": "num", "label": "operador numérico" },
    { "from": "op", "to": "bool", "label": "contexto condicional" }
  ],
  "steps": [
    {
      "label": "1. El + binario favorece la concatenación de texto",
      "note": "Si cualquiera de los operandos de + es una cadena, JavaScript convierte el otro a cadena y concatena de izquierda a derecha.",
      "activeNodes": ["op", "str"],
      "activeEdge": "op->str",
      "states": { "str": "\"10\" + 5 = \"105\"" },
      "badge": "El orden importa: 10 + 5 + \"px\" es \"15px\""
    },
    {
      "label": "2. Los demás operadores aritméticos fuerzan coerción numérica",
      "note": "Resta (-), multiplicación (*), división (/), resto (%) y exponente (**) convierten siempre ambos operandos a número.",
      "activeNodes": ["op", "num"],
      "activeEdge": "op->num",
      "states": { "num": "\"10\" - 5 = 5" },
      "badge": "null pasa a 0; undefined pasa a NaN"
    },
    {
      "label": "3. Las condiciones aplican reglas truthy/falsy",
      "note": "Solo ocho valores son falsy (false, 0, -0, 0n, \"\", null, undefined, NaN). Todo lo demás, incluidos \"0\" y [], es truthy.",
      "activeNodes": ["op", "bool"],
      "activeEdge": "op->bool",
      "states": { "bool": "\"0\" es truthy" },
      "badge": "Compruebe === null o === undefined si 0 es válido"
    }
  ]
}
```

## El operador `+` frente a los demás operadores aritméticos

El operador `+` realiza suma numérica o concatenación de cadenas. Si **cualquiera** de los operandos es una cadena, gana la concatenación y el otro operando se convierte a texto. Como `+` se evalúa de izquierda a derecha, la agrupación cambia por completo el resultado:

```js
console.log("10" + 5);
console.log(10 + 5);
console.log("Total: " + 10 + 5);
console.log(10 + 5 + " units");
console.log(1 + true);
console.log("a" + null);
```

Salida: `105`, `15`, `Total: 105`, `15 units`, `2` y `anull`. En `"Total: " + 10 + 5`, el primer `+` produce `"Total: 10"`, forzando al segundo `+` a concatenar `"5"`. En `10 + 5 + " units"`, los dos números se suman a `15` primero. Cuando ningún operando es cadena, los booleanos se convierten en números (`true` -> `1`, `false` -> `0`).

En cambio, `-`, `*`, `/`, `%` y `**` **siempre** convierten ambos operandos a número:

```js
console.log("10" - 5);
console.log("6" * "7");
console.log("8" / 2);
console.log("abc" * 2);
console.log(true * 5);
console.log(null + 1);
console.log(undefined + 1);
```

Salida: `5`, `42`, `4`, `NaN`, `5`, `1` y `NaN`. Recuerde esta pareja clave: `null` se convierte en `0`, mientras que `undefined` se convierte en `NaN`. Un `+` unario (`+"42"`) convierte un operando a número (`42`), aunque `Number("42")` suele leerse mejor.

## Igualdad débil (`==`) frente a igualdad estricta (`===`)

- La **igualdad débil (`==`)** intenta convertir tipos antes de comparar valores distintos.
- La **igualdad estricta (`===`)** compara tipo y valor sin coerción; tipos distintos siempre devuelven `false`.

```js
console.log(5 == "5");
console.log(5 === "5");
console.log(0 == "");
console.log(0 == "0");
console.log("" == "0");
console.log(null == undefined);
console.log(null == 0);
console.log(NaN == NaN);
```

Salida: `true`, `false`, `true`, `true`, `false`, `true`, `false` y `false`. Observe que `==` ni siquiera es transitiva: `0 == ""` y `0 == "0"` son `true`, pero `"" == "0"` es `false`. Memorice además la regla especial de `null`: `null == undefined` es `true`, y `null` no es débilmente igual a `0`, `""` ni `false`. Use `===` y `!==` por defecto en código de producción.

## Valores truthy y falsy en condiciones

Dentro de `if`, `while`, el ternario `?:` y los operadores lógicos, JavaScript convierte valores a booleanos. Los ocho valores **falsy** exactos son `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`. Todo lo demás es **truthy**:

```js
const values = [0, "0", "", " ", [], {}, null, NaN, "false"];
for (const v of values) {
  console.log(v ? "truthy" : "falsy");
}
```

Salida: `falsy`, `truthy`, `falsy`, `truthy`, `truthy`, `truthy`, `falsy`, `falsy` y `truthy`. Cadenas no vacías como `"0"` y `"false"`, así como arreglos vacíos `[]` y objetos vacíos `{}`, evalúan siempre a truthy.

## Comparaciones relacionales con cadenas frente a números

Los operadores `<`, `>`, `<=` y `>=` comparan de forma numérica salvo cuando **ambos** operandos son cadenas, caso en que comparan lexicográficamente (orden de unidades UTF-16):

```js
console.log(10 > 9);
console.log("10" > "9");
console.log("10" > 9);
console.log("a" < "b");
```

Salida: `true`, `false`, `true` y `true`. `"10" > "9"` es `false` porque `"1"` precede a `"9"` en orden alfabético de caracteres.

| Expresión | Resultado | Regla de coerción |
|---|---|---|
| `"5" + 2` | `"52"` | `+` concatena cuando algún lado es texto |
| `"5"-2` | `3` | `-` convierte ambos lados a número |
| `"5" * "2"` | `10` | `*` convierte ambos lados a número |
| `5 == "5"` | `true` | `==` convierte tipos antes de comparar |
| `5 === "5"` | `false` | `===` rechaza tipos distintos |
| `null == undefined` | `true` | Regla especial de igualdad débil |
| `[] ? "yes" : "no"` | `"yes"` | Un arreglo vacío es truthy |

:::predict Prediga la salida: `console.log(1 + 2 + "3", "3" + 2 + 1, "10"-"4" + 1);`
Imprime `33 321 7`. La evaluación va de izquierda a derecha: `1 + 2` es `3` y luego `"33"`; `"3" + 2` es `"32"` y luego `"321"`; `"10"-"4"` es `6` numérico y `+ 1` da `7`.
:::

## Recorrido práctico: corregir los tres errores de coerción

Primero, Tomas corrige el subtotal `1015` convirtiendo explícitamente el texto antes de sumar el impuesto:

```js
const price = "10";
const tax = 15;
console.log(price + tax);
console.log(Number(price) + tax);
console.log(+price + tax);
```

Salida: `1015`, `25` y `25`.

Segundo, sustituye la igualdad débil por igualdad estricta en el contador del carrito:

```js
const cartCount = 0;
console.log(cartCount == "0");
console.log(cartCount == "");
console.log(cartCount === 0);
console.log(!cartCount);
```

Salida: `true`, `true`, `true` y `true`. Las dos primeras solo aciertan por coerción accidental; `cartCount === 0` expresa la intención exacta.

Tercero, corrige un error de búsqueda donde `if (value)` trataba erróneamente el número `0` como valor ausente:

```js
function describe(value) {
  if (value === undefined || value === null) {
    return "missing";
  }
  return "got " + value;
}
console.log(describe(0));
console.log(describe(undefined));
```

Salida: `got 0` y `missing`.

### Auditoría del repositorio para errores silenciosos de coerción

Al revisar módulos antiguos de reservas, Tomas aplica una lista rápida de cuatro puntos:

1. **Buscar `==` y `!=`.** Salvo comprobaciones intencionadas `value == null`, sustituya igualdad débil por `===` o `!==`.
2. **Revisar cada `+` que mezcle variables.** Si algún valor procede de un formulario, URL o `prompt()`, conviértalo con `Number()` antes de sumar y use plantillas literales para formatear texto.
3. **Comprobar `if (value)` en números y cadenas.** Si `0`, `0n` o `""` son válidos, compare explícitamente contra `null` y `undefined`.
4. **Verificar comparaciones numéricas.** Confirme que ambos operandos de `<`, `>`, `<=` y `>=` sean números reales antes de comparar o ordenar.


### Revisión de incidencia: normalizar los valores del formulario en el límite

En la revisión de la compra, el contrato de la API indica que `quantity` debe ser un entero no negativo, pero el formulario del navegador entrega texto. No deje que cada llamada decida si `+` significa suma o concatenación. Valide una sola vez en el límite y devuelva un número o un rechazo claro:

```js
function parseQuantity(raw) {
  if (typeof raw !== "string" || raw.trim() === "") return null;
  const quantity = Number(raw);
  if (!Number.isInteger(quantity) || quantity < 0) return null;
  return quantity;
}
for (const raw of ["0", " 3 ", "3items", "", "-1"]) {
  const quantity = parseQuantity(raw);
  console.log(raw, quantity, quantity === null ? "reject" : "accept");
}
```

Los casos aceptados son `"0"` y `" 3 "`; ambos se convierten en números, por lo que sumar una tarifa o comparar existencias produce resultados numéricos. `"3items"` se convierte en `NaN`, la cadena vacía se convertiría en `0` si llegara a `Number()` sin la comprobación previa, y `"-1"` incumple la regla del negocio. La primera condición conserva el significado de una entrada vacía, mientras que las comprobaciones de entero y rango aplican el contrato. Una condición truthy como `if (!quantity)` rechazaría por error la cantidad válida cero.

La persona revisora puede seguir tres pasos: identificar el tipo de entrada, identificar la conversión que aplica el operador y decidir si el valor convertido cumple la regla del negocio. Para mostrar texto, use una plantilla después de calcular el total numérico: `` `Total: ${quantity * unitPrice}` ``. Para hacer operaciones, use `Number()` en el límite y mantenga variables internas numéricas. Para valores opcionales, distinga la ausencia (`null` o `undefined`) de valores válidos como `0` y `""`. El resumen de JavaScript de MDN repasa estas conversiones; aun así, la incidencia debe probar los casos exactos que la función acepta y rechaza.

:::warning Trampas de coerción implícita
- **Cadenas `+` de izquierda a derecha.** `"Total: " + 10 + 5` evalúa a `"Total: 105"`. Use paréntesis o convierta antes de concatenar.
- **Suponer que `if (x)` comprueba si `x` está definido.** Rechaza valores válidos `0` y `""`. Compare explícitamente contra `null` y `undefined`.
- **Confiar en `==`.** Las peculiaridades no transitivas (`0 == ""` y `0 == "0"`, pero `"" != "0"`) ocultan errores. Use `===`.
- **Comparar números como texto con `<` o `>`.** `"10" > "9"` es `false` porque ambos lados son cadenas.
:::

:::exam-lens Qué evalúa JSE-2.3 (conversión implícita)
Espere preguntas de trazado mezclando cadenas, números, booleanos, `null` y `undefined` con `+`, `-`, `*`, `==`, `===` y `<`/`>`. Memorice los ocho valores falsy y recuerde que `null + 1` es `1` mientras que `undefined + 1` es `NaN`.
:::

## Repaso rápido

- `+` concatena de izquierda a derecha si algún operando es cadena; `-`, `*`, `/`, `%` y `**` siempre convierten a número.
- En coerción numérica: `true` -> `1`, `false` -> `0`, `null` -> `0`, `undefined` -> `NaN`.
- `==` convierte tipos; `===` no. Prefiera `===`.
- Existen ocho valores falsy: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`.
- Dos cadenas se comparan alfabéticamente por código de carácter, no numéricamente.
