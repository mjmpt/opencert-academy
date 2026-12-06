---
id: jse-l-3.1b
exam: jse
lang: es
title: "Operadores de comparación"
summary: "Cómo comparar valores con igualdad estricta y débil, desigualdad y operadores relacionales, incluido el comportamiento de cadenas, tipos mixtos, NaN y objetos."
---

## Escenario

El sitio de reservas tiene un control de edad: los clientes menores de 18 años necesitan el nombre de un tutor. Un informe de error dice que un cliente que escribió `18` en el campo de edad fue tratado como menor, y que otro que escribió `7` pudo pasar, aunque 7 es menor que 18. Ambos casos vienen de que los operadores de comparación trabajan sobre texto. Tomas debe escribir comparaciones que siempre den la respuesta prevista, y debe saber qué hace cada operador con distintos tipos.

## Lo que necesita saber

### Los operadores de comparación

Un **operador de comparación** compara dos valores y devuelve un booleano: `true` o `false`. El resultado lo usan `if`, los bucles y los operadores lógicos.

|| Operador | Significado | Ejemplo | Resultado |
||---|---|---|---|
|| `===` | Igual estricto | `3 === 3` | `true` |
|| `!==` | Distinto estricto | `3 !== "3"` | `true` |
|| `==` | Igual débil | `3 == "3"` | `true` |
|| `!=` | Distinto débil | `3 != "3"` | `false` |
|| `<` | Menor que | `2 < 5` | `true` |
|| `>` | Mayor que | `2 > 5` | `false` |
|| `<=` | Menor o igual que | `5 <= 5` | `true` |
|| `>=` | Mayor o igual que | `4 >= 5` | `false` |

### Igualdad estricta

El operador de igualdad estricta `===` devuelve `true` solo si ambos operandos tienen el mismo tipo y el mismo valor. No realiza ninguna conversión. Su pareja `!==` es la desigualdad estricta. Por esta razón, `===` y `!==` son la opción por defecto en el código JavaScript moderno.

```js
console.log(1 === 1);
console.log(1 === "1");
console.log("a" === "a");
console.log(true === 1);
console.log(null === undefined);
console.log(NaN === NaN);
```

La salida es `true`, `false`, `true`, `false`, `false` y `false`. Incluso `true === 1` es `false`, ya que un booleano y un número difieren en tipo. `NaN` es el único valor que no es estrictamente igual a sí mismo.

### Igualdad débil

El operador débil `==` primero convierte los operandos a un tipo común si sus tipos son distintos, y después compara. De ahí vienen muchas sorpresas. Sus reglas son extensas, pero para el examen bastan unos pocos casos.

```js
console.log(1 == "1");
console.log(0 == false);
console.log("" == 0);
console.log(null == undefined);
console.log(null == 0);
console.log([] == false);
```

La salida es `true`, `true`, `true`, `true`, `false` y `true`. El par `null == undefined` es `true`, y `null` no es débilmente igual a ningún otro valor, por eso `null == 0` es `false`. Como la igualdad débil tiene tantos casos especiales, muchos equipos la prohíben, o solo la permiten en la comparación `value == null`, que comprueba `null` y `undefined` a la vez.

### Operadores relacionales con números

Los operadores `<`, `>`, `<=` y `>=` comparan números por su valor. La comparación con `NaN` siempre es `false`, en ambos sentidos.

```js
console.log(5 > 3);
console.log(5 >= 5);
console.log(NaN < 1);
console.log(NaN >= 1);
```

La salida es `true`, `true`, `false` y `false`. Esto significa que `!(a < b)` no siempre equivale a `a >= b`. Cuando puede aparecer `NaN`, compruébelo primero.

### Operadores relacionales con cadenas

Cuando ambos operandos son cadenas, JavaScript las compara **un carácter cada vez**, usando los códigos de carácter. Los dígitos van antes que las letras mayúsculas, y las letras mayúsculas van antes que las minúsculas.

```js
console.log("apple" < "banana");
console.log("Zebra" < "apple");
console.log("10" < "9");
console.log("10" < 9);
console.log("abc" < "abcd");
```

