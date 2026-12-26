---
id: cissp-l-7.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.9
lang: es
title: Comprender y participar en los procesos de gestión de cambios
summary: Cómo se solicitan, evalúan, aprueban, prueban, implementan, documentan y revisan los cambios, los tipos de cambio, el papel del comité
  asesor de cambios y el lugar de la seguridad en cada paso.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/configuration_control
  title: Configuration control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - configuration control
- url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
  title: SP 800-128, Guide for Security-Focused Configuration Management (NIST)
  checked: 2026-11-25
  expect:
  - configuration management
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
Un viernes por la tarde, una caída deja sin funcionar durante tres horas el proceso de pago de un comercio en línea. La causa: un ingeniero de red cambió una regla del cortafuegos para ayudar a un desarrollador a probar un nuevo proveedor de pagos. El cambio no quedó registrado, nadie más lo revisó, se hizo directamente en producción y, por error, se eliminó la regla antigua que protegía la base de datos. Cuando el ingeniero intentó deshacerlo, no recordaba el ajuste anterior exacto. El lunes, el CIO pide a los responsables de seguridad y de operaciones que expliquen cómo deben gestionarse los cambios y cómo participa la seguridad. La respuesta es un proceso de gestión de cambios lo bastante rápido para usarlo y lo bastante riguroso para que importe.
:::

## Lo que necesita saber
### Por qué la gestión de cambios

La mayoría de las caídas y muchos incidentes de seguridad van precedidos de un cambio. La **gestión de cambios** hace que los cambios sean visibles, revisados y reversibles. NIST llama a la disciplina relacionada **control de configuración**: el proceso de controlar las modificaciones del hardware, el firmware, el software y la documentación, para proteger los sistemas frente a modificaciones indebidas antes, durante y después de la implementación. La seguridad se preocupa por dos motivos: los cambios no revisados pueden abrir brechas, y los cambios no registrados impiden distinguir los legítimos de los de un atacante.

### El proceso de cambio

| Paso | Qué ocurre | Papel de la seguridad |
|---|---|---|
| Solicitud | El solicitante describe el cambio, el motivo, los sistemas afectados y el momento | Las solicitudes deben estar en el sistema; nada de "cambios de pasillo" |
| Evaluación | Impacto, riesgo, dependencias, recursos y plan de marcha atrás | Análisis de impacto en seguridad para los cambios que afectan a controles o datos |
| Aprobación | La autoridad adecuada aprueba según el riesgo | Revisor de seguridad o miembro del comité para los cambios relevantes |
| Pruebe | El cambio se prueba en un entorno que no es de producción | Comprobar que los controles siguen funcionando; sin exposición nueva |
| Programación y comunicación | Se elige la ventana de cambio y se informa a los usuarios afectados | Evitar conflictos con eventos de seguridad o con periodos de congelación |
| Implementación | El cambio lo realiza personal autorizado, siguiendo el plan | Separación de funciones: quien implementa no es el único aprobador |
| Verificación | Se confirma que el cambio funcionó y que nada se rompió | Verificar los ajustes de seguridad y la monitorización |
| Documentación | Se actualizan los registros: configuración, CMDB, diagramas | Las líneas base se actualizan para que la detección de desviaciones siga siendo precisa |
| Revisión | Revisión posterior a la implementación, sobre todo para los cambios fallidos o de emergencia | Lecciones sobre el impacto en seguridad |

### Tipos de cambio

- **Cambios estándar**: cambios de bajo riesgo, repetibles y preaprobados, con un procedimiento documentado, como añadir un usuario a un grupo estándar o desplegar un parche rutinario. Se realizan con rapidez.
- **Cambios normales**: se evalúan y aprueban caso por caso, a menudo por un **comité asesor de cambios (CAB)** para los elementos de mayor riesgo.
- **Cambios de emergencia**: necesarios con urgencia para restaurar un servicio o corregir una amenaza activa. Usan una vía de aprobación abreviada, a menudo un CAB de emergencia con pocas personas, y se documentan y revisan después. Urgencia no significa falta de registro.

### El comité asesor de cambios

Un CAB reúne a representantes de operaciones, de los propietarios de aplicaciones, de seguridad y del negocio para revisar los cambios significativos. Comprueba el riesgo, el momento, los recursos y los conflictos. Un CAB debe centrarse en los cambios arriesgados; si tiene que aprobar cada cambio trivial, la gente lo saltará.

### Análisis de impacto en seguridad

Para los cambios que tocan partes de un sistema relevantes para la seguridad, un **análisis de impacto en seguridad** pregunta: ¿el cambio afecta a un control, expone una interfaz nueva, altera los flujos de datos, modifica los derechos de acceso o exige nueva monitorización? NIST SP 800-128 lo convierte en un paso estándar de la gestión de configuración centrada en la seguridad.

### Planes de marcha atrás

Todo cambio necesita una forma de volver atrás: una configuración guardada, una instantánea, una versión anterior del código o un procedimiento manual documentado. El plan incluye un momento de decisión: si a esa hora el cambio no funciona, se revierte.

### Detectar cambios no autorizados

La gestión de cambios funciona junto con la monitorización de la configuración. La monitorización de la integridad de archivos, la detección de desviaciones de configuración y los registros de auditoría de la nube muestran los cambios; compararlos con los registros de cambios aprobados revela los cambios no autorizados, que pueden ser errores o ataques.

### Gestión de cambios en DevOps

