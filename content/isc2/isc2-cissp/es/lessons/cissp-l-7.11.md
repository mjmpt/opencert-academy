---
id: cissp-l-7.11
exam: isc2-cissp
lang: es
title: "Implementar los procesos de recuperación ante desastres"
summary: "Qué ocurre cuando se declara un desastre: respuesta y declaración, roles y personal, comunicaciones, evaluación de daños, restauración por orden de prioridad, vuelta a la normalidad y la formación que hace que el plan funcione."
---

## Escenario

A las 05:30 de un día laborable, la rotura de una tubería de agua inunda el centro de datos del sótano de una empresa regional de distribución. Los bomberos cortan la energía de la sala. La empresa tiene un plan de recuperación ante desastres, un entorno de recuperación en la nube y copias de seguridad recientes. Aun así, se pierden las primeras dos horas: la persona que podía declarar el desastre está en un vuelo, el árbol de llamadas incluye a personal que se fue hace dos años, nadie sabe en qué orden restaurar los sistemas y el almacén no deja de llamar a la mesa de ayuda para preguntar si deben empezar a cargar los camiones. Los sistemas acaban volviendo, pero el consejo pregunta por qué no funcionó un plan que existía. La respuesta es que un plan de DR es un proceso que ejecutan personas, y cada parte de ese proceso debe estar preparada.

## Lo que necesita saber
### La recuperación ante desastres y su lugar

La **recuperación ante desastres (DR)** restaura los sistemas de información y los servicios de TI tras una interrupción grave, a menudo en un sitio alternativo. Forma parte de la **planificación de contingencias** más amplia que describe NIST SP 800-34, que también incluye la continuidad del negocio, la comunicación de crisis y la respuesta a incidentes. La DR se guía por el **objetivo de tiempo de recuperación (RTO)**, el tiempo dentro del cual debe restaurarse un sistema, y por el **objetivo de punto de recuperación (RPO)**, el momento hasta el cual deben recuperarse los datos. Ambos proceden del análisis de impacto en el negocio.

### Respuesta: del suceso a la declaración

La primera fase consiste en detectar el suceso, proteger a las personas y decidir si se trata de un desastre.

- **La seguridad de las personas primero**: evacuar, controlar al personal y seguir las indicaciones de los servicios de emergencia.
- **Aviso inicial**: el personal de guardia avisa al coordinador de DR.
- **Evaluación inicial**: qué ha pasado, qué está afectado y cuánto puede durar.
- **Declaración**: una persona autorizada declara el desastre, lo que activa el plan, el sitio alternativo y los contratos correspondientes. El plan debe nombrar quién puede declararlo, con **suplentes**, y los criterios, como "centro de datos no disponible durante más de cuatro horas".

### Personal y roles

Un plan de DR nombra equipos y roles, cada uno con personal titular y suplente:

| Rol o equipo | Responsabilidad |
|---|---|
| Coordinador de DR / jefe del incidente | Dirige la recuperación, toma decisiones, sigue el avance |
| Equipo de evaluación de daños | Inspecciona el lugar y estima el tiempo de reparación |
| Equipos de recuperación (infraestructura, aplicaciones, datos) | Restauran los sistemas en el sitio alternativo por orden de prioridad |
| Responsable de comunicación | Mensajes internos y externos |
| Enlace con el negocio | Confirma qué procesos funcionan y qué necesitan los usuarios |
| Seguridad | Mantiene los controles en el sitio alternativo y vigila los ataques oportunistas |

Las personas deben conocer su papel antes del día del desastre. Los datos de contacto se mantienen actualizados y disponibles sin conexión, porque el correo y los teléfonos de la red corporativa pueden estar caídos.

### Comunicaciones

Las comunicaciones cubren varios públicos: el personal (qué hacer y dónde trabajar), la dirección y el consejo (estado y decisiones), los clientes y socios (impacto y recuperación prevista), los proveedores (lo que necesita de ellos), los reguladores cuando sea obligatorio, y los medios. Use plantillas de mensajes aprobadas de antemano, un único portavoz, un ritmo fijo de actualizaciones y canales que no dependan del sitio caído.

### Evaluación

La **evaluación de daños** responde a: ¿qué está dañado?, ¿qué puede salvarse?, ¿cuánto tardará la reparación? Decide si la recuperación se hace en el sitio alternativo o si se espera al sitio principal. También identifica riesgos para la seguridad y las pruebas que necesita el seguro.

### Restauración

