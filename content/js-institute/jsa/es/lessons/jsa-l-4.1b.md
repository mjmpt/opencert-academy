---
id: jsa-l-4.1b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-4.1
lang: es
title: Desestructuración de objetos y parámetros de objeto de opciones
summary: Desestructure objetos y arreglos con predeterminados y renombrado, y use después un solo parámetro de objeto de opciones para argumentos
  nombrados legibles.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Functions/Rest_parameters
  title: Rest parameters (MDN)
  checked: 2026-12-09
  expect:
  - rest parameters
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Spread_syntax
  title: Spread syntax (MDN)
  checked: 2026-12-09
  expect:
  - spread syntax
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
  title: Object (MDN)
  checked: 2026-12-09
  expect:
  - Object
  - properties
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
Una función de gráficos toma históricamente seis parámetros posicionales para anchura, altura, título, tema, locale y flags de animación. Quienes llaman intercambian rutinariamente tema y locale, y producen salida incorrecta sin errores. Una refactorización acepta un solo objeto de opciones y lo desestructura dentro de la función con predeterminados para campos opcionales. Un segundo sitio de llamada usa desestructuración de arreglos con posiciones saltadas y una cola rest. El ticket exige patrones de desestructuración, renombrado, predeterminados y diseño de objeto de opciones que impida intercambios posicionales.
:::

## Lo que necesita saber

### Ideas centrales

**Fundamentos de la desestructuración de objetos**: La desestructuración de objetos extrae propiedades nombradas en variables con un patrón, y coincide por nombre de propiedad en lugar de por posición. Las propiedades ausentes producen undefined, salvo que el patrón suministre un predeterminado. Las variables extraídas son enlaces nuevos, así que la mutación posterior del objeto fuente sigue las reglas normales de referencias para valores anidados. Empareje los nombres desestructurados exactamente con los nombres de propiedad fuente.

**Renombrado y predeterminados**: Dos puntos en un patrón renombra la variable local manteniendo el nombre fuente como clave. Un predeterminado tras un signo igual se aplica cuando el valor extraído es undefined. Renombrar más predeterminados expresa en una sola declaración tanto el nombre de la interfaz externa como la preferencia de nombre local. Use renombrado con dos puntos para nombres locales y predeterminados con igual para casos undefined.

**Desestructuración de arreglos**: La desestructuración de arreglos coincide por posición, puede saltar entradas con huecos vacíos, recoger colas con rest y suministrar predeterminados por posición. Los patrones anidados desestructuran elementos que son a su vez arreglos u objetos. La coincidencia por posición hace silenciosos los errores de orden, así que los patrones de arreglo convienen a datos ordenados estilo tupla. Siga las posiciones con cuidado en patrones de arreglo, incluidos los huecos saltados.

### Cómo encajan las piezas

**Desestructuración anidada**: Los patrones pueden anidarse para alcanzar campos profundos en una declaración, y extraer directamente valores hoja. Cada nivel debe existir o suministrar un patrón de objeto predeterminado, para evitar leer propiedades de undefined. Existen alternativas con encadenamiento opcional para lecturas únicas, mientras que los patrones anidados convienen a declaraciones que necesitan varias hojas a la vez. Proteja los patrones anidados cuando puedan faltar objetos intermedios.

**Parámetros de objeto de opciones**: Un solo parámetro de objeto de opciones convierte argumentos posicionales en campos nombrados, y elimina errores de intercambio entre valores del mismo tipo. Desestructurar el parámetro con predeterminados da una firma limpia y campos extensibles. Quienes llaman escriben los nombres de campo en el sitio de llamada, lo que hace visible la intención en revisión. Prefiera un único objeto de opciones desestructurado para muchos ajustes opcionales.

**Patrones de intercambio y rest**: La desestructuración de arreglos admite el idioma clásico de intercambio sin temporal para dos variables. Los elementos rest en patrones recogen propiedades o elementos restantes en un contenedor nuevo. El rest de objeto omite las claves extraídas del resto, lo que conviene para excluir campos conocidos reenviando lo demás. Use rest en patrones para recoger lo que quede tras la extracción nombrada.

| Parte del patrón | Efecto |
|---|---|
| {theme} | enlaza la propiedad theme |
| {theme: mode} | enlaza theme como mode local |
| {theme = "dark"} | predeterminado cuando es undefined |
| [first, , third] | salta la segunda posición |
| {...rest} | recoge las propiedades propias restantes |

### Comprobar su comprensión

Refactorice en un ejercicio de laboratorio una función posicional de seis parámetros convirtiendo la firma a un objeto de opciones desestructurado y actualizando dos sitios de llamada que intercambiaban argumentos intencionalmente. Las llamadas convertidas producen ahora salida correcta, porque los nombres de campo viajan con los valores. Después desestructure el mismo objeto de opciones con un campo ausente, un campo undefined explícito y un campo null, y registre qué predeterminados se activan. Undefined activa predeterminados en desestructuración igual que en parámetros, mientras null no, y enlaza null en su lugar. Ese trío de llamadas es una referencia compacta para el manejo de opciones. Una pasada final usa rest de objeto para excluir un campo conocido reenviando los ajustes restantes, lo que muestra cómo extracción y reenvío se componen en un patrón.