La salida es `true`, `true`, `true`, `false` y `true`. La `Z` mayúscula va antes que la `a` minúscula, así que `"Zebra" < "apple"` es verdadero. El texto `"10" < "9"` es verdadero porque deciden los primeros caracteres `"1"` y `"9"`. Cuando un lado es número, el texto se convierte: `"10" < 9` es `false`, porque `10 < 9` es falso. Una cadena más corta que es el inicio de otra más larga es menor.

Este es exactamente el error del control de edad. El campo de edad entrega texto. Al comparar `"7" >= "18"` se hace una comparación de cadenas, en la que `"7"` es mayor que `"1"`, así que el menor pasó.

### Comparar objetos y arrays

Los objetos y los arrays se comparan por **identidad**, no por contenido. Dos objetos distintos con las mismas propiedades no son iguales, como tampoco lo son dos arrays con los mismos elementos. Solo un nombre que apunta exactamente al mismo objeto es igual a sí mismo.

```js
const a = { id: 1 };
const b = { id: 1 };
const c = a;
console.log(a === b);
console.log(a === c);
console.log([1, 2] === [1, 2]);
```

La salida es `false`, `true` y `false`. Para comparar contenido, compare las propiedades una por una.

### Encadenar comparaciones no funciona como en matemáticas

La expresión `1 < x < 10` no significa "x está entre 1 y 10". Se evalúa de izquierda a derecha: `1 < x` da un booleano, y ese booleano se convierte en `0` o `1` y se compara con `10`. El resultado es siempre `true`. Escriba ambas partes y únalas con el AND lógico: `x > 1 && x < 10`.

```js
const x = 50;
console.log(1 < x < 10);
console.log(x > 1 && x < 10);
```

La salida es `true` y `false`.

## Cómo funciona en la práctica

Tomas corrige el control de edad. Convierte el texto en número y lo valida, y luego compara con `>=`.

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

La salida es `adult`, `guardian needed`, `enter a number` y `enter a number`. El valor `18` se acepta porque `>=` incluye el límite. El texto `7` está por debajo de 18 porque la comparación ahora es numérica.

Después revisa todas las comparaciones del módulo de reservas con la tabla de operadores a su lado. Encuentra tres problemas más y los corrige.

```js
const role = "admin";
console.log(role == "admin");
console.log(role === "admin");
console.log(role !== "guest");

const seats = [12, 4, 30];
console.log(seats.sort());
console.log(seats.sort((p, q) => p-q));
```

Las tres primeras líneas imprimen `true`, `true` y `true`, y las versiones estrictas pasan al código. El `sort()` por defecto compara los elementos como **cadenas**, así que los números salen como `[ 12, 30, 4 ]`. El ordenamiento con una función de comparación, `(p, q) => p-q`, los ordena numéricamente como `[ 4, 12, 30 ]`. El error con la lista de asientos pertenecía a la misma familia que el error del control de edad: se usaba un orden de texto sobre números.

## Errores comunes

- **Comparar texto de formulario como si fuera un número.** `"7" >= "18"` es una comparación de cadenas. Convierta primero con `Number()`.
- **Usar `==` y confiar en el resultado.** Convierte tipos de formas sorprendentes. Use `===`.
- **Probar `x === NaN`.** Siempre es falso. Use `Number.isNaN(x)`.
- **Comparar objetos o arrays con `===`.** Objetos distintos nunca son iguales, sea cual sea su contenido.
- **Escribir `1 < x < 10`.** Siempre es verdadero. Use `x > 1 && x < 10`.
- **Ordenar números sin función de comparación.** El orden por defecto es alfabético.

## Enfoque del examen

- Prediga los resultados de `==` y `===` para tipos mixtos, `null`, `undefined` y `NaN`.
- Sepa cómo se comparan las cadenas y por qué `"10" < "9"` es verdadero.
- Elija `>=` o `>` correctamente en casos límite.
- Explique por qué dos objetos con el mismo contenido no son `===`.
- Escriba una comprobación de rango correcta con `&&`.

## Resumen

- Los operadores de comparación devuelven `true` o `false`.
- `===` y `!==` comparan tipo y valor. `==` y `!=` convierten tipos primero. Prefiera las formas estrictas.
- `NaN` no es igual a nada, ni siquiera a sí mismo, y toda comparación relacional con él es `false`.
- Las cadenas se comparan carácter a carácter. Una cadena frente a un número se convierte en números.
- Los objetos y los arrays se comparan por identidad.
- Las comparaciones encadenadas necesitan `&&`.
