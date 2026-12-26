---
id: cissp-l-7.8
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.8
lang: es
title: Implementar y dar soporte a la gestión de parches y de vulnerabilidades
summary: 'La gestión de parches y de vulnerabilidades como proceso planificado, basado en el riesgo, probado y medido: inventario de activos,
  descubrimiento, priorización, pruebas, despliegue, verificación, excepciones y métricas.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-25
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/vulnerability_management
  title: Vulnerability management (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - vulnerability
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
El departamento de TI de una universidad parchea los equipos de sobremesa con Windows cada mes sin problemas. Pero una auditoría encuentra otra situación en el resto: el 30 por ciento de los servidores Linux llevan más de un año de retraso, el dispositivo VPN se quedó siete semanas sin una corrección crítica, los instrumentos de laboratorio ejecutan un sistema operativo que el fabricante ya no soporta, y nadie sabe quién es responsable de parchear las bases de datos en la nube que crean los grupos de investigación. Cuando una vulnerabilidad crítica de la VPN empieza a explotarse activamente en todo el mundo, el CIO pregunta con qué rapidez puede la universidad asegurarse de que todos los sistemas afectados están corregidos. Nadie puede responder. La tarea consiste en convertir el parcheado, de una rutina mensual de sobremesas, en un programa empresarial de gestión de parches y de vulnerabilidades.
:::

## Lo que necesita saber
### Gestión de vulnerabilidades y gestión de parches

La **gestión de vulnerabilidades** es el proceso continuo de identificar, evaluar, tratar e informar de las vulnerabilidades de los sistemas y del software. La **gestión de parches** es la parte que adquiere, prueba, despliega y verifica las actualizaciones de software. No toda vulnerabilidad tiene un parche, y no todo parche corrige un fallo de seguridad, pero ambos procesos trabajan juntos. NIST SP 800-40 Rev. 4 presenta el parcheado como un **mantenimiento preventivo** que debe planificarse, y no tratarse como una sucesión de emergencias.

### El ciclo

1. **Inventario de activos**: conocer cada sistema, su software, su versión, su propietario y su importancia. No se puede parchear lo que nadie sabe que existe.
2. **Descubrimiento**: encontrar vulnerabilidades mediante escáneres, avisos de los fabricantes, comparación con el inventario de software, inteligencia sobre amenazas e informes de errores.
3. **Priorización**: decidir qué corregir primero.
4. **Pruebas**: comprobar que el parche no rompe funciones importantes, en proporción al riesgo.
5. **Despliegue**: distribuir por fases, usando la automatización siempre que sea posible.
6. **Verificación**: confirmar que el parche está instalado y que la vulnerabilidad ha desaparecido, a menudo volviendo a escanear.
7. **Informes y métricas**: seguir la cobertura y el tiempo de corrección.

### Priorización basada en el riesgo

Priorice con la gravedad más el contexto:

- la gravedad técnica (por ejemplo, una puntuación CVSS);
- la **explotación conocida**: ¿la vulnerabilidad se explota activamente? Los catálogos de vulnerabilidades explotadas conocidas ayudan en este punto;
- la **exposición**: si está expuesta a Internet o es interna;
- la **importancia del activo**: qué datos y servicios dependen de él;
- los controles compensatorios que ya existen.

Un fallo explotado activamente en un dispositivo VPN expuesto a Internet va primero, incluso antes que un fallo con mayor puntuación en un sistema aislado.

### Grupos de mantenimiento y anillos de despliegue

NIST SP 800-40 sugiere agrupar los activos en **grupos de mantenimiento** con características y enfoques de parcheado similares, como los equipos de sobremesa gestionados, los servidores, los dispositivos de red, los servicios en la nube y los dispositivos que no pueden parchearse de forma normal. El despliegue suele usar **anillos**: primero un grupo piloto y después grupos más amplios, para que los problemas aparezcan pronto.

### Parcheado de emergencia

Algunas vulnerabilidades requieren actuar en días o en horas. El programa define un **proceso de emergencia**: quién decide, cómo se acorta la prueba, qué aprobaciones de cambio se aplican y cómo se comunica. El parcheado de emergencia sigue el proceso de cambios de emergencia; no se salta el control por completo.

### Cuando no se puede parchear

Algunos sistemas no pueden parchearse rápido o no pueden parchearse en absoluto: instrumentos médicos y de laboratorio certificados con un sistema operativo concreto, controladores industriales y productos al final de su vida útil. Opciones:

- **mitigar**: cambiar configuraciones, desactivar funciones vulnerables;
- **aislar**: segmentación de red, controles de acceso estrictos;
- **monitorizar**: detección adicional alrededor del sistema;
- **sustituir**: planificar la retirada y presupuestarla;
- **aceptar**: una aceptación de riesgo documentada, con responsable y fecha de caducidad.

### Responsabilidades

Cada activo necesita un propietario responsable del parcheado, incluidos los recursos en la nube creados fuera de la TI central. En los servicios en la nube, el modelo de responsabilidad compartida decide quién parchea qué: el proveedor parchea la plataforma en los servicios gestionados, mientras que el cliente parchea sus propias máquinas virtuales y aplicaciones.

### Métricas

| Métrica | Qué muestra |
|---|---|
| Cobertura: activos escaneados y gestionados | Huecos de visibilidad |
| Tiempo medio de corrección, por gravedad | Velocidad |
| Porcentaje corregido dentro del objetivo | Cumplimiento de los niveles de servicio |
| Número de vulnerabilidades críticas vencidas | Exposición al riesgo actual |
| Número de excepciones de riesgo activas | Riesgo aceptado y sin tratar |

### Software de terceros y cadena de suministro

Muchas vulnerabilidades están en componentes que la organización no escribió: bibliotecas dentro de las aplicaciones, firmware de los dispositivos de red y agentes instalados por los proveedores. Una lista de materiales de software (SBOM) enumera los componentes de un producto y ayuda a responder "¿nos afecta?" cuando se publica un fallo nuevo en una biblioteca popular. Los contratos con los proveedores deben establecer con qué rapidez entregarán las correcciones de seguridad y cómo avisarán a los clientes.

### Comunicarse con los propietarios de los sistemas

Los programas de parcheado tienen éxito cuando los propietarios entienden su parte. Publique el calendario de las ventanas de mantenimiento, explique por qué los objetivos varían según la gravedad y dé a cada propietario una vista sencilla de sus elementos vencidos. Escale los elementos que siguen vencidos al responsable del propietario según una regla fija, no caso por caso, para que la presión sea justa y previsible.

## Cómo funciona en la práctica

### El programa de la universidad

```text
Inventario: descubrimiento mediante agente + API de la nube; cada servidor y cada base de datos en la
  nube tiene un propietario (el responsable del grupo de investigación para los sistemas de investigación)
Grupos de mantenimiento: sobremesas | servidores Linux | servidores Windows | red y VPN | PaaS en la
  nube (parcheado por el proveedor) | instrumentos de laboratorio (no se pueden parchear)
Objetivos: explotada activamente + expuesta a Internet: 72 h | crítica: 14 días |
  alta: 30 días | el resto: siguiente ciclo
Anillos: piloto del personal de TI (día 1) -> 10 % (día 3) -> todos (día 7) en sobremesas;
  prueba y después producción en servidores
Emergencia: el CISO y el responsable de cambios deciden; prueba abreviada; registro de cambio de emergencia
Instrumentos de laboratorio: VLAN separada, acceso solo desde los PC de los instrumentos, monitorización,
  presupuesto de sustitución solicitado; las excepciones de riesgo caducan a los 12 meses
Verificación: reescaneos autenticados semanales; panel por propietario
```

### La pregunta de la VPN, respondida la próxima vez

Cuando aparezca la próxima vulnerabilidad de VPN explotada activamente, el inventario enumera todos los dispositivos afectados en minutos, el proceso de emergencia aplica la corrección en 48 horas y un reescaneo confirma el cierre. El CIO recibe una única respuesta: todos los sistemas afectados están corregidos y verificados, a una hora indicada.

:::predict El escáner de la universidad señala un problema crítico en un dispositivo VPN, pero el inventario de activos muestra una versión antigua y el responsable del dispositivo informa que se actualizó recientemente. ¿Qué evidencia debe guiar la decisión sobre el parche?
Confirme la versión en ejecución mediante la interfaz de administración aprobada del dispositivo, concilie el registro del inventario y luego relacione el aviso del proveedor con esa versión y su exposición. No implemente un paquete basándose en un registro de escaneo desactualizado. Registre la validación y vuelva a escanear cuando coincidan el inventario y el estado del dispositivo.
:::
```oca-lab
{
  "id": "cissp-7-8-patch-review",
  "type": "branch",
  "title": "Priorizar un parche",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Un parche crítico corresponde a un dispositivo VPN público que se usa para clases remotas. El responsable confirma que la versión actual está afectada. ¿Cuál es el siguiente paso adecuado?",
      "choices": [
        {
          "label": "Consultar las indicaciones del proveedor y probar el parche en un grupo representativo",
          "verdict": "best",
          "outcome": "El equipo prepara una implementación basada en el riesgo y define una condición conocida para revertirla.",
          "explain": "La exposición confirmada hace importante actuar pronto, mientras que las pruebas comprueban la compatibilidad del servicio.",
          "next": "decision"
        },
        {
          "label": "Esperar a la próxima ventana de mantenimiento habitual sin registrar el riesgo",
          "verdict": "avoid",
          "outcome": "El servicio expuesto sigue sin seguimiento ni mitigación.",
          "explain": "Una debilidad crítica expuesta requiere una persona responsable, urgencia y una decisión explícita sobre su tratamiento."
        }
      ]
    },
    "decision": {
      "prompt": "El grupo de prueba pasa la validación, pero el responsable del dispositivo no puede aprobar hoy un reinicio en producción. ¿Cómo debe gestionar el equipo la demora?",
      "choices": [
        {
          "label": "Marcar la vulnerabilidad como cerrada porque las pruebas pasaron",
          "verdict": "avoid",
          "outcome": "Producción sigue siendo vulnerable mientras los registros dan a entender que se corrigió.",
          "explain": "Una prueba satisfactoria no demuestra que se haya instalado el parche en producción."
        },
        {
          "label": "Documentar la aprobación de la persona responsable, las salvaguardas temporales y un plan de implementación con fecha",
          "verdict": "best",
          "outcome": "La exposición restante tiene una persona responsable y una ruta de corrección que se puede revisar.",
          "explain": "Una mitigación y una fecha de revisión ayudan a gestionar el riesgo hasta que la verificación en producción confirme la corrección."
        }
      ]
    }
  }
}
```

Las decisiones sobre parches requieren contexto técnico y una persona responsable del servicio debidamente identificada. Un hallazgo del escáner señala una posible debilidad, pero el equipo aún debe confirmar el producto y la versión afectados, la exposición y la corrección disponible del proveedor. Luego, la universidad puede comparar el riesgo de dejar abierta la debilidad con el riesgo operativo de cambiar un servicio crítico. El grupo de prueba debe representar las configuraciones importantes, no solo los equipos más fáciles de probar. El registro de implementación debe identificar el paquete aprobado, los resultados de las pruebas, los activos afectados y la condición para revertir el cambio. Si se demora un parche, registre el motivo, las salvaguardas compensatorias, quién lo aprobó y la próxima fecha de revisión. Una mitigación como restringir el acceso puede reducir la exposición, pero no cierra la vulnerabilidad. Haga seguimiento hasta que la corrección se instale y verifique. Una comunicación clara permite que instructores y responsables del servicio se preparen para reinicios e interrupciones. El historial resultante ayuda a detectar demoras recurrentes, deficiencias en el inventario de activos y productos que necesitan otro plan de mantenimiento.

:::warning Errores comunes
- **Parchear solo lo fácil.** Los sobremesas se parchean; los servidores, los dispositivos de red y los equipos quedan atrasados.
- **No tener inventario.** Los activos desconocidos nunca se parchean.
- **Priorizar solo por la puntuación.** La explotación conocida y la exposición pesan más.
- **Saltarse la verificación.** Las instalaciones fallidas dejan los sistemas vulnerables mientras los informes dicen "hecho".
- **Tratar los sistemas que no se pueden parchear como un problema ajeno.** Aíslelos, monitorícelos y planifique su sustitución.
- **Saltarse el control de cambios en las emergencias.** Use una vía de emergencia rápida y definida.
:::

:::exam-lens Enfoque del examen
- Describa los pasos de la gestión de vulnerabilidades y de parches.
- Priorice las vulnerabilidades según el riesgo, incluidas la explotación conocida y la exposición.
- Explique las pruebas, el despliegue por fases y la verificación.
- Elija acciones compensatorias cuando no es posible parchear.
- Identifique métricas útiles para el programa.
:::

## Resumen

- La gestión de vulnerabilidades encuentra y trata las debilidades; la gestión de parches despliega las correcciones.
- Un inventario preciso de activos con propietarios va primero.
- Priorice según la gravedad, la explotación activa, la exposición y el valor del activo.
- Pruebe en proporción al riesgo, despliegue por anillos y verifique volviendo a escanear.
- Los sistemas que no se pueden parchear necesitan aislamiento, monitorización, planes de sustitución o una aceptación formal del riesgo.
- Mida la cobertura y el tiempo de corrección, no solo el número de parches.
