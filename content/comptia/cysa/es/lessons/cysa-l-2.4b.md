---
id: cysa-l-2.4b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-2.4
lang: es
title: Creación de un programa de gestión de vulnerabilidades
summary: Ciclo de vida, funciones, políticas, métricas y tratamiento de casos especiales que convierten el escaneo en un programa operativo.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)
  checked: 2026-11-23
  expect:
  - patch management
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)
  checked: 2026-11-23
  expect:
  - risk assessments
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
Hace dos años, la empresa compró un escáner. Hoy, cada mes, el escáner genera un informe que llega a un buzón compartido que nadie lee. El auditor pregunta quién se encarga de corregir las fallas, cuáles son los plazos y cómo se sabe si disminuye la cantidad de hallazgos críticos. Hay una herramienta, pero no existe un programa. Esta lección explica qué hace falta para crear un programa de gestión de vulnerabilidades: funciones, política, ciclo, métricas y gestión de casos difíciles.
:::

## Lo que necesita saber

### El ciclo

El programa repite estas etapas:

1. **Detectar activos.** Mantenga el inventario. Sin inventario, no hay programa.
2. **Escanear y evaluar.** Elija métodos y calendarios por clase de activo.
3. **Analizar y priorizar.** Valide hallazgos y aplique contexto de riesgo.
4. **Tratar.** Aplique parches, mitigue, aísle, acepte o retire.
5. **Verificar.** Vuelva a escanear para confirmar la corrección.
6. **Informar y mejorar.** Comparta métricas, revise excepciones y ajuste el proceso.

### Funciones y responsabilidades

| Función | Responsabilidad |
| --- | --- |
| Seguridad, equipo de vulnerabilidades | Escaneo, validación, priorización, informes y política |
| Responsables de sistemas y aplicaciones | Corrección, pruebas y solicitudes de excepción |
| Operaciones de TI | Despliegue, ventanas de cambio y reversión |
| Equipos de desarrollo | Corregir código y actualizar bibliotecas |
| Dirección | Definir apetencia de riesgo, aprobar excepciones y financiar el trabajo |
| Cumplimiento y auditoría | Verificar pruebas y cumplimiento |

Un diagrama RACI, con responsables de ejecutar, rendir cuentas, ser consultados y ser informados, evita el problema clásico en que seguridad encuentra fallas, pero nadie se hace cargo de corregirlas.

### Política y niveles de servicio

La política de gestión de vulnerabilidades define alcance, frecuencia de escaneo, plazos de corrección por prioridad, tratamiento de excepciones y responsables de aprobarlas. Los acuerdos de nivel de servicio (SLA) entre seguridad y los responsables establecen los plazos. CIS Critical Security Controls incluye la gestión continua de vulnerabilidades como salvaguarda básica, con escaneo automatizado, gestión de parches y correcciones priorizadas.

### Casos especiales del objetivo

- **Vulnerabilidades de día cero.** No hay parche. Use mitigaciones del proveedor, parches virtuales, supervisión adicional y restricciones de red. Haga seguimiento hasta que haya una corrección.
- **Sistemas heredados y sin soporte.** Aísle, restrinja el acceso, supervise y planifique su sustitución.
- **Terceros y SaaS.** No escanee ni aplique parches a sus sistemas. Gestione los riesgos con contratos, atestaciones de seguridad, avisos del proveedor y su propia configuración.
- **Nube y contenedores.** Las cargas efímeras cambian más rápido que un escaneo mensual. Escanee las imágenes en la canalización y en tiempo de ejecución. Corrija la imagen, no la instancia.
- **Tecnología operativa (OT).** Aplicar parches es raro y arriesgado. Use segmentación, supervisión pasiva y recomendaciones del proveedor.
- **Fusiones y redes nuevas.** Detecte y escanee pronto los activos adquiridos. Son una superficie de ataque desconocida.
- **Programas de recompensas y divulgación de fallas.** Permiten que personas externas informen problemas. Un archivo `security.txt` o una política publicada indica dónde enviar los informes y establece expectativas.

### Métricas

Las métricas deben respaldar decisiones.

| Métrica | Uso |
| --- | --- |
| Cobertura de activos | Proporción de activos conocidos escaneados con credenciales en el período |
| Tiempo medio de corrección por prioridad | Muestra si se cumplen los SLA |
| Hallazgos abiertos por antigüedad | Permite evaluar el volumen pendiente y su antigüedad |
| Tasa de recurrencia | Mide si las correcciones se mantienen |
| Cantidad de excepciones y excepciones vencidas | Muestra el estado de la gobernanza |
| Exposición de elementos incluidos en KEV | Mide la urgencia más alta |

Elija pocas métricas y muestre tendencias, no solo resultados puntuales.

