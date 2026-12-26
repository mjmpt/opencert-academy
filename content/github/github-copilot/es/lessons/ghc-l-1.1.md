---
id: ghc-l-1.1
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.1
lang: es
title: Principios de IA responsable, riesgos y limitaciones de la IA generativa
summary: Aplique los principios de IA responsable de Microsoft y GitHub mientras reconoce alucinaciones, sesgos, límites de contexto y no determinismo
  en herramientas de IA generativa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/responsible-use/inline-suggestions
  title: 'Application card: GitHub Copilot inline suggestions (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - fairness
  - reliability and safety
  - hallucination
- url: https://learn.microsoft.com/en-us/training/modules/responsible-ai-with-github-copilot/
  title: Responsible AI with GitHub Copilot (Microsoft Learn)
  checked: 2026-12-18
  expect:
  - six principles of responsible ai
  - mitigate ai risks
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
Un director de ingeniería en una empresa de software sanitario pide a su equipo de plataforma que evalúe GitHub Copilot antes de habilitarlo para 120 desarrolladores. Durante una prueba piloto de dos semanas, un ingeniero de backend acepta una sugerencia en línea que invoca un asistente de cifrado obsoleto, y otro desarrollador recibe una respuesta en el chat que hace referencia a una marca de configuración que no existe en la biblioteca de cliente HTTP del proyecto. La dirección solicita un informe de políticas claro que explique por qué un asistente de programación comete errores plausibles y qué principios de IA responsable rigen su despliegue.
:::

## Lo que necesita saber

### Los seis principios de IA responsable

GitHub se adhiere a los seis principios fundamentales de Microsoft para la IA responsable, integrados en el Estándar de IA Responsable y puestos en práctica mediante las Application Cards públicas para sugerencias en línea, chat y agentes. En el examen GH-300, necesita conectar cada principio con prácticas concretas de ingeniería en lugar de tratarlos como lemas éticos abstractos.

- **Equidad (Fairness)**: Los sistemas de IA deben tratar a todas las personas de manera justa y evitar amplificar el sesgo presente en los corpus públicos de entrenamiento. En los equipos de software, esto implica evitar comentarios, nombres de variables o datos de prueba sesgados, y revisar la lógica orientada al usuario, como las reglas de validación, para detectar discriminación no intencional.
- **Fiabilidad y seguridad (Reliability and safety)**: Los sistemas deben funcionar de manera fiable dentro de sus límites previstos y fallar de forma segura cuando existe incertidumbre. Dado que los modelos generativos predicen tokens probables en lugar de ejecutar demostraciones formales, los equipos combinan la salida de Copilot con compiladores deterministas, linters y suites de pruebas.
- **Privacidad y seguridad (Privacy and security)**: El código fuente sensible, las credenciales y los datos personales deben permanecer protegidos en los prompts y las respuestas. Copilot aplica filtros y controles de retención por nivel de plan, mientras que los equipos los refuerzan con exclusiones de contenido y secret scanning.
- **Inclusión (Inclusiveness)**: Las herramientas deben respaldar a desarrolladores diversos, flujos de trabajo variados y necesidades de accesibilidad. Los desarrolladores deben seguir auditando el marcado de interfaz de usuario y los mensajes de error generados frente a estándares de accesibilidad como WCAG en lugar de asumir que el código generado es accesible por defecto.
- **Transparencia (Transparency)**: Los usuarios deben saber cómo funciona la herramienta, cuáles son sus límites y cuándo contribuyó la IA a un artefacto. GitHub publica Application Cards que documentan los usos previstos, el comportamiento del modelo y las métricas de evaluación, y las organizaciones mantienen normas claras de divulgación en los pull requests.
- **Responsabilidad (Accountability)**: Las personas siguen siendo responsables de cada línea enviada a producción. GitHub Copilot es un asistente, no un propietario legal ni de ingeniería autónomo, por lo que los revisores humanos y los code owners aprueban los cambios.

### Riesgos y limitaciones principales de la IA generativa

Los modelos de lenguaje grandes (LLM) que impulsan GitHub Copilot aprenden patrones estadísticos a partir de vastos corpus de texto y código públicos. No razonan sobre el estado real en tiempo de ejecución a menos que un agente ejecute herramientas explícitamente en su entorno, e incluso entonces, la generación de texto subyacente sigue siendo probabilística.

