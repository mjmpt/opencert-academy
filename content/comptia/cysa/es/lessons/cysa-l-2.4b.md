---
id: cysa-l-2.4b
exam: cysa
lang: es
title: Creación de un programa de gestión de vulnerabilidades
summary: Ciclo de vida, funciones, políticas, métricas y tratamiento de casos especiales que convierten el escaneo en un programa operativo.
---

## Escenario

Hace dos años, la empresa compró un escáner. Hoy, cada mes, el escáner genera un informe que llega a un buzón compartido que nadie lee. El auditor pregunta quién se encarga de corregir las fallas, cuáles son los plazos y cómo se sabe si disminuye la cantidad de hallazgos críticos. Hay una herramienta, pero no existe un programa. Esta lección explica qué hace falta para crear un programa de gestión de vulnerabilidades: funciones, política, ciclo, métricas y gestión de casos difíciles.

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
- Inventory: reconcile network discovery, CMDB, cloud accounts and endpoint management.
  Result: 4,820 assets, 3,970 in CMDB, 850 added; 61 with no owner -> escalate.
- Policy v1: approved by CISO and CIO.
- Roles: system owner named for each of 40 business services.
- Scanner: credentialed profiles built per asset class; coverage baseline measured at 71 percent.
```

**Días 31 a 60: operación.**

```text
- Weekly scan cycle; P1 and P2 findings opened as tickets automatically, assigned by asset owner.
- SLA table published:
    P1 48 hours   P2 7 days   P3 14 days   P4 30 days   P5 90 days
- Weekly 30-minute review with IT operations on P1 and P2 items.
- Exception process live: form, approver, expiry, compensating controls required.
```

**Días 61 a 90: mejora.**

```text
- Dashboard: coverage 93 percent, P1 SLA met 88 percent, 14 expired exceptions.
- Root cause: 60 percent of recurring findings come from two base images; fixed in the build pipeline.
- Executive report: backlog of criticals down from 410 to 126; KEV exposure down to 2 items with approved exceptions.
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

## Errores habituales

- **Escanear sin asignar responsables.** Los hallazgos sin una persona encargada de corregirlos decoran el panel.
- **Establecer SLA sin acuerdo.** Los plazos impuestos solo por seguridad fracasan. Acuérdelos con operaciones y dirección.
- **Contar hallazgos en vez de riesgo.** Una cifra total menor puede ocultar un aumento de elementos KEV.
- **No controlar las excepciones.** Las excepciones permanentes debilitan el programa.
- **Ignorar activos de nube y terceros.** Los atacantes no respetan el alcance del escáner.
- **Informar solo al equipo de seguridad.** La dirección y los responsables necesitan sus propias vistas.

## Enfoque del examen

- Describa las etapas del ciclo de gestión de vulnerabilidades y las responsabilidades.
- Explique políticas, SLA, excepciones y métricas como elementos del programa.
- Gestione casos especiales: días cero, sistemas heredados, terceros, nube y OT.
- Elija métricas que muestren progreso real.
- Relacione el programa con conceptos de riesgo y gobernanza.

## Resumen

- Un programa es el ciclo, las funciones, la política, los SLA y las métricas, no el escáner.
- La asignación de responsables y los plazos acordados determinan si se corrigen los hallazgos.
- Los casos especiales requieren otro tratamiento, normalmente aislamiento, supervisión y coordinación con el proveedor.
- Mida cobertura, tiempo de corrección, antigüedad de pendientes, recurrencia y vigencia de excepciones.
- Revise y mejore el proceso con aportes de ingeniería y operaciones.
