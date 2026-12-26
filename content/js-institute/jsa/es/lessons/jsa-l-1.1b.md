---
id: jsa-l-1.1b
exam: jsa
exam_version: 'syllabus last updated 2025-09-22, aligned with JSA-41-01 (status: Active)'
objective_ids:
- jsa-1.1
lang: es
title: Claves de propiedad, pruebas de pertenencia y patrones de acceso seguro
summary: Convierta las claves a cadenas de forma predecible, compruebe la pertenencia propia y heredada y lea campos que quizá falten sin errores
  accidentales.
origin: ai-draft
sources:
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object
  title: Object (MDN)
  checked: 2026-12-09
  expect:
  - Object
  - properties
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Object/hasOwn
  title: Object.hasOwn() (MDN)
  checked: 2026-12-09
  expect:
  - Object.hasOwn
- url: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/in
  title: in operator (MDN)
  checked: 2026-12-09
  expect:
  - in operator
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
Un cargador de configuración combina valores predeterminados con ajustes del usuario. Un ajuste llamado `2fa` y otro llamado `true` llegan como datos, y el cargador debe guardarlos sin colisiones. Un segundo módulo comprueba si existe una marca leyendo su valor, y una marca en false explícito se confunde con una ausente. Un tercer sitio lee un ajuste anidado por una cadena de objetos posibles y falla si falta un objeto intermedio. El ticket exige una explicación única y coherente de conversión de claves, pertenencia y lectura segura de opcionales en objetos planos.
:::

## Lo que necesita saber

### Ideas centrales

**Claves de propiedad**: Las claves son cadenas o símbolos, y las numéricas se convierten en cadenas al usarse en un objeto. Así, 1 y "1" se dirigen a la misma propiedad en un objeto plano, a diferencia de un Map, donde son distintas. Por eso las claves procedentes de datos deben tratarse como texto aunque parezcan numéricas. Indique que en objetos planos las claves se vuelven cadenas; en Map conservan su tipo.

**Propiedades propias frente a heredadas**: Una propia pertenece al objeto; una heredada se encuentra recorriendo la cadena de prototype. El acceso alcanza lo heredado de forma transparente y oculta la diferencia hasta usar pertenencia o enumeración. Los métodos de Object.prototype, como toString, son alcanzables en objetos planos por esa razón. Distinga lo alcanzable por acceso de lo que pertenece al objeto.

**El operador in**: El operador in informa de si una propiedad existe en algún punto de la cadena de prototype, propia o heredada. Responde la pregunta de existencia que una lectura de valor no responde, incluso si la propiedad vale undefined o false. Su amplitud es su límite: nombres heredados como toString dan true en objetos ordinarios. Use in cuando la presencia heredada cuente como presencia.

### Cómo encajan las piezas

**Object.hasOwn**: Object.hasOwn informa solo de la presencia propia e ignora la cadena de prototype. Sirve para validación que debe saber si los datos aportaron el campo, en vez de heredarlo como predeterminado. Comparar in y hasOwn en el mismo objeto muestra la distinción en un experimento. Use hasOwn cuando solo cuenten los campos del propio objeto.

**Nombres de propiedad calculados**: Los nombres calculados de un literal, con corchetes alrededor de una expresión, evalúan esa expresión al crear el objeto y la usan de clave. Así se crean propiedades conocidas solo mientras corre el literal, como un nombre leído de un formulario. El resultado sigue las reglas normales de conversión para la propiedad nueva. Use nombres calculados cuando la clave se decida al crear el literal.

**Lecturas con encadenamiento opcional**: El encadenamiento opcional con ?. detiene la cadena y produce undefined si un valor intermedio es null o undefined. Evita el fallo común de leer una propiedad de un objeto ausente y deja intactos los valores presentes. No crea propiedades ausentes ni convierte undefined en un predeterminado. Use encadenamiento opcional para proteger la cadena y maneje undefined explícitamente.

| Prueba o acceso | Ve lo heredado | Ve solo lo propio | Resultado si falta |
|---|---|---|---|
| obj.key | sí |  | undefined |
| "key" in obj | sí |  | false |
| Object.hasOwn(obj, "key") |  | sí | false |
| Object.keys(obj) |  | sí | arreglo vacío |

### Comprobar su comprensión

