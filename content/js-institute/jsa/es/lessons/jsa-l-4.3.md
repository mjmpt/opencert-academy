---
id: jsa-l-4.3
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.3
lang: es
title: Iteradores y el protocolo iterable
summary: Implemente el protocolo de iterador con resultados next, consuma iterables con for of y personalice la iteración mediante Symbol.iterator.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Iteration_protocols
  title: Iteration protocols (MDN)
  checked: 2026-12-09
  expect:
  - iteration protocols
  - iterable
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Symbol/iterator
  title: Symbol.iterator (MDN)
  checked: 2026-12-09
  expect:
  - Symbol.iterator
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array
  title: Array (MDN)
  checked: 2026-12-09
  expect:
  - Array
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
Una fuente de datos paginada debe producir registros uno a uno sin cargar todas las páginas en memoria. Un objeto iterador hecho a mano devuelve pares value y done, y un bucle for of lo consume mediante el protocolo iterable. Un objeto de rango necesita después su propia iteración desde un valor inicial hasta un valor final exclusive. El ticket pide mecánica del protocolo, conducción manual con next y un iterable personalizado construido alrededor de Symbol.iterator.
:::

## Lo que necesita saber

### Ideas centrales

**Objetos resultado del iterador**: Un iterador es un objeto con un método next que devuelve objetos resultado con campos value y done. La marca done señala la finalización por separado del valor actual, que puede ser undefined en sí mismo. Quienes consumen se detienen cuando done es true y suelen ignorar el campo value final en secuencias ordinarias. Impulse a quienes consumen mediante pares de resultados value y done.

**Protocolo iterable**: Un iterable es un objeto con un método Symbol.iterator que devuelve un iterador para cada recorrido. Arreglos, cadenas, Maps, Sets y arreglos tipados implementan este protocolo de forma nativa. Los bucles for of y la sintaxis spread consumen objetos mediante este protocolo en lugar de mediante índices. Exponga la iteración aportando Symbol.iterator que devuelva un iterador.

**Consumidores con for of**: Un bucle for of llama repetidamente next en el iterador obtenido de Symbol.iterator hasta que done informa true. Salir del bucle invoca el método return del iterador cuando está presente para limpiar. Los bucles basados en índices siguen siendo posibles, pero los consumidores del protocolo funcionan uniformemente en iterables incorporados y personalizados. Consuma todo tipo de iterable mediante un único patrón for of.

### Cómo encajan las piezas

**Objetos iterables personalizados**: Un objeto de rango puede implementar Symbol.iterator para devolver un iterador nuevo que cierre sobre el estado de posición actual. Cada recorrido llama de nuevo a Symbol.iterator, así que bucles repetidos reinician desde el principio. El estado del iterador vive en el objeto devuelto en lugar de compartirse en el propio iterable. Devuelva un iterador nuevo en cada llamada a Symbol.iterator.

**Conducción manual con next**: Llamar next manualmente revela pasos del protocolo que for of oculta, incluido el resultado final done. La conducción manual conviene a ejercicios y consumidores especializados que necesitan control paso a paso. Los errores lanzados dentro de next se propagan a quien llama manualmente igual que dentro de un bucle. Use llamadas manuales a next para inspeccionar el comportamiento del protocolo paso a paso.

**Consumidores con spread y desestructuración**: El spread en arreglos y la desestructuración de arreglos también consumen iterables mediante el protocolo. Desestructurar un generador o un iterable personalizado extrae exactamente el número de resultados necesario. La conciencia del protocolo cubre así bucles, spreads y patrones con un mecanismo. Reconozca spread y la desestructuración como consumidores del protocolo.

| Participante | Superficie requerida | Produce |
|---|---|---|
| iterable | método Symbol.iterator | iterador por recorrido |
| iterador | método next | pares value y done |
| Bucle for of | entrada iterable | consumidor paso a paso |
| Llamador manual | referencia al iterador | objetos resultado observados |

### Comprobar su comprensión

Conduzca manualmente el iterador de rango en un script de laboratorio llamando a next cinco veces e imprimiendo cada objeto resultado. La secuencia muestra valores con done en false seguidos de un resultado final cuyo done es true y cuyo value está ausente. Esa observación fija el error común de creer que done llega junto con el último valor. Después itere el rango dos veces en el mismo script para confirmar que cada recorrido reinicia, porque Symbol.iterator fabrica un iterador nuevo con estado fresco. Por último, salga de un bucle for of tras dos valores y añada al iterador un método return que registre la limpieza. Observar la llamada de limpieza demuestra el manejo de salida temprana que incluyen las preguntas de escenario al preguntar por generadores e iterables personalizados detenidos a mitad de secuencia.

