---
id: jsa-l-4.2b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.2
lang: es
title: Enlace de contexto y funciones de orden superior con decoradores
summary: Fije receptores con bind, pase funciones como valores a funciones de orden superior y componga comportamiento con decoradores estilo
  envoltorio.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Function/bind
  title: Function.prototype.bind() (MDN)
  checked: 2026-12-09
  expect:
  - bind()
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Arrow_functions
  title: Arrow functions (MDN)
  checked: 2026-12-09
  expect:
  - arrow functions
- url: https://developer.mozilla.org/en-US/docs/Glossary/Closure
  title: Closure (MDN)
  checked: 2026-12-09
  expect:
  - closure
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
Un objeto botón registra su propio método como manejador de eventos, y el manejador pierde su receptor cuando dispara el evento. Un auxiliar de reintentos debe aceptar una función de operación y llamarla varias veces sin duplicar código de bucle. Un envoltorio de registro necesita después observar llamadas a otra función conservando sus argumentos, receptor y valor devuelto. El ticket pide arreglos de enlace de contexto, composición con funciones de orden superior y un envoltorio decorador que cambie la observación sin cambiar el comportamiento.
:::

## Lo que necesita saber

### Ideas centrales

**Funciones como valores**: Un valor de función se puede guardar, pasar como argumento, devolver e invocar después por un poseedor. Las funciones de orden superior son las que aceptan o devuelven funciones, y permiten flujo de control compartido como repetición, mapeo y políticas de reintento. Tratar las funciones como valores ordinarios explica el registro de manejadores y el diseño de bibliotecas basado en callbacks. Pase y devuelva valores de función para compartir el flujo de control en auxiliares.

**Pérdida del receptor en callbacks**: Registrar un método de objeto como referencia simple a función pierde el receptor cuando quien registra lo llama después sin receptor. El método lee entonces campos this desde el contexto equivocado o lanza error en modo estricto. El fallo está en la extracción al registrar, no solo en el sitio posterior de invocación. Enlace los receptores al registrar cuando los manejadores necesiten contexto de objeto.

**Function.prototype.bind**: Bind devuelve una función nueva prefijada con un valor this elegido y argumentos iniciales opcionales. El receptor enlazado sobrevive a llamadas simples posteriores, lo que repara el registro de manejadores de eventos. Reenlazar una función enlazada no puede sustituir su receptor original, así que las decisiones de enlace son duraderas una vez tomadas para ese envoltorio. Fije un receptor de forma persistente con bind en el punto de extracción.

### Cómo encajan las piezas

**Invocación con call y apply**: Call y apply invocan una función de inmediato con un receptor suministrado, aplicando argumentos desempaquetados o como arreglo, respectivamente. Convienen para préstamos de una sola vez y para reenviar listas variables de argumentos. Bind difiere al producir una función configurada reutilizable en lugar de invocar al instante. Invoque de inmediato con call o apply, y configure para después con bind.

**Auxiliares de repetición de orden superior**: Un auxiliar como repeat(fn, times) centraliza el control de bucle mientras la función suministrada aporta el comportamiento por paso. Quienes llaman componen comportamiento eligiendo funciones en lugar de copiar bucles. Los argumentos de callback también pueden incluir información de índice o intento para políticas más ricas. Centralice el flujo de control en auxiliares y suministre el comportamiento como funciones.

**Envoltorios decoradores**: Un patrón decorador envuelve una función con otra que añade observación o transformación alrededor de la llamada original. El envoltorio reenvía argumentos y receptor con invocación estilo apply y devuelve el resultado original. Los envoltorios de registro, tiempos y caché siguen esta forma sin modificar la definición de la función envuelta. Envuelva el comportamiento alrededor de una llamada reenviando receptor y resultado.

| Técnica | Momento | Control del receptor |
|---|---|---|
| call | inmediato | suministrado al invocar |
| apply | inmediato con argumentos de arreglo | suministrado al invocar |
| bind | devuelve función nueva | fijo en la función enlazada |
| Auxiliar de orden superior | decide quien llama | los callbacks reciben contexto del auxiliar |

### Comprobar su comprensión

