---
id: cysa-l-2.3b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.3
lang: es
title: 'Mitigación y corrección: parches, controles compensatorios, excepciones y validación'
summary: Cómo corregir o reducir una vulnerabilidad cuando aplicar parches es fácil, difícil o imposible, y cómo demostrar que la solución funcionó.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/compensating_controls
  title: Compensating controls (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - compensating
- url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
  title: Known Exploited Vulnerabilities Catalog (CISA)
  checked: 2026-11-23
  expect:
  - known exploited vulnerabilities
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
La lista de prioridades está lista, pero tres tickets se atascan. El sistema financiero usa una versión del sistema operativo admitida por el proveedor, que se niega a corregirla hasta el próximo trimestre. Un servidor de base de datos de producción no puede reiniciarse fuera de la ventana trimestral. Una estación de imágenes médicas usa una versión de Windows sin soporte porque el software del escáner no funciona en una versión más reciente. La corrección es donde la seguridad se cruza con las operaciones, y la respuesta rara vez consiste solo en «instalar el parche».
:::

## Lo que necesita saber

### Opciones de corrección

Para cada vulnerabilidad, puede elegir una o varias acciones:

| Opción | Función | Cuándo usarla |
| --- | --- | --- |
| Aplicar parche o actualizar | Elimina la falla | Opción predeterminada para software con soporte |
| Cambiar la configuración | Desactiva la función o el servicio vulnerable | La falla se evita al cambiar una opción, como desactivar SMBv1 o quitar un módulo |
| Control compensatorio | Reduce el riesgo mientras persiste la falla | No es posible aplicar el parche todavía o nunca |
| Parche virtual | Una regla de WAF, IPS o EDR bloquea el patrón de exploit | Mientras se espera una solución del proveedor |
| Aislar o segmentar | Elimina rutas de red al activo | Sistemas heredados o sin soporte |
| Retirar | Elimina el activo | Sistemas innecesarios o al final de su vida útil |
| Aceptar el riesgo | La dirección conserva el riesgo deliberadamente | Riesgo bajo o costo muy superior al beneficio |

El glosario de NIST describe controles compensatorios como salvaguardas usadas en lugar de los controles recomendados, con protección equivalente o comparable. Deben ser reales, probados y documentados, con una fecha de vencimiento.

### Gestión de parches como proceso

NIST SP 800-40 Rev. 4 presenta la aplicación de parches como mantenimiento rutinario con un proceso definido, no como una serie de emergencias. Incluye:

- **Inventario y responsables.** Qué sistemas, quién responde por ellos y cuándo se pueden mantener.
- **Categorías de mantenimiento.** Actualizaciones mensuales rutinarias y actualizaciones de emergencia para fallas explotadas.
- **Pruebas.** Un grupo piloto o entorno de ensayo antes de ampliar el despliegue.
- **Despliegue con reversión.** Una copia de seguridad o instantánea, un plan para revertir y criterios claros de éxito.
- **Verificación.** Confirme que se aplicó el parche, que el servicio funciona y que el escáner lo confirma.
- **Métricas.** Tiempo de corrección por prioridad, cobertura de parches y antigüedad de pendientes.

### Obstáculos y cómo gestionarlos

Razones habituales por las que un sistema vulnerable sigue sin corregirse:

- **Interrupción del negocio.** El servicio no puede detenerse. Planifique redundancia, como corregir un nodo por vez, o acuerde una ventana.
- **Software heredado y sin soporte.** No hay correcciones. Aísle, restrinja el acceso, aumente la supervisión y planifique su sustitución.
- **Dependencia del proveedor y contratos.** Los acuerdos de soporte pueden exigir autorización del proveedor para realizar cambios. Plantee el problema pronto y haga seguimiento de sus compromisos.
- **Riesgo de compatibilidad.** Un parche podría romper la aplicación. Pruébelo y tenga preparada una reversión.
- **Impedimentos como certificaciones.** Los dispositivos regulados pueden requerir una nueva validación después de cualquier cambio.

Cuando no pueda corregir a tiempo, documente la excepción: el activo y la falla, el motivo, los controles compensatorios, la persona que aprueba, el vencimiento y la revisión. La aceptación del riesgo firmada por el responsable del sistema o un delegado autorizado forma parte del programa; no es una vía para eludirlo.

### Corrección mediante código seguro

Las fallas de aplicaciones requieren cambios de código. Use consultas parametrizadas para evitar inyección, codifique la salida para impedir cross-site scripting, aplique autorización en cada solicitud para corregir controles de acceso deficientes, actualice bibliotecas vulnerables y cambie secretos filtrados. Añada una prueba de regresión para cada corrección.

### Validación

La corrección no está terminada hasta verificarla:

1. **Vuelva a escanear** el activo con el mismo método que detectó la falla.
2. **Pruebe la función** para confirmar que el servicio sigue funcionando.
3. **Revise registros y supervisión** para detectar efectos secundarios.
4. **Cierre el ticket** con pruebas: identificador del escaneo y números de versión.
5. **Compruebe si reaparece la falla.** Si vuelve, busque la plantilla, imagen o script que la reintroduce.

## Cómo funciona en la práctica

Resuelva los tres tickets bloqueados.

**Sistema financiero, el proveedor no aplicará parches durante un trimestre.** La falla permite ejecución remota de código en un servicio del puerto 8443. Aplique controles provisionales y documéntelos:

```text
Excepción EX-2026-114
Activo: fin-app-01     CVE: CVE-2024-XXXX (ejecución remota de código, KEV: no, EPSS 0.34)
Motivo: parche del proveedor programado para 2027-02-15
Controles compensatorios:
  1. Cortafuegos: tcp/8443 permitido solo desde 10.20.9.0/28 (servidores de aplicaciones financieras)
  2. Firma de IPS habilitada en modo de bloqueo (verificada con tráfico de prueba 2026-11-23)
  3. Alerta de EDR ante procesos secundarios del ejecutable del servicio
Responsable: director de TI de Finanzas      Aprobado: CISO 2026-11-23     Vence: 2027-03-01
```

**Base de datos de producción, ventana trimestral.** Compruebe si se puede alcanzar la falla. Si es posible desactivar el componente vulnerable mediante la configuración, pruebe el cambio en ensayo y aplíquelo reiniciando solo ese componente. Si no, programe el parche para la siguiente ventana y restrinja la red ahora.

```text
-- verify the vulnerable feature is unused before disabling
SELECT feature_name, usage_count FROM audit_feature_usage WHERE feature_name='legacy_xml_import';
-- result: usage_count 0 over 12 months -> safe to disable
```

**Estación de imágenes con un sistema sin soporte.** Asígnela a su propia VLAN y use un firewall de denegación predeterminada que permita solo el servidor PACS y el servidor de actualizaciones del proveedor. Desactive el almacenamiento masivo USB, active la lista de permitidas de aplicaciones y supervise el host con un sensor de red. Registre un plan y una fecha para sustituirla.

**Cierre del proceso.** Vuelva a escanear después de la ventana de parches.

```text
Scanner rescan summary (generic export)
Host db-02: plugin 192345 (not found in latest scan)    -> verified fixed
Host fin-app-01: plugin 188233 present, mitigated by EX-2026-114 -> status: mitigated, not fixed
```

Observe la diferencia en el campo de estado. «Mitigada» conserva el elemento en el panel y le asigna vencimiento; «corregida» lo elimina.

### Cambios de emergencia

Cuando una falla de KEV afecta un sistema expuesto a Internet, use un proceso de cambio de emergencia: aprobación más breve, acción inmediata y documentación completa después. Acuerde de antemano quién aprueba para que el proceso funcione a las 02:00.

### Ejemplo trabajado: distinguir mitigación de corrección

Hay una actualización crítica disponible para un servidor de aplicaciones con soporte, pero el responsable del servicio informa que el proveedor aún no terminó las pruebas de compatibilidad. El servidor gestiona registros internos de casos y solo es accesible desde un conjunto limitado de hosts de aplicaciones. El equipo de seguridad no debe anular el requisito de actualización solo por la preocupación del responsable ni exigir un cambio de producción no probado sin un plan de reversión.

El responsable del servicio proporciona la dependencia del proveedor, el calendario de pruebas y la fecha de la siguiente versión. El responsable de vulnerabilidades consulta el inventario y los registros de red para confirmar qué hosts de aplicaciones pueden acceder al servidor. Operaciones verifica que se pueda aplicar una restricción de acceso sin interrumpir el flujo de casos. El cambio se documenta, revisa y prueba para el rango de origen previsto. Se asigna la supervisión a una persona responsable de operaciones, con una ruta de alerta específica si aparecen conexiones inesperadas. Estas medidas reducen la exposición mientras continúa el trabajo de compatibilidad.

El registro de excepción identifica los activos afectados, la vulnerabilidad, el servicio empresarial, el responsable de riesgos, el motivo, la evidencia de controles, el riesgo residual, la fecha de vencimiento y la siguiente revisión necesaria. Enlaza con un ticket de corrección que incluye un hito de prueba y una ventana de despliegue prevista. La fecha de revisión debe ser anterior al vencimiento de la excepción, para que el responsable tenga tiempo de actuar si fallan las pruebas. Si aumenta la exposición del sistema o se detiene la supervisión, el equipo reevalúa de inmediato en lugar de esperar el recordatorio del calendario.

Después de un despliegue correcto, el equipo comprueba la versión instalada y ejecuta un análisis de validación adecuado. El resultado debe mostrar que el componente afectado ya no está presente o no es vulnerable. Si el analizador informa del mismo hallazgo, investigue si falló el parche, si el análisis llegó a otra instancia o si la detección está desactualizada. Mantenga abierta la excepción hasta que la evidencia resuelva la discrepancia. Luego actualice el registro como corregido y conserve la evidencia del cambio. Esta distinción reconoce a los responsables del servicio la reducción del riesgo y mantiene visible el trabajo restante.

:::predict Un servidor heredado no se puede actualizar esta semana y su responsable solicita una excepción de seis meses. ¿Qué debe exigir el responsable de vulnerabilidades antes de decidir?
Exija un responsable de riesgos identificado, el motivo empresarial, evidencia de la exposición actual, un control compensatorio de duración limitada y una fecha de revisión más próxima vinculada a un plan de parches. Confirme que el control funcione y defina cómo detectará el equipo un cambio de riesgo. Una excepción registra la aceptación del riesgo residual; no marca la falla como corregida. Vuelva a validar después del cambio aprobado y cierre solo cuando la evidencia demuestre que la condición vulnerable desapareció.
:::

:::warning Errores habituales
- **Marcar como corregida una falla con control compensatorio.** Mantenga el estado abierto como mitigado hasta instalar la corrección real.
- **Crear excepciones sin vencimiento.** Las excepciones permanentes se convierten en exposición permanente.
- **Aplicar parches sin plan de reversión.** Si el parche rompe la aplicación, necesitará volver atrás.
- **No probar el control compensatorio.** Una regla de firewall que nunca se ha probado puede no funcionar. Valídela con tráfico real.
- **Corregir la instancia, pero no su origen.** Actualice la imagen base o plantilla para que la falla no reaparezca en el siguiente despliegue.
- **Omitir la aprobación del responsable.** Aceptar el riesgo es una decisión del negocio. Seguridad asesora; los responsables deciden.
:::

:::exam-lens Enfoque del examen
- Elija entre parche, cambio de configuración, control compensatorio, aislamiento, aceptación y retirada.
- Identifique impedimentos habituales y cómo resolverlos.
- Redacte o evalúe un registro de excepción: alcance, control, responsable y vencimiento.
- Describa cómo validar y qué pruebas confirman una corrección.
- Explique cómo manejar cambios de emergencia ante fallas explotadas activamente.
:::

## Resumen

- Hay varias opciones válidas de corrección. La adecuada depende del riesgo, costo y restricciones.
- Los controles compensatorios y los parches virtuales reducen temporalmente el riesgo y deben probarse y tener límite de tiempo.
- La gestión de parches es un proceso planificado con pruebas, reversión, verificación y métricas.
- Las excepciones necesitan responsables, aprobación y vencimiento.
- La verificación mediante nuevo escaneo y prueba funcional cierra el proceso.