## Cómo funciona en la práctica

Ponga en marcha el programa en 90 días.

**Días 1 a 30: base.**

```text
- Inventario: conciliar descubrimiento de red, CMDB, cuentas en la nube y administración de endpoints.
  Resultado: 4,820 activos, 3,970 en CMDB, se añadieron 850; 61 sin responsable -> escalar.
- Política v1: aprobada por CISO y CIO.
- Roles: responsable del sistema identificado para cada uno de los 40 servicios empresariales.
- Analizador: perfiles autenticados creados por clase de activo; cobertura de referencia medida en 71 por ciento.
```

**Días 31 a 60: operación.**

```text
- Ciclo de análisis semanal; hallazgos P1 y P2 abiertos automáticamente como tickets y asignados por responsable del activo.
- Tabla de SLA publicada:
    P1 48 hours   P2 7 days   P3 14 days   P4 30 days   P5 90 days
- Revisión semanal de 30 minutos con operaciones de TI sobre elementos P1 y P2.
- Proceso de excepciones activo: formulario, aprobador, vencimiento y controles compensatorios obligatorios.
```

**Días 61 a 90: mejora.**

```text
- Panel: cobertura 93 por ciento, SLA P1 cumplido en 88 por ciento, 14 excepciones vencidas.
- Causa raíz: 60 por ciento de los hallazgos recurrentes procede de dos imágenes base; se corrigieron en el flujo de compilación.
- Informe ejecutivo: pendientes críticos reducidos de 410 a 126; exposición KEV reducida a 2 elementos con excepciones aprobadas.
```

**Ejemplo de automatización de tickets**, genérico:

```text
when finding.priority in ("P1","P2") and finding.status == "new":
    owner = cmdb.owner(finding.asset)
    ticket.create(assignee=owner, due=now + sla[finding.priority],
                  title=f"{finding.cve} on {finding.asset}",
                  body=finding.evidence + finding.solution)
    notify(owner.manager if finding.priority == "P1")
```

**Divulgación pública.** Publique un `security.txt` en `/.well-known/security.txt` con una dirección de contacto y una URL de política, como describe RFC 9116. Defina una regla interna para clasificar informes externos en un plazo de dos días laborables.

### Gestión de un informe de una persona investigadora externa

Una persona investigadora escribe a la dirección de `security.txt` e informa que el portal de clientes expone datos de pedidos a través de un endpoint de API sin autenticación. El programa ya debería saber qué hacer.

1. **Acuse recibo** dentro del plazo prometido, agradezca el aviso y solicite pasos de reproducción si faltan. No amenace con acciones legales a quienes investigan de buena fe y respetan la política.
2. **Valide** en un entorno de prueba, valore la falla con CVSS y contexto y determine la prioridad.
3. **Asigne** la corrección al equipo de desarrollo con los mismos plazos de SLA que un hallazgo interno P1 o P2.
4. **Corrija y verifique**, y luego confirme el resultado con quien informó.
5. **Busque indicios de explotación.** Revise registros de acceso para encontrar usos anteriores del endpoint. Si se expusieron datos personales, remita el caso a los equipos de respuesta a incidentes y privacidad porque podrían empezar a correr plazos de notificación legal.
6. **Cierre con lecciones.** ¿Por qué las pruebas no detectaron el problema? Añada una prueba de regresión y una comprobación a la canalización.

### Revisión trimestral del programa

Una vez por trimestre, el responsable de vulnerabilidades y el director de TI revisan la misma lista breve: cobertura por clase de activo, los cinco hallazgos críticos más antiguos y sus responsables, excepciones que vencen dentro de 30 días, hallazgos recurrentes agrupados por causa raíz y estado del escáner, incluidos errores de autenticación, plugins desactualizados y segmentos inaccesibles. Documentan las decisiones: ampliar o cancelar una excepción, financiar la reconstrucción de una imagen base o cambiar un SLA. Las revisiones sin decisiones son reuniones de estado y dejan de tener asistentes.

### Madurez del programa

| Nivel | Señales |
| --- | --- |
| Ad hoc | Escaneos ocasionales, sin responsables y resultados por correo |
| Definido | Política, calendario, responsables y SLA |
| Gestionado | Métricas, excepciones, automatización y escaneo en la canalización |
| Optimizado | Clasificación basada en riesgo e inteligencia, cobertura continua y retroalimentación a ingeniería |

### Ejemplo trabajado: diagnosticar una mejora engañosa

En la revisión trimestral, el responsable de seguridad ve que los hallazgos abiertos disminuyeron un tercio. El panel sugiere progreso, pero el equipo de endpoints cambió recientemente el método de autenticación y se excluyeron dos cuentas en la nube durante una migración. El responsable compara los resultados del análisis con el inventario de activos aprobado y observa que la cobertura bajó al mismo tiempo que el recuento de hallazgos. La primera tarea es determinar si los activos faltantes se retiraron, se trasladaron o simplemente dejaron de evaluarse.

