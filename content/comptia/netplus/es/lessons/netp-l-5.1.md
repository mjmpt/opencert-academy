---
id: netp-l-5.1
exam: netplus
lang: es
title: "La metodología de resolución de problemas"
summary: "El método de siete pasos para resolver problemas de red: identificar el problema, establecer y probar una teoría, planificar y aplicar la solución, verificar el funcionamiento completo y documentar los hallazgos, con técnicas prácticas para cada paso."
---

## Escenario

El lunes a las 08:30, el servicio de asistencia recibe 15 incidencias en diez minutos: "Internet no funciona". Un técnico junior empieza a reiniciar el conmutador de núcleo, lo que tumba todas las llamadas telefónicas del edificio y no arregla el problema. El ingeniero senior lo detiene y recorre un método: quién está afectado exactamente, qué ha cambiado, qué dicen las pruebas y cuál es la prueba menos disruptiva. El problema resulta ser un servidor DNS que se quedó sin espacio en disco durante la noche. Esta lección cubre el método estructurado que evita las conjeturas.

## Lo que necesita saber
### Los siete pasos

La metodología de resolución de problemas de CompTIA para redes sigue estos pasos, en orden:

1. **Identificar el problema**
   - Reúna información: mensajes de error, registros, alertas de monitorización.
   - **Pregunte a los usuarios**: qué falla exactamente, desde cuándo, a quién afecta, desde dónde.
   - **Identifique los síntomas** y **determine si algo ha cambiado** (cambios, actualizaciones, dispositivos nuevos, clima, cortes de energía).
   - **Reproduce el problema** si es posible.
   - **Aborde varios problemas por separado**: un solo ticket puede esconder dos incidencias.
2. **Establecer una teoría de la causa probable**
   - **Cuestione lo obvio** (¿está enchufado?, ¿está el servicio en marcha?).
   - Elija un enfoque: **de arriba abajo** o **de abajo arriba** por las capas OSI, o **dividir y conquistar** (empiece en el medio, por ejemplo con un ping, y suba o baje según el resultado).
   - Considere varias causas posibles.
3. **Probar la teoría para determinar la causa**
   - Si la teoría se confirma, determina los siguientes pasos para arreglarla.
   - Si no se confirma, establece una nueva teoría o **escala** el caso.
4. **Establecer un plan de acción** para resolver el problema e identificar los posibles efectos (tiempo de inactividad, otros usuarios, aprobación del cambio).
5. **Implementar la solución o escalar** según sea necesario.
6. **Verificar el funcionamiento completo del sistema** y, si procede, **implementar medidas preventivas**.
7. **Documentar los hallazgos, las acciones, los resultados y las lecciones aprendidas.**

### Enfoques comparados

| Enfoque | Cómo | Cuándo funciona |
|---|---|---|
| De abajo arriba (OSI 1 a 7) | Revisar cables y luces, después direccionamiento y después servicios | Son probables los problemas físicos, como una instalación nueva |
| De arriba abajo (OSI 7 a 1) | Empezar por la aplicación y bajar | Falla una aplicación y las demás funcionan |
| Dividir y conquistar | Empezar en la capa 3 o 4 con ping o una prueba de puerto | Acotar rápido en redes grandes |
| Seguir la ruta | Trazar salto a salto desde el cliente hasta el servidor | Problemas de enrutamiento y de WAN |
| Comparar con un sistema que funciona | Encontrar la diferencia | Falla un usuario o una sede y las demás funcionan |

### Preguntas de alcance que acotan rápido

- **¿Un usuario, un grupo o todos?** Un solo usuario apunta al dispositivo o a su puerto; toda una VLAN apunta al conmutador o a la puerta de enlace; todos apuntan a un servicio compartido o al enlace de Internet.
- **¿Una aplicación o todas?** Si fallan todas las aplicaciones, sospecha de la red; si falla una, sospecha del servicio.
- **¿Desde cuándo?** Relaciona la hora con los cambios, los registros y la monitorización.
- **¿Por nombre o por IP?** Si `ping 10.0.5.30` funciona y `ping fileserver` no, mira el DNS.

### Herramientas de los primeros minutos

`ipconfig /all` o `ip addr`, `ping`, `tracert` o `traceroute`, `nslookup` o `dig`, el panel de monitorización, los tickets de cambios recientes y los registros de los dispositivos. Más herramientas se cubren en la lección de herramientas de resolución de problemas.

