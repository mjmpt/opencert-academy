---
id: ghc-l-6.2
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-6.2
lang: es
title: Configuración del filtrado de sugerencias coincidentes con código público
summary: Habilite y configure los filtros de coincidencia de código público de GitHub Copilot en políticas personales y de organización, e inspeccione
  los registros de referencias de código público cuando estén permitidas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/how-tos/manage-your-account/manage-policies
  title: Managing GitHub Copilot policies as an individual subscriber (GitHub Docs)
  checked: 2026-12-18
  expect:
  - 150 characters
  - block
  - allow
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/copilot-for-common-tasks/find-matching-code
  title: Finding public code that matches GitHub Copilot suggestions (GitHub Docs)
  checked: 2026-12-18
  expect:
  - '[public code references]'
  - license type
  - log file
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
Una responsable de cumplimiento de código abierto descubre un fragmento de `fizzbuzz.js` en una solicitud de incorporación de cambios que coincide con un repositorio público bajo licencia GPL-3.0 en GitHub. Pregunta cómo comprueba GitHub Copilot las completaciones frente al código público, por qué apareció el fragmento en el IDE JetBrains de un desarrollador cuando otro equipo pensaba que el código coincidente estaba bloqueado y cómo pueden inspeccionar los ingenieros las URL exactas de repositorios y tipos de licencia cuando el código coincidente está permitido. Usted debe configurar correctamente el filtrado de código público y mostrar cómo auditar `[Public Code References]`.
:::

## Lo que necesita saber

### Cómo funciona el filtrado de sugerencias coincidentes con código público

Durante el posprocesamiento saliente, GitHub Copilot puede comparar sugerencias de código candidatas frente a un índice masivo de código disponible públicamente en GitHub:

- **Ventana de comparación (~150 caracteres)**: En la mayoría de los productos Copilot, el detector de duplicación compara la sugerencia de código generada junto con su código circundante cubriendo aproximadamente **150 caracteres** frente a repositorios públicos en GitHub.
- **Dos modos de política (`Block` frente a `Allow`)**:
  - **`Block` (deshabilitado para código público coincidente)**: Cuando se detecta una coincidencia o casi coincidencia, la sugerencia se **descarta y no se muestra** al usuario. Es el ajuste recomendado para bases de código comerciales propietarias y una mitigación exigida para la indemnización comercial de propiedad intelectual.
  - **`Allow` (habilitado para código público coincidente)**: Las sugerencias coincidentes se muestran al desarrollador. En los IDE compatibles, Copilot registra **referencias de código** que enumeran las URL de repositorios públicos coincidentes y las licencias de código abierto detectadas (como `MIT`, `GPL-3.0` o `NOASSERTION` cuando no se detecta ningún archivo de licencia).
- **Fragmentos idiomáticos cortos**: Los fragmentos muy cortos por debajo del umbral de comparación de aproximadamente 150 caracteres o las expresiones triviales ubicuas no se tratan como coincidencias sustanciales, evitando falsos positivos en sintaxis básica como `for (let i = 0; i < n; i++)`.

### Dónde se configura la política y reglas de precedencia

- **Suscriptores individuales**: Se configura en **Profile picture > Copilot settings > Suggestions matching public code** (`Allow` o `Block`). Tenga en cuenta que los cambios aplican en todas las superficies donde el usuario inicie sesión, salvo que una organización los anule.
- **Cuentas de organización y empresa**: Se configura en **Enterprise > AI controls** o **Organization Settings > Copilot > Policies > Suggestions matching public code**. Si una empresa bloquea el ajuste, los propietarios de organizaciones no pueden cambiarlo, y cualquier usuario al que una organización asigne una licencia ve su ajuste de cuenta personal anulado y bloqueado según la elección de la organización.
- **Productos que no admiten el modo `Block`**: Si una superficie o cliente concreto de Copilot no admite el modo `Block`, Copilot recurre a mostrar y registrar referencias de código público donde la referencia de código es compatible (consulte la matriz de funcionalidades de Copilot: VS Code, Visual Studio, IDE de JetBrains y Eclipse admiten referencias de código, mientras que Xcode y Neovim no).