## Cómo funciona en la práctica

El objeto de rango devuelve un iterador nuevo por recorrido, el bucle for of imprime cada valor hasta done, y spread recoge la misma secuencia en un arreglo.

```js
const range = {
  from: 2,
  to: 5,
  [Symbol.iterator]() {
    let current = this.from;
    const end = this.to;
    return {
      next() {
        return current < end
          ? { value: current++, done: false }
          : { done: true };
      }
    };
  }
};
for (const n of range) console.log(n);
console.log([...range].join(","));
```

El bucle imprime 2, 3 y 4, porque el iterador incrementa su valor current cerrado hasta alcanzar el límite final, y devuelve después un resultado done sin valor. Expandir el rango a un arreglo repite el protocolo desde un iterador nuevo, y une los valores como 2,3,4. Las llamadas manuales a next mostrarían los mismos pares value y done un paso cada vez, incluido el resultado final. Las preguntas del examen aportan objetos del protocolo y piden salida de bucle, contenido de spread o el efecto de salir pronto, y trazar los resultados de next paso a paso resuelve cada caso solo desde la definición del protocolo.

Antes de entregar código con iteradores, pruebe por separado las tres formas de entrada: un iterable incorporado como un arreglo o una cadena, un objeto personalizado con método iterador y un iterador ya agotado. Cada forma puede fallar de modo distinto, y un bucle que funciona con la primera puede no hacer nada en silencio con la tercera. Registrar el conteo de pasos en una prueba hace visible la diferencia e impide que un resultado vacío pase por una lista vacía con éxito.

### Seguimiento diagnóstico

El rango imprime 2, 3 y 4, pero un segundo bucle `for...of` no produce valores porque se guardó un iterador ya agotado. Compare el objeto iterable con el iterador que devuelve su método `Symbol.iterator`. El rango puede crear un iterador nuevo en cada recorrido, pero el estado de `next()` avanza y no se reinicia automáticamente. Compruebe el resultado final `{ done: true }` y si quien llama conservó el iterable o solo el iterador consumido. Pruebe dos recorridos del rango y una secuencia manual de `next()` que termine con `done: true`.

:::predict Un segundo `for...of` sobre el iterador guardado no produce valores, pero spread vuelve a recorrer el rango. ¿Qué distinción lo explica?
El rango es iterable y puede devolver un iterador nuevo; el iterador guardado ya avanzó hasta `done: true`. Conserve el iterable para repetir el recorrido y pruebe tanto recorridos nuevos como el resultado terminal de `next()`.
:::

:::warning Errores comunes
- **Devolver un solo iterador compartido desde Symbol.iterator.** Los recorridos repetidos continuarían desde el estado agotado en lugar de reiniciar.
- **Señalar la finalización solo mediante el valor.** Quienes consumen dependen de la marca done, porque undefined puede ser un valor producido legítimo.
- **Suponer que las cadenas iteran por puntos de código sin comprobar.** La iteración de cadenas sigue puntos de código mediante el protocolo, a diferencia de la indexación por longitud.
- **Olvidar la limpieza al salir pronto del bucle.** Los iteradores pueden definir return para liberarse cuando los bucles se rompen antes del agotamiento.
- **Confundir iterable con iterador.** Los iterables fabrican iteradores, mientras que los iteradores producen paso a paso mediante next.
:::

:::exam-lens Enfoque del examen
- Trace objetos resultado de next en una secuencia manual de iteración hasta completarla.
- Implemente Symbol.iterator devolviendo un iterador nuevo por recorrido.
- Prediga resultados de for of, spread y desestructuración para un iterable personalizado.
- Indique el efecto de romper un bucle antes del agotamiento del iterador.
:::

## Resumen

- **Objetos resultado del iterador**: Impulse a quienes consumen mediante pares de resultados value y done.
- **Protocolo iterable**: Exponga la iteración aportando Symbol.iterator que devuelva un iterador.
- **Consumidores con for of**: Consuma todo tipo de iterable mediante un único patrón for of.
- **Objetos iterables personalizados**: Devuelva un iterador nuevo en cada llamada a Symbol.iterator.
- **Conducción manual con next**: Use llamadas manuales a next para inspeccionar el comportamiento del protocolo paso a paso.
- **Consumidores con spread y desestructuración**: Reconozca spread y la desestructuración como consumidores del protocolo.
