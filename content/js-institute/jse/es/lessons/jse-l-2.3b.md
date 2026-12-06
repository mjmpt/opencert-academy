---
id: jse-l-2.3b
exam: jse
lang: es
title: "Conversión implícita y valores truthy y falsy"
summary: "Cómo JavaScript convierte valores por su cuenta en aritmética, uniones de cadenas, comparaciones y condiciones, y las reglas sobre el signo más frente al menos, la igualdad débil y los valores truthy y falsy."
---

## Escenario

Un comentario de revisión en una pull request dice: "`if (cartCount == '0')` funciona hoy, pero nos va a dar problemas." Otro desarrollador muestra una captura de pantalla de un error: la página mostró un total de "precio + impuesto" como `1015` en lugar de `25`. Tomas aprendió la conversión explícita en la lección anterior, pero ambos errores vienen de la **conversión implícita**: el motor cambió el tipo de un valor sin que se lo pidieran. Para leer el código de otras personas, y para responder preguntas de examen sobre este tema, debe aprender las reglas de memoria.

## Lo que necesita saber

### Qué es la conversión implícita

La **conversión implícita**, o **coerción de tipos**, ocurre cuando un operador o una sentencia espera un tipo y recibe otro. JavaScript convierte el valor de forma discreta a un tipo que encaje y sigue adelante. No lanza ningún error. Esto resulta cómodo en scripts pequeños y peligroso en programas grandes, porque el resultado puede no ser el que se pretendía.

### El operador más: gana el texto

El operador `+` tiene dos funciones: sumar números y unir cadenas. Si **cualquiera** de los operandos es una cadena, `+` los une como texto y convierte el otro operando en cadena.

```js
console.log("10" + 5);
console.log(10 + 5);
console.log("Total: " + 10 + 5);
console.log(10 + 5 + " units");
console.log(1 + true);
console.log("a" + null);
```

La salida es `105`, `15`, `Total: 105`, `15 units`, `2` y `anull`. Las operaciones se ejecutan de izquierda a derecha. En `"Total: " + 10 + 5`, el primer más crea el texto `"Total: 10"`, y el segundo añade `5` como texto. En `10 + 5 + " units"`, primero se suman los dos números. Los booleanos en operaciones aritméticas se convierten en números: `true` es `1` y `false` es `0`.

### Otros operadores aritméticos: ganan los números

Los operadores `-`, `*`, `/`, `%` y `**` siempre trabajan con números. Convierten ambos operandos con las reglas de `Number()`.

```js
console.log("10" - 5);
console.log("6" * "7");
console.log("8" / 2);
console.log("abc" * 2);
console.log(true * 5);
console.log(null + 1);
console.log(undefined + 1);
```

La salida es `5`, `42`, `4`, `NaN`, `5`, `1` y `NaN`. El valor `null` se convierte en `0`, mientras que `undefined` se convierte en `NaN`. Esta diferencia entre más y menos es la principal fuente de errores y de preguntas de examen. El mismo texto `"10"` se convierte en número con menos y sigue siendo texto con más.

Un signo más unario delante de un valor es una forma breve de convertir a número: `+"42"` es `42`.

### Igualdad débil y estricta

Hay dos operadores de igualdad.

- `==` es la **igualdad débil**. Si los dos operandos tienen tipos distintos, los convierte antes de comparar.
- `===` es la **igualdad estricta**. Compara sin convertir, así que valores de tipos distintos nunca son iguales.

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

La salida es `true`, `false`, `true`, `true`, `false`, `true`, `false` y `false`. Las filas `0 == ""` y `0 == "0"` dan `true`, pero `"" == "0"` da `false`, así que la igualdad débil ni siquiera es transitiva. Las reglas para `null` son especiales: `null == undefined` es `true`, y no es igual con `==` a ningún otro valor. `NaN` nunca es igual a nada, ni siquiera con `===`.

El consejo es sencillo: use `===` y `!==` por defecto. Son predecibles.

### Truthy y falsy

En una condición (`if`, `while`, el operador `?:`, `&&`, `||`, `!`), el motor convierte el valor en booleano. Un valor que se convierte en `true` se llama **truthy**, y uno que se convierte en `false` es **falsy**. Hay exactamente ocho valores falsy: `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`. Todos los demás valores son truthy, incluidas sorpresas como `"0"`, `"false"`, `[]` y `{}`.

```js
const values = [0, "0", "", " ", [], {}, null, NaN, "false"];
for (const v of values) {
  console.log(v ? "truthy" : "falsy");
}
```