Construya una tabla pequeña de pertenencia para un objeto con una marca propia false, una propia undefined y ningún campo más. Para cada marca registre el valor leído, los resultados de in y hasOwn, y si la clave aparece en Object.keys. La marca false se lee false y supera ambas pruebas de presencia; la marca undefined se lee undefined y también las supera; una ausente de verdad falla ambas. Esa tabla facilita luego el patrón del examen: el valor describe contenido, la pertenencia describe presencia y la enumeración, las claves propias presentes. Una segunda pasada con toString muestra el cuidado que exigen los nombres heredados en pruebas pensadas para validar datos aportados.



## Cómo funciona en la práctica

El ejemplo guarda claves con forma numérica y booleana, contrasta pertenencia con prototype y solo propia, y lee un campo anidado inexistente.

```js
const settings = { 2: "two", true: "yes" };
settings[1] = "none";
const hasTwo = "2" in settings;
const ownMissing = Object.hasOwn(settings, "toString");
const nested = settings.ui?.theme;
console.log(settings["2"], hasTwo, ownMissing, nested);
console.log(Object.keys(settings));
```

Las claves 2 y 1 quedan como cadenas "2" y "1": leer settings["2"] devuelve two y la pertenencia de "2" es true. Object.hasOwn da false para toString aunque settings.toString sea alcanzable por el prototype, lo que prueba que acceso y propiedad responden preguntas distintas. La cadena opcional settings.ui?.theme da undefined en lugar de TypeError porque ui falta, y quien llama aún debe decidir qué significa undefined al mostrar. Object.keys confirma las claves como cadenas. El examen explota cada capa por separado (conversión de claves, alcance heredado, pertenencia propia, lectura protegida), y mezclarlas produce respuestas incorrectas seguras.


### Diagnóstico práctico: false está configurado, no ausente

Un cargador de configuración hereda un valor predeterminado enabled: true. Un usuario proporciona explícitamente enabled: false para desactivar una función, pero la combinación usa if (settings.enabled) para comprobar la presencia. El valor falso no satisface la condición, por lo que el cargador recurre al true heredado y activa la función. Es un defecto de pertenencia, no de conversión de claves. La propiedad está presente en el objeto de configuración aunque su valor sea falso.

El ejemplo hace visible la diferencia. Antes de eliminar la sobrescritura propia, tanto in como Object.hasOwn devuelven verdadero y la lectura devuelve falso. Después de eliminarla, in sigue siendo verdadero porque el prototipo proporciona un valor predeterminado, mientras que Object.hasOwn pasa a falso y la lectura devuelve el true heredado. Una capa de configuración debe usar Object.hasOwn para determinar si el usuario proporcionó el campo y luego conservar su valor incluso cuando sea falso. Use in solo si la presencia heredada forma parte deliberada del contrato.

El mismo cargador recibe claves como 2fa o true desde datos. Las claves de objetos convierten los valores numéricos y booleanos en cadenas, mientras que Map conserva el tipo original de la clave. Normalice en el límite cuando el contrato exija claves de texto y no use la veracidad para inferir presencia. En lecturas anidadas opcionales, el encadenamiento opcional evita un error cuando falta un objeto intermedio, pero el resultado aún requiere una decisión explícita de valor alternativo o validación. Pruebe por separado los casos de valor propio falso, propio indefinido, valor predeterminado heredado y ausencia completa.

Para el JSON entrante, trate la normalización de claves como parte del esquema y no como una conversión incidental de JavaScript. Un número y su forma de texto colisionan como claves de un objeto simple, por lo que una migración que cambie uno por otro puede sobrescribir datos. Si la aplicación debe distinguir los tipos, use Map o normalícelos en cadenas distintas y documentadas antes de crear el objeto.

```js
const defaults = { enabled: true };
const settings = Object.create(defaults);
settings.enabled = false;
console.log("enabled" in settings, Object.hasOwn(settings, "enabled"), settings.enabled);
delete settings.enabled;
console.log("enabled" in settings, Object.hasOwn(settings, "enabled"), settings.enabled);
```

```text
true true false
true false true
```

:::predict Evidencia: el usuario proporciona enabled: false, pero una prueba de veracidad usa el valor heredado enabled: true. ¿Qué comprobación debe controlar la combinación?
Use Object.hasOwn(settings, "enabled") para detectar el campo proporcionado por el usuario y conservar su valor falso. Use in solo cuando también deba contar la presencia heredada.
:::