Los responsables de activos confirman que se desmanteló un segmento de pruebas antiguo. El equipo de plataforma en la nube indica que las dos cuentas aún alojan cargas de trabajo de producción, por lo que su ausencia es una brecha de cobertura. El responsable asigna a alguien que restablezca el acceso del analizador mediante el proceso aprobado de credenciales y registra las fechas en que las cuentas dejaron de ser visibles. Los hallazgos de los sistemas cubiertos siguen siendo válidos, pero el total no se puede comparar directamente con el trimestre anterior hasta entender el alcance. El informe indica el cambio real de cobertura junto a la tendencia de hallazgos.

El programa comprueba luego las demás etapas de su ciclo de vida. El descubrimiento de activos identifica lo que existe. Una política establece la frecuencia de evaluación y la responsabilidad. El análisis produce observaciones que los analistas validan y priorizan. Los equipos de corrección aplican parches o controles aprobados. Un nuevo análisis comparable comprueba el resultado, mientras que la gobernanza revisa elementos vencidos y excepciones. Si alguna etapa se queda sin responsable, el proceso puede estancarse aunque las herramientas de análisis sigan ejecutándose.

Para las cuentas restablecidas, el equipo de seguridad valida una pequeña muestra autorizada antes de programar la evaluación completa. El responsable de la nube revisa los hallazgos y confirma el contexto del servicio. Cada elemento aceptado recibe un ticket, una fecha límite basada en el riesgo y un responsable de corrección. Tras los cambios, el equipo vuelve a analizar los mismos recursos y registra si desapareció el hallazgo original. Si persiste, el responsable y el analista investigan juntos la configuración y la evidencia del analizador en lugar de cerrar y reabrir el ticket repetidamente.

El resumen trimestral separa cobertura, hallazgos nuevos, cierres validados, antigüedad del trabajo vencido, recurrencia y excepciones próximas a vencer. El responsable explica que la disminución inicial se debió en parte a una falta de visibilidad y luego informa de la mejora tras recuperar la cobertura. Esto proporciona a la dirección un informe más fiable y da a la siguiente revisión una referencia clara. El equipo ya puede preguntarse si la corrección está siendo más rápida sin ocultar los sistemas que requieren atención.

:::predict Un análisis mensual muestra menos hallazgos, pero varias unidades de negocio dejaron de informar activos al analizador. ¿Ha mejorado el programa de vulnerabilidades?
No hay evidencia suficiente para llegar a esa conclusión. Compare la cobertura de análisis con el inventario de activos, identifique segmentos y responsables ausentes y restablezca la cobertura autorizada antes de interpretar el menor recuento. Informe tanto la tendencia de hallazgos como el porcentaje de activos conocidos evaluados. Un total menor puede reflejar menos visibilidad, no menos riesgo; por eso, considere la cobertura una métrica del programa junto con el tiempo de corrección y los hallazgos recurrentes.
:::

:::warning Errores habituales
- **Escanear sin asignar responsables.** Los hallazgos sin una persona encargada de corregirlos decoran el panel.
- **Establecer SLA sin acuerdo.** Los plazos impuestos solo por seguridad fracasan. Acuérdelos con operaciones y dirección.
- **Contar hallazgos en vez de riesgo.** Una cifra total menor puede ocultar un aumento de elementos KEV.
- **No controlar las excepciones.** Las excepciones permanentes debilitan el programa.
- **Ignorar activos de nube y terceros.** Los atacantes no respetan el alcance del escáner.
- **Informar solo al equipo de seguridad.** La dirección y los responsables necesitan sus propias vistas.
:::

:::exam-lens Enfoque del examen
- Describa las etapas del ciclo de gestión de vulnerabilidades y las responsabilidades.
- Explique políticas, SLA, excepciones y métricas como elementos del programa.
- Gestione casos especiales: días cero, sistemas heredados, terceros, nube y OT.
- Elija métricas que muestren progreso real.
- Relacione el programa con conceptos de riesgo y gobernanza.
:::

## Resumen

- Un programa es el ciclo, las funciones, la política, los SLA y las métricas, no el escáner.
- La asignación de responsables y los plazos acordados determinan si se corrigen los hallazgos.
- Los casos especiales requieren otro tratamiento, normalmente aislamiento, supervisión y coordinación con el proveedor.
- Mida cobertura, tiempo de corrección, antigüedad de pendientes, recurrencia y vigencia de excepciones.
- Revise y mejore el proceso con aportes de ingeniería y operaciones.