La salida, línea por línea, es `falsy`, `truthy`, `falsy`, `truthy`, `truthy`, `truthy`, `falsy`, `falsy` y `truthy`.

### Operadores de comparación

Los operadores relacionales `<`, `>`, `<=` y `>=` comparan dos números numéricamente. Si ambos operandos son cadenas, las comparan **alfabéticamente** según el código de cada carácter. Si uno es cadena y otro número, la cadena se convierte en número.

```js
console.log(10 > 9);
console.log("10" > "9");
console.log("10" > 9);
console.log("a" < "b");
```

La salida es `true`, `false`, `true` y `true`. Dos cadenas, `"10"` y `"9"`, se comparan carácter a carácter, y `"1"` va antes que `"9"`, así que `"10" > "9"` es `false`. Una mezcla de texto y número se convierte primero en números.

|| Expresión | Resultado | Regla |
||---|---|---|
|| `"5" + 2` | `"52"` | El más une cuando un lado es texto |
|| `"5"-2` | `3` | El menos convierte en números |
|| `"5" * "2"` | `10` | La multiplicación convierte en números |
|| `5 == "5"` | `true` | La igualdad débil convierte |
|| `5 === "5"` | `false` | La igualdad estricta no convierte |
|| `null == undefined` | `true` | Regla especial |
|| `[] ? "yes" : "no"` | `"yes"` | Los arrays son truthy |

## Cómo funciona en la práctica

Tomas reproduce el error `1015`. Un valor leído de un campo es texto, y el código le suma el impuesto.

```js
const price = "10";
const tax = 15;
console.log(price + tax);
console.log(Number(price) + tax);
console.log(+price + tax);
```

La salida es `1015`, `25` y `25`. El más vio una cadena, así que la unió. Convertir primero con `Number()` o con el signo más unario da el total previsto. Corrige el código para convertir en el punto donde el valor entra al programa.

Después revisa el comentario sobre el carrito. El código anterior comparaba un contador con texto.

```js
const cartCount = 0;
console.log(cartCount == "0");
console.log(cartCount == "");
console.log(cartCount === 0);
console.log(!cartCount);
```

La salida es `true`, `true`, `true` y `true`. Las dos primeras comparaciones solo funcionan gracias a la coerción, y la segunda es claramente una fuente de errores: el número cero es igual a una cadena vacía. Reescribe la comprobación como `cartCount === 0`, que dice exactamente lo que significa.

Por último, revisa el proyecto en busca de condiciones que traten `0` como "ausente". Un cuadro de búsqueda no devolvía resultados cuando el usuario escribía el número 0, porque el código tenía `if (value)`. La solución es comparar explícitamente con `undefined` o `null`.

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

La salida es `got 0` y `missing`. La revisión se aprueba con una condición: el equipo añade una regla de lint que exige `===`.

## Errores comunes

- **Sumar textos y números.** `"10" + 5` es `"105"`. Convierta primero con `Number()`.
- **Esperar que el menos una textos.** `"10"-5` es `5`. El menos siempre trabaja con números.
- **Usar `==` por costumbre.** Convierte valores y da respuestas sorprendentes. Use `===`.
- **Probar `if (value)` cuando `0` o `""` son valores válidos.** Son falsy. Compare explícitamente con `undefined` o `null`.
- **Tratar `"0"` o `[]` como falso.** Son truthy. Solo los ocho valores falsy dan `false`.
- **Comparar números guardados como texto.** `"10" > "9"` es `false`. Convierta antes de comparar.

## Enfoque del examen

- Prediga el resultado de expresiones que mezclan cadenas, números, booleanos y `null`.
- Recuerde la evaluación de izquierda a derecha del más con cadenas.
- Distinga `==` de `===` y conozca casos especiales como `null == undefined`.
- Enumere los valores falsy y clasifique valores dados como truthy o falsy.
- Explique por qué `"10" > "9"` es `false`.

## Resumen

- La conversión implícita ocurre sin que el programador la solicite.
- El más une como texto si cualquiera de los lados es una cadena. Los demás operadores aritméticos convierten en números.
- `true` se convierte en `1`, `false` en `0`, `null` en `0`, y `undefined` en `NaN`.
- `==` convierte tipos, `===` no. Prefiera `===`.
- Los ocho valores falsy son `false`, `0`, `-0`, `0n`, `""`, `null`, `undefined` y `NaN`. Todos los demás son truthy.
- Dos cadenas se comparan alfabéticamente, no por su valor numérico.