En los pipelines automatizados, muchos controles se trasladan al propio pipeline: los cambios se hacen como código, se revisan entre pares en las solicitudes de incorporación de cambios (pull requests), se prueban automáticamente, se aprueban mediante políticas y se despliegan con reversión automática. Los principios siguen siendo los mismos: visibilidad, revisión, pruebas y trazabilidad.

### Métricas de la gestión de cambios

Las medidas útiles muestran si el proceso protege el negocio sin frenarlo: el porcentaje de cambios que causaron incidentes, el número de cambios de emergencia comparado con los normales, el número de cambios no autorizados detectados y el tiempo medio desde la solicitud hasta la implementación. Un aumento de la proporción de cambios de emergencia suele indicar una mala planificación, mientras que un tiempo de aprobación largo empuja a la gente a saltarse el proceso.

## Cómo funciona en la práctica

### Cómo debería haber sido el cambio del cortafuegos

```text
Solicitud:      CHG-8812 permitir las IP de pruebas del proveedor de pagos hacia la API de staging
                (no de producción)
Evaluación:     notas de revisión de seguridad: solo staging; la regla de la base de datos debe
                permanecer sin cambios; la regla caduca en 14 días
Aprobación:     responsable de red + revisor de seguridad (cambio normal, riesgo medio)
Prueba:         regla aplicada en el cortafuegos de staging; el desarrollador confirma la conectividad
Implementación: ventana del martes a las 19:00; el ingeniero aplica; un segundo ingeniero revisa la diferencia
Verificación:   la prueba de pago funciona; el escaneo confirma que la base de datos no es accesible desde Internet
Documentación:  línea base de la regla del cortafuegos actualizada; la regla tiene responsable y caducidad
Revisión:       no necesaria (correcto, sin incidentes)
Marcha atrás:   configuración guardada de antes del cambio; comando de restauración documentado
```

### Después de la caída

El comercio añade detección automática: cualquier cambio en el cortafuegos sin ticket correspondiente genera una alerta al SOC en minutos. Se amplían los cambios estándar para que el trabajo rutinario sea rápido, lo que elimina la principal excusa para saltarse el proceso.

:::predict Una actualización del cortafuegos restableció el servicio durante una interrupción, pero el ticket de emergencia no incluye el conjunto final de reglas y la persona revisora habitual no estaba disponible. ¿Qué debe ocurrir ahora?
Quien implementó el cambio debe adjuntar la configuración real y la evidencia de la interrupción, identificar los servicios afectados y solicitar cuanto antes una revisión retrospectiva de la persona autorizada responsable. El equipo debe comparar la regla activa con el acceso mínimo necesario, eliminar cualquier exceso y documentar las acciones posteriores y la aprobación.
:::

Un registro de cambios es útil solo si describe el alcance real y ofrece a quienes lo revisan información suficiente para decidir. En el cambio del cortafuegos, la solicitud debe identificar la necesidad empresarial, el origen y el destino, el servicio, la persona responsable, la duración y los sistemas que dependen de la regla. La revisión del impacto de seguridad comprueba si el acceso propuesto es más amplio de lo necesario y si los registros permiten observar su uso. El plan de pruebas debe indicar el resultado esperado y quién lo verificará. El plan de reversión debe ser viable durante la misma ventana de cambio, con una versión de configuración conocida y autoridad para restaurarla. Después de implementar, compare la configuración activa con la solicitud aprobada y adjunte evidencia. Si una interrupción obliga a actuar de emergencia, registre cuanto antes el motivo y el cambio realizado. Una revisión posterior debe comprobar tanto el restablecimiento del servicio como el cumplimiento de las políticas. Estos pasos permiten que la gestión de cambios controle el riesgo y, a la vez, facilite el trabajo necesario.

:::warning Errores comunes
- **Cambios no registrados.** Provocan caídas y ocultan ataques.
- **No tener plan de marcha atrás.** Sin el estado anterior, la recuperación tarda horas.
- **Un CAB para todo.** Los procesos lentos y burocráticos se saltan; use cambios estándar.
- **La emergencia como excusa.** Los cambios de emergencia siguen necesitando registro y revisión.
- **Ignorar el impacto en seguridad.** Los cambios en controles, accesos y flujos de datos necesitan una mirada de seguridad.
- **No actualizar las líneas base ni la documentación.** La detección de desviaciones marca entonces cambios aprobados o no detecta los reales.
:::

:::exam-lens Enfoque del examen
- Ordene los pasos de la gestión de cambios y explique cada uno.
- Distingue los cambios estándar, normales y de emergencia.
- Describa el papel del CAB y el papel de la seguridad en la gestión de cambios.
- Explique el análisis de impacto en seguridad y la planificación de la marcha atrás.
- Relacione la gestión de cambios con la gestión de configuración y la detección de cambios no autorizados.
:::

## Resumen

- La gestión de cambios hace que los cambios sean visibles, revisados, probados y reversibles.
- Pasos: solicitud, evaluación, aprobación, prueba, implementación, verificación, documentación y revisión.
- Los cambios estándar están preaprobados; los normales se evalúan; los de emergencia son rápidos pero se registran igualmente.
- La seguridad participa mediante el análisis de impacto, las aprobaciones y la verificación.
- Todo cambio necesita un plan de marcha atrás con un momento de decisión.
- Compare los cambios detectados con los registros aprobados para encontrar los cambios no autorizados.
