---
id: jse-l-2.2
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: es
title: "Números, BigInt y cadenas"
summary: "El tipo number (dobles IEEE 754, NaN, Infinity, enteros seguros), el tipo BigInt para enteros muy grandes, y las cadenas: comillas, plantillas literales, length, indexado e inmutabilidad."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number
    title: "Number (MDN)"
    checked: 2026-12-23
    expect: ["IEEE 754", "MAX_SAFE_INTEGER", "Infinity"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/BigInt
    title: "BigInt (MDN)"
    checked: 2026-12-23
    expect: ["BigInt", "Number.MAX_SAFE_INTEGER"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
    title: "String (MDN)"
    checked: 2026-12-23
    expect: ["UTF-16", "length"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Template_literals
    title: "Template literals (MDN)"
    checked: 2026-12-23
    expect: ["template literal"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/stringify
    title: "JSON.stringify() (MDN)"
    checked: 2026-12-23
    expect: ["Attempting to serialize BigInt values will throw"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres incidencias: precios en punto flotante, ID de pedido repetidos y formato de correo
Tres reportes distintos llegan la misma mañana. Primero, un cliente indica: "La pantalla de pago mostró un total de `0.30000000000000004` euros". Segundo, el servicio de números de pedido empieza a repetir el mismo identificador al superar `9007199254740992`. Tercero, el generador de correos de confirmación tiene una cadena frágil de concatenaciones con `+` a la que le faltan espacios. Resolver los tres requiere entender cómo JavaScript representa `number`, `BigInt` y `string`.
:::

## El tipo `number` y la precisión IEEE 754

JavaScript tiene un único tipo numérico estándar para enteros y decimales: un valor de **punto flotante de doble precisión IEEE 754 de 64 bits**. Los literales incluyen `42`, `3.14`, `-7` y notación científica como `2e3` (`2000`).

Como el formato binario no puede representar exactamente ciertas fracciones en base 10 (como `0.1` y `0.2`), aparecen pequeños artefactos de redondeo en la aritmética:

```js
console.log(0.1 + 0.2);
console.log(0.1 + 0.2 === 0.3);
console.log((0.1 + 0.2).toFixed(2));
```

Salida: `0.30000000000000004`, `false` y `0.30`. Observe que `toFixed(2)` devuelve una **cadena**, no un número, por lo que sirve para mostrar resultados. Para cálculos monetarios, guarde unidades enteras mínimas (como céntimos enteros) y convierta a decimales solo al renderizar la salida.

### Valores numéricos especiales: `Infinity` y `NaN`

Tres valores especiales pertenecen al tipo `number`:

- `Infinity` y `-Infinity` resultan de dividir un número distinto de cero entre `0` o superar la magnitud máxima representable.
- `NaN` ("Not a Number") indica un resultado numérico inválido como `0 / 0` o `Number("hello")`. De manera crucial, `typeof NaN` es `"number"`, y `NaN` nunca es igual a sí mismo bajo `===`.

```js
console.log(1 / 0);
console.log(0 / 0);
console.log(typeof NaN);
console.log(NaN === NaN);
console.log(Number.isNaN(NaN));
```

Salida: `Infinity`, `NaN`, `number`, `false` y `true`. Compruebe siempre `NaN` usando `Number.isNaN(value)`.

### Enteros seguros y `Number.MAX_SAFE_INTEGER`

Los dobles IEEE 754 representan enteros con exactitud solo hasta `Number.MAX_SAFE_INTEGER` (`9007199254740991`, igual a $2^{53}-1$). Más allá de ese límite, enteros distintos se redondean a la misma representación binaria:

```js
console.log(Number.MAX_SAFE_INTEGER);
console.log(9007199254740992 === 9007199254740993);
```

Salida: `9007199254740991` y después `true`. Dos identificadores de pedido diferentes colisionaron en silencio.

## Enteros de precisión arbitraria con `BigInt`

El primitivo **`BigInt`** almacena enteros de precisión arbitraria. Se crea añadiendo `n` al final de un literal entero o llamando a `BigInt()`:

```js
const big = 9007199254740993n;
console.log(big + 2n);
console.log(typeof big);
```

Salida: `9007199254740995n` y `bigint`. Recuerde dos reglas estrictas:

1. No puede mezclar `BigInt` y `number` en aritmética (`1n + 1` lanza un `TypeError`). Convierta explícitamente antes de combinarlos.
2. La división entre `BigInt` trunca hacia cero sin parte fraccionaria (`5n / 2n` evalúa a `2n`).

## Cadenas y plantillas literales

Una **cadena (string)** representa texto como una secuencia inmutable de unidades de código UTF-16. Puede delimitar literales de cadena con comillas simples (`'...'`), comillas dobles (`"..."`) o acentos graves (`` `...` ``). Las comillas simples y dobles se comportan igual.

```js
const first = 'Ada';
const last = "Lovelace";
console.log(first.length);
console.log(first[0]);
console.log(first + " " + last);
console.log(last.toUpperCase());
```

Salida: `3`, `A`, `Ada Lovelace` y `LOVELACE`. Los índices empiezan en `0`. Como las cadenas son **inmutables**, métodos como `toUpperCase()` o `trim()` siempre devuelven una nueva cadena sin alterar la original. Asignar `first[0] = "E"` falla en silencio en modo no estricto (o lanza error en modo estricto).

Use secuencias de escape con barra invertida para incluir caracteres especiales dentro de cadenas entrecomilladas: `\"` para comilla doble, `\n` para salto de línea y `\\` para una barra invertida literal.

### Plantillas literales

Una **plantilla literal (template literal)** usa acentos graves, admite saltos de línea directamente e interpola cualquier expresión JavaScript dentro de `${...}`:

```js
const name = "Ada";
const total = 12.5 * 2;
console.log(`Hello ${name}, your total is ${total} euros.`);
```

Salida: `Hello Ada, your total is 25 euros.` Las plantillas literales eliminan cadenas frágiles de concatenación con `+` y errores de espaciado.

| Tipo primitivo | Literales de ejemplo | `typeof` | Restricción clave |
|---|---|---|---|
| `number` | `42`, `3.14`, `NaN`, `Infinity` | `"number"` | Doble IEEE 754; enteros exactos hasta `MAX_SAFE_INTEGER` |
| `bigint` | `42n`, `9007199254740993n` | `"bigint"` | No se mezcla directo con `number`; división truncada |
| `string` | `"hi"`, `'hi'`, `` `hi` `` | `"string"` | Unidades UTF-16 inmutables; indexado desde cero |

:::predict Prediga la salida: ¿a qué evalúa `typeof (10 / 0)` y qué ocurre al ejecutar `10n + 1`?
`typeof (10 / 0)` evalúa a `"number"` porque `Infinity` es un valor del tipo `number`. Ejecutar `10n + 1` lanza un `TypeError` porque JavaScript prohíbe mezclar `BigInt` y `number` en operaciones aritméticas.
:::

## Recorrido práctico: resolver las tres incidencias

Primero, Tomas cambia los cálculos de pago a céntimos enteros y aplica formato solo al mostrar:

```js
const itemOneCents = 10;
const itemTwoCents = 20;
const totalCents = itemOneCents + itemTwoCents;
const euros = (totalCents / 100).toFixed(2);
console.log(`Total: ${euros} EUR`);
```

Salida: `Total: 0.30 EUR`.

Segundo, confirma que el identificador del pedido supera la precisión entera segura y mueve esa aritmética a `BigInt`:

```js
const orderId = 9007199254740993n;
const next = orderId + 1n;
console.log(next);
console.log(Number.isSafeInteger(9007199254740993));
```

Salida: `9007199254740994n` y `false`.

Tercero, limpia el nombre del cliente y construye el mensaje de confirmación con una plantilla literal:

```js
const customer = "  ada lovelace ";
const clean = customer.trim();
const label = clean[0].toUpperCase() + clean.slice(1);
console.log(`Dear ${label}, your order is confirmed.`);
console.log(label.length);
```

Salida: `Dear Ada lovelace, your order is confirmed.` y `12`. Como las cadenas son inmutables, cada paso captura la cadena devuelta (`clean`, `label`) en vez de esperar que `trim()` o `toUpperCase()` muten `customer` en el sitio.

### Comprobaciones prácticas al leer entradas numéricas y de texto

En servicios reales de producción, números y cadenas chocan constantemente en los límites del sistema: parámetros de consulta, exportaciones CSV, formularios y cargas JSON. Tres hábitos defensivos evitan la mayoría de los fallos de datos:

- Verifique `Number.isSafeInteger(id)` antes de operar con identificadores numéricos o secuencias de factura. Si una API envía enteros de 64 bits, almacénelos como cadenas o `BigInt`.
- Recuerde que `toFixed(n)` devuelve un `string`, no un `number` redondeado. Realice sumas, descuentos e impuestos en céntimos enteros antes de llamar a `toFixed(2)`.
- Nunca descarte el valor devuelto por `trim()`, `slice()`, `toLowerCase()` o `toUpperCase()`. Debido a la inmutabilidad, llamar a `customer.trim();` sin asignar el resultado no tiene efecto útil.
- Prefiera plantillas literales al ensamblar mensajes con variables y puntuación.

### Conservar los valores numéricos al cruzar límites de API

La página de pago es solo uno de los límites. Un identificador de pedido puede pasar de un controlador de base de datos a JavaScript, luego a JSON y a otro servicio. Si el identificador se analiza como `number` y supera el límite de enteros seguros, puede cambiar antes de que la aplicación lo compare o lo muestre. Convertir después ese valor redondeado a `BigInt` no recupera los dígitos perdidos. Mantenga los identificadores grandes como cadenas decimales en JSON y convierta la cadena a `BigInt` solo en el código que necesite aritmética entera exacta.

`BigInt` también necesita un formato de transporte explícito. `JSON.stringify()` estándar lanza un `TypeError` cuando encuentra un `BigInt`; no lo convierte silenciosamente en una cadena. Este ejemplo captura el fallo de serialización y muestra un campo de cadena que una API asociada puede conservar exactamente.

```js
const orderId = 9007199254740993n;
try {
  console.log(JSON.stringify({ orderId }));
} catch (error) {
  console.log(error.name);
}

const wireBody = JSON.stringify({ orderId: orderId.toString() });
console.log(wireBody);
const received = JSON.parse(wireBody);
console.log(BigInt(received.orderId) + 1n);
```

La salida es `TypeError`, `{"orderId":"9007199254740993"}` y `9007199254740994n`. La conversión es segura aquí porque el contrato de la API define el identificador como una cadena. Quien consuma el dato debe respetar el mismo contrato y no analizar primero ese campo como `number`.

La precisión y la presentación son decisiones distintas. Para dinero, conserve céntimos enteros durante el cálculo y redondee o dé formato solo en la interfaz. Para una cantidad recibida de un formulario, valide el tipo y el intervalo originales antes de convertirla. `Number("12x")` produce `NaN`; `Number.isNaN()` detecta ese resultado sin convertir otros valores. `Infinity` sigue siendo un `number`, así que use una comprobación de número finito cuando la regla de negocio exija una cantidad acotada. Estas comprobaciones convierten una carga no válida de una API asociada en un error de validación útil, en vez de un cero engañoso o un total de factura imposible de reproducir.

El texto tiene un detalle parecido en el límite. Los índices y `length` de las cadenas de JavaScript cuentan unidades de código UTF-16. Un símbolo visible fuera del plano multilingüe básico puede usar dos unidades, por lo que la longitud de una etiqueta de un símbolo puede ser dos. Use `.length` cuando el requisito sea un límite de unidades de código JavaScript. Si el formulario solicita caracteres percibidos por una persona, la regla del producto debe especificar cómo contar puntos de código Unicode o grupos de grafemas, sin suponer que `.length` cuenta lo que ve el usuario.

:::warning Errores comunes con números y cadenas
- **Comparar totales decimales con `===`.** `0.1 + 0.2 === 0.3` evalúa a `false`. Use céntimos enteros para dinero.
- **Olvidar que `toFixed()` devuelve una cadena.** Sumar `"0.30" + 1` concatena `"0.301"` en vez de sumar números.
- **Probar `value === NaN`.** Siempre evalúa a `false`; use `Number.isNaN(value)`.
- **Mezclar `BigInt` y `number`.** Convierta explícitamente antes de operar para evitar `TypeError`.
- **Ignorar la inmutabilidad de las cadenas.** Descartar el retorno de `trim()` o `toUpperCase()` deja sin cambios la variable original.
:::

:::exam-lens Qué evalúa JSE-2.2 (números, BigInt y cadenas)
Espere preguntas sobre precisión IEEE 754 (`0.1 + 0.2`), `typeof NaN` devolviendo `"number"`, `NaN === NaN` devolviendo `false`, sufijo `n` de `BigInt` y `TypeError` al mezclar tipos, `Number.MAX_SAFE_INTEGER`, inmutabilidad de cadenas, indexado desde cero, `length` e interpolación `${...}` en plantillas literales.
:::

## Repaso rápido

- `number` usa dobles IEEE 754 de 64 bits, así que algunos decimales arrastran pequeños errores y los enteros seguros llegan hasta `Number.MAX_SAFE_INTEGER`.
- `Infinity` surge al dividir números no nulos entre `0`; `NaN` indica una operación numérica inválida y se verifica con `Number.isNaN()`.
- `BigInt` maneja enteros arbitrariamente grandes con exactitud, pero no puede mezclarse directo con `number`.
- Las cadenas son secuencias UTF-16 inmutables; use plantillas literales (`` `...${expr}...` ``) para una interpolación limpia.