- **Alucinaciones**: Un LLM puede producir código, nombres de paquetes, opciones de CLI o métodos de API que suenan sintácticamente idiomáticos pero no existen. Un nombre de paquete alucinado es especialmente peligroso porque un atacante puede registrar ese nombre en un registro público (un patrón de cadena de suministro conocido como slopsquatting).
- **No determinismo**: Enviar exactamente el mismo prompt dos veces puede producir implementaciones, nombres de variables o manejo de casos límite diferentes. Los equipos no pueden depender de que Copilot genere resultados idénticos sin comprobaciones deterministas y restricciones explícitas.
- **Límites de la ventana de contexto**: Cada modelo tiene una capacidad fija de tokens que almacena instrucciones del sistema, definiciones de herramientas, archivos abiertos e historial de conversación. Cuando archivos críticos quedan fuera de la ventana de contexto activa, Copilot rellena los vacíos con suposiciones generales en lugar de sus reglas de dominio internas.
- **Corte de datos de entrenamiento y obsolescencia**: Los modelos reflejan patrones vistos hasta su fecha de corte de entrenamiento y de tutoriales antiguos muy difundidos. Sin documentación actual o ejemplos del repositorio en contexto, Copilot puede sugerir firmas de bibliotecas desactualizadas, primitivas criptográficas obsoletas o sintaxis heredada.
- **Sesgo y variación de calidad entre lenguajes**: Los lenguajes con repositorios públicos masivos (Python, JavaScript, TypeScript, Go, C#, C++, Ruby) generan mejores autocompletados que los lenguajes de nicho, propietarios o con pocos recursos. Los comentarios de código y los ejemplos de entrenamiento también pueden reflejar hábitos inseguros comunes en foros públicos, como deshabilitar la verificación TLS en demostraciones rápidas.

| Limitación | Qué ocurre en la práctica | Impacto en ingeniería | Control técnico principal |
| --- | --- | --- | --- |
| Alucinación | El modelo inventa un método o nombre de paquete | Compilaciones rotas o riesgo de cadena de suministro | Verificación de paquetes y comprobaciones de compilador |
| No determinismo | El mismo prompt devuelve implementaciones variables | Patrones inconsistentes entre módulos | Custom instructions y linters automatizados |
| Límite de contexto | El modelo omite archivos del repositorio no referenciados | Llamadas a ayudantes erróneas o lógica duplicada | Indexación del espacio de trabajo, Spaces y contexto explícito |
| Sesgo de entrenamiento | El modelo reproduce patrones inseguros de foros | Valores predeterminados débiles como `verify=False` o concatenación SQL | Análisis con CodeQL y revisión obligatoria entre pares |
| Desbalance entre lenguajes | Los frameworks poco comunes reciben sugerencias frágiles | Mayor tasa de error en pilas especializadas | Ejemplos few-shot de la documentación local |

## Cómo funciona en la práctica

Al redactar un informe de políticas para el equipo, comience mapeando las capacidades de Copilot con los riesgos conocidos mediante las Application Cards de GitHub y las salvaguardas del repositorio. Primero, documente una lista rápida de verificación que los desarrolladores ejecuten antes de confiar en cualquier autocompletado o fragmento de chat no trivial. Segundo, configure salvaguardas a nivel de repositorio para que las comprobaciones automatizadas detecten las clases de defectos que los LLM suelen introducir.

Por ejemplo, si Copilot sugiere un cliente HTTP saliente o la instalación de una dependencia durante una sesión de programación, verifique el símbolo y el paquete antes de confirmar el cambio:

```sh
# 1. Confirm a suggested Python package exists and inspect its metadata before installing
python3 -m pip index versions requests

# 2. Verify a suggested Node dependency in the lockfile and run an audit
npm info express version
npm audit --audit-level=high
```

Combine las comprobaciones locales con automatización a nivel de repositorio para que las sugerencias de IA sin validar no superen una revisión apresurada. Agregue una nota mínima en `.github/copilot-instructions.md` que oriente las sugerencias lejos de patrones obsoletos, y exija comprobaciones de estado de CI (pruebas unitarias, linter y CodeQL) mediante conjuntos de reglas de rama:

```markdown
# .github/copilot-instructions.md
- Use parameterized SQL queries only; never concatenate user input into query strings.
- Use TLS 1.2 or higher and never disable certificate verification in HTTP clients.
- Prefer standard library modules already listed in requirements.txt before proposing new packages.
```

Dado que las custom instructions sirven como guía y no como una imposición estricta, trátelas como contexto orientativo y confíe en las puertas de CI como límite obligatorio.

### Convertir los principios en evidencia para la revisión

Un resumen de políticas solo es útil si el equipo puede aplicarlo a una sugerencia real. Para el helper de cifrado del piloto, la fiabilidad y la seguridad exigen comprobar la documentación actual de la biblioteca y la versión compatible con el repositorio antes de aceptar la llamada. La responsabilidad exige que el ingeniero que presenta el cambio pueda explicar el primitivo seleccionado e identificar la prueba que cubre su uso. La transparencia permite que los revisores vean que se examinó la sugerencia y entiendan cualquier limitación o supuesto que deje el código. Una explicación fluida del modelo no demuestra que el helper sea seguro ni actual.

Para la opción inexistente del cliente HTTP, separe tres causas posibles en vez de tratar cada error de la misma manera. El símbolo podría ser una alucinación porque el modelo generó un nombre plausible. También podría estar desactualizado porque los ejemplos de entrenamiento conocidos usan una versión anterior del paquete. O quizá sea válido en otra biblioteca, pero incorrecto para la dependencia de este repositorio. Compruebe la versión instalada, el archivo de bloqueo y la documentación del proveedor. Si el símbolo no está en la interfaz compatible, rechace la sugerencia y añada una prueba específica que falle si la conducta está ausente. Esta revisión respalda directamente la fiabilidad y evita introducir una dependencia solo para compilar código inventado.

El contexto también genera incertidumbre. Un prompt que omite un wrapper interno, un modelo de amenazas o una regla de compatibilidad invita a una respuesta general. Añada los archivos pertinentes o una descripción breve y no sensible del requisito; después, verifique que la respuesta siga el contrato local. No pegue credenciales ni datos de clientes para completar el contexto. Si la fuente necesaria no se puede compartir con la herramienta, el ingeniero puede inspeccionarla por separado y usar el asistente solo para obtener una explicación general.

Un registro práctico del piloto debe indicar la función utilizada, el riesgo observado, la revisión humana realizada y el control final. No use la tasa de aceptación como sustituto de la calidad. Rechazar una sugerencia al detectar una opción inexistente puede ser un resultado de seguridad satisfactorio. Compare los defectos que llegaron a producción, la cobertura de pruebas de límites relevantes y los hallazgos de los revisores, recordando que estas medidas orientan el despliegue, pero no demuestran que el modelo sea seguro en todo contexto.

:::predict Evidencia: la sugerencia del piloto llama a un helper de cifrado obsoleto y la respuesta del chat nombra una opción de cliente HTTP ausente en la versión instalada de la biblioteca del repositorio. ¿Qué acción de revisión aborda mejor ambos riesgos antes de la fusión?
Respuesta: compruebe la API de cifrado y la opción frente a la versión fijada de la dependencia y la documentación actual; después, añada pruebas deterministas y revisión humana en lugar de confiar en una salida fluida.
:::

:::warning Errores comunes
- **Tratar el código fluido como código verificado**: Una salida sintácticamente limpia con comentarios convincentes aún puede contener errores de desplazamiento por uno, condiciones de carrera o marcas inventadas. Compile y ejecute pruebas siempre.
- **Instalar paquetes sugeridos a ciegas**: Aceptar una importación de terceros desconocida desde el chat sin revisar el archivo de bloqueo o los metadatos del registro expone la compilación a confusión de dependencias o paquetes maliciosos.
- **Asumir que el modelo conoce su entorno de ejecución**: Salvo que Copilot se ejecute dentro de un espacio de trabajo con contexto actualizado o realice una comprobación mediante una herramienta aprobada, infiere las versiones de las bibliotecas a partir de datos previos del entrenamiento.
- **Ignorar la disparidad entre lenguajes y frameworks**: Confiar en prompts zero-shot para lenguajes heredados o específicos de dominio sin proporcionar ejemplos locales produce errores sutiles de sintaxis o semántica.
- **Pasar por alto el no determinismo en las revisiones**: Asumir que, porque Copilot completó una tarea ayer con un prompt, un compañero que ejecute el mismo prompt hoy obtendrá una postura de seguridad idéntica.
:::

:::exam-lens Enfoque del examen
- Identifique los seis principios de IA responsable de Microsoft y GitHub (equidad, fiabilidad y seguridad, privacidad y seguridad, inclusión, transparencia y responsabilidad) y relacione cada uno con un escenario operativo.
- Distinga las alucinaciones (API, marcas o paquetes inventados) del sesgo de datos de entrenamiento (reproducir modismos inseguros comunes) y los límites de ventana de contexto (omitir archivos relevantes del repositorio).
- Reconozca por qué el no determinismo y los patrones de entrenamiento desactualizados exigen validación determinista en lugar de confiar en la seguridad aparente del modelo.
- Conozca el papel de las Application Cards de GitHub para ofrecer transparencia sobre los usos previstos, las capacidades y las limitaciones en sugerencias en línea, chat y agentes.
:::

## Resumen

- GitHub Copilot pone en práctica los seis principios de IA responsable de Microsoft: equidad, fiabilidad y seguridad, privacidad y seguridad, inclusión, transparencia y responsabilidad.
- Los modelos de IA generativa predicen tokens probables en lugar de verificar la verdad, lo que genera riesgos de alucinaciones, salidas no deterministas y patrones desactualizados.
- Los límites de la ventana de contexto y la cobertura desigual del entrenamiento entre lenguajes de programación afectan directamente la precisión de las sugerencias.
- Las custom instructions ayudan a orientar la generación, mientras que los compiladores, las auditorías de dependencias, el análisis estático y la revisión humana siguen siendo controles esenciales.
