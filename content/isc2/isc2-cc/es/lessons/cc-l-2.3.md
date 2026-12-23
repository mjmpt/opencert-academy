---
id: cc-l-2.3
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-2.3
lang: es
title: 'Concienciación en seguridad: enseñar a las personas a detectar y reportar amenazas'
summary: Por qué las personas son a la vez un objetivo y una defensa, las técnicas de ingeniería social que usan los atacantes (phishing, vishing, pretexting, tailgating y falsificaciones hechas con IA), y cómo construir un programa de concienciación que cambie el comportamiento y lo mida.
sources:
- url: https://csrc.nist.gov/pubs/sp/800/50/r1/final
  title: SP 800-50 Rev. 1, Building a Cybersecurity and Privacy Learning Program (NIST)
  checked: 2026-11-24
  expect:
  - learning program
- url: https://csrc.nist.gov/glossary/term/social_engineering
  title: Social engineering (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - social engineering
- url: https://csrc.nist.gov/glossary/term/phishing
  title: Phishing (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - phishing
---

:::brief Una llamada con voz sintética intenta autorizar una transferencia
El auxiliar de finanzas de una firma de arquitectura recibe una llamada de alguien que suena exactamente como el socio director. La voz dice que un negocio con un cliente se cierra hoy y pide una transferencia urgente de 48.000 euros a la cuenta de un proveedor nuevo, con "la documentación después". El auxiliar la envía. La voz fue generada por una herramienta de IA a partir de un video de una conferencia. La firma tiene antivirus, cortafuegos y MFA, pero nadie le había dicho al personal que una voz conocida puede falsificarse. Los socios le piden al responsable de seguridad de TI que diseñe un programa de concienciación que hubiera impedido esto.
:::

## Diseñar concienciación que transforme el comportamiento real

### Por qué importa la concienciación

Muchos ataques no rompen la tecnología. Engañan a una persona para que haga algo: hacer clic en un enlace, dar una contraseña, abrir un adjunto, transferir dinero o sostener una puerta abierta. La **ingeniería social** es el uso del engaño para manipular a las personas y obtener información o acceso. Los controles técnicos reducen el riesgo, pero las personas toman decisiones finales todos los días. El personal capacitado se convierte en una capa de detección: nota y reporta lo que las herramientas no detectan.

### Técnicas comunes de ingeniería social

- **Phishing**: mensajes fraudulentos, normalmente correos electrónicos, que se hacen pasar por una fuente de confianza para obtener credenciales, dinero o instalar malware en un dispositivo.
- **Spear phishing**: phishing dirigido a una persona o grupo concreto, que usa datos sobre ellos para resultar convincente.
- **Whaling**: spear phishing dirigido a altos ejecutivos.
- **Compromiso de correo electrónico empresarial (BEC)**: los atacantes suplantan o toman el control de la cuenta de correo de un ejecutivo o de un proveedor para pedir pagos o datos.
- **Smishing**: phishing por SMS o aplicaciones de mensajería.
- **Vishing**: phishing por voz, por teléfono, que ahora incluye la **clonación de voz con IA**.
- **Pretexting**: inventar una historia creíble, como "soy de TI y necesito verificar su cuenta".
- **Baiting (cebo)**: dejar memorias USB infectadas o ofrecer descargas gratuitas.
- **Tailgating / piggybacking**: seguir a una persona autorizada a través de una puerta segura.
- **Deepfakes**: video o audio generados por IA que suplantan a una persona real.

### Los resortes de presión

Los atacantes usan emociones y presión para que la gente deje de pensar:

- **Urgencia**: "Esto debe hacerse en la próxima hora."
- **Autoridad**: "El CEO necesita esto."
- **Miedo**: "Su cuenta será bloqueada."
- **Escasez o recompensa**: "Solo hoy", "Ha ganado".
- **Familiaridad y confianza**: un nombre, un logotipo o una voz conocidos.
- **Secreto**: "No le diga a nadie todavía."

Enseñar a las personas a notar estos resortes funciona mejor que enseñarles una lista de correos falsos de ejemplo.

### Concienciación, capacitación y educación

NIST describe un continuo de aprendizaje:

- **Concienciación**: mensajes breves y frecuentes que mantienen la seguridad presente para todos: carteles, boletines, videos cortos, recordatorios.
- **Capacitación**: enseña habilidades específicas para un puesto, como cómo el personal de finanzas verifica los cambios de pago o cómo los desarrolladores escriben código seguro.
- **Educación**: aprendizaje más profundo y prolongado para profesionales de seguridad, como cursos y certificaciones.

Un programa tiene los tres, ajustados a los puestos.

### Construir el programa

1. **Obtener el respaldo de la dirección** y convertirlo en parte de la política.
2. **Evaluar las necesidades**: qué puestos enfrentan qué amenazas (finanzas enfrenta BEC; recepción enfrenta pretexting y tailgating).
3. **Entregar contenido** en piezas cortas y regulares, capacitación de incorporación para el personal nuevo y repasos anuales.
4. **Realizar simulaciones**, como pruebas de phishing, para practicar de forma segura.
5. **Facilitar el reporte**: un botón de "reportar phishing", un número de teléfono claro y una cultura sin culpables, para que las personas reporten sus errores rápido.
6. **Medir y mejorar.**

### Medir la efectividad

Las métricas útiles incluyen:

- **Tasa de clic** en el phishing simulado (debe bajar con el tiempo).
- **Tasa de reporte**: porcentaje del personal que reporta phishing simulado y real (debe subir; a menudo es más útil que la tasa de clic).
- **Tiempo de reporte** de un correo de phishing real.
- **Tasas de finalización** de la capacitación por departamento.
- Número de incidentes reales causados por ingeniería social.

### Procedimientos que respaldan a las personas

La concienciación funciona mejor con procedimientos sencillos que den a las personas una forma segura de decir no. El más importante en pagos: **verificar cualquier cambio de datos bancarios o solicitud de pago urgente por un segundo canal conocido**, como llamar a un número del archivo del proveedor, nunca a uno que aparezca en el mensaje.

### Ingeniería social física

No todos los ataques llegan por una pantalla. Los atacantes pueden hacerse pasar por repartidores, personal de limpieza o contratistas para entrar a un edificio, mirar por encima del hombro para ver una contraseña (**shoulder surfing**) o revisar la basura en busca de documentos (**dumpster diving**). Los procedimientos de visitantes, las credenciales, los escritorios limpios y los contenedores de trituración son las defensas.

## Fomentar el reporte sin culpa ante phishing y engaños con AI

El programa del responsable de seguridad:

```text
Todo el personal (trimestral): módulo de 10 minutos sobre los resortes de la ingeniería social;
  consejo mensual de una página; carteles junto a las impresoras y las puertas
Finanzas (capacitación por puesto):
  - Procedimiento de cambio de pago: llamar al número conocido, segundo aprobador
    para cualquier beneficiario nuevo o importe superior a 5.000 EUR
  - Sesión sobre BEC y falsificaciones de voz y video con IA, con demostración
Recepción: registro de visitantes, nada de tailgating, pedir con cortesía identificación a quien no se conoce
Simulaciones: pruebas mensuales de phishing, con dificultad variada; una prueba de vishing
  por trimestre para finanzas
Reporte: botón "Reportar phishing" en el cliente de correo; línea directa; sin culpables
Métricas a los socios cada trimestre: tasa de clic, tasa de reporte, tiempo de reporte
```

### Los primeros meses

La primera simulación de phishing tiene una tasa de clic del 21 % y una tasa de reporte del 9 %. Tras tres meses de módulos breves y retroalimentación inmediata para quien hace clic, la tasa de clic baja al 6 % y la tasa de reporte sube al 48 %. En el cuarto mes llega un correo real de BEC que pide cambiar la cuenta bancaria de un proveedor. El auxiliar llama al proveedor al número del archivo, se confirma que la solicitud es falsa y el correo se reporta en diez minutos.

### Cultura por encima de la culpa

Cuando un arquitecto admite que hizo clic en un enlace de phishing real, el responsable de seguridad le agradece por reportarlo rápido. La contraseña de la cuenta se restablece y el dispositivo se revisa en menos de una hora. Culpar a las personas hace que oculten sus errores, lo que le da más tiempo a los atacantes.

:::predict ¿Por qué conviene reconocer los reportes rápidos de mensajes sospechosos aunque resulten falsos positivos?
Fomentar reportes sin culpa reduce el tiempo de detección y evita que el temor oculte ataques reales.
:::

:::warning Evitar la formación punitiva que inhibe el reporte de incidentes
- **Capacitar una vez al año y nada más.** Los recordatorios breves y frecuentes funcionan mejor.
- **Medir solo las tasas de clic** e ignorar el reporte.
- **Avergonzar a quienes fallan las simulaciones**, lo que reduce el reporte.
- **No tener un procedimiento de verificación** para las solicitudes de pago o de datos.
- **Suponer que una voz o un rostro conocidos son una prueba** en la era de los deepfakes.
:::

:::exam-lens Reconocer prácticas eficaces frente a charlas aisladas
- Identificar técnicas de ingeniería social: phishing, spear phishing, whaling, vishing, smishing, pretexting, baiting, tailgating.
- Reconocer resortes de presión como la urgencia y la autoridad.
- Distinguir concienciación, capacitación y educación.
- Describir cómo construir y medir un programa de concienciación.

Puntos clave:

- La ingeniería social manipula a las personas; el personal capacitado es una capa de detección.
- Los atacantes usan urgencia, autoridad, miedo y familiaridad.
- La concienciación es para todos; la capacitación depende del puesto; la educación es profunda.
- Las simulaciones, un reporte sencillo y una cultura sin culpables construyen buenos hábitos.
- Mida la tasa de clic, la tasa de reporte y el tiempo de reporte, y verifique las solicitudes por un segundo canal.
:::
