---
id: jse-l-2.2b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: es
title: "Booleanos, null, undefined y typeof"
summary: "Los primitivos restantes: los valores booleanos, null como valor vacío intencionado, undefined como ausencia de valor, y el operador typeof, incluida su célebre respuesta para null."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/typeof
    title: "typeof (MDN)"
    checked: 2026-12-23
    expect: ["typeof", "undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/undefined
    title: "undefined (MDN)"
    checked: 2026-12-23
    expect: ["undefined"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/null
    title: "null (MDN)"
    checked: 2026-12-23
    expect: ["null"]
  - url: https://developer.mozilla.org/en-US/docs/Glossary/Primitive
    title: "Primitive (MDN glossary)"
    checked: 2026-12-23
    expect: ["primitive", "BigInt"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/JSON/stringify
    title: "JSON.stringify() (MDN)"
    checked: 2026-12-23
    expect: ["undefined", "omitted"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: facturas que imprimen literalmente "undefined"
El sitio de reservas incluye un campo opcional de nombre de empresa al pagar. Algunos pedidos llegan desde la API con `null`, otros omiten el campo (`undefined`) y otros traen una cadena vacía `""`. Tres clientes reciben facturas en PDF con el texto literal `Company: undefined`. Tomas abre la incidencia para corregir la plantilla y aclarar cómo distingue JavaScript entre `boolean`, `null`, `undefined` y cadenas vacías mediante `typeof`.
:::

## Los tipos primitivos en JavaScript

Un **primitivo** es un valor que no es un objeto y no puede mutarse en el sitio. El glosario de MDN enumera siete tipos de datos primitivos en JavaScript: `string`, `number`, `bigint`, `boolean`, `undefined`, `symbol` y `null`. El temario JSE-40-01 se centra en seis de ellos: `boolean`, `number`, `bigint`, `string`, `null` y `undefined`. A diferencia de los objetos y arreglos, los primitivos son inmutables: reasignar una variable reemplaza el valor guardado en ese enlace en vez de alterar el primitivo original.

## Los booleanos representan verdad lógica

El tipo **`boolean`** tiene exactamente dos valores: `true` y `false`, escritos en minúsculas y sin comillas. Los operadores de comparación devuelven booleanos, y las ramas condicionales (`if`, `while`, `for`) dependen de ellos.

```js
const stock = 0;
const isAvailable = stock > 0;
console.log(isAvailable);
console.log(typeof isAvailable);
console.log("false" === false);
```

Salida: `false`, `boolean` y `false`. No confunda la cadena `"false"` con el booleano `false`. Cualquier cadena no vacía evalúa a `true` dentro de una condición `if`, lo cual provoca errores sutiles cuando las API o cadenas de consulta envían `"false"` como texto en vez de un booleano real.

Recuerde también que JavaScript distingue mayúsculas y minúsculas. Escribir `True` o `False` con mayúscula inicial lanza un `ReferenceError` salvo que haya declarado variables con esos nombres.

## Valores ausentes: `undefined` frente a `null`

Quienes empiezan suelen tratar `undefined` y `null` como sinónimos, pero señalan situaciones distintas.

### Cuatro fuentes comunes de `undefined`

`undefined` indica que un valor no se ha asignado o no existe. El motor lo produce automáticamente en cuatro casos cotidianos:

1. Una variable `let` o `var` declarada sin inicializador vale `undefined`.
2. Leer una propiedad de objeto o índice de arreglo que no existe devuelve `undefined`.
3. Una función que termina sin ejecutar `return` devuelve `undefined`.
4. Un parámetro de función omitido por quien llama recibe `undefined`.

```js
let company;
const order = { id: 7 };
function logIt() {}
console.log(company);
console.log(order.company);
console.log(logIt());
```

Las tres líneas imprimen `undefined`. Eso explica la factura defectuosa: `order.company` faltaba en esos pedidos y la concatenación convirtió `undefined` directamente en el texto `"undefined"`.

### Ausencia intencionada con `null`

`null` es un valor primitivo que un desarrollador asigna **explícitamente** para expresar "aquí no hay valor de forma intencionada". JavaScript nunca asigna `null` automáticamente a una propiedad faltante. Un asistente de búsqueda puede devolver `null` cuando no encuentra coincidencias, o un formulario puede guardar `null` cuando el usuario borra un campo opcional.

```js
let selectedSeat = null;
console.log(selectedSeat);
console.log(typeof selectedSeat);
```

Salida: `null` y después `object`. Esa segunda línea es una de las peculiaridades históricas más famosas desde la primera versión del lenguaje: `typeof null` evalúa a `"object"`, aunque `null` es un primitivo y no un objeto.

## Inspeccionar tipos con `typeof`

El operador `typeof` devuelve una cadena en minúsculas que describe el tipo de su operando. Puede escribir `typeof value` o `typeof(value)`.

| Valor | Resultado de `typeof` | Cómo comprobar con seguridad |
|---|---|---|
| `42`, `NaN`, `Infinity` | `"number"` | `typeof v === "number"` (más `Number.isNaN(v)` para `NaN`) |
| `42n` | `"bigint"` | `typeof v === "bigint"` |
| `"text"`, `""` | `"string"` | `typeof v === "string"` |
| `true`, `false` | `"boolean"` | `typeof v === "boolean"` |
| `undefined` | `"undefined"` | `v === undefined` |
| `null` | `"object"` | `v === null` |
| `[1, 2]` | `"object"` | `Array.isArray(v)` |
| `{ a: 1 }` | `"object"` | `typeof v === "object" && v !== null && !Array.isArray(v)` |
| `function () {}` | `"function"` | `typeof v === "function"` |

Como `typeof` devuelve `"object"` para objetos planos, arreglos y `null`, combine siempre `typeof` con comprobaciones directas `=== null` y `Array.isArray()` al distinguir esos tres tipos de valores.

### Comparación entre `undefined`, `null` y `""`

| Valor | Significado | Origen típico | Igualdad estricta | En una condición booleana |
|---|---|---|---|---|
| `undefined` | Nunca asignado o ausente | Motor JavaScript | Igual solo a `undefined` | Falsy |
| `null` | Vacío de forma intencionada | Desarrollador o API | Igual solo a `null` | Falsy |
| `""` | Texto de cero caracteres | Entrada de usuario o valor inicial | Igual solo a `""` | Falsy |

Los tres valores son distintos bajo `===`. Bajo igualdad débil (`==`), `null == undefined` es `true`, y ninguno es igual a `""`, `0` ni `false`. Muchos proyectos usan `value == null` específicamente para abarcar `null` y `undefined` en una expresión, mientras que guías más estrictas prefieren `value === undefined || value === null` por claridad.

:::predict Prediga la salida: ¿qué imprime `console.log(typeof null, typeof [], undefined === null, undefined == null)`?
Imprime `object object false true`. Tanto `null` como los arreglos informan `"object"` con `typeof`; `undefined` y `null` son tipos distintos bajo igualdad estricta (`===`), pero débilmente iguales bajo `==`.
:::

## Recorrido práctico: corregir la plantilla de factura

Este es el código original que imprimía `"Company: undefined"`:

```js
const order = { id: 7, name: "Ada" };
console.log("Company: " + order.company);
```

Tomas lo reemplaza por una función auxiliar que maneja valores ausentes (`undefined`), borrados explícitamente (`null`) y vacíos (`""`) de forma uniforme:

```js
function companyLine(order) {
  if (order.company === undefined || order.company === null || order.company === "") {
    return "Company: not given";
  }
  return "Company: " + order.company;
}
console.log(companyLine({ id: 7 }));
console.log(companyLine({ id: 8, company: null }));
console.log(companyLine({ id: 9, company: "" }));
console.log(companyLine({ id: 10, company: "Acme" }));
```

Salida: `Company: not given` tres veces, seguido de `Company: Acme`.

Para auditar qué envía realmente el formulario en campos opcionales, Tomas ejecuta un bucle rápido de inspección con `typeof`:

```js
const fields = [undefined, null, "", 0, false, "false"];
for (const value of fields) {
  console.log(typeof value);
}
```

Salida: `undefined`, `object`, `string`, `number`, `boolean` y `string`. El resultado confirma que `null` informa `"object"`, que `""` es cadena y que `"false"` llega como texto en lugar de booleano.

En una nota de revisión para el equipo, Tomas recomienda una convención única: dejar `undefined` para valores que el motor no ha inicializado o claves omitidas en JSON, asignar `null` solo cuando el código borre un campo deliberadamente o devuelva "sin resultados", y normalizar entradas de texto opcionales con comprobaciones explícitas de cadena vacía antes de generar documentos al cliente.

### Conservar el significado de los campos opcionales en JSON

La incidencia de facturación requiere una comprobación más en el límite de la API. Una clave ausente y una clave presente cuyo valor es `null` pueden significar cosas distintas para el negocio. La primera puede indicar que un cliente antiguo no envió el campo. La segunda puede indicar que el usuario borró intencionadamente el nombre de la empresa. La cadena vacía es otro caso: el cliente envió texto, pero no contiene caracteres. No agrupe los tres estados con una prueba de veracidad si el equipo de soporte necesita saber si el valor se omitió o se borró.

JSON añade una regla de serialización que afecta este diagnóstico. Cuando `JSON.stringify()` encuentra una propiedad de objeto cuyo valor es `undefined`, omite la propiedad. Una propiedad con valor `null` sí aparece, y un booleano `false` conserva su tipo. El siguiente ejemplo muestra lo que recibe realmente el servicio.

```js
const draft = {
  company: undefined,
  clearedCompany: null,
  subscribed: false,
  nickname: "",
};
console.log(JSON.stringify(draft));
```

La salida es `{"clearedCompany":null,"subscribed":false,"nickname":""}`. No hay una clave `company` en ese texto JSON. Después de analizarlo, un programa ve una propiedad ausente, no una propiedad cuyo valor sea `undefined`. Por eso, un registro de la solicitud no demuestra por sí solo qué escribió el usuario. El cliente debe respetar el contrato y el servidor debe validar la forma analizada antes de crear la factura.

Para este endpoint, el equipo documenta tres estados de presentación: si no existe la clave `company`, significa «no proporcionado»; `null` significa «borrado»; y `""` significa «en blanco». Una cadena no vacía se muestra después de recortarla. `subscribed` debe ser un booleano JSON, no texto como `"false"`; `Boolean("false")` es `true` porque toda cadena no vacía es verdadera. Una comparación estricta como `payload.subscribed === true` solo acepta el booleano esperado. No corrige una entrada mal formada, pero evita que la forma textual conceda acceso o active una notificación por accidente.

Esta distinción es útil cuando una API usa actualizaciones de tipo PATCH. Un cliente puede omitir un campo para conservar el valor guardado, enviar `null` para borrarlo o enviar una cadena para sustituirlo. El contrato de la API define esos significados, pero el código JavaScript debe conservar las diferencias hasta aplicar el contrato. Las pruebas deben incluir una propiedad omitida, `null` explícito, una cadena vacía, `false` y texto normal. Probar solo el caso esperado oculta precisamente los casos que produjeron la línea literal `undefined` en la factura.

:::warning Errores comunes al comprobar tipos
- **Comprobar `typeof x === "null"`.** Esa condición es siempre `false` porque `typeof null` devuelve `"object"`. Use `x === null`.
- **Comprobar `typeof x === "array"`.** Siempre `false`. Use `Array.isArray(x)`.
- **Guardar booleanos como cadenas con comillas.** `"false"` es truthy en un `if`. Convierta o valide los booleanos de forma estricta.
- **Concatenar propiedades opcionales directamente.** `"Company: " + order.company` imprime `"Company: undefined"` si falta la clave.
- **Asignar `undefined` manualmente.** Prefiera `null` para expresar vacío intencionado y conserve `undefined` para "aún no definido".
:::

:::exam-lens Qué evalúa JSE-2.2 (booleanos, null, undefined y typeof)
Espere preguntas sobre la cadena exacta devuelta por `typeof` para cada primitivo (en especial `typeof null === "object"`, `typeof [] === "object"` y `typeof fn === "function"`), las cuatro situaciones que producen `undefined`, en qué difiere `null` de `undefined`, y cómo comprobar `null` y arreglos de forma segura.
:::

## Repaso rápido

- `boolean` tiene dos literales en minúsculas: `true` y `false`. La cadena `"false"` es truthy.
- `undefined` significa que falta un valor o no se inicializó; `null` se asigna a propósito para indicar vacío.
- `typeof null` devuelve `"object"` por una peculiaridad histórica; compruebe con `value === null`.
- `typeof []` también devuelve `"object"`; compruebe arreglos con `Array.isArray(value)`.
- `typeof` sobre un identificador no declarado devuelve `"undefined"` sin lanzar error.
