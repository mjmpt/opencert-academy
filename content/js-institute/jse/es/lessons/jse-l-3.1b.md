---
id: jse-l-3.1b
exam: jse
exam_version: "syllabus last updated 2025-09-22, aligned with JSE-40-01 (status: Active)"
objective_ids: [jse-3.1]
lang: es
title: "Operadores de comparación"
summary: "Cómo comparar valores con igualdad estricta y débil, desigualdad y operadores relacionales, incluido el comportamiento de cadenas, tipos mixtos, NaN y objetos."
origin: ai-draft
sources:
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Strict_equality
    title: "Strict equality (===) (MDN)"
    checked: 2026-12-06
    expect: ["==="]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Equality
    title: "Equality (==) (MDN)"
    checked: 2026-12-06
    expect: ["=="]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Expressions_and_operators
    title: "Expressions and operators (MDN)"
    checked: 2026-12-06
    expect: ["comparison", "typeof"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/isNaN
    title: "Number.isNaN() (MDN)"
    checked: 2026-12-23
    expect: ["Number.isNaN"]
  - url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/sort
    title: "Array.prototype.sort() (MDN)"
    checked: 2026-12-23
    expect: ["sort"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: el control de edad deja pasar a un niño de 7 años y falla con 18
El sitio de reservas aplica un control de edad: los menores de `18` necesitan un tutor. Llegan dos reportes contradictorios: alguien que escribió `7` pasó como adulto, mientras que una entrada `18` dio problemas. Tomas revisa la función de validación y descubre que compara cadenas sin convertir (`"7" >= "18"`) en orden alfabético en vez de numérico. Dominar cada operador de comparación corrige el filtro y evita fallos de ordenamiento similares.
:::

## Resumen de operadores de comparación

Todo operador de comparación evalúa dos operandos y devuelve un booleano (`true` o `false`).

| Operador | Significado | Ejemplo | Resultado |
|---|---|---|---|
| `===` | Estrictamente igual (sin coerción) | `3 === 3` | `true` |
| `!==` | Estrictamente distinto (sin coerción) | `3 !== "3"` | `true` |
| `==` | Débilmente igual (con coerción) | `3 == "3"` | `true` |
| `!=` | Débilmente distinto (con coerción) | `3 != "3"` | `false` |
| `<` | Menor que | `2 < 5` | `true` |
| `>` | Mayor que | `2 > 5` | `false` |
| `<=` | Menor o igual que | `5 <= 5` | `true` |
| `>=` | Mayor o igual que | `4 >= 5` | `false` |

## Igualdad estricta (`===`) frente a igualdad débil (`==`)

La igualdad estricta (`===`) devuelve `true` solo cuando ambos operandos comparten exactamente el mismo tipo y valor, sin conversión implícita:

```js
console.log(1 === 1);
console.log(1 === "1");
console.log("a" === "a");
console.log(true === 1);
console.log(null === undefined);
console.log(NaN === NaN);
```

Salida: `true`, `false`, `true`, `false`, `false` y `false`.

La igualdad débil (`==`) convierte los operandos a un tipo común antes de comparar, creando casos borde confusos:

```js
console.log(1 == "1");
console.log(0 == false);
console.log("" == 0);
console.log(null == undefined);
console.log(null == 0);
console.log([] == false);
```

Salida: `true`, `true`, `true`, `true`, `false` y `true`. Use `===` y `!==` por defecto en código de producción. La única excepción que permiten algunos equipos es `value == null` para comprobar `null` y `undefined` a la vez.

## Operadores relacionales con números y cadenas

Con números, `<`, `>`, `<=` y `>=` comparan magnitud numérica. Cualquier comparación relacional que involucre `NaN` evalúa a `false`:

```js
console.log(5 > 3);
console.log(5 >= 5);
console.log(NaN < 1);
console.log(NaN >= 1);
```

Salida: `true`, `true`, `false` y `false`.

Cuando **ambos** operandos son cadenas, JavaScript compara carácter por carácter según unidades UTF-16 (los dígitos van antes que las mayúsculas, y las mayúsculas antes que las minúsculas):

```js
console.log("apple" < "banana");
console.log("Zebra" < "apple");
console.log("10" < "9");
console.log("10" < 9);
console.log("abc" < "abcd");
```

Salida: `true`, `true`, `true`, `false` y `true`. Esto explica directamente el fallo del control de edad: comparar `"7"` contra `"18"` revisa `'7'` frente a `'1'`, por lo que `"7" >= "18"` evaluó a `true`.

## Identidad de objetos y comparaciones encadenadas

Los objetos y arreglos se comparan por **identidad de referencia**, no por su contenido:

```js
const a = { id: 1 };
const b = { id: 1 };
const c = a;
console.log(a === b);
console.log(a === c);
console.log([1, 2] === [1, 2]);
```

Salida: `false`, `true` y `false`.

Tampoco encadene comparaciones como `1 < x < 10`. JavaScript evalúa de izquierda a derecha: `(1 < x)` devuelve un booleano, que se convierte en `0` o `1`, y ambos son menores que `10`:

```js
const x = 50;
console.log(1 < x < 10);
console.log(x > 1 && x < 10);
```

Salida: `true` y `false`. Escriba siempre las comprobaciones de rango de forma explícita con `&&`.

:::predict Prediga la salida: `console.log("2" > "12", 2 > "12", [1] === [1]);`
Imprime `true false false`. `"2" > "12"` compara caracteres (`"2" > "1"` es `true`). `2 > "12"` convierte `"12"` al número `12` (`false`). `[1] === [1]` compara dos referencias de arreglo distintas (`false`).
:::

## Laboratorio de código: corrija igualdad débil y comprobaciones NaN

Actualice el validador para usar igualdad estricta (`===`), reemplazar `age === NaN` por `Number.isNaN(age)` y corregir el rango encadenado utilizando `&&`.

```oca-lab
{
  "id": "jse-l-3-1b-comparisons",
  "type": "code",
  "lang": "javascript",
  "file": "age-gate.js",
  "title": "Corregir igualdad estricta, detección de NaN y rangos",
  "prompt": "Reemplace raw == \"18\" por === sobre el número convertido, reemplace age === NaN por Number.isNaN(age) y reescriba 18 <= age <= 120 con &&.",
  "trademark": "Validador de patrones JavaScript en el navegador. JavaScript es una marca registrada de Oracle Corporation. OpenCert Academy no está afiliada a Oracle.",
  "starter": "function checkAge(raw) {\n  const age = Number(raw);\n  if (age === NaN) return \"invalid\";\n  if (raw == \"18\") return \"exact boundary\";\n  if (18 <= age <= 120) return \"adult\";\n  return \"minor\";\n}",
  "hint": "Use Number.isNaN(age), age === 18 y age >= 18 && age <= 120.",
  "diagnostics": [
    {
      "match": "age\\s*===\\s*NaN",
      "why": "NaN nunca es estrictamente igual a sí mismo. Reemplace age === NaN por Number.isNaN(age)."
    },
    {
      "match": "raw\\s*==\\s*[\"']18[\"']",
      "why": "Evite igualdad débil sobre texto sin convertir. Compare el número con age === 18."
    }
  ],
  "tests": [
    {
      "name": "Usar Number.isNaN(age)",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*Number\\.isNaN\\(\\s*age\\s*\\)\\s*\\)",
      "okMsg": "Ahora NaN se detecta con fiabilidad.",
      "failMsg": "Reemplace age === NaN por Number.isNaN(age)."
    },
    {
      "name": "Usar igualdad estricta age === 18",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*age\\s*===\\s*18\\s*\\)",
      "okMsg": "La comparación numérica estricta sustituye a la igualdad débil.",
      "failMsg": "Use age === 18 en lugar de raw == \"18\"."
    },
    {
      "name": "Usar && lógico para el rango",
      "mustMatch": "^[ \\t]*if\\s*\\(\\s*age\\s*>=\\s*18\\s*&&\\s*age\\s*<=\\s*120\\s*\\)",
      "okMsg": "La comprobación de rango ahora evalúa ambos límites correctamente.",
      "failMsg": "Reemplace 18 <= age <= 120 por age >= 18 && age <= 120."
    }
  ]
}
```

## Recorrido práctico: corregir el filtro de edad y el orden numérico

Tomas convierte la entrada a número antes de comparar, valida contra texto vacío y `NaN`, y comprueba el límite `18` con `>=`:

```js
function ageGate(ageText) {
  const age = Number(ageText);
  if (ageText.trim() === "" || Number.isNaN(age)) {
    return "enter a number";
  }
  if (age >= 18) {
    return "adult";
  }
  return "guardian needed";
}
console.log(ageGate("18"));
console.log(ageGate("7"));
console.log(ageGate("abc"));
console.log(ageGate(""));
```

Salida: `adult`, `guardian needed`, `enter a number` y `enter a number`.

En la misma auditoría descubre un error relacionado donde `seats.sort()` sin comparador ordena números de asiento alfabéticamente como cadenas:

```js
const role = "admin";
console.log(role == "admin");
console.log(role === "admin");
console.log(role !== "guest");

const seats = [12, 4, 30];
console.log(seats.sort());
console.log(seats.sort((p, q) => p - q));
```

Salida: `true`, `true`, `true`, `[ 12, 30, 4 ]` y `[ 4, 12, 30 ]`. Pasar `(p, q) => p-q` fuerza orden numérico ascendente.

### Por qué los equipos prohíben `==` y `.sort()` por defecto en listas numéricas

Dos errores de comparación explican gran parte de las incidencias reales en JavaScript. Primero, `==` crea equivalencias inesperadas (`"" == 0` es `true`, `false == "0"` es `true`, `[] == ""` es `true`, pero `"" == "0"` es `false`). Imponer `===` y `!==` con un linter elimina estas sorpresas. Segundo, `Array.prototype.sort()` convierte elementos a cadena por defecto incluso si todos son números. Suministre siempre un comparador numérico `(a, b) => a-b` para orden ascendente o `(a, b) => b-a` para descendente.

### Lista de pruebas de límite para cada condición

En cada límite condicional pruebe al menos tres valores: uno por debajo, el valor exacto y uno por encima (por ejemplo `17`, `18` y `19`), además de entradas inválidas como `""`, `"abc"` y `NaN`.

### Comparar cadenas sin distinguir mayúsculas

Recuerde también que en orden UTF-16 todas las mayúsculas (`"A"` a `"Z"`) preceden a las minúsculas (`"a"` a `"z"`), por lo que `"Zebra" < "apple"` es `true`; normalice con `toLowerCase()` o use `localeCompare()` cuando compare texto sin distinguir mayúsculas.


### Revisión de incidencia: demostrar los límites del filtro de edad

Una revisión de versión encontró dos fallos en el mismo endpoint: el texto incorrecto superaba una comprobación poco fiable `age === NaN`, y la expresión encadenada `18 <= age <= 120` aceptaba valores que no estaban dentro del rango previsto. Antes de editar, convierta el ticket en casos explícitos: aceptar edades numéricas de 18 a 120, ambos inclusive; rechazar texto vacío o no numérico, 17 y 121. La función corregida muestra la conversión y cada decisión.

```js
function checkAge(raw) {
  if (typeof raw !== "string" || raw.trim() === "") return "invalid";
  const age = Number(raw);
  if (Number.isNaN(age)) return "invalid";
  if (age === 18) return "exact boundary";
  if (age >= 18 && age <= 120) return "adult";
  return "minor or outside policy";
}
for (const value of ["17", "18", "45", "121", "abc", ""]) {
  console.log(value, checkAge(value));
}
```

Se acepta `"18"` como límite exacto y `"45"` como persona adulta. `"abc"` y la cadena vacía se rechazan como entradas no válidas, y `"121"` no se clasifica como adulto. La última etiqueta es deliberadamente más amplia que `"minor"`: la comprobación también rechaza edades superiores a 120, así que llamar menor a todo número rechazado sería inexacto. Si esta función se usa para elegibilidad legal, el rango permitido debe proceder de la política real del producto; el ejemplo solo ilustra las comparaciones.

Las tres comprobaciones del laboratorio son estructurales, así que confirme también el comportamiento con una tabla pequeña, además de leer los mensajes de las expresiones regulares. `age === NaN` falla porque `NaN` no es igual a ningún valor, ni siquiera a sí mismo. La expresión `18 <= age <= 120` primero convierte `18 <= age` en un booleano y luego compara ese booleano numéricamente con `120`; no crea un rango. Dos comparaciones unidas por `&&` expresan ambos límites. Pruebe el ordenamiento por separado: el `array.sort()` predeterminado convierte los elementos a cadenas, así que `[2, 12, 100]` puede quedar como `[100, 12, 2]`; use un comparador numérico, por ejemplo `values.sort((left, right) => left < right ? -1 : left > right ? 1 : 0)`, para ordenar de menor a mayor.

:::warning Trampas con operadores de comparación
- **Comparar números en texto directamente.** `"7" >= "18"` es `true` en orden de código de carácter. Convierta primero.
- **Usar `x === NaN`.** Siempre es `false`. Use `Number.isNaN(x)`.
- **Encadenar `1 < x < 10`.** Siempre evalúa a `true`. Una dos comparaciones con `&&`.
- **Ordenar números con `.sort()` por defecto.** Ordena como cadenas (`[12, 30, 4]`).
- **Comparar objetos o arreglos con `===`.** Compara referencias, no contenido.
:::

:::exam-lens Qué evalúa JSE-3.1 (operadores de comparación)
Espere preguntas que contrasten `===` y `==` en tipos mixtos (`null`, `undefined`, `""`, `0`, `false`), predigan comparaciones relacionales de cadenas frente a números (`"10" < "9"` frente a `"10" < 9`), detecten rangos rotos `1 < x < 10`, evalúen identidad de objetos y expliquen las comparaciones con `NaN`.
:::

## Repaso rápido

- Prefiera `===` y `!==` sobre `==` y `!=` para evitar coerción implícita.
- `NaN` nunca es igual a sí mismo y todas las comparaciones `<`, `>`, `<=`, `>=` con `NaN` devuelven `false`.
- Dos cadenas se comparan carácter a carácter en orden UTF-16; convierta entradas numéricas con `Number()`.
- Los objetos y arreglos se comparan por identidad de referencia.
- Escriba siempre comprobaciones de rango con `&&` (por ejemplo, `x > 1 && x < 10`).