Los sistemas se restauran por el **orden de prioridad** que fija el análisis de impacto en el negocio, no por el orden en que más se grita. El orden habitual es: primero la infraestructura básica (red, identidad, DNS, herramientas de seguridad), después los sistemas de negocio más críticos y, por último, el resto. Para cada sistema, el equipo de recuperación sigue un runbook, verifica la integridad de los datos, confirma que el punto recuperado cumple el RPO y pide a los usuarios del negocio que validen que el sistema funciona antes de anunciarlo.

La seguridad no se detiene durante la recuperación. Los sitios alternativos necesitan los mismos controles de acceso, el mismo registro y los mismos niveles de parches. Restaurar desde copias que pueden contener malware, como después de un ransomware, exige análisis y reconstrucciones limpias. Los atacantes también aprovechan los desastres con phishing que se hace pasar por actualizaciones de recuperación.

### Vuelta a la normalidad

Cuando se repara el sitio principal, las operaciones regresan de forma planificada y probada, lo que en sí mismo es un cambio arriesgado. Los sistemas menos críticos suelen volver primero, para detectar problemas antes de poner en riesgo los críticos. La DR termina solo cuando se restablecen las operaciones normales y el sitio alternativo vuelve a estar en espera.

### Formación y concienciación

Los planes funcionan solo si las personas los conocen. La formación cubre las tareas de cada equipo, el proceso de declaración, las comunicaciones y las herramientas del sitio alternativo. El personal nuevo en roles de DR recibe formación al incorporarse, y todo el mundo participa en ejercicios periódicos. Después de cada ejercicio y de cada suceso real, el plan se actualiza.

## Cómo funciona en la práctica

### Las primeras horas revisadas de la empresa de distribución

```text
05:30  Inundación detectada; instalaciones evacua el sótano; el ingeniero de guardia avisa al
       coordinador de DR
05:45  El coordinador de DR (suplente, porque el titular viaja) revisa los criterios:
       centro de datos caído > 4 h probable -> declara el desastre a las 06:00
06:00  Árbol de llamadas mediante mensajería fuera de banda; los equipos se reúnen en la llamada de DR
06:15  Comunicaciones: el personal recibe aviso (teletrabajo; almacén: esperar la actualización de las 08:00);
       el aviso a clientes se redacta con jurídico
06:30  La restauración empieza en el entorno de recuperación en la nube:
         1. red y VPN, identidad, DNS, EDR y reenvío al SIEM
         2. sistema de gestión del almacén (RTO 4 h)
         3. portal de pedidos (RTO 6 h)
         4. correo y servicios de archivos (RTO 24 h)
09:40  El responsable del almacén valida el sistema de almacén; se reanuda la carga de camiones
       Pérdida de datos: 12 minutos (RPO de 15 min cumplido)
```

### Evidencias para la revisión de lecciones aprendidas

El equipo registra la cronología, las decisiones, el RTO y el RPO conseguidos para cada sistema y las carencias encontradas: dos runbooks hacían referencia a nombres de servidor antiguos, y faltaba una regla del cortafuegos en el sitio de recuperación.

## Errores comunes

- **Que una sola persona pueda declarar un desastre.** Nombre siempre suplentes y criterios claros.
- **Guardar las listas de contactos solo en los sistemas de la empresa.** Mantenga copias actualizadas y disponibles sin conexión.
- **Restaurar en el orden equivocado.** Siga las prioridades del análisis de impacto, empezando por la infraestructura compartida.
- **Rebajar la seguridad en el sitio alternativo.** Los entornos de recuperación necesitan los mismos controles.
- **Saltarse la validación por parte del negocio.** Un sistema restaurado no está recuperado hasta que los usuarios confirman que funciona.
- **Olvidar la vuelta al sitio principal.** Es un cambio planificado y arriesgado en sí mismo.

## Enfoque del examen

- Describa el proceso de DR: respuesta, declaración, evaluación, restauración y vuelta.
- Identifique los roles de DR y la necesidad de suplentes.
- Planifique las comunicaciones para públicos internos y externos.
- Aplique las prioridades del análisis de impacto, el RTO y el RPO durante la restauración.
- Explique por qué la formación y las actualizaciones posteriores a un suceso forman parte de la DR.

## Resumen

- La DR restaura los servicios de TI tras una interrupción grave; forma parte de la planificación de contingencias.
- La seguridad de las personas va primero; después se evalúa y se declara formalmente el desastre.
- Cada rol tiene personal titular y suplente formado, con datos de contacto disponibles sin conexión.
- Comuníquese pronto y con regularidad con el personal, los directivos, los clientes, los proveedores y los reguladores.
- Restaure por el orden de prioridad del análisis de impacto, mantenga los controles de seguridad y obtenga la validación del negocio.
- Forme a los equipos y actualice el plan después de cada ejercicio y de cada suceso.
