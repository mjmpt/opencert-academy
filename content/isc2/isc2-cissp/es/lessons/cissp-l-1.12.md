---
id: cissp-l-1.12
exam: isc2-cissp
lang: es
title: "Concienciación, educación y formación en seguridad: métodos, contenido y medición del efecto"
summary: "La diferencia entre concienciación, formación y educación, cómo diseñar un programa y cómo saber si funciona."
---

## Escenario

Una empresa manufacturera sufrió un fraude de pagos después de que un contable siguiera un correo convincente que parecía venir del CEO. La empresa ya imparte cada año un curso en línea de 45 minutos que todos completan haciendo clic. La tasa de finalización es del 98 por ciento, pero la tasa de clics en las pruebas de phishing sigue siendo del 22 por ciento. Los responsables de finanzas quieren saber por qué fracasó la formación y qué cambiar. El responsable de seguridad tiene que proponer un programa que trate la concienciación, la educación y la formación de forma distinta, que se dirija a los roles, que use mediciones y que cambie el comportamiento, no solo los registros de finalización.

## Lo que necesita saber
### Tres actividades relacionadas

El NIST SP 800-50 las separa según su finalidad.

| Actividad | Finalidad | Público | Ejemplo |
|---|---|---|---|
| Concienciación | Captar la atención y hacer que la gente se fije en la seguridad | Todos | Carteles, vídeos cortos, recordatorios de phishing |
| Formación | Enseñar habilidades concretas para un puesto | Grupos por rol | Curso de programación segura para desarrolladores, análisis de registros para analistas |
| Educación | Construir un conocimiento profundo y amplio, y favorecer el crecimiento profesional | Profesionales de seguridad | Curso universitario, preparación de certificaciones |

La concienciación dice "esto importa". La formación dice "así se hace su parte". La educación construye la pericia para diseñar y juzgar.

### Ciclo de vida del programa

1. **Diseño**: fijar objetivos ligados a los riesgos y a las políticas, identificar los públicos, elegir los métodos y el presupuesto.
2. **Desarrollo**: escribir contenidos que encajen con los roles y con las herramientas y la cultura de la organización.
3. **Implantación**: programar la entrega, dar a los líderes un papel visible y resolver la logística.
4. **Evaluación y mejora**: medir los resultados y revisar el programa.

El primer requisito es el apoyo de la alta dirección y un presupuesto. Un programa sin respaldo de los líderes se ignora.

### Segmentación por públicos

| Grupo | Necesidades |
|---|---|
| Todo el personal | Phishing, contraseñas y MFA, manejo seguro de datos, canal de notificación, seguridad física, trabajo remoto |
| Personal de nuevo ingreso | Orientación antes de tener acceso, uso aceptable, a quién llamar |
| Mandos intermedios | Su deber de hacer cumplir la política, aprobar accesos, detectar señales de amenaza interna |
| Directivos | Ataques dirigidos (whaling), deberes de decisión, funciones en un incidente |
| TI y administradores | Configuración segura, cuidado de las cuentas privilegiadas |
| Desarrolladores | Programación segura, clases comunes de debilidades, modelado de amenazas |
| Atención al cliente y finanzas | Ingeniería social, verificación de pagos, llamadas con pretexto |
| Contratistas y proveedores | Políticas aplicables y notificación |
| Equipo de seguridad | Habilidades avanzadas, formación en herramientas, certificaciones |

### Métodos

- Sesiones y talleres presenciales o virtuales.
- Módulos cortos de e-learning y microaprendizaje.
- Simulaciones, como pruebas de phishing, ejercicios de mesa y eventos de captura de la bandera.
- Carteles, boletines, páginas de la intranet, charlas en la pausa del almuerzo.
- Gamificación y reconocimiento de buenas conductas, como notificar un mensaje sospechoso.
- Avisos en el momento preciso, como un banner de advertencia en los correos externos o un recordatorio justo al subir un archivo.
- Ejemplo de cultura y de liderazgo: los líderes que cumplen las normas son más convincentes que cualquier curso.

### Temas que merece la pena cubrir

Ingeniería social y phishing en todas sus formas (correo, SMS, voz, audio o vídeo falsificados con deepfake), higiene de contraseñas y MFA, uso seguro de la nube y de los dispositivos personales, manejo de datos sensibles, hábitos de seguridad física (seguir a alguien sin autorización para entrar, mesa limpia), notificación rápida de incidentes, deberes de privacidad y el riesgo de las herramientas de IA generativa cuando el personal pega datos de la empresa en ellas. Los contenidos deben actualizarse a medida que cambia el panorama de amenazas.

### Medir la eficacia

Los recuentos de finalización muestran actividad, no comportamiento. Mejores medidas son:

- La tasa de clics en las simulaciones de phishing y, más importante, la tasa de notificación.
- El tiempo que transcurre desde que llega un correo sospechoso hasta que se notifica.
- El número de incidentes reales causados por error humano, a lo largo del tiempo.
- El recuento de infracciones de la política y de reincidentes.
- Pruebas de conocimiento antes y después de la formación.
- Resultados de encuestas sobre cultura y confianza.
- Llamadas a la mesa de ayuda sobre cuestiones de seguridad.

Fije líneas base y objetivos. Compare grupos. Use los resultados para mejorar los contenidos, no solo para castigar a personas concretas.

### Aspectos éticos y legales

Las simulaciones deben ser justas y evitar trucos que molesten al personal, como ofertas de bonificación falsas en plena crisis. Los registros de formación pueden respaldar la diligencia debida y el cumplimiento de los requisitos legales y contractuales. Hay que informar al personal de que el programa existe y de lo que mide.

### Refuerzo y cultura

La gente necesita una forma sencilla y sin culpabilización para notificar sus errores. Un botón de notificación en el cliente de correo y una respuesta de agradecimiento animan a informar pronto. Repetir mensajes breves funciona mejor que una única charla anual.

## Cómo funciona en la práctica

### Rediseñar el programa del fabricante

1. **Línea base**: medir la tasa de clics actual (22 por ciento), la tasa de notificación (4 por ciento) y el tiempo hasta la primera notificación (3 horas).
2. **Segmentar**: finanzas y los asistentes de dirección reciben cada mes sesiones cortas sobre fraude de pagos y compromiso del correo corporativo (BEC). Los desarrolladores tienen un laboratorio trimestral de programación segura. Todo el personal recibe cada mes módulos de cinco minutos.
3. **Cambio de proceso**: cualquier cambio en una instrucción de pago necesita una llamada de confirmación a un número conocido. La formación explica la regla, y la propia regla bloquea el fraude aunque alguien sea engañado.
4. **Herramientas**: añadir un botón de notificación, un banner para los correos externos y un filtrado automático del correo.
5. **Medir** cada trimestre e informar al comité directivo.

Un cuadro de mando trimestral podría tener este aspecto.

| Métrica | Línea base | T1 | T2 | Objetivo |
|---|---|---|---|---|
| Tasa de clics de phishing | 22% | 15% | 9% | por debajo del 8% |
| Tasa de notificación del phishing simulado | 4% | 18% | 33% | por encima del 40% |
| Mediana del tiempo para notificar | 3 h | 50 min | 20 min | menos de 15 min |
| Solicitudes de cambio de pago verificadas por llamada de confirmación | no se registraba | 71% | 96% | 100% |
| Personal que notifica correos sospechosos reales | 12 al mes | 40 | 75 | en aumento |

Un número creciente de notificaciones es una buena noticia, porque significa que la gente se fija y habla.

### Una lista de comprobación para simulaciones de phishing

```
- Definir el objetivo y el público; informar a recursos humanos y a jurídico
- Usar señuelos realistas y variados; evitar temas humillantes o que se aprovechen de la gente
- Mostrar una lección útil en el momento en que se hace clic
- No publicar nombres individuales; escalar solo las conductas de riesgo repetidas,
  primero con coaching
- Informar de los resultados por grupo; ajustar los contenidos a los temas más débiles
```

### Mantener los contenidos al día

Cuando aparece un nuevo tipo de fraude (por ejemplo, una llamada con clon de voz generada por IA), añada una alerta breve y actualice los módulos. Vincule la formación con incidentes reales, eliminando los nombres.

## Errores comunes

- **Contar las finalizaciones como éxito.** Mida el cambio de comportamiento.
- **Un único curso para todos.** Los contenidos específicos por rol calan mejor.
- **Una cultura punitiva.** El miedo lleva a ocultar los errores. Premie la notificación.
- **Formación solo anual.** Un refuerzo frecuente y breve supera a una maratón anual.
- **Formar en lugar de arreglar el proceso.** Los controles como la verificación por llamada de confirmación y el filtrado del correo ayudan a las personas.
- **Material desfasado.** Las amenazas cambian, así que los contenidos deben actualizarse.

## Enfoque del examen

- Distingue la concienciación, la formación y la educación por finalidad y público.
- Elija el método que encaja con un público y un objetivo dados.
- Identifique métricas que muestren cambio de comportamiento, no solo participación.
- Reconoce el apoyo de la dirección, los contenidos por rol y el refuerzo continuo como factores de éxito.
- Elija las respuestas que combinan la formación con controles de proceso y técnicos.

## Resumen

- La concienciación capta la atención, la formación desarrolla habilidades para el puesto y la educación construye una pericia profunda.
- Diseñe los programas en torno a públicos, riesgos y políticas, y actualícelos a medida que cambian las amenazas.
- Use métodos variados, simulaciones y avisos en el momento preciso.
- Mida las tasas de clics y de notificación, las tendencias de incidentes y el comportamiento, no solo la finalización.
- Cree una cultura de notificación sin culpabilización, con un respaldo visible de los líderes.
- Combine la formación con salvaguardas de proceso y técnicas.
