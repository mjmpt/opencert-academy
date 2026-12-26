---
id: jsa-l-3.3b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-3.3
lang: es
title: Métodos de cadena impulsados por expresiones regulares
summary: Haga coincidir, sustituya, busque y divida cadenas con métodos de patrón, maneje la sustitución de capturas en los reemplazos y elija
  entre argumentos de cadena y de patrón.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/match
  title: String.prototype.match() (MDN)
  checked: 2026-12-09
  expect:
  - match()
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/String/replace
  title: String.prototype.replace() (MDN)
  checked: 2026-12-09
  expect:
  - replace()
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/RegExp
  title: RegExp (MDN)
  checked: 2026-12-09
  expect:
  - regular expression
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
Un script de limpieza extrae códigos de producto de texto libre, redacta grupos de dígitos con forma de tarjeta, halla la posición de un separador y divide una fila con comas entrecomilladas. Los argumentos de cadena en línea sirven en casos simples, pero la sustitución de capturas y la división con patrones exigen reglas precisas. El ticket pide los cuatro métodos frente a patrones, sus valores devueltos y cuándo los argumentos simples son más seguros.
:::

## Lo que necesita saber

### Ideas centrales

**match y matchAll**: Sin flag global, match devuelve la primera coincidencia con captura e índice. Con flag global devuelve un arreglo de coincidencias completas, sin detalles de grupo. MatchAll exige flag global y produce un iterador detallado por ocurrencia. Elija match, match global o matchAll según el detalle necesario por ocurrencia.

**Replace con capturas**: Replace sustituye la primera coincidencia, o todas con flag global, con cadena o expresión regular. Las cadenas de reemplazo interpretan $1 para grupos de captura y $& para toda la coincidencia. Una función replacer recibe los detalles y devuelve el reemplazo calculado. Indique patrones con signo de dólar o argumentos replacer antes de predecir el reemplazo.

**Posiciones con search**: Search devuelve el índice de la primera coincidencia, o menos uno si nada coincide. Acepta solo expresión regular e ignora la flag global al posicionar. Search responde dónde; test responde si: no se intercambian en validación. Use search para posiciones y test para presencia booleana.

### Cómo encajan las piezas

**Split con patrones**: Split divide en las coincidencias del separador, que puede ser cadena o expresión regular. Un separador de patrón puede consumir espacios o delimitadores circundantes por el propio patrón. Un límite topa las piezas devueltas, y el resto se descarta, no se fusiona. Diseñe el separador para consumir exactamente el delimitador deseado.

**Argumentos de cadena frente a patrón**: Los argumentos simples a replace y split coinciden literalmente, sin escape para delimitadores fijos. Los de patrón ganan clases, cuantificadores y capturas, a costa de escapes para texto literal. Argumentos literales para coma y espacio evitan errores accidentales de patrón. Prefiera argumentos literales cuando separador o destino sea texto fijo.

**Replacers con función**: Un callback replacer recibe la coincidencia completa, grupos de captura, desplazamiento y la cadena entera. Puede formatear cada ocurrencia distinto, como rellenar números o pasar códigos a mayúsculas. Devolver un valor decide cada reemplazo por separado, algo que $ no expresa. Use replacers con callback cuando cada coincidencia necesite reemplazo calculado.

| Método | Efecto global | Devuelve |
|---|---|---|
| match sin g | solo el primero, con detalles | resultado de coincidencia o null |
| match con g | todas las coincidencias completas | arreglo de cadenas |
| replace | primero o todos con g | cadena nueva |
| search | solo primera posición | índice o menos uno |
| split | todos los separadores | arreglo de piezas |

### Comprobar su comprensión

Ejecute el mismo texto con match con y sin flag global y registre la forma de cada resultado, incluidos detalles de grupo e índice. El contraste explica por qué extraer exige elegir la forma necesaria, no tratar match como comportamiento fijo. Después sustituya con patrón de dólar y luego con un callback en mayúsculas, comparando salidas con capturas. Un split final aplica coma literal y luego patrón con espacios, para ver cómo el patrón controla la limpieza. Esos tres contrastes forman una tabla de decisión reproducible bajo presión del examen.

## Cómo funciona en la práctica

La coincidencia global extrae ambos códigos, una sustitución de captura redacta los dígitos conservando las letras, search encuentra la posición de la palabra clave, y un split con patrón consume el espacio opcional tras las comas.

```js
const text = "code AB-12 and CD-34";
const codes = text.match(/[A-Z]{2}-[0-9]{2}/g);
const redacted = text.replace(/([A-Z]{2})-[0-9]{2}/g, "$1-XX");
const at = text.search(/and/);
const parts = "a, b,c".split(/,\s*/);
console.log(codes, redacted, at, parts);
```

La coincidencia global devuelve ambos códigos sin detalle de grupo, ideal para recogerlos. El reemplazo conserva cada par capturado con $1 y escribe XX por los dígitos en ambas ocurrencias. Search devuelve 15, índice de and. Split consume coma y espacios siguientes, y produce piezas limpias sin blancos iniciales. El examen distingue estas formas y reglas de dólar, e incluye argumentos literales donde predecir patrón sería errar. Nombrar método, flag y tipo de argumento fija cada predicción antes de trazar sustituciones.