```oca-lab
{
  "id": "jsa-l-1.1b-own-membership",
  "type": "branch",
  "title": "Conservar un valor de configuración false explícito",
  "prompt": "Use la evidencia de propiedad propia para decidir si el valor suministrado sobrescribe el predeterminado.",
  "start": "presence",
  "nodes": {
    "presence": {
      "prompt": "Un usuario proporciona enabled: false, pero el cargador usa una prueba de veracidad y lee el valor heredado true. ¿Qué debe determinar si el usuario proporcionó el campo?",
      "choices": [
        {
          "label": "Use Object.hasOwn(settings, 'enabled') y conserve el valor false almacenado.",
          "verdict": "best",
          "outcome": "El ajuste explícito del usuario sobrescribe el predeterminado heredado.",
          "explain": "La presencia es distinta de la veracidad y del valor leído.",
          "next": "fallback"
        },
        {
          "label": "Mantenga if (settings.enabled), porque false significa que no hay ajuste.",
          "verdict": "avoid",
          "outcome": "El valor heredado true puede activar incorrectamente la función.",
          "explain": "Un valor false sigue siendo una propiedad propia presente."
        },
        {
          "label": "Use Object.keys(defaults) para decidir si el usuario proporcionó el ajuste.",
          "verdict": "avoid",
          "outcome": "El objeto de valores predeterminados no indica qué claves proporcionó el usuario.",
          "explain": "Compruebe la pertenencia propia en el objeto settings real."
        }
      ]
    },
    "fallback": {
      "prompt": "El ajuste puede faltar y settings.ui también puede no existir. ¿Cómo debe manejarse la lectura anidada?",
      "choices": [
        {
          "label": "Use encadenamiento opcional y luego maneje undefined con un valor predeterminado o una validación explícita.",
          "verdict": "best",
          "outcome": "La lectura no genera una excepción y quien llama decide claramente qué significa la ausencia.",
          "explain": "El encadenamiento opcional protege una cadena, pero no crea valores ni predeterminados."
        },
        {
          "label": "Lea settings.ui.theme directamente y convierta cualquier error en false.",
          "verdict": "avoid",
          "outcome": "Fallos distintos se ocultan como un único valor de configuración.",
          "explain": "Proteja la cadena opcional y distinga deliberadamente los datos ausentes."
        },
        {
          "label": "Cambie cada ajuste false a undefined antes de leerlo.",
          "verdict": "avoid",
          "outcome": "Se pierde un valor explícito false que sí es válido.",
          "explain": "No combine presencia y valor en una sola señal."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que las claves numéricas quedan numéricas.** En objetos planos se vuelven cadenas: 1 y "1" colisionan.
- **Usar una lectura de valor como prueba de presencia.** false y undefined son valores guardados que una lectura no separa de la ausencia.
- **Olvidar los nombres heredados en comprobaciones con in.** Los nombres de Object.prototype existen aunque los datos no los aportaran.
- **Esperar que el encadenamiento opcional dé predeterminados.** Solo detiene la cadena; quien llama debe sustituir undefined si necesita un valor visible.
- **Crear claves dinámicas con punto.** El acceso calculado necesita corchetes en literales y en lecturas y escrituras ordinarias.
:::

:::exam-lens Enfoque del examen
- Prediga la clave guardada cuando un número o booleano es clave de un objeto plano.
- Elija entre el operador in y Object.hasOwn según si la presencia heredada debe contar.
- Lea un opcional anidado sin TypeError e indique el resultado si falta un objeto intermedio.
- Explique por qué un false guardado está presente aunque la veracidad lo trate como ausencia.
:::

## Resumen

- **Claves de propiedad**: Indique que en objetos planos las claves se vuelven cadenas; en Map conservan su tipo.
- **Propiedades propias frente a heredadas**: Distinga lo alcanzable por acceso de lo que pertenece al objeto.
- **El operador in**: Use in cuando la presencia heredada cuente como presencia.
- **Object.hasOwn**: Use hasOwn cuando solo cuenten los campos del propio objeto.
- **Nombres de propiedad calculados**: Use nombres calculados cuando la clave se decida al crear el literal.
- **Lecturas con encadenamiento opcional**: Use encadenamiento opcional para proteger la cadena y maneje undefined explícitamente.
