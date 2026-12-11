---
id: jsa-l-3.2b
exam: jsa
lang: es
title: "Utilidades Math, redondeo y casos numéricos límite"
summary: "Use correctamente los auxiliares de redondeo y rango de Math, genere valores aleatorios acotados y reconozca el comportamiento de NaN, Infinity y la precisión."
---

## Escenario

Un script de precios redondea importes monetarios, acota un porcentaje de descuento a un rango permitido y elige un índice aleatorio de cupón. La primera versión redondea las mitades hacia infinito positivo, donde las notas de revisión de finanzas esperan tratar la mitad alejándose de cero. Un índice aleatorio iguala ocasionalmente la longitud del arreglo y selecciona undefined. Una rutina de búsqueda produce después comparaciones con NaN que nunca coinciden. El ticket pide elecciones precisas de Math, fórmulas aleatorias acotadas y manejo explícito de NaN.

## Lo que necesita saber

### Ideas centrales

**Métodos de redondeo**: Math.round devuelve el entero más cercano, con las mitades hacia infinito positivo, mientras Math.floor va hacia infinito negativo, Math.ceil hacia infinito positivo y Math.trunc hacia cero. Elegir un método de redondeo es elegir una regla de dirección para valores negativos además de para las mitades. La visualización monetaria suele redondear el valor absoluto y reaplicar el signo deliberadamente. Elija cada método de redondeo por su dirección y su regla para las mitades.

**Formato de precisión**: ToFixed formatea un número con un conteo elegido de dígitos decimales, convirtiendo a cadena tras el redondeo decimal. Devolver esa cadena a la aritmética causa trampas de concatenación o reconversión, así que el formato pertenece al momento de mostrar. ToPrecision controla dígitos significativos para salidas estilo medición, con resultados de cadena similares. Formatee con toFixed al final y mantenga los números numéricos durante el cálculo.

**Auxiliares de rango y signo**: Math.min y Math.max admiten patrones de acotamiento como limitar un porcentaje entre 0 y 100. Math.abs admite flujos de trabajo de redondeo de valor absoluto, y Math.sign informa de la dirección positiva, negativa o cero. Componer estos auxiliares expresa reglas de rango sin ramas escritas a mano. Combine min, max y abs para acotar y comprobar dirección.

### Cómo encajan las piezas

**Generación aleatoria**: Math.random devuelve un valor pseudoaleatorio en el intervalo desde 0 inclusive hasta 1 exclusive. La selección entera hasta un límite exclusive usa Math.floor(Math.random()*count), que no puede alcanzar el propio count. Multiplicar por count con un método de redondeo puede desbordar el índice final, lo que explica selecciones ocasionales de undefined. Genere índices con floor para respetar el límite exclusivo.

**Comportamiento de NaN**: NaN resulta de operaciones numéricas inválidas y fallos de conversión, y toda comparación con NaN es falsa, incluida la igualdad consigo mismo. Number.isNaN comprueba estrictamente el valor NaN sin sorpresas de coerción. Bucles y búsquedas deben manejar NaN explícitamente o saltan en silencio filas coincidentes. Compruebe NaN con Number.isNaN y trátelo como caso propio.

**Infinity y rango seguro**: Dividir por cero da Infinity con signo en aritmética de punto flotante, y desbordar el rango representable también se vuelve Infinity. La aritmética entera permanece exacta solo dentro del rango de enteros seguros. Los scripts que ramifican por magnitud deben comprobar la finititud antes de formatear o indexar. Compruebe Number.isFinite antes de mostrar o calcular índices.

| Auxiliar | Comportamiento con entrada negativa | Devuelve |
|---|---|---|
| Math.round | mitades hacia infinito positivo | número entero |
| Math.floor | hacia infinito negativo | número entero |
| Math.ceil | hacia infinito positivo | número entero |
| Math.trunc | hacia cero | número entero |
| Number.isNaN | true solo para NaN | booleano |

### Comprobar su comprensión