### Seguimiento diagnóstico

Una rutina de limpieza divide `"a,b",c` por comas y obtiene tres partes, aunque la primera coma está entre comillas. El `.split(/,\s*/)` actual solo maneja una fila sencilla sin comillas; no es un analizador CSV y no mantiene estado de comillas. Use un analizador CSV aprobado para campos entrecomillados y conserve el patrón actual para la entrada sencilla documentada. Por separado, verifique la sustitución de redacción en ambas coincidencias: `$1-XX` conserva las dos letras capturadas y reemplaza los dígitos. Pruebe una cadena sin coincidencias y otra fila con coma entrecomillada para que un caso sencillo no parezca demostrar compatibilidad CSV completa.

:::predict Dividir `"a,b",c` por comas produce tres partes, pero la primera coma está entrecomillada. ¿Qué debe cambiar?
Use un analizador CSV que gestione campos entrecomillados; el patrón simple solo sirve para filas sin comillas. Verifique por separado que `$1-XX` conserva las letras capturadas en cada coincidencia, y pruebe una fila sencilla y otra con coma entrecomillada.
:::

```oca-lab
{
  "id": "jsa-l-3.3b-branch",
  "type": "branch",
  "title": "Redactar códigos sin afirmar compatibilidad CSV",
  "prompt": "Seguir la captura de reemplazo y elegir un analizador para campos entrecomillados.",
  "trademark": "Ejercicio ilustrativo de JavaScript basado en la especificación ECMAScript. OpenCert Academy es independiente de los organismos que mantienen los estándares de JavaScript.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Para `code AB-12 and CD-34`, el reemplazo es `$1-XX`. ¿Cuál es la salida exacta?",
      "choices": [
        {
          "label": "`code $1-XX and $1-XX`; el texto de reemplazo siempre es literal.",
          "verdict": "avoid",
          "outcome": "En una cadena de reemplazo, `$1` representa el primer grupo capturado.",
          "explain": "Verifique el grupo y la sintaxis de reemplazo."
        },
        {
          "label": "`code XX and XX`; la captura se elimina.",
          "verdict": "avoid",
          "outcome": "El reemplazo incluye explícitamente las letras capturadas.",
          "explain": "Trace la cadena de reemplazo de izquierda a derecha."
        },
        {
          "label": "`code AB-XX and CD-XX`; cada `$1` inserta la captura de dos letras.",
          "verdict": "best",
          "outcome": "El resultado sigue las dos coincidencias globales y el token de reemplazo.",
          "explain": "Los dígitos originales se sustituyen en cada caso.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Otra fila es `\"a,b\",c` y debe producir dos campos CSV. ¿Qué debe usar el script?",
      "choices": [
        {
          "label": "Use un analizador CSV que entienda campos entrecomillados; reserve split con regex para la forma documentada sin comillas.",
          "verdict": "best",
          "outcome": "La herramienta elegida coincide con la gramática de entrada.",
          "explain": "La coma dentro de comillas es dato, no separador."
        },
        {
          "label": "Use `.split(/,\\s*/)` y elimine después el campo extra.",
          "verdict": "avoid",
          "outcome": "El split ya perdió el contexto de comillas y los límites correctos.",
          "explain": "Analice las comillas como parte de la sintaxis CSV."
        },
        {
          "label": "Reemplace cada coma por punto y coma antes de dividir.",
          "verdict": "avoid",
          "outcome": "También se cambiaría el delimitador dentro de datos entrecomillados.",
          "explain": "Use un analizador que mantenga el estado de comillas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Esperar detalles de grupo de una coincidencia global.** El match global devuelve solo coincidencias completas; matchAll detalla por ocurrencia.
- **Olvidar el significado de patrones con signo de dólar en reemplazos.** $1 y $& se refieren a capturas y a toda la coincidencia, no a texto literal.
- **Usar search donde pertenece una prueba booleana.** Search devuelve un índice: la presencia necesita test o comparación explícita.
- **Dividir con un patrón que deja espacios del delimitador.** El patrón separador debe consumir los espacios del delimitador.
- **Escapar innecesariamente texto literal fijo en patrones.** Los argumentos de cadena a replace y split ya coinciden literalmente.
:::

:::exam-lens Enfoque del examen
- Prediga match con y sin flag g, más la iteración de matchAll.
- Trace reemplazos con patrones de dólar y replacers con callback.
- Elija search para posiciones y test para preguntas de presencia en código de validación.
- Diseñe separadores de split literales o de patrón, y prediga las piezas.
:::

## Resumen

- **match y matchAll**: Elija match, match global o matchAll según el detalle necesario por ocurrencia.
- **Replace con capturas**: Indique patrones con signo de dólar o argumentos replacer antes de predecir el texto de reemplazo.
- **Posiciones con search**: Use search para posiciones y test para presencia booleana.
- **Split con patrones**: Diseñe el patrón separador para consumir exactamente el texto delimitador deseado.
- **Argumentos de cadena frente a patrón**: Prefiera argumentos de cadena literales cuando el separador o el destino sea texto fijo.
- **Replacers con función**: Use replacers con callback cuando cada coincidencia necesite texto de reemplazo calculado.
