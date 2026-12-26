---
id: ghc-l-3.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-3.1
lang: es
title: Procesamiento de entrada, creación de prompts, filtrado de proxy y posprocesamiento
summary: Sigue el pipeline de procesamiento entrante y saliente de GitHub Copilot, desde la recopilación de contexto y la creación de prompts
  FIM hasta el proxy de Azure y los filtros de toxicidad, seguridad y código público.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/training/modules/introduction-prompt-engineering-with-github-copilot/3-github-copilot-user-prompt-process-flow
  title: GitHub Copilot user prompt process flow (Microsoft Learn)
  checked: 2026-12-23
  expect:
  - fill-in-the-middle
  - proxy filter
  - post-processing
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - suggestions matching public code
  - near match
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
Una arquitecta de seguridad de aplicaciones está revisando cómo GitHub Copilot transforma unas pocas líneas de TypeScript en un editor abierto en una sugerencia de código. Quiere saber qué ocurre antes de que el prompt llegue al LLM (cómo se ensamblan el prefijo y el sufijo del código, qué detiene los ataques de extracción de prompts y si se eliminan los datos personales o el texto ofensivo) y qué ocurre después de que responde el LLM (cómo se detecta el código inseguro o los duplicados de repositorios públicos antes de que aparezcan en la pantalla de la persona desarrolladora). Debes describir con precisión ambos pipelines, el entrante y el saliente.
:::

## Lo que necesitas saber

### Flujo entrante: recopilación de contexto y creación de prompts

Antes de que una solicitud llegue a un modelo de IA, el cliente y el backend de Copilot crean un prompt estructurado en tres etapas entrantes:

1. **Recopilación de contexto y transmisión HTTPS segura**: Tanto si se activa al escribir en un editor como al enviar una pregunta de chat, el cliente envía la solicitud mediante HTTPS cifrado. Al mismo tiempo, Copilot recopila señales de contexto local:
   - Código **anterior y posterior** a la posición del cursor.
   - El **nombre y el tipo/extensión del archivo** activo.
   - Fragmentos de **pestañas abiertas adyacentes** en el IDE (excepto los archivos bloqueados por exclusiones de contenido).
   - **Estructura del proyecto, rutas de archivos e idiomas y frameworks detectados**.
2. **Preprocesamiento Fill-in-the-Middle (FIM)**: En lugar de predecir únicamente a partir del texto *encima* del cursor, Copilot usa **Fill-in-the-Middle (FIM)** para incorporar tanto el prefijo anterior como el sufijo de código posterior al cursor. Esto evita que las sugerencias dupliquen llaves de cierre, instrucciones return o lógica de limpieza que ya existen debajo del cursor.
3. **Creación del prompt**: Las instrucciones del sistema, las instrucciones personalizadas del repositorio (cuando están activas), el historial de conversación o las menciones en el chat y el contexto de los archivos recopilado se ensamblan dentro del presupuesto de tokens del modelo de destino.

### Filtrado del proxy entrante y análisis de toxicidad y privacidad

Una vez ensamblado, el prompt pasa por un **servidor proxy** antes de llegar al LLM:

- **Filtro del proxy (seguridad contra abusos y de prompts)**: El proxy inspecciona el tráfico para bloquear intentos de manipulación de prompts diseñados para hacer que el sistema revele instrucciones internas o detalles internos de generación del modelo.
- **Filtrado de toxicidad**: Los algoritmos de filtrado de contenido analizan el texto entrante para bloquear discursos de odio, lenguaje ofensivo o material dañino antes de que continúen la extracción de intención y la generación.
- **Filtrado de datos personales**: Los filtros entrantes buscan activamente datos personales, como nombres, direcciones físicas o números de identificación, para proteger la privacidad de las personas usuarias antes de la inferencia del LLM.

### Generación de código y posprocesamiento saliente

Después de superar los filtros entrantes, el prompt llega al LLM seleccionado (o al modelo al que se haya dirigido), que genera sugerencias de código candidatas o tokens de chat. Antes de que se muestre un solo byte en el IDE, la respuesta pasa por el **posprocesamiento saliente**:

1. **Filtro de toxicidad saliente**: Elimina cualquier contenido generado que sea dañino u ofensivo.
2. **Comprobaciones de calidad y seguridad del código**: El proxy aplica comprobaciones de posprocesamiento para detectar fallos de seguridad y errores comunes, como patrones de cross-site scripting (XSS) o SQL injection.
3. **Filtro de coincidencias con código público (política opcional)**: Cuando está activado (`Block`), Copilot compara las sugerencias de código y aproximadamente **150 caracteres** del código circundante con repositorios públicos de GitHub. Las coincidencias exactas o aproximadas se **truncan o descartan** antes de llegar a la persona usuaria. Si se configura como `Allow` (o en herramientas que no admiten `Block`), las coincidencias con código público se anotan con referencias al repositorio y a la licencia.
4. **Entrega y ciclo de retroalimentación**: Solo se da formato a las sugerencias que superan todas las comprobaciones y se entregan al cliente. Las acciones posteriores de la persona usuaria (aceptar, editar o descartar) alimentan la telemetría operativa y mejoran la relevancia de las sugerencias.

| Etapa del pipeline | Dirección | Dónde se ejecuta | Responsabilidad principal |
| --- | --- | --- | --- |
| Recopilación de contexto y FIM | Entrante | IDE del cliente / generador de prompts | Recopilar prefijo, sufijo, nombre de archivo y pestañas abiertas; aplicar Fill-in-the-Middle |
| Filtro del proxy | Entrante | un tenant de Azure de GitHub u otro fabricante de modelos | Bloquear intentos de extracción/manipulación de prompts y validar el tráfico |
| Filtro de toxicidad y datos personales | Entrante | Pipeline de seguridad de Copilot | Analizar discursos de odio, entradas abusivas y datos personales (nombres, direcciones, identificaciones) |
| Inferencia del LLM | Núcleo | Endpoints de modelos alojados de Copilot | Generar tokens candidatos condicionados por el prompt y el contexto |
| Comprobaciones de calidad del posprocesamiento y de código público | Saliente | Proxy/capa de seguridad de Copilot | Analizar XSS/SQLi, toxicidad y coincidencias de ~150 caracteres con código público; descartar o truncar los resultados que no superen las comprobaciones |

## Cómo funciona en la práctica

Considera a una persona desarrolladora que edita `src/orders/lookup.ts` en VS Code y tiene abierto `src/orders/types.ts` en una pestaña adyacente. Observa el contenido del editor en la posición del cursor (`|`):

```typescript
import { OrderRecord } from "./types";

export async function findOrderByCustomer(db: Database, customerId: string): Promise<OrderRecord | null> {
  // Query orders table safely for this customerId
  |
  if (!row) {
    return null;
  }
  return mapRowToOrder(row);
}
```

Sigue cómo el pipeline entrante y saliente gestiona esta solicitud de sugerencia:

1. **Recopilación de contexto y FIM**: Copilot recopila el prefijo (la firma de `findOrderByCustomer` y el comentario), el sufijo (`if (!row) { return null; } return mapRowToOrder(row);`), el nombre del archivo (`lookup.ts`) y las definiciones de `OrderRecord` de la pestaña adyacente `types.ts`. Gracias a FIM, Copilot ve que se espera `row` justo antes de `if (!row)`.
2. **Filtrado del proxy y de toxicidad/datos personales**: El prompt ensamblado viaja mediante HTTPS al proxy de Azure de GitHub, que verifica que no contenga exploits de prompt injection, discursos de odio ni datos personales sin procesar.
3. **Inferencia del LLM**: El modelo genera `const row = await db.queryOne("SELECT * FROM orders WHERE customer_id = $1", [customerId]);`.
4. **Posprocesamiento saliente**:
   - Los filtros de toxicidad y seguridad comprueban la sugerencia (la consulta parametrizada `$1` pasa; una concatenación SQL ingenua como `"SELECT ... " + customerId` se marcaría).
   - Si la organización aplica **Suggestions matching public code = Block**, el detector de duplicados de ~150 caracteres verifica que el fragmento no coincida con un archivo público de GitHub; si coincide, la sugerencia se descarta.
