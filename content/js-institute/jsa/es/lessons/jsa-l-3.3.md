---
id: jsa-l-3.3
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-3.3
lang: es
title: Expresiones regulares con literales y constructores RegExp
summary: Construya patrones con literales y el constructor RegExp, use las flags deliberadamente, compruebe y extraiga coincidencias y gestione
  el estado lastIndex.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp
  title: RegExp (MDN)
  checked: 2026-12-09
  expect:
  - regular expression
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String
  title: String (MDN)
  checked: 2026-12-09
  expect:
  - String
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/match
  title: String.prototype.match() (MDN)
  checked: 2026-12-09
  expect:
  - match()
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un validador de registros comprueba identificadores que deben empezar por una letra y continuar con letras, dígitos o guiones bajos. Un patrón construido desde texto suministrado por el usuario se rompe cuando el texto contiene barras, y una prueba global en un bucle alterna entre true y false para la misma entrada. El validador también necesita la parte coincidente y su posición, no solo un booleano. El ticket pide construcción correcta del patrón, selección de flags, extracción de coincidencias y manejo del estado en expresiones globales.
:::

## Lo que necesita saber

### Ideas centrales

**Literales frente a constructor**: Un literal como /abc/ compila un patrón del texto fuente, mientras new RegExp(pattern, flags) lo construye desde una cadena en ejecución. La entrada dinámica usa el constructor, con escape para el texto literal. Elegir forma es decidir si el patrón es fuente fija o dato calculado. Use literales para patrones fijos y el constructor para patrones en ejecución.

**Bloques de construcción de patrones**: Clases como [a-z] agrupan alternativas en una posición, cuantificadores como +, *, ? y {2,4} controlan la repetición, y anclas ^ y $ fijan coincidencias a los límites del texto. El punto coincide con todo menos terminadores de línea, salvo flag s. Componerlos expresa la regla del identificador. Construya patrones con clases, cuantificadores y anclas deliberadamente.

**Flags**: Las flags modifican la coincidencia: g activa búsqueda global, i ignora mayúsculas, m cambia anclas de línea, s permite al punto cruzar líneas, u activa unicode y y fija coincidencias en lastIndex. Forman parte del valor de la expresión y afectan a los métodos, sobre todo al estado global. Declararlas por tarea evita resultados alternantes en bucles. Elija las flags según la tarea e indique sus efectos secundarios en métodos.

### Cómo encajan las piezas

**test y exec**: Test devuelve un booleano sobre si existe coincidencia; exec devuelve detalles (índice y grupos de captura) o null. Con flag global, ambos reanudan desde lastIndex y lo actualizan, causa de resultados alternantes en bucles repetidos. Reiniciar lastIndex o evitar el estado global arregla validadores con bucle. Use test para booleanos y exec para detalles, vigilando lastIndex.

**Grupos de captura**: Los paréntesis crean grupos cuyo texto devuelve exec en un arreglo tras la coincidencia completa. Los grupos sin captura (?:...) agrupan sin ranura de captura. La numeración sigue el orden de apertura, clave al predecir índices de extracción. Prediga las posiciones de captura desde ese orden.

**Escape en patrones en ejecución**: Construir desde texto arbitrario exige escapar metacaracteres u el texto se leerá como sintaxis de patrón. Las barras no necesitan escape en constructor; los literales exigen cuidado con el delimitador. Patrones dinámicos sin escape causan coincidencias y errores sorprendentes. Escape el texto literal antes de usarlo como patrón.

| Herramienta | Resultado | Efecto del estado global |
|---|---|---|
| test | booleano | avanza lastIndex cuando es global |
| exec | arreglo de coincidencia o null | avanza lastIndex cuando es global |
| Literal /x/g | valor RegExp | arrastra lastIndex entre llamadas |
| new RegExp(str) | RegExp desde datos | mismas reglas de flags |

### Comprobar su comprensión

Escriba el patrón del identificador por etapas y pruebe cada etapa contra un corpus pequeño antes de añadir el siguiente elemento. Empiece con una sola clase de carácter permitido, añada después el requisito de letra inicial, luego el cuantificador de repetición y por último las anclas. Registrar qué entradas del corpus acepta cada etapa muestra exactamente qué bloque impone qué regla. Un segundo ejercicio llama a una prueba global tres veces sobre la misma entrada válida e imprime lastIndex tras cada llamada. Observar el patrón alternante de true y false, y arreglarlo reiniciando lastIndex o dejando la flag global para validar, convierte una trampa notoria en un mecanismo con nombre, reconocible a primera vista en código de escenario.