## Cómo funciona en la práctica

El parámetro de opciones se desestructura con predeterminados y renombrado, mientras que el patrón de arreglo salta una posición y recoge la cola con rest.

```js
function chart({ width = 640, title = "Untitled", theme: mode = "light" }) {
  return [width, title, mode];
}
console.log(chart({ title: "Sales", theme: "dark" }));
const [lead, , third, ...tail] = [1, 2, 3, 4, 5];
console.log(lead, third, tail);
```

La llamada a chart omite width, así que se aplica el predeterminado 640; renombra theme a la variable local mode y conserva el title suministrado. El patrón de arreglo enlaza 1 y 3 saltando la segunda posición, y rest recoge 4 y 5 en tail. Ningún intercambio posicional entre theme y locale puede ocurrir en la forma de opciones, porque los campos se nombran en el sitio de llamada. Las preguntas del examen combinan renombrado, predeterminados activados por undefined, posiciones saltadas y recolección con rest, y cada elemento se predice leyendo la gramática del patrón en lugar de recordar ejemplos completos. Declarar primero el contrato del patrón vuelve rutinarias esas predicciones.

En revisión, pregunte una cosa sobre el objeto de opciones: qué ocurre cuando quien llama lo omite por completo, y qué ocurre cuando contiene un nombre que la función no conoce. Un predeterminado de objeto vacío responde al primer caso, y una lista explícita de nombres admitidos responde al segundo. Desestructurar con predeterminados da entonces a cada opción un valor predecible. Esa pequeña disciplina convierte un parámetro flexible en una interfaz documentada, y hace visible el mal uso en pruebas en lugar de silencioso en el comportamiento de producción.

### Seguimiento diagnóstico

Una llamada a chart omite todo el argumento de opciones y falla antes de aplicar los predeterminados de width o title. Los predeterminados de propiedades no protegen un parámetro de objeto ausente. Compare la firma con la forma de llamada: dé al parámetro completo un objeto vacío predeterminado y conserve luego los predeterminados de cada campo en el patrón. Revise también los nombres de opción admitidos, porque los campos desconocidos se ignoran salvo que la función los valide. Pruebe objeto omitido, objeto vacío, campos explícitamente undefined y un campo mal escrito para hacer observable el contrato.

:::predict Llamar `chart()` falla antes de aplicar los predeterminados de propiedades, mientras que `chart({})` funciona. ¿Qué firma y pruebas deben revisarse?
Dé al parámetro completo de opciones un objeto vacío predeterminado y mantenga los predeterminados por propiedad. Pruebe sin argumento, objeto vacío, undefined explícito y un campo desconocido o mal escrito; los predeterminados de propiedades no protegen un objeto ausente.
:::

:::warning Errores comunes
- **Intercambiar argumentos posicionales del mismo tipo.** Los objetos de opciones eliminan la ambigüedad nombrando campos en los sitios de llamada.
- **Esperar que los predeterminados de desestructuración se activen con null.** Los predeterminados se aplican solo a extracciones undefined, así que null enlaza como null.
- **Saltar posiciones sin contar.** Los huecos vacíos en patrones de arreglo aún avanzan el contador de posición.
- **Desestructurar rutas anidadas a través de objetos ausentes.** Los valores intermedios undefined lanzan error salvo que se suministren predeterminados o protecciones.
- **Renombrar sin seguir los nombres fuente.** El lado izquierdo de dos puntos es la clave de propiedad, mientras que el derecho es solo el nombre de la variable local.
:::

:::exam-lens Enfoque del examen
- Extraiga campos nombrados con renombrado y predeterminados en patrones de objeto.
- Prediga resultados de patrones de arreglo con huecos saltados, predeterminados y colas rest.
- Sustituya muchos parámetros posicionales por un objeto de opciones desestructurado.
- Recoja propiedades restantes con rest de objeto tras la extracción nombrada.
:::

## Resumen

- **Fundamentos de la desestructuración de objetos**: Empareje los nombres desestructurados exactamente con los nombres de propiedad fuente.
- **Renombrado y predeterminados**: Use renombrado con dos puntos para nombres locales y predeterminados con igual para casos undefined.
- **Desestructuración de arreglos**: Siga las posiciones con cuidado en patrones de arreglo, incluidos los huecos saltados.
- **Desestructuración anidada**: Proteja los patrones anidados cuando puedan faltar objetos intermedios.
- **Parámetros de objeto de opciones**: Prefiera un único objeto de opciones desestructurado para muchos ajustes opcionales.
- **Patrones de intercambio y rest**: Use rest en patrones para recoger lo que quede tras la extracción nombrada.
