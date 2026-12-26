---
id: cissp-l-7.14
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.14
lang: es
title: Implementar y gestionar la seguridad física
summary: 'Operar a diario la seguridad física perimetral e interna: barreras, iluminación, vigilancia, sistemas de control de acceso, guardias,
  cerraduras, detección de intrusiones, gestión de visitantes, monitorización y pruebas.'
origin: ai-draft
sources:
- url: https://www.cisa.gov/topics/physical-security
  title: Physical Security (CISA)
  checked: 2026-11-25
  expect:
  - physical security
- url: https://csrc.nist.gov/glossary/term/physical_access_control
  title: Physical access control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - physical access
- url: https://csrc.nist.gov/glossary/term/fail_secure
  title: Fail secure (NIST CSRC glossary)
  checked: 2026-11-25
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
Un equipo rojo contratado por una empresa farmacéutica entra en el edificio de investigación en menos de 20 minutos. Uno de los evaluadores sigue a los empleados por la entrada del personal llevando dos vasos de café. Otro encuentra una puerta cortafuegos sujeta con una cuña cerca del muelle de carga. Dentro, un laboratorio con datos de investigación sensibles tiene un lector de credenciales, pero la alarma de la puerta está desactivada porque "saltaba todo el rato". Las cámaras grabaron todo, pero nadie vio las imágenes hasta que llegó el informe. El responsable de seguridad de la sede tiene los controles sobre el papel; el problema está en cómo se operan. Esta lección trata de implementar y gestionar la seguridad física como práctica diaria.
:::

## Lo que necesita saber
### Controles perimetrales

- **Vallas y muros** definen el límite y retrasan a los intrusos; su altura y su remate (por ejemplo, diseños antiescalada) determinan cuánto retraso ofrecen.
- **Puertas de acceso** controlan la entrada de vehículos y peatones; con personal o automatizadas mediante control de acceso.
- **Bolardos y barreras** impiden que los vehículos lleguen a los edificios.
- **La iluminación** disuade y complementa a las cámaras; debe cubrir las aproximaciones y las entradas sin zonas ciegas, y mantenerse.
- **Vigilancia**: cámaras (CCTV) que cubran las entradas, los perímetros y las áreas críticas, con retención suficiente para las investigaciones y con monitorización o análisis que generen alertas.
- **Detección de intrusiones perimetrales**: sensores en las vallas y detección de movimiento en las zonas abiertas.

### Controles internos y del edificio

- **Sistemas de control de acceso**: credenciales, PIN y biometría, con niveles de acceso por zona y por horario; registros de cada intento de acceso.
- **Esclusas de control de acceso** (mantraps) y torniquetes para evitar el **tailgating** (seguir a alguien sin que lo sepa) y el **piggybacking** (seguir a alguien con su consentimiento).
- **Cerraduras**: cerraduras mecánicas con control de llaves, cerraduras de combinación y electrónicas; los sistemas de llave maestra necesitan una gestión estricta.
- **Alarmas de puerta**: alarmas de puerta forzada y de puerta sujeta.
- **Detección de intrusiones en el interior**: sensores de movimiento, sensores de rotura de cristal, sensores de contacto en puertas y ventanas.
- **Guardias**: pueden juzgar, responder a los sucesos y disuadir; necesitan formación, instrucciones de puesto claras y supervisión. A veces se usan perros para las rondas perimetrales.
- **Gestión de visitantes**: registro, comprobación de identidad, credenciales visibles, acompañamiento, registro de salida y devolución de la credencial.

### Fallo seguro y fallo a salvo

Cuando falla la energía o un sistema de control, una cerradura eléctrica **falla a salvo** (se libera) o **falla en seguro** (permanece cerrada). NIST describe el fallo en seguro como un modo en el que los controles de seguridad siguen vigentes cuando se produce un fallo. Las puertas de salida en las rutas de evacuación deben permitir salir a las personas, así que las normas de seguridad para la vida exigen que fallen a salvo o que permitan la salida libre desde el interior. Las puertas hacia zonas por las que las personas no necesitan escapar, como las jaulas de almacenamiento, pueden fallar en seguro.

### Detectar, retrasar y responder en la operación

Los controles físicos funcionan como un sistema. Las barreras **retrasan**, los sensores y las cámaras **detectan**, y los guardias o la policía **responden**. Operar el sistema significa asegurarse de que cada parte funciona a diario: se actúa sobre las alarmas, las cámaras funcionan y se vigilan, las puertas cierran y se bloquean, y los tiempos de respuesta son conocidos.