Cuando un bucle `exec` llega al final de `a12 b34`, la última llamada devuelve null y restablece `lastIndex` de una expresión global. Si otro llamador reutiliza la misma expresión antes de que termine el bucle, ese estado compartido puede cambiar la siguiente posición de coincidencia. Mantenga el estado de extracción local a una operación y evite flags globales en validadores booleanos. Una prueba con entrada repetida detecta tanto el índice residual como el uso compartido accidental entre solicitudes.

## Cómo funciona en la práctica

Las anclas y una clase de caracteres validan identificadores, y después un patrón global se ejecuta repetidamente sobre el texto registrando el texto y la posición de cada coincidencia.

```js
const idPattern = /^[A-Za-z][A-Za-z0-9_]*$/;
console.log(idPattern.test("user_42"), idPattern.test("2user"));
const globalPattern = /[0-9]+/g;
const text = "a12 b34";
let match;
while ((match = globalPattern.exec(text)) !== null) {
  console.log(match[0], match.index);
}
```

La prueba acepta user_42 y rechaza 2user: el patrón anclado exige letra inicial antes de la continuación permitida. El bucle exec avanza por lastIndex global y registra 12 en el índice 1 y 34 en el 4. Sin flag global repetiría para siempre la primera coincidencia; una prueba global en validación alternaría resultados por lastIndex residual. El examen explora forma de construcción, anclas, flags y extracción como decisiones separadas, y nombrar lastIndex resuelve trampas de bucle que la prosa pasa por alto.

### Seguimiento diagnóstico

La misma expresión global devuelve false en la segunda llamada a `.test()` con el mismo identificador válido. Revise los flags de la expresión regular y `lastIndex`; las expresiones globales y sticky mantienen estado entre pruebas. Para validar un booleano, quite el flag `g` o restablezca `lastIndex` antes de cada prueba. Para extraer coincidencias, conserve el flag global e itere con `exec`, observando cada coincidencia y posición hasta que devuelva null. No comparta un validador global entre solicitudes sin restablecer su estado, porque el resultado puede depender de la llamada anterior.

:::predict Un patrón global acepta un identificador válido una vez y luego rechaza el mismo valor en `.test()`. ¿Qué estado debe comprobarse?
Revise `lastIndex` y el flag `g` o `y`. Quite esos flags para validación booleana o restablezca `lastIndex`; para extracción global, use `exec` hasta null. Pruebe llamadas repetidas con la misma entrada válida.
:::

:::warning Errores comunes
- **Construir patrones desde texto de usuario sin escapar.** Los metacaracteres se vuelven sintaxis y cambian la coincidencia.
- **Usar una expresión global para pruebas repetidas de validación.** El lastIndex arrastrado alterna entradas idénticas entre aprobado y suspendido.
- **Olvidar las anclas en la validación de toda la cadena.** Sin anclas, un patrón halla una subcadena válida en texto inválido.
- **Esperar que el punto coincida con saltos de línea por defecto.** El punto excluye terminadores de línea salvo flag s.
- **Contar grupos de captura sin comprobar el orden de paréntesis.** Los índices siguen el orden de apertura, incluidos anidados.
:::

:::exam-lens Enfoque del examen
- Elija la forma literal frente a constructor según si el patrón es fijo o calculado.
- Prediga resultados de test y exec con anclas, clases, cuantificadores y flags.
- Explique el avance de lastIndex para expresiones globales y fijas en bucles.
- Extraiga coincidencias completas y grupos de captura con sus índices desde resultados de exec.
:::

## Resumen

- **Literales frente a constructor**: Use literales para patrones fijos y el constructor para patrones en ejecución.
- **Bloques de construcción de patrones**: Construya patrones con clases, cuantificadores y anclas deliberadamente.
- **Flags**: Elija las flags según la necesidad de la tarea e indique sus efectos secundarios en métodos.
- **test y exec**: Use test para booleanos y exec para detalles, vigilando lastIndex.
- **Grupos de captura**: Prediga las posiciones de captura desde el orden de paréntesis de apertura.
- **Escape en patrones en ejecución**: Escape el texto literal antes de usarlo como patrón en ejecución.
