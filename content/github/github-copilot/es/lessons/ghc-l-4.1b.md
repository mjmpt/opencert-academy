---
id: ghc-l-4.1b
exam: github-copilot
lang: es
title: "Técnicas de prompting zero-shot y few-shot"
summary: Elija entre prompting zero-shot, one-shot y few-shot en GitHub Copilot para imponer formatos personalizados, reglas de dominio y patrones de prueba coherentes.
---

## Escenario

Un ingeniero de integraciones necesita que Copilot analice cadenas heredadas de facturación de telecomunicaciones y las convierta a un esquema JSON interno estricto, y más adelante pide a Copilot que genere una función auxiliar estándar de comprobación de estado SQL. Para la comprobación de estado estándar, un prompt simple de una línea produce código limpio de inmediato. Para el analizador de facturación personalizado, las instrucciones simples clasifican erróneamente de forma repetida los códigos de descuento opcionales y los formatos de fecha. Usted debe explicar cuándo basta el **prompting zero-shot** y cómo el **prompting one-shot** y **few-shot** resuelven la ambigüedad de formatos y casos límite.

## Lo que necesita saber

### Prompting zero-shot

En el **prompting zero-shot**, usted describe la tarea directamente sin aportar ningún ejemplo de entrada y salida. El modelo se apoya únicamente en su conocimiento preentrenado y en el contexto del archivo circundante.

- **Cuándo funciona bien el zero-shot**: Idiomas de programación estándar, algoritmos comunes, llamadas a bibliotecas conocidas (por ejemplo, ordenar objetos, escribir una comprobación de estado HTTP estándar o explicar una traza de error), o tareas de refactorización en las que el propio código existente ya muestra el estilo del proyecto.
- **Ventajas**: Es rápido de escribir, consume un mínimo de tokens en la ventana de contexto y evita sesgar al modelo hacia un caso límite estrecho no deseado.
- **Limitaciones**: Falla cuando su organización emplea reglas de formato propietarias, convenciones poco obvias para casos límite, DSL personalizados o estilos de aserción específicos que difieren de los valores predeterminados públicos genéricos.

### Prompting one-shot y few-shot

En el **prompting one-shot** (un único ejemplo) y **few-shot** (por lo general, de dos a cinco ejemplos diversos), usted inserta pares representativos de entrada y salida, transformaciones de datos de muestra o implementaciones de código existentes directamente dentro del prompt o del archivo activo antes de pedir a Copilot que genere el elemento siguiente.

- **Por qué los ejemplos superan a la prosa**: Mostrar casos límite exactos (como el análisis de fechas `05/02/24` frente a `12-1-23`, o el uso específico de mayúsculas y minúsculas en campos JSON) elimina ambigüedades que requerirían párrafos enteros de texto y reduce los reintentos de prompt.
- **Elección de ejemplos representativos**: Incluya casos normales *y* casos límite complejos (valores vacíos, sufijos opcionales, formatos de frontera) para que el modelo no se sobreajuste a una sola estructura de ruta feliz.
- **Las pruebas como especificaciones few-shot**: GitHub recomienda explícitamente usar **pruebas unitarias como ejemplos**. Escribir o generar primero los casos de prueba unitaria proporciona a Copilot expectativas few-shot ejecutables antes de escribir la implementación.
- **Compromiso del presupuesto de tokens**: Añadir decenas de ejemplos redundantes desperdicia tokens de la ventana de contexto y puede desplazar el contexto de los archivos. Mantenga los conjuntos few-shot concisos (a menudo de 2 a 5 ejemplos distintos) y traslade las convenciones permanentes a plantillas `.github/copilot-instructions.md` o `.prompt.md`.

### Aplicación de zero-shot frente a few-shot en edición en línea y Chat

En las **completaciones en línea**, el prompting few-shot suele producirse de forma natural en el código: escribir dos casos `switch`, dos pruebas unitarias o dos pares comentario-ejemplo encima del cursor hace que Copilot imite el patrón exacto para el tercer y cuarto elemento. En **Copilot Chat**, usted proporciona ejemplos explícitamente dentro del prompt o referencia un archivo ejemplar existente con `#file:tests/example.test.ts` para que el nuevo módulo generado refleje las convenciones del equipo.

| Técnica | Ejemplos incluidos | Coste de tokens | Más adecuada para | Riesgo si se usa mal |
| --- | --- | --- | --- | --- |
| Zero-shot | `0` | El más bajo | Tareas conocidas, código repetitivo, explicación de código, API estándar | Formato de salida ambiguo o manejo erróneo de casos límite |
| One-shot | `1` | Bajo | Coincidir con una plantilla existente clara o un único esquema objetivo | El modelo puede sobreajustarse al caso límite de esa única muestra |
| Few-shot | `2` a `5+` | Moderado | Analizadores personalizados, mapeo estricto JSON/log, reglas de dominio, pruebas unitarias | Prompt inflado o patrones conflictivos si los ejemplos se contradicen |

## Cómo funciona en la práctica

Compare los prompts zero-shot y few-shot en las dos tareas del escenario.