Tabule Math.round, Math.floor, Math.ceil y Math.trunc para los valores 1.5, menos 1.5, 1.9 y menos 1.1 antes de ejecutar código. Predecir la tabla expone las reglas de mitad y dirección que difuminan las descripciones en prosa. Después ejecute un bucle que elige índices aleatorios de un arreglo pequeño mil veces y cuenta cualquier selección undefined bajo la fórmula con floor y bajo una fórmula con round. La fórmula con floor no produce ninguna, mientras que la de round produce ocasionalmente el índice fuera de rango. Observar esa distribución una vez fija el razonamiento del límite exclusivo. Una comprobación final formatea un total calculado con toFixed e intenta luego aritmética sobre la cadena formateada, para demostrar por qué el formato permanece en el momento de mostrar en código de producción.

Trabaje en orden fijo en cada ejercicio: escriba primero el ejemplo ejecutable más pequeño, prediga la salida antes de ejecutarlo y cambie un detalle cada vez. Las respuestas de JavaScript suelen depender de una sola distinción, como propiedad propia frente a heredada o llamada a método frente a referencia extraída. Aislarla en un script mínimo evita que un ejemplo grande oculte la regla exacta que examina el examen, y le da una comprobación repetible tras cada edición.

## Cómo funciona en la práctica

El script contrasta direcciones de redondeo para una mitad negativa, acota un porcentaje, detecta NaN de texto malo y selecciona un cupón con un índice basado en floor.

```js
const clampPct = (v) => Math.min(100, Math.max(0, v));
const pick = (arr) => arr[Math.floor(Math.random()*arr.length)];
console.log(Math.round(-1.5), Math.floor(-1.5), Math.ceil(-1.5));
console.log(clampPct(120), Number.isNaN(Number("bad")));
const coupons = ["A", "B", "C"];
console.log(typeof pick(coupons), pick(coupons) !== undefined);
```

Redondear menos uno y medio da menos uno con round, menos dos con floor y menos uno con ceil, lo que prueba que las reglas de dirección difieren más allá del caso familiar de la mitad. El auxiliar de acotamiento limita 120 a 100 componiendo max y min en el orden correcto. Number.isNaN sobre una conversión fallida devuelve true, lo que da a la rama de validación una prueba fiable. El selector aleatorio multiplica por la longitud del arreglo y aplica floor, así que los índices permanecen entre 0 y 2 para un arreglo de tres elementos y nunca seleccionan más allá del final. Los escenarios del examen combinan dirección de redondeo, límites aleatorios exclusivos y propagación de NaN, y cada uno se resuelve nombrando con precisión el contrato del auxiliar.

## Errores comunes

- **Usar round para toda necesidad de redondeo.** Floor, ceil y trunc difieren en negativos y mitades, así que debe elegirse la regla de dirección.
- **Seleccionar índices aleatorios con round.** Redondear puede producir el propio valor de longitud y seleccionar undefined más allá del final.
- **Operar con resultados de toFixed.** ToFixed devuelve una cadena, así que una suma posterior concatena salvo conversión deliberada de vuelta.
- **Comparar valores con NaN directamente.** Todas las comparaciones con NaN son falsas, así que Number.isNaN es la prueba fiable.
- **Ignorar Infinity por desbordamiento o división por cero.** Formatear e indexar Infinity produce sinsentidos en etapas posteriores.

## Enfoque del examen

- Prediga resultados de Math.round, floor, ceil y trunc para mitades negativas y fracciones.
- Construya una expresión de acotamiento con Math.min y Math.max para un porcentaje acotado.
- Genere un índice entero aleatorio que respete un límite superior exclusivo.
- Detecte NaN y valores no finitos con Number.isNaN y Number.isFinite.

## Resumen

- **Métodos de redondeo**: Elija cada método de redondeo por su dirección y su regla para las mitades.
- **Formato de precisión**: Formatee con toFixed al final y mantenga los números numéricos durante el cálculo.
- **Auxiliares de rango y signo**: Combine min, max y abs para acotar y comprobar dirección.
- **Generación aleatoria**: Genere índices con floor para respetar el límite exclusivo.
- **Comportamiento de NaN**: Compruebe NaN con Number.isNaN y trátelo como caso propio.
- **Infinity y rango seguro**: Compruebe Number.isFinite antes de mostrar o calcular índices.