### Gestión del programa

| Actividad | Finalidad |
|---|---|
| Revisiones de acceso | Retirar el acceso de credenciales que ya no se necesita; revisar con más frecuencia las zonas de alta seguridad |
| Gestión de alarmas | Corregir las causas de las alarmas molestas en lugar de desactivar las alarmas |
| Rondas e inspecciones | Encontrar puertas sujetas, cerraduras rotas y luces averiadas |
| Comprobaciones de salud de las cámaras | Confirmar que las cámaras graban, tienen las vistas correctas y conservan las imágenes el periodo establecido |
| Control de llaves y credenciales | Inventario, entrega y devolución; desactivar de inmediato las credenciales perdidas |
| Pruebas | Visitas de equipos rojos, pruebas de tailgating, simulacros de respuesta a alarmas |
| Concienciación | El personal pregunta a las personas sin credencial y comunica las puertas sujetas |
| Métricas | Alarmas de puerta forzada y de puerta sujeta, tiempos de respuesta, resultados de las pruebas de tailgating |

### Integración con la seguridad lógica

Los sistemas de acceso físico también son sistemas de TI: los controladores, los servidores y las cámaras conectadas a la red necesitan parches, segmentación, credenciales robustas y registro. Los datos de las credenciales combinados con los registros de TI pueden revelar anomalías, como un inicio de sesión remoto de alguien que tiene registrada la entrada al edificio.

### Gestión de visitantes y contratistas en la práctica

Los visitantes y los contratistas son una vía habitual para los intrusos, porque el personal está acostumbrado a los desconocidos en esos papeles. Un buen proceso comprueba la identidad frente a una visita registrada previamente, entrega una credencial fechada que se distingue visualmente de las del personal, asigna un anfitrión responsable que acompaña al visitante en las zonas restringidas y recoge la credencial a la salida. Los contratistas que vienen con frecuencia reciben un acceso limitado en el tiempo y vinculado a su contrato, lo revisa el responsable que los contrata y reciben una explicación de las normas de la sede, como la de mesa limpia o los límites para fotografiar.

## Cómo funciona en la práctica

### Las medidas correctoras de la empresa farmacéutica

```text
Tailgating:       torniquetes con sensores antitailgating en la entrada del personal;
                  campaña de concienciación: "una credencial, una persona"; visitas de prueba mensuales
Puerta cortafuegos sujeta: alarma de puerta sujeta al puesto de seguridad tras 30 segundos;
                  rondas cada 2 horas; la puerta cortafuegos sigue fallando a salvo para la evacuación
Alarma de la puerta del laboratorio: causa raíz encontrada (cierrapuertas demasiado débil) y corregida;
                  alarma reactivada; las alarmas molestas se registran cada semana en lugar de apagarse
Cámaras:          el análisis genera alertas por puerta sujeta y movimiento fuera de horario;
                  el operador revisa las alertas en directo; las imágenes se conservan 30 días
Control de acceso: revisión trimestral del acceso al laboratorio por parte de los responsables del
                  laboratorio; los controladores de credenciales se trasladan a una red segmentada
                  con parches y registro en el SIEM
```

### Medir la mejora

Tras tres meses, las pruebas de tailgating tienen éxito 2 veces de cada 20 en lugar de 17 de cada 20, las alarmas de puerta sujeta bajan un 60 por ciento tras reparar las puertas, y cada alarma del laboratorio recibe respuesta en cuatro minutos.

:::predict El lector de credenciales del laboratorio de investigación registra las entradas, pero la alarma de puerta abierta se desactivó tras varias alertas repetidas y nadie revisa las grabaciones de las cámaras durante el turno. ¿Qué debería restablecer primero el responsable del sitio?
El responsable debe restablecer una alarma de puerta que genere una acción y asignar una función de respuesta específica para cada turno. El equipo de instalaciones debe inspeccionar la puerta y el sensor para averiguar por qué se repiten las alertas, mientras que seguridad mantiene la alarma activada y documenta rondas compensatorias temporales si la reparación tarda. La grabación de las cámaras puede ayudar en una investigación posterior, pero no sustituye la detección y respuesta oportunas. El responsable debe verificar el recorrido del evento desde el sensor hasta la notificación y la persona que responde, registrar el tiempo de respuesta y confirmar que la puerta se cierra y queda bloqueada. La revisión también debe comprobar quién puede cambiar los ajustes de la alarma y si se registra cada cambio. Después de la reparación, una prueba controlada durante un turno con personal puede confirmar que la alerta llega a la persona adecuada y que el personal sabe cómo responder sin retrasar una salida segura. Las pruebas periódicas y los registros de tendencias muestran si la solución se mantiene.
:::