Primero, para el punto de conexión de comprobación de estado estándar **zero-shot** en Go, no hacen falta ejemplos porque la tarea encaja con patrones universales de controladores HTTP:

```text
Write an HTTP handler named `HealthHandler` in Go that returns HTTP 200 with JSON `{"status":"ok"}` and `Content-Type: application/json`, and returns HTTP 503 if `db.PingContext(r.Context())` returns an error.
```

Segundo, para el **analizador de facturación personalizado**, un prompt zero-shot deja ambiguas las reglas de delimitadores, los códigos de descuento opcionales y la escala de moneda. Cambie al **prompting few-shot** proporcionando pares concretos de entrada y salida directamente en el prompt (o como comentarios de ejemplo en línea encima de la función):

```text
Write a TypeScript function `parseBillingCode(raw: string): BillingLine` that parses legacy billing strings into strict objects.

Examples:
Input: "INV-2026-0041|USD|1995|DISC10"
Output: { invoiceId: "INV-2026-0041", currency: "USD", amountCents: 1995, discountCode: "DISC10" }

Input: "INV-2026-0042|EUR|500|"
Output: { invoiceId: "INV-2026-0042", currency: "EUR", amountCents: 500, discountCode: null }

Input: "CM-2026-0009|USD|-250|REFUND"
Output: { invoiceId: "CM-2026-0009", currency: "USD", amountCents: -250, discountCode: "REFUND" }

Throw an `InvalidBillingCodeError` if pipe count is not 3 or `amountCents` is not an integer.
```

Esos tres ejemplos aclaran de inmediato la estructura delimitada por barras verticales, la conservación de centavos enteros, la asignación de campos finales vacíos a `null` y las notas de crédito negativas (`CM-`) sin redactar una especificación de 200 palabras.

De manera similar, dentro de un archivo de pruebas unitarias, escribir dos métodos de prueba concretos actúa como contexto few-shot para las completaciones en línea al añadir un tercer caso límite, o referenciar `#file:src/routes/users.test.ts` en Chat aporta una plantilla one-shot viva para probar una ruta nueva. También puede aplicar prompting few-shot dentro de comentarios de código en línea justo encima de la firma de una función cuando trabaja en un IDE sin abrir el panel de Chat. Al colocar dos líneas breves de comentario entrada/salida encima de `parseBillingCode`, Copilot refleja de inmediato los nombres de campo, el manejo de delimitadores y la convención de errores en el texto fantasma mientras escribe el cuerpo de la función.

Cuando más adelante estandarice un prompt few-shot que todo el equipo repite entre sprints, guárdelo dentro de `.github/prompts/` como una plantilla `.prompt.md` en lugar de volver a escribir los ejemplos en cada nueva sesión de chat. Eso preserva la coherencia entre ingenieros mientras mantiene los prompts individuales de chat breves y rápidos.

## Errores comunes

- **Usar prompts few-shot con ejemplos incoherentes**: Si el Ejemplo 1 devuelve `undefined` para campos faltantes y el Ejemplo 2 devuelve `null`, Copilot produce salidas impredecibles.
- **Incluir 20 ejemplos casi idénticos en un prompt**: Los ejemplos redundantes consumen tokens y diluyen la atención sin enseñar nuevos casos límite; prefiera de 3 a 4 casos de frontera distintos.
- **Insistir en zero-shot tras dos reintentos fallidos**: Si Copilot malinterpreta dos veces un formato personalizado de fecha o CSV, deje de reformular adjetivos y añada ejemplos concretos de entrada y salida.
- **Olvidar incluir ejemplos negativos o de error**: Mostrar solo entradas válidas hace que Copilot omita la validación o invente respaldos silenciosos ante datos malformados.
- **Insertar registros reales de clientes como ejemplos few-shot**: Sintetice siempre entradas de muestra anonimizadas al demostrar formatos en prompts.

## Enfoque del examen

- Defina y diferencie el prompting **zero-shot** (sin ejemplos, se apoya en patrones preentrenados y contexto del código), **one-shot** (un único ejemplo de referencia) y **few-shot** (múltiples ejemplos de entrada y salida).
- Elija la técnica adecuada para un escenario: zero-shot para patrones estándar frente a few-shot para esquemas estrictos, análisis multiformato o convenciones personalizadas del equipo.
- Reconozca que aportar **pruebas unitarias** o adjuntar un `#file` ejemplar sirve como contexto few-shot o one-shot eficaz.
- Comprenda el equilibrio entre la cobertura de ejemplos (cubriendo fronteras válidas y de error) y el presupuesto de contexto de tokens.

## Resumen

- El prompting zero-shot instruye a Copilot directamente sin ejemplos y funciona mejor para patrones de programación conocidos y explicaciones directas.
- El prompting one-shot y few-shot suministra ejemplos representativos (entradas, salidas, plantillas de código o pruebas unitarias) para fijar formatos personalizados y casos límite.
- Unos ejemplos diversos y coherentes que cubran tanto casos normales como fallos brindan mayor precisión que las descripciones largas en prosa.
- Mantenga concisos los conjuntos de ejemplos para que quepan cómodamente junto con el contexto del repositorio en la ventana de tokens del modelo.
