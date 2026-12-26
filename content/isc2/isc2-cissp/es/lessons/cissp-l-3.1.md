---
id: cissp-l-3.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-3.1
lang: es
title: Principios de diseño seguro en los procesos de ingeniería
summary: Modelado de amenazas, mínimo privilegio, defensa en profundidad, valores seguros por defecto, fallo seguro, separación de funciones,
  simplicidad, confianza cero, privacidad desde el diseño, confiar pero verificar y responsabilidad compartida.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/160/v1/r1/final
  title: SP 800-160 Vol. 1 Rev. 1, Engineering Trustworthy Secure Systems (NIST)
  checked: 2026-11-23
  expect:
  - systems security engineering
- url: https://csrc.nist.gov/pubs/sp/800/207/final
  title: SP 800-207, Zero Trust Architecture (NIST)
  checked: 2026-11-23
  expect:
  - zero trust
- url: https://csrc.nist.gov/glossary/term/fail_safe
  title: Fail safe (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - fail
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
Una empresa de logística está diseñando un nuevo portal de clientes y una API para socios. El primer esbozo de la arquitectura tiene una red plana, una base de datos a la que la capa web accede con una cuenta de administrador compartida, secretos guardados en un archivo de configuración y una nota de diseño que dice "añadiremos la seguridad antes de la puesta en producción". La arquitecta de seguridad se incorpora en la revisión de diseño. Su tarea no es añadir productos después, sino hacer que el diseño en sí sea resistente: menos privilegios, menos partes expuestas, capas más independientes y un comportamiento seguro cuando algo falla. Necesita principios que acepte todo el equipo y una forma repetible de comprobar los diseños frente a ellos.
:::

## Lo que necesita saber
### Seguridad desde el diseño

La ingeniería de seguridad consiste en incorporar la seguridad a los requisitos, la arquitectura, la implementación y la operación. La norma NIST SP 800-160 describe la ingeniería de seguridad de sistemas como una disciplina que abarca todo el ciclo de vida y que se alinea con la ingeniería de sistemas. Las decisiones de diseño tomadas al principio determinan la mayor parte de la seguridad de un sistema, y corregir un fallo más tarde cuesta mucho más que evitarlo.

### Principios básicos de diseño seguro

| Principio | Significado | Ejemplo |
|---|---|---|
| Mínimo privilegio | Dar a cada usuario, proceso y servicio solo el acceso que necesita para su tarea, y nada más | La capa web usa una cuenta de base de datos que solo puede ejecutar las consultas que necesita |
| Defensa en profundidad | Usar varias capas independientes para que un fallo no exponga todo | Filtrado de red, autenticación, comprobaciones de aplicación, cifrado, monitorización |
| Separación de funciones | Dividir las tareas críticas entre personas o componentes distintos | Un desarrollador no puede desplegar en producción solo |
| Valores seguros por defecto (secure by default) | La configuración más segura es el punto de partida | Las cuentas nuevas no tienen acceso hasta que se conceda |
| Fallo seguro (fail closed) y fallo a salvo (fail safe) | Ante un fallo, el sistema deniega el acceso o protege a las personas | Una cerradura de una sala de datos falla cerrada, y una salida de emergencia falla abierta para la seguridad de las personas |
| Economía de mecanismos (mantenerlo simple) | Los diseños simples tienen menos fallos y son más fáciles de verificar | Usar un único servicio de autenticación probado en lugar de cinco hechos a medida |
| Mediación completa | Comprobar la autorización en cada acceso, no solo en el primero | El servidor revalida el permiso en cada llamada a la API |
| Diseño abierto | La seguridad no depende del secreto del diseño, solo de las claves | Algoritmos públicos con claves secretas |
| Mecanismo común mínimo | Limitar los recursos compartidos entre usuarios para evitar fugas | Separar los inquilinos en la capa de datos |
| Aceptabilidad psicológica | Los controles que los usuarios encuentran utilizables se usan | Inicio de sesión único con MFA en lugar de diez contraseñas |
| Confianza cero (zero trust) | Ninguna confianza implícita por ubicación de red. Verificar explícitamente, usar mínimo privilegio, asumir que habrá una brecha | Cada petición autenticada y autorizada, microsegmentación |
| Privacidad desde el diseño | Integrar la protección de la privacidad en el sistema desde el inicio | Recoger datos mínimos, separar identificadores |
| Responsabilidad compartida | El proveedor y el cliente reparten los deberes en los servicios en la nube | El proveedor protege el hardware, el cliente protege la configuración y los datos |
| Confiar pero verificar | Confiar en los socios pero comprobar su trabajo | Derechos de auditoría, registro de las acciones de los proveedores |

La defensa en profundidad solo funciona si las capas son independientes. Dos controles que fallan por la misma causa cuentan como uno.

### Arquitectura de confianza cero

La confianza cero, descrita en la NIST SP 800-207, elimina la idea de una red interna de confianza. Las decisiones de acceso se toman por cada petición, según la identidad, el estado del dispositivo, el contexto y la política, por un punto de decisión de políticas y se aplican en un punto de aplicación de políticas. Los recursos se protegen de forma individual y las sesiones se evalúan de forma continua. Esto encaja con la nube, el trabajo remoto y el uso móvil, donde ya no existe un perímetro.

### Proteger todo el ciclo de vida

Los requisitos de seguridad se escriben junto con los funcionales, los riesgos se analizan, los diseños se revisan, las implementaciones se prueban contra los requisitos y la operación mantiene viva la garantía. El mismo razonamiento se aplica al hardware, al firmware, al software, a los servicios y a los procesos.

### Revisiones de diseño y modelado de amenazas

Una revisión de diseño comprueba la arquitectura frente a los principios y a las debilidades conocidas. El modelado de amenazas, tratado en el dominio de riesgos, proporciona la lista de amenazas contra la que probar el diseño. Las revisiones se realizan en los hitos clave, y los hallazgos entran en el backlog del proyecto con responsables.

### Resiliencia y diversidad

Los sistemas deben seguir funcionando en forma degradada. La redundancia, la degradación controlada, la limitación de tasa y los cortacircuitos evitan que un fallo se extienda. La diversidad (distintos proveedores o tecnologías en capas redundantes) reduce la probabilidad de que un fallo común anule ambas.

### Proteger los componentes de terceros y de código abierto

Elija componentes con mantenimiento activo y procedencia conocida. Regístrelos en una lista de materiales de software (SBOM), evalúe su riesgo y planifique las actualizaciones. Un diseño que depende de una única biblioteca poco conocida tiene un riesgo oculto en la cadena de suministro.

### Tecnología embebida y tecnología operativa

Cuando se controlan procesos físicos, la seguridad de las personas y la disponibilidad van primero. Los diseños separan las redes de control de las redes de negocio, limitan el acceso remoto y usan modos de fallo seguros. Las actualizaciones son más difíciles, así que importan el soporte a largo plazo y los controles compensatorios.

## Cómo funciona en la práctica

### Revisar el diseño del portal

Compare el esbozo con los principios y registre los hallazgos.

| Observación | Principio incumplido | Cambio |
|---|---|---|
| Red plana, capa web junto a la base de datos | Defensa en profundidad | Colocar las capas web, de aplicación y de datos en segmentos separados con rutas filtradas |
| Cuenta de base de datos de administrador compartida | Mínimo privilegio | Cuentas de servicio separadas por componente, de solo lectura cuando sea posible |
| Secretos en un archivo de configuración | Valores seguros por defecto, economía de mecanismos | Secretos en una bóveda gestionada, inyectados en tiempo de ejecución y rotados |
| Interfaz de administración abierta a internet | Mínimo privilegio, confianza cero | Accesible solo mediante un bastión con MFA y grabación de sesiones |
| La API de socios confía en la dirección de red del socio | Confianza cero, mediación completa | TLS mutuo y un token por petición con ámbitos |
| Sin comportamiento definido ante el fallo de una dependencia | Fallo seguro | Si el servicio de autorización no responde, denegar y alertar |
| "Añadir seguridad antes de la puesta en producción" | Seguridad desde el diseño | Requisitos y pruebas de seguridad en cada sprint |

### Escribir requisitos de seguridad

```
SR-04  Toda petición a la API de socios debe llevar un token emitido por el
       servicio de identidad; el ámbito debe comprobarse en el servidor en cada llamada.
SR-09  La cuenta de base de datos de la capa web solo debe tener SELECT e INSERT
       en las tablas indicadas; sin derechos de esquema ni de administración.
SR-12  Si el servicio de identidad no responde, la API debe devolver un error
       y no debe recurrir a un acceso en caché ni por defecto.
SR-15  Los secretos no deben aparecer en el control de código, en las imágenes ni en
       los registros; el escaneo de secretos debe bloquear los commits que los contengan.
```

Cada requisito es comprobable. El equipo añade pruebas y vincula cada una con elementos del diseño.

### Comprobar la independencia de las capas

Si el cortafuegos de aplicaciones web y la aplicación dependen de la misma biblioteca de validación de entradas, un fallo en la biblioteca anula ambas. Añada una capa que funcione con un mecanismo distinto, como una cuenta de base de datos con derechos limitados, para que un fallo en la validación tenga un impacto contenido.

### Elegir el modo de fallo

Para la cerradura de la puerta de un centro de datos, el fallo seguro (quedarse cerrada) protege los datos, pero podría atrapar a personas, así que las normas de seguridad exigen un desbloqueo de emergencia. Gana la seguridad de las personas. Documente la decisión, porque el examen suele preguntar cuál tiene prioridad.

:::predict Evidencia: El propietario de un servicio propone una nueva comprobación de identidad después de la revisión del diseño, pero el cambio podría impedir el acceso del personal de campo durante una interrupción. ¿Qué debe resolver ingeniería antes de implementarlo?
Antes de implementarlo, resolver cómo puede autenticarse el personal y recuperar el acceso cuando el servicio de identidad no esté disponible. Definir una vía de emergencia acotada y aprobada, con atribución, vencimiento y revisión, y luego probar tanto la denegación normal como la recuperación durante una interrupción con usuarios de campo. No implementar una comprobación con una vía de bloqueo sin probar ni depender de una omisión permanente.
:::

### Ejemplo resuelto: Aplicar la decisión

Convertir la necesidad del servicio en requisitos medibles de seguridad y disponibilidad, y luego examinar el efecto en los usuarios y la recuperación. La revisión del diseño debe identificar quién se autentica, qué evidencia se acepta, cómo se aplican las decisiones y qué ocurre cuando el servicio de identidad no está disponible. El personal de campo puede tener conectividad intermitente, así que el diseño necesita una vía de recuperación aprobada que mantenga la rendición de cuentas. Una alternativa no debe conceder acceso amplio de forma silenciosa. Definir un rol de emergencia acotado, exigir un aprobador responsable, registrar su uso y revisar cada evento pronto. Asociar el requisito con los componentes y las interfaces, incluidos el punto de acceso, la red, el proveedor de identidad y el servicio. Asignar una prueba a cada afirmación: inicio de sesión normal, acceso denegado, credenciales vencidas y recuperación controlada. Incluir medidas de rendimiento y facilidad de uso, porque un control que el personal no puede usar puede llevar a soluciones improvisadas inseguras. El propietario debe aceptar el riesgo residual documentado antes de la implementación. Durante la ventana de cambio, comprobar el comportamiento previsto con un grupo piloto pequeño y un contacto de recuperación conocido. Si la prueba revela una vía de bloqueo insegura, revertir el cambio y revisar el diseño. Así, la seguridad forma parte del ciclo de vida del sistema y no queda como una tarea tardía de configuración.



```oca-lab
{
  "id": "cissp-branch-3-1-md",
  "type": "branch",
  "title": "Probar la vía de recuperación durante una interrupción",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El servicio de identidad podría no estar disponible para el personal de campo durante una interrupción. ¿Qué debe exigir la revisión del diseño?",
      "choices": [
        {
          "label": "Definir una vía de recuperación acotada y registrada, y probar sus límites de acceso.",
          "verdict": "best",
          "outcome": "El personal de campo tiene una vía de recuperación acotada y su uso se puede atribuir.",
          "explain": "Una alternativa para interrupciones debe permitir reanudar el trabajo necesario sin conceder acceso amplio y permanente.",
          "next": "second"
        },
        {
          "label": "Permitir que todo el personal de campo tenga un rol permanente de omisión.",
          "verdict": "avoid",
          "outcome": "El acceso de omisión permanente sigue disponible tras la interrupción y debilita el diseño.",
          "explain": "La comodidad no limita el rol ni permite saber quién lo usó."
        }
      ]
    },
    "second": {
      "prompt": "El piloto informa bloqueos de acceso. ¿Qué debe hacer el ingeniero antes del despliegue general?",
      "choices": [
        {
          "label": "Implementar ampliamente y pedir a los usuarios que informen los problemas.",
          "verdict": "avoid",
          "outcome": "Los bloqueos sin resolver pueden interrumpir el trabajo de campo y fomentar soluciones improvisadas inseguras.",
          "explain": "El piloto aporta evidencia de una falla que debe entenderse antes del despliegue general."
        },
        {
          "label": "Revisar los casos fallidos, corregir el diseño y volver a ejecutar las pruebas de recuperación.",
          "verdict": "best",
          "outcome": "Se revisó el diseño teniendo en cuenta las fallas observadas y se volvió a probar la recuperación.",
          "explain": "Una comprobación piloto repetible confirma que el acceso sigue disponible y limitado."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Seguridad como añadido tardío.** Los costes suben, y algunos fallos no pueden corregirse sin rediseñar.
- **Contar capas similares como profundidad.** Las capas deben fallar de forma independiente.
- **Confundir fallo a salvo y fallo seguro.** El fallo a salvo protege a las personas, el fallo seguro protege los activos. La seguridad de las personas va primero.
- **Depender de la oscuridad.** Los diseños ocultos no son un control.
- **Confiar en exceso en la red interna.** Dentro del perímetro existen personal interno y equipos comprometidos.
- **Ignorar la usabilidad.** Los controles que bloquean el trabajo se evitan.
:::

:::exam-lens Enfoque del examen
- Aplique los principios por su nombre a un fallo de diseño descrito y elija la corrección.
- Distingue el fallo seguro del fallo a salvo y sabe que la seguridad de la vida humana tiene prioridad.
- Describa la confianza cero en términos de verificación explícita, mínimo privilegio y asumir la brecha.
- Reconoce la responsabilidad compartida en la nube y que sigue siendo responsable de los datos.
- Elija diseños que pongan la seguridad en los requisitos y en las revisiones tempranas.
:::

## Resumen

- Los principios de diseño seguro guían las decisiones de arquitectura desde el principio.
- El mínimo privilegio, la defensa en profundidad, la separación de funciones y los valores seguros por defecto son los cimientos.
- La confianza cero elimina la confianza implícita basada en la ubicación de red.
- El fallo seguro protege los activos, el fallo a salvo protege a las personas, y la seguridad de las personas gana.
- Use revisiones de diseño y modelos de amenazas para comprobar los diseños frente a los principios.
- Escriba requisitos de seguridad comprobables y siga su rastro a lo largo del ciclo de vida.