5. **Entrega**: Solo aparece como texto fantasma, justo encima de `if (!row)`, la instrucción parametrizada que superó las comprobaciones.

:::predict Una sugerencia de TypeScript incluye el prefijo y el sufijo alrededor del cursor; el SQL generado usa un marcador de posición para parámetros y la organización tiene la coincidencia con código público configurada en Block. ¿Qué evidencia describe las comprobaciones anteriores a que el código aparezca en el editor?

**Respuesta:** El flujo de entrada recopila el contexto y aplica filtros de proxy y seguridad antes de la inferencia. El procesamiento de salida comprueba el candidato en busca de contenido dañino, patrones de seguridad comunes y coincidencias con código público configuradas; solo se entrega una sugerencia que supera esas comprobaciones.
:::

:::warning Errores comunes
- **Suponer que Copilot solo lee las líneas anteriores al cursor**: Como Copilot usa Fill-in-the-Middle (FIM), el código *debajo* del cursor influye mucho en las sugerencias; el código obsoleto o contradictorio que aparece debajo del cursor las empeora.
- **Confiar en los filtros salientes como sustituto completo de SAST**: Las comprobaciones de seguridad salientes detectan patrones comunes como SQLi o XSS, pero no sustituyen a CodeQL, Dependabot ni a las pruebas de integración completas.
- **Esperar que los filtros entrantes de datos personales detecten todos los secretos internos o claves de API**: Los filtros de contenido se centran en formatos comunes de datos personales, no en todos los tokens privados ni en todas las cadenas de configuración; usa exclusiones de contenido y análisis de secretos.
- **Dejar abiertas en pestañas adyacentes del editor archivos que no guardan relación**: Como las pestañas cercanas aportan contexto, los scripts que no guardan relación contaminan el prompt, salvo que se cierren o excluyan.
- **No entender qué sucede cuando una sugerencia no supera el filtrado saliente**: Los segmentos que no superan los filtros se truncan o descartan silenciosamente, en lugar de mostrarse con un banner de advertencia.
:::

:::exam-lens Enfoque del examen
- Ordena el pipeline **entrante**: transmisión HTTPS y recopilación de contexto (antes/después del cursor, nombre del archivo, pestañas abiertas y estructura del proyecto) con **Fill-in-the-Middle (FIM)** -> **filtro del proxy** -> **filtrado de toxicidad y datos personales** -> **generación de código del LLM**.
- Ordena el pipeline **saliente**: **posprocesamiento** (eliminación de toxicidad, comprobaciones de calidad/seguridad del código para XSS/SQLi, filtro opcional de **coincidencias con código público** de ~150 caracteres que descarta o trunca las coincidencias) -> **entrega y ciclo de retroalimentación**.
- Explica qué resuelve **Fill-in-the-Middle (FIM)** (incorpora tanto el prefijo como el sufijo de código alrededor del cursor).
- Reconoce por qué los intentos de prompt hacking se bloquean en la capa del proxy de Azure antes de llegar al modelo.
:::

## Resumen

- El pipeline entrante de Copilot recopila contexto local, aplica el preprocesamiento Fill-in-the-Middle (FIM) y envía los prompts mediante HTTPS a un proxy.
- Los filtros entrantes del proxy y de seguridad bloquean la manipulación de prompts, los discursos de odio y los datos personales antes de la inferencia del LLM.
- El posprocesamiento saliente analiza el código generado para detectar toxicidad, vulnerabilidades comunes como XSS y SQL injection, y coincidencias opcionales de ~150 caracteres con código público de GitHub.
- Las sugerencias que no superan las comprobaciones salientes se truncan o descartan antes de llegar al editor de la persona desarrolladora.