### Inspección de `[Public Code References]` en los registros del IDE

Cuando `Suggestions matching public code` está en `Allow` (o cuando se usa una superficie compatible sin aplicación de `Block`), aceptar una sugerencia que coincide con código público escribe una entrada **`[Public Code References]`** en el registro del IDE:

- En **IDE de JetBrains**: Abra **Help > Show Log in Finder/Explorer** (por ejemplo `idea.log`) y busque `[Public Code References]`.
- En **Visual Studio Code**: Abra el panel de salida **GitHub Copilot** o **GitHub Copilot Log** y busque entradas `[Public Code References]` (y enlaces de referencia clicables en la interfaz de chat o de referencias de código).

Cada entrada de registro guarda:
1. Marca de tiempo en que aceptó la sugerencia.
2. Ruta del archivo destino, número de línea y número de columna.
3. Una lista numerada de URL públicas coincidentes en GitHub con SHA de confirmación permanentes y la etiqueta de licencia SPDX del repositorio (por ejemplo `[GPL-3.0]` o `[NOASSERTION]`).

| Modo o escenario | Comportamiento ante coincidencia pública de ~150 car. | Visibilidad para el desarrollador | Más adecuado para |
| --- | --- | --- | --- |
| `Block` (org/empresa o personal) | La sugerencia se suprime antes de renderizarse | No se muestra coincidencia; solo completaciones limpias originales o más cortas | Desarrollo comercial propietario y cumplimiento |
| `Allow` en IDE compatible (VS Code, JetBrains, VS, Eclipse) | La sugerencia se renderiza; referencias registradas al aceptar | `[Public Code References]` muestra URL, SHA de commit y licencia | Exploración de código abierto o equipos que auditan compatibilidad de licencias |
| Superficie sin soporte de `Block` | Recurre a mostrar referencias donde sea compatible | Consulte la matriz de funcionalidades de Copilot para soporte de referencias de código | Equipos que estandarizan en IDE compatibles con funciones completas |

## Cómo funciona en la práctica

Verifique y bloquee el filtrado de código público en toda una empresa u organización, y practique la auditoría de `[Public Code References]` en un entorno sandbox de pruebas donde `Allow` esté permitido intencionadamente.

Primero, para **bloquear** el código público coincidente en toda una organización en GitHub.com:

1. Navegue a **Organizations > Your Organization > Settings > Copilot > Policies** (o **Enterprise > AI controls** para bloquearlo en todas las organizaciones).
2. Localice **Suggestions matching public code**.
3. Seleccione **Disabled** (o **Blocked**, según el control de interfaz) y confirme **Save**.
4. Verifique en **Copilot settings** personales de un miembro que el desplegable aparece ahora como heredado o deshabilitado por la organización.

Segundo, en una organización de investigación de código abierto que establezca **Suggestions matching public code** en **Allowed**, inspeccione el registro del IDE tras aceptar una completación de algoritmo clásica (como `fizzBuzz`):

```text
2026-12-18 09:22:12,045 [5581906] INFO - #copilot - [Public Code References] Text found matching public code in file:///Users/dev/repos/sample/fizzbuzz.js [Ln 1, Col 10] near fizzBuzz() ...:
1) [NOASSERTION] https://github.com/example-org/todos/blob/ae427a721c7784da64a619ba17f60637fe1cc819/Loops/fizzbuzz/fizzbuzz.js
2) [GPL-3.0] https://github.com/example-dev/algocasts/blob/34b423517486f908ca167b390d3b8bd05653829f/exercises/fizzbuzz/index.js
```

Leer esa entrada de registro permite al ingeniero ver de inmediato que la coincidencia 2 conlleva una licencia copyleft `[GPL-3.0]` y la coincidencia 1 tiene `[NOASSERTION]` (todos los derechos reservados por defecto cuando no existe archivo de licencia), lo que lleva al desarrollador a reescribir la lógica limpiamente o sustituirla antes de abrir una solicitud de incorporación de cambios.