```oca-lab
{
  "id": "cissp-714-door",
  "type": "branch",
  "title": "Verifique la alarma de la puerta del laboratorio",
  "start": "shift",
  "nodes": {
    "shift": {
      "prompt": "El equipo de instalaciones reparó el cierrapuertas. Ahora la alarma llega a un buzón que solo se revisa entre semana. ¿Qué debe cambiar antes del fin de semana?",
      "choices": [
        {
          "label": "Dirija las alertas a la persona de guardia y confirme la cobertura durante el cambio de turno.",
          "outcome": "En cada turno hay alguien responsable de confirmar la recepción de la alerta.",
          "explain": "Aunque el sensor funcione, el recorrido de notificación debe estar supervisado durante el acceso de fin de semana.",
          "verdict": "best",
          "next": "check"
        },
        {
          "label": "Pida al supervisor de entre semana que revise el lunes las grabaciones del fin de semana.",
          "outcome": "Una puerta que quede abierta el sábado podría permanecer sin atención durante dos días.",
          "explain": "El video puede ayudar a reconstruir los hechos después. El laboratorio necesita una respuesta oportuna cuando suene la alarma.",
          "verdict": "avoid"
        }
      ]
    },
    "check": {
      "prompt": "Durante una prueba de fin de semana aprobada, el panel registra la alarma, pero nadie acude. ¿Qué debe verificar el responsable?",
      "choices": [
        {
          "label": "Acepte el registro del panel como prueba de que la reparación está completa.",
          "outcome": "La prueba termina sin confirmar que alguien haya respondido.",
          "explain": "El registro demuestra que el panel detectó la condición. No dice nada sobre la entrega ni la confirmación de recepción.",
          "verdict": "avoid"
        },
        {
          "label": "Siga la entrega, la confirmación de recepción y el despacho con la persona de guardia; después, repita la prueba.",
          "outcome": "El responsable puede identificar el traspaso fallido y medir la respuesta después de corregirlo.",
          "explain": "Comparar la hora del panel con los registros de entrega y despacho permite distinguir un problema de enrutamiento de una respuesta sin personal asignado.",
          "verdict": "best"
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Desactivar las alarmas por las falsas alarmas.** Corrija la causa; una alarma silenciada no protege nada.
- **Cámaras que nadie mira.** La grabación ayuda a las investigaciones; la detección necesita monitorización o análisis.
- **Confiar solo en las credenciales en las puertas con mucho tránsito.** El tailgating las anula; añada torniquetes, esclusas y concienciación.
- **Hacer que las puertas de evacuación fallen en seguro.** La seguridad de la vida exige la salida libre.
- **Olvidar que los sistemas de seguridad física son sistemas de TI.** Los controladores y las cámaras necesitan parches y segmentación.
- **No revisar los niveles de acceso.** Los accesos de las credenciales se acumulan igual que los accesos de TI.
:::

:::exam-lens Enfoque del examen
- Elija controles perimetrales e internos para una sede y explique sus funciones de disuadir, detectar, retrasar y responder.
- Explique el tailgating y el piggybacking y los controles contra ellos.
- Elija fallo a salvo o fallo en seguro para una puerta y justifíquelo.
- Describa la operación diaria, las pruebas y las métricas de un programa de seguridad física.
:::

## Resumen

- Los controles perimetrales definen, disuaden y retrasan; los controles internos limitan el movimiento por zonas.
- Las esclusas, los torniquetes y la concienciación evitan el tailgating y el piggybacking.
- Los guardias aportan juicio y respuesta; las cámaras necesitan monitorización para detectar, no solo para grabar.
- Las puertas de evacuación fallan a salvo; las zonas seguras que no son de evacuación pueden fallar en seguro.
- Opere el programa: revisiones de acceso, gestión de alarmas, rondas, pruebas y métricas.
- Los sistemas de seguridad física son sistemas de TI en red y necesitan la misma protección.
