---
id: jse-l-2.2c
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-2.2]
lang: es
title: "Arreglos"
summary: "Creación de arreglos, lectura y escritura de elementos por índice, length, push, pop, includes y slice, y por qué los arreglos son objetos que cambian en el mismo sitio."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
    title: "Array (MDN)"
    checked: 2026-12-06
    expect: ["zero-indexed", "length", "push"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/push
    title: "Array.prototype.push() (MDN)"
    checked: 2026-12-06
    expect: ["new length"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/pop
    title: "Array.prototype.pop() (MDN)"
    checked: 2026-12-06
    expect: ["pop"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/slice
    title: "Array.prototype.slice() (MDN)"
    checked: 2026-12-06
    expect: ["slice"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/includes
    title: "Array.prototype.includes() (MDN)"
    checked: 2026-12-06
    expect: ["includes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tarea: operaciones del carrito de compras sin mutar vistas previas
El sitio de reservas necesita un carrito de compras respaldado por un arreglo. Tomas debe mostrar el número de artículos, agregar nuevos elementos, quitar el último añadido, comprobar si un código de cupón ya está presente y generar una vista previa de dos artículos sin alterar el carrito real. En la revisión de código, su líder señala un fallo sutil: asignar `const preview = cart;` provocó que editar la vista previa mutara también el carrito activo.
:::

## Crear arreglos e indexado desde cero

Un **arreglo (array)** es una lista ordenada de valores encerrada entre corchetes (`[...]`). Sus elementos pueden ser de cualquier tipo, incluidos tipos mezclados o arreglos anidados:

```js
const cart = ["pen", "notebook", "stapler"];
const mixed = [1, "two", true, null];
const empty = [];
console.log(cart);
console.log(mixed.length);
console.log(empty.length);
```

Salida: `[ 'pen', 'notebook', 'stapler' ]`, `4` y `0`.

MDN describe los arreglos JavaScript como **indexados desde cero**: el primer elemento está en el índice `0` y el último en `array.length-1`. Leer más allá del final devuelve `undefined` en lugar de lanzar un error:

```js
const cart = ["pen", "notebook", "stapler"];
console.log(cart[0]);
console.log(cart[2]);
console.log(cart[3]);
cart[1] = "folder";
console.log(cart);
console.log(cart[cart.length - 1]);
```

Salida: `pen`, `stapler`, `undefined`, `[ 'pen', 'folder', 'stapler' ]` y `stapler`. La propiedad `length` se actualiza automáticamente cada vez que se añaden o quitan elementos.

## Métodos clave de arreglos: mutables frente a no mutables

Todo desarrollador debe recordar dos datos sobre cada método: **si muta el arreglo original en el sitio** y **qué valor devuelve**.

### Añadir y quitar elementos

- `push(value)` agrega uno o más elementos al final y devuelve la **nueva longitud** (no el arreglo).
- `pop()` elimina el último elemento y devuelve el **elemento eliminado** (o `undefined` si está vacío).
- `unshift(value)` inserta elementos al principio y devuelve la nueva longitud.
- `shift()` elimina el primer elemento y lo devuelve.

```js
const cart = ["pen"];
const newLength = cart.push("book");
console.log(newLength);
console.log(cart);
const removed = cart.pop();
console.log(removed);
console.log(cart);
```

Salida: `2`, `[ 'pen', 'book' ]`, `book` y `[ 'pen' ]`.

### Buscar y copiar sin mutar

- `includes(value)` devuelve `true` si el valor existe en el arreglo y `false` en caso contrario.
- `indexOf(value)` devuelve el primer índice coincidente, o `-1` si no se encuentra. Ambos métodos usan igualdad estricta (`"1"` no coincide con `1`).
- `slice(start, end)` devuelve una **nueva copia superficial** desde `start` hasta (sin incluir) `end`, dejando intacto el arreglo original. Llamar a `slice()` sin argumentos copia todo el arreglo.

```js
const items = ["a", "b", "c", "d"];
console.log(items.includes("b"));
console.log(items.indexOf("c"));
console.log(items.indexOf("z"));
console.log(items.slice(1, 3));
console.log(items);
```

Salida: `true`, `2`, `-1`, `[ 'b', 'c' ]` y `[ 'a', 'b', 'c', 'd' ]`.

| Método | ¿Muta el original? | Valor devuelto |
|---|---|---|
| `push(x)` | Sí | Nueva `length` |
| `pop()` | Sí | Último elemento eliminado |
| `shift()` | Sí | Primer elemento eliminado |
| `unshift(x)` | Sí | Nueva `length` |
| `includes(x)` | No | Booleano (`true` o `false`) |
| `indexOf(x)` | No | Primer índice o `-1` |
| `slice(start, end)` | No | Nuevo arreglo copiado |

## Los arreglos son objetos almacenados por referencia

En JavaScript, `typeof []` devuelve `"object"`. Los arreglos se asignan **por referencia**: escribir `const b = a` crea una segunda variable que apunta exactamente al mismo arreglo en memoria, no una copia independiente.

```js
const a = [1, 2];
const b = a;
b.push(3);
console.log(a);
console.log(a === [1, 2, 3]);
console.log(Array.isArray(a));
```

Salida: `[ 1, 2, 3 ]`, `false` y `true`. Comparar dos arreglos distintos con `===` compara identidad de objeto y no contenido, por lo que `[1, 2, 3] === [1, 2, 3]` es `false`. Compruebe siempre si un valor es un arreglo usando `Array.isArray(value)`.

Los arreglos anidados funcionan igual: una cuadrícula bidimensional es un arreglo cuyos elementos son arreglos. Leer `grid[1][0]` accede al primer elemento de la segunda fila.

:::predict Prediga la salida: `const list = ["a", "b"]; const result = list.push("c"); console.log(result, list.length);`
Imprime `3 3`. `push()` muta `list` en el sitio y devuelve la nueva longitud (`3`), no el arreglo mismo.
:::

## Laboratorio de código: corrija la vista previa compartida del carrito

Edite el fragmento para que `preview` sea una copia independiente de los dos primeros elementos creada con `slice(0, 2)`, y luego añada `"extra"` a `preview` sin mutar `cart`.

```oca-lab
{
  "id": "jse-l-2-2c-array-slice",
  "type": "code",
  "lang": "javascript",
  "file": "cart-preview.js",
  "title": "Construir una vista previa no mutable del carrito con slice()",
  "prompt": "Corrija el fallo para que preview copie solo los dos primeros elementos de cart usando slice(0, 2) en lugar de referenciar cart directamente, y compruebe si existe voucher con includes().",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "const cart = [\"ticket-adult\", \"ticket-child\", \"voucher\"];\nconst preview = cart;\npreview.push(\"extra\");\nconst hasVoucher = cart.indexOf(\"voucher\");\nconsole.log(cart.length, preview.length, hasVoucher);",
  "hint": "Reemplace const preview = cart; por const preview = cart.slice(0, 2); y use cart.includes(\"voucher\") para hasVoucher.",
  "diagnostics": [
    { "match": "const\\s+preview\\s*=\\s*cart\\s*;", "why": "Asignar cart directamente comparte la misma referencia del arreglo. Use cart.slice(0, 2) para crear una copia independiente." }
  ],
  "tests": [
    {
      "name": "Copiar los dos primeros elementos con slice(0, 2)",
      "mustMatch": "\\.slice\\(\\s*0\\s*,\\s*2\\s*\\)",
      "okMsg": "preview es ahora una copia superficial con solo los dos primeros elementos.",
      "failMsg": "Use cart.slice(0, 2) para que cart no se mute cuando cambie preview."
    },
    {
      "name": "Comprobar voucher con includes()",
      "mustMatch": "cart\\.includes\\(\\s*[\"']voucher[\"']\\s*\\)",
      "okMsg": "includes() devuelve limpiamente un booleano.",
      "failMsg": "Reemplace indexOf por cart.includes(\"voucher\") para una comprobación booleana directa."
    },
    {
      "name": "Eliminar la asignación directa de alias",
      "mustNotMatch": "const\\s+preview\\s*=\\s*cart\\s*;",
      "okMsg": "Ya no queda un alias de referencia compartida.",
      "failMsg": "Elimine la asignación directa const preview = cart;"
    }
  ]
}
```

## Recorrido práctico: integrar el carrito completo

Tomas combina los cuatro requisitos de la tarea de forma limpia:

```js
const cart = [];
cart.push("ticket-adult");
cart.push("ticket-child");
cart.push("voucher");
console.log(`Items in cart: ${cart.length}`);

if (cart.includes("voucher")) {
  console.log("Voucher already added");
}

const lastItem = cart.pop();
console.log(`Removed: ${lastItem}`);
console.log(cart);
```

Salida: `Items in cart: 3`, `Voucher already added`, `Removed: voucher` y `[ 'ticket-adult', 'ticket-child' ]`.

Luego verifica que recortar la vista previa deja intacto el carrito activo:

```js
const cart = ["ticket-adult", "ticket-child", "voucher"];
const preview = cart.slice(0, 2);
preview.push("extra");
console.log(preview);
console.log(cart);
console.log(cart[10]);
```

Salida: `[ 'ticket-adult', 'ticket-child', 'extra' ]`, `[ 'ticket-adult', 'ticket-child', 'voucher' ]` y `undefined`. El carrito activo conserva sus tres elementos originales porque `slice()` devolvió un arreglo nuevo, y leer el índice `10` devuelve `undefined` de forma segura sin fallar.

### Lista de revisión para el manejo de arreglos

Antes de aprobar cambios que manipulan arreglos, Tomas verifica cuatro casos borde habituales:

1. **Arreglos vacíos.** Llamar a `pop()` o `shift()` en un arreglo vacío devuelve `undefined` en lugar de lanzar error, y `cart[cart.length-1]` evalúa a `cart[-1]`, que también es `undefined`.
2. **Mutación accidental entre funciones.** Pasar un arreglo a un asistente pasa la referencia al arreglo original. Use `arr.slice()` o `[...arr]` cuando necesite una copia de trabajo independiente.
3. **Confusión con el valor devuelto.** `push()` y `unshift()` devuelven la **nueva longitud numérica**, mientras que `pop()` y `shift()` devuelven el **elemento eliminado**.
4. **Límites de la copia superficial.** `slice()` duplica solo el arreglo externo. Si contiene objetos, tanto el original como la copia siguen apuntando a los mismos objetos internos.

### Casos borde entre `slice()` e `indexOf()`

Recuerde que `slice(start, end)` acepta índices negativos desde el final: `items.slice(-2)` devuelve los dos últimos elementos sin alterar `items`. Cuando `indexOf(value)` busca un valor repetido, devuelve solo el **primer** índice coincidente; si no existe, devuelve `-1`. Compruebe siempre `items.indexOf(x) !== -1` (nunca `if (items.indexOf(x))`), porque el índice `0` es falsy. Para comprobar pertenencia simple, `includes()` resulta más claro.

:::warning Errores con arreglos que rompen producción
- **Olvidar el indexado desde cero.** El primer elemento es `0` y el último es `cart[cart.length-1]`. `cart[cart.length]` es siempre `undefined`.
- **Tratar el retorno de `push()` como el arreglo.** `const next = arr.push("x");` guarda un número (la nueva longitud), no un arreglo.
- **Esperar que `const b = a` copie un arreglo.** Crea un alias al mismo objeto. Use `a.slice()` para copiar.
- **Comparar dos arreglos con `===`.** Arreglos distintos con elementos idénticos evalúan a `false`.
- **Confundir `slice()` con métodos mutables.** `slice()` deja intacto el original; `push()`, `pop()`, `shift()` y `unshift()` lo modifican en el sitio.
:::

:::exam-lens Qué evalúa JSE-2.2 (arreglos)
Espere preguntas trazando índices y `length`, prediciendo el retorno de `push()` (nueva longitud) frente a `pop()` (elemento eliminado), verificando que `indexOf()` devuelve `-1` cuando no encuentra coincidencia, distinguiendo la copia no mutable de `slice()` frente al alias `const b = a`, y recordando que `typeof [] === "object"`.
:::

## Repaso rápido

- Los arreglos son listas ordenadas indexadas desde cero creadas con `[...]`.
- El último índice válido es `array.length-1`; leer fuera de rango devuelve `undefined`.
- `push`/`pop` y `unshift`/`shift` mutan el arreglo en el sitio; `includes`, `indexOf` y `slice` no.
- Los arreglos son objetos almacenados por referencia: `const copy = arr.slice()` crea una copia superficial.