### Diagnóstico guiado: encaminar a revisión una referencia a código público

Un registro de Public Code References es evidencia para inspeccionar, no una conclusión legal automática. En el ejemplo proporcionado, una sugerencia aceptada está asociada con dos URL de repositorios: una etiquetada GPL-3.0 y otra NOASSERTION. Conserva en el registro de revisión la marca de tiempo, la ubicación del archivo, las referencias a los commits y las etiquetas de licencia para que el equipo pueda identificar el bloque aceptado exacto. No describas NOASSERTION como permiso para copiar; la lección indica que el detector no identificó un archivo de licencia estándar.

Si la política de la organización es Block, verifica la configuración efectiva de la organización o empresa y la asignación del asiento a la persona desarrolladora antes de decidir que no debería haber aparecido una sugerencia coincidente. Si el entorno de pruebas usa Allow deliberadamente, inspecciona las referencias antes de fusionar y remite la compatibilidad de licencias al proceso establecido. Una expresión común y breve, por debajo de la ventana de comparación indicada, quizá no genere una referencia; por tanto, la ausencia de una entrada en el registro no demuestra que cada línea sea única. El filtro y sus referencias son un control, no un análisis completo de procedencia.

Cuando la coincidencia sea relevante, pausa el bloque propuesto, compara el requisito del equipo con las opciones de implementación y pide a una persona revisora autorizada que decida si se debe reescribir, reemplazar o continuar conforme a una licencia aplicable. Vincula esa decisión al código exacto y al estado de la política. No pegues el código del repositorio coincidente en una nueva solicitud para pedirle a Copilot que lo reproduzca; eso frustraría la revisión y entraría en conflicto con las salvaguardas de las solicitudes.

:::predict Evidencia: en un entorno de pruebas con Allow, el registro de una sugerencia aceptada nombra un repositorio GPL-3.0 y otro NOASSERTION para la ubicación registrada del archivo. ¿Puede la persona desarrolladora tratar la segunda referencia como de libre copia y fusionar el bloque sin revisión?
No. NOASSERTION significa que no se identificó una licencia estándar, no que copiar esté permitido. Conserva ambas referencias, pausa el bloque y aplica la revisión de compatibilidad de licencias del equipo para decidir si se debe reescribir, reemplazar o continuar conforme a las condiciones aplicables.
:::