Reproduzca primero la pérdida del receptor extrayendo un método de objeto a una variable y llamándolo simplemente en modo estricto, y registre el error lanzado o la lectura equivocada. Repare después la misma llamada de tres maneras en fragmentos separados: una flecha envoltorio que llama al método en su objeto, una llamada explícita con el receptor, y bind en el momento de extracción. Comparar las tres reparaciones muestra qué contextos encaja cada técnica, porque bind conviene a manejadores guardados mientras call conviene a invocación inmediata. Después envuelva una función simple con registro y confirme que argumentos, resultados dependientes del receptor y valores devueltos pasan intactos. Esa comprobación de paso es la prueba de aceptación de los envoltorios decoradores en preguntas de escenario, donde el reenvío roto es el fallo plantado.

## Cómo funciona en la práctica

El auxiliar repeat impulsa una función de elevar al cuadrado suministrada, bind conserva el receptor account para llamadas simples posteriores, y el envoltorio de registro reenvía la llamada observando su resultado.

```js
function repeat(fn, times) {
  const results = [];
  for (let i = 0; i < times; i++) results.push(fn(i));
  return results;
}
const account = {
  balance: 20,
  read() { return this.balance; }
};
const boundRead = account.read.bind(account);
function withLog(fn) {
  return function(...args) {
    const out = fn.apply(this, args);
    console.log("saw", out);
    return out;
  };
}
console.log(repeat((i) => i*i, 3), boundRead());
console.log(withLog(boundRead)());
```

El auxiliar repeat devuelve 0, 1 y 4 porque el callback suministrado calcula cuadrados para los índices 0 a 2. El lector enlazado devuelve 20 aunque se llame como variable simple, porque bind fijó el receptor account al crearlo. El envoltorio de registro invoca la función enlazada mediante apply con el receptor y los argumentos del envoltorio, registra el resultado observado y lo devuelve intacto a quien llama. Las preguntas del examen superponen esos mecanismos preguntando qué lee un manejador tras registrarse, qué devuelve un auxiliar para entradas dadas y si un envoltorio conserva resultados. Separar los pasos de fijar, invocar y envolver responde cada capa sin confundirlas.

### Seguimiento diagnóstico

Un manejador de botón separado lee `undefined` para el saldo, mientras `account.read()` devuelve 20. El método se llama sin su receptor original. Confirme si el registro almacena una función enlazada o un cierre que llama al método sobre el objeto account. En un decorador general, revise si reenvía argumentos y receptor con `apply` y devuelve el resultado original. Pruebe una llamada simple como evento y otra explícita con argumentos; el registro debe observar el comportamiento sin sustituirlo. No arregle el receptor copiando el saldo a una variable global.

:::predict `account.read()` devuelve 20, pero el manejador separado lee `undefined`. ¿Qué evidencia identifica el problema?
Compare el receptor de la llamada directa con el de la llamada separada. Enlace el método o use un cierre que lo invoque sobre `account`. Para los envoltorios, verifique que `apply` reenvíe receptor y argumentos y que se devuelva el resultado original.
:::

:::warning Errores comunes
- **Registrar métodos de objeto sin bind.** Los receptores se pierden al extraer, así que los manejadores fallan cuando bibliotecas los invocan después.
- **Confundir bind con invocación inmediata.** Bind devuelve una función configurada, mientras call y apply invocan al instante.
- **Intentar reenlazar una función enlazada a un receptor nuevo.** El primer receptor fijo gana en las funciones enlazadas.
- **Escribir envoltorios que pierden argumentos o receptor.** Los decoradores deben reenviar ambos mediante invocación estilo apply para conservar el comportamiento.
- **Duplicar bucles para cada comportamiento de callback.** Los auxiliares de orden superior centralizan el flujo de control y aceptan comportamiento como valores.
:::

:::exam-lens Enfoque del examen
- Repare la pérdida del receptor en manejadores guardados con bind o flechas envoltorio.
- Distinga la invocación inmediata con call y apply de la configuración con bind.
- Prediga resultados de auxiliares cuando los callbacks reciben argumentos de índice o intento.
- Envuelva una función con observación reenviando receptor, argumentos y valor devuelto.
:::

## Resumen

- **Funciones como valores**: Pase y devuelva valores de función para compartir el flujo de control en auxiliares.
- **Pérdida del receptor en callbacks**: Enlace los receptores al registrar cuando los manejadores necesiten contexto de objeto.
- **Function.prototype.bind**: Fije un receptor de forma persistente con bind en el punto de extracción.
- **Invocación con call y apply**: Invoque de inmediato con call o apply, y configure para después con bind.
- **Auxiliares de repetición de orden superior**: Centralice el flujo de control en auxiliares y suministre el comportamiento como funciones.
- **Envoltorios decoradores**: Envuelva el comportamiento alrededor de una llamada reenviando receptor y resultado.