### Preguntas que encuentran lo que cambió

"¿Ha cambiado algo?" suele recibir la respuesta "no". Mejores preguntas dan mejores respuestas: ¿Instaló o actualizó algo? ¿Cambió de mesa o conectó un dispositivo nuevo? ¿Empezó después de un reinicio, un corte de luz o una tormenta? ¿Ocurre a una hora concreta del día? ¿Ocurre también en casa? Combine las respuestas con el registro de cambios, el historial de actualizaciones y las gráficas de monitorización de la misma franja horaria.

## Cómo funciona en la práctica

El recorrido del ingeniero senior por la caída del lunes:

1. **Identificar**: las incidencias llegan de usuarios de todas las VLAN. Los usuarios dicen que las páginas web no cargan, pero las llamadas de Teams funcionan. La monitorización muestra el enlace de Internet con una utilización normal. El registro de cambios no muestra nada del fin de semana, pero la alerta de disco del servidor DNS saltó a las 03:12.
2. **Teoría**: como las llamadas (que usan direcciones IP aprendidas antes) funcionan y la navegación web falla, la resolución de nombres es una causa probable. Dividir y conquistar en las capas 3 y 7:

```
C:\> ping 8.8.8.8
Reply from 8.8.8.8: bytes=32 time=12ms TTL=117
C:\> ping www.example.com
Ping request could not find host www.example.com.
C:\> nslookup www.example.com 10.0.5.10
*** dns1.corp.example can't find www.example.com: Server failed
```

3. **Probar**: la conectividad IP funciona; las consultas DNS al servidor interno fallan. La teoría se confirma. En el servidor DNS, el volumen de registros está lleno y el servicio DNS se ha detenido.
4. **Planificar**: liberar espacio en disco moviendo registros antiguos y reiniciar el servicio DNS; el impacto es mínimo porque el DNS ya está caído. No hace falta aprobación de cambio para la reparación de emergencia; se registra como cambio de emergencia.
5. **Implementar**: registros archivados, servicio reiniciado.
6. **Verificar**: los usuarios vuelven a navegar; la monitorización muestra tiempos de respuesta del DNS normales. **Medidas preventivas**: rotación de registros configurada, la alerta de disco se envía al teléfono de guardia en lugar de a un buzón sin leer, y se añade un segundo servidor DNS a las opciones de DHCP.
7. **Documentar**: el ticket registra los síntomas, las pruebas, la causa, la solución y los seguimientos.

Reiniciar el conmutador de núcleo habría causado una nueva caída sin tocar la causa real.

## Errores comunes

- **Saltar directamente a una solución.** Reiniciar o reconfigurar sin una teoría puede crear nuevos problemas.
- **No preguntar qué cambió.** La mayoría de las caídas siguen a un cambio, una actualización o un suceso.
- **Probar varios cambios a la vez.** No sabrá cuál ayudó. Cambie una cosa cada vez.
- **No verificar con los usuarios.** La solución puede resolver el síntoma para usted, pero no para ellos.
- **Sin documentación.** El mismo problema vuelve y el siguiente técnico empieza de cero.
- **Escalar demasiado tarde o sin información.** Escala con las pruebas que ha recogido.
- **Arreglar el síntoma y cerrar el ticket.** Reiniciar un servicio puede restaurarlo hoy mientras la causa, como un disco lleno o una fuga de memoria, vuelve la semana que viene. Registre las acciones preventivas y abra un registro de problema cuando la causa no se haya eliminado por completo.

## Enfoque del examen

- Ordene los siete pasos de resolución de problemas e identifique a qué paso pertenece una acción descrita.
- Elija de arriba abajo, de abajo arriba o dividir y conquistar para un escenario.
- Identifique buenas preguntas para acotar un problema y para encontrar qué cambió.
- Explique la verificación, las medidas preventivas y la documentación.

## Resumen

- Identifique el problema, formule una teoría, pruébela, planifique, implemente o escale, verifique y documente.
- Acote el problema: quién, qué, desde cuándo, qué cambió.
- Use enfoques basados en OSI o dividir y conquistar para acotar la causa.
- Cambie una cosa cada vez y verifique con los usuarios.
- Documente para que la solución y las lecciones se conserven.