```oca-lab
{
  "id": "ghc-6-2-public-reference-review",
  "type": "branch",
  "title": "Revisar las referencias a código público antes de fusionar",
  "prompt": "Caso sintético: en un entorno de pruebas con Allow, una sugerencia aceptada en src/fizzbuzz.js tiene un registro de Public Code References con dos URL de repositorios, una marcada GPL-3.0 y otra NOASSERTION. Una persona propone fusionarla porque la segunda etiqueta parece no imponer restricciones. Elige cómo responder a la evidencia y luego el siguiente paso.",
  "trademark": "Ejercicio ilustrativo del flujo de trabajo de GitHub Copilot con evidencia sintética del equipo.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué debe hacer quien revisa con las dos referencias registradas?",
      "choices": [
        {
          "label": "Tratar NOASSERTION como permiso de dominio público y fusionar.",
          "verdict": "avoid",
          "outcome": "La etiqueta no demuestra que haya permiso, y la referencia GPL-3.0 también requiere revisión.",
          "explain": "No deduzcas un permiso de una identificación ausente."
        },
        {
          "label": "Eliminar el registro y pedirle a Copilot que reproduzca la misma implementación.",
          "verdict": "avoid",
          "outcome": "Eso descarta la procedencia y entra en conflicto con las salvaguardas de las solicitudes.",
          "explain": "No uses una nueva solicitud para eludir la revisión."
        },
        {
          "label": "Conservar los detalles exactos del registro y pausar el bloque para revisar la compatibilidad de licencias.",
          "verdict": "best",
          "outcome": "La ubicación y las etiquetas permiten al equipo remitir el material exacto para revisión.",
          "explain": "Conserva la evidencia de procedencia junto con el cambio.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "La revisión está en curso. ¿Qué siguiente acción se ajusta a la evidencia?",
      "choices": [
        {
          "label": "Suponer que el filtro realizó un análisis completo de licencias.",
          "verdict": "avoid",
          "outcome": "El filtro y las referencias son salvaguardas, no una decisión completa sobre procedencia.",
          "explain": "Comprueba por separado la política y la compatibilidad."
        },
        {
          "label": "Suponer que la ausencia de un registro significa que las líneas futuras son únicas.",
          "verdict": "avoid",
          "outcome": "Los fragmentos comunes y breves quizá no generen una referencia.",
          "explain": "Trata el registro como evidencia con límites conocidos."
        },
        {
          "label": "Pedir a una persona revisora autorizada que decida si se debe reescribir, reemplazar o continuar según las condiciones aplicables.",
          "verdict": "best",
          "outcome": "Esto deja la decisión en manos del proceso establecido de revisión de licencias.",
          "explain": "Vincula la decisión al código exacto y al estado de la política."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Asumir que el modo `Allow` no deja rastro de coincidencias con licencias de código abierto**: Incluso cuando se elige `Allow`, los IDE compatibles registran `[Public Code References]` con URL exactas de repositorios y etiquetas de licencia para que los equipos puedan auditar las coincidencias.
- **Esperar que una línea de 20 caracteres active el filtro de ~150 caracteres**: Las sentencias repetitivas cortas por debajo de la ventana de comparación no se bloquean, porque la sintaxis básica del lenguaje es universal.
- **Intentar cambiar el ajuste de código público en la configuración personal de GitHub mientras se usa una licencia de organización**: Las políticas de organización y empresa anulan y bloquean las preferencias personales.
- **Usar un editor no compatible como Neovim y suponer que existen registros de referencias de código**: Según la matriz de funcionalidades de Copilot, la referencia de código es compatible en VS Code, Visual Studio, IDE de JetBrains y Eclipse, no en Xcode ni en Neovim.
- **Tratar `[NOASSERTION]` como "dominio público / libre para copiar"**: `[NOASSERTION]` simplemente significa que el detector de licencias de GitHub no pudo identificar un archivo de licencia estándar, lo cual equivale legalmente por defecto a todos los derechos reservados salvo que se verifique lo contrario.
:::

:::exam-lens Enfoque del examen
- Conozca la ventana de comparación de **~150 caracteres** utilizada por el filtro de coincidencia con código público de Copilot durante el posprocesamiento saliente.
- Contraste **`Block`** (suprime sugerencias coincidentes o casi coincidentes antes de mostrarse; obligatorio para la protección comercial de propiedad intelectual) con **`Allow`** (muestra sugerencias y genera **`[Public Code References]`** con URL de repositorios e identificadores de licencia).
- Recuerde cómo las políticas de organización y empresa anulan los ajustes personales cuando un usuario posee una licencia asignada por la organización.
- Reconozca `[NOASSERTION]` frente a licencias SPDX explícitas (como `[GPL-3.0]`) en los registros de referencia del IDE.
:::

## Resumen

- El filtro de código público de GitHub Copilot compara las sugerencias y aproximadamente 150 caracteres de código circundante frente a repositorios públicos de GitHub.
- Configurar la política en `Block` descarta las coincidencias y casi coincidencias antes de mostrarse y cumple una salvaguarda clave para la protección comercial de propiedad intelectual.
- Configurar la política en `Allow` (o usar una superficie sin modo `Block`) permite a los desarrolladores inspeccionar los registros `[Public Code References]` que muestran URL y tipos de licencia coincidentes.
- Las políticas de organización y empresa anulan las preferencias individuales de suscriptor para todas las licencias asignadas por la organización.
