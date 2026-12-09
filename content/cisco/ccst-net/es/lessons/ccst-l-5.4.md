---
id: ccst-l-5.4
exam: ccst-net
lang: es
title: "Métodos de acceso para dispositivos de red"
summary: "Diferenciar RDP, SSH, telnet, VPN, consola, NMS, gestión en la nube y acceso mediante scripts para recopilar datos de dispositivos."
---

## Escenario

La pantalla de monitoreo muestra un router de sucursal en rojo. El técnico en sitio tiene una laptop, un cable azul de consola, un teléfono con una aplicación de gestión y credenciales para varias rutas de acceso. Qué puerta debe abrirse primero y qué puerta nunca debe abrirse en una red alcanzable. La elección del método de acceso es una decisión de seguridad y confiabilidad tomada en segundos. Secure Shell cifra la gestión. Telnet envía la misma conversación en texto claro. La consola funciona cuando la red no lo hace. Las VPN transportan rutas privadas a través de redes públicas. Las plataformas de gestión recopilan evidencia sin tocar puerta por puerta en cada dispositivo.

## Lo que necesita saber

### Acceso interactivo: SSH, telnet, RDP y consola

Secure Shell, SSH, proporciona acceso remoto cifrado a la línea de comandos sobre el puerto TCP 22. La autenticación utiliza contraseñas o claves públicas, las claves de host demuestran la identidad del servidor y la sesión transporta comandos y subsistemas de transferencia de archivos bajo cifrado. SSH es la ruta de administración predeterminada para routers, switches, servidores y sistemas Linux. Las advertencias de clave de host deben verificarse a través de un canal confiable porque defienden contra la suplantación. Los algoritmos deshabilitados o débiles pertenecen a la lista de remediación durante las auditorías de dispositivos.

Telnet antecede a SSH con un servicio de terminal remoto en el puerto TCP 23 y sin cifrado. Las credenciales y los comandos cruzan la red legibles para cualquier oyente. Telnet sobrevive en rincones de dispositivos heredados y ejercicios de laboratorio. Las guías de producción deshabilitan telnet siempre que exista SSH. Los reactivos del examen tratan la disponibilidad de telnet como un hallazgo por remediar, no como una opción neutral. Remote Desktop Protocol, RDP, transporta sesiones de escritorio gráfico hacia sistemas Windows típicamente en el puerto TCP 3389. RDP se adapta a consolas de servidor y escritorios, consume más ancho de banda que un shell y exige autenticación a nivel de red más disciplina de puerta de enlace cuando se expone.

El acceso por consola es local y fuera de banda. Una conexión de consola serial o USB llega a la línea de comandos sin importar el estado IP, el enrutamiento o las caídas vecinas. El trabajo por consola recupera dispositivos que no pueden alcanzarse por ninguna ruta de red. La presencia física o un servidor de terminales lo otorgan de forma remota en centros de datos. Por ello, los cables de consola viven en el kit del rack. La ruta es lenta y manual, que es precisamente la razón por la que sigue siendo la última puerta confiable cuando todas las puertas de red están cerradas.

### Rutas de red: VPN, jump hosts y redes de gestión

Una red privada virtual extiende una ruta de red privada a través de una red compartida mediante encapsulación y cifrado. Las VPN sitio a sitio unen redes LAN de sucursales como un circuito privado. Las VPN de acceso remoto brindan a usuarios individuales una ruta gestionada hacia los recursos organizacionales desde redes no confiables. Los diseños basados en IPsec y TLS dominan, con IKEv2 y variantes modernas de TLS comunes en productos actuales. La tunelización dividida envía tráfico seleccionado por el túnel mientras otro tráfico sale localmente. La tunelización completa envía casi todo a través del túnel. Las preguntas sobre métodos de acceso deben indicar qué alcance de túnel aplica.

Los jump hosts y bastiones concentran la administración a través de un sistema endurecido con autenticación robusta, registro y reglas de firewall. Los ingenieros se conectan hacia afuera desde el jump host hacia los dispositivos, de modo que los puertos de gestión de dispositivos nunca quedan expuestos directamente a las redes de usuarios. Las redes de gestión fuera de banda transportan interfaces de administración de dispositivos en infraestructura separada que sobrevive a fallas de tráfico. Las listas de control de acceso restringen aún más qué orígenes pueden abrir SSH o interfaces web de gestión. La defensa en profundidad para la gestión refleja las buenas prácticas de cualquier otra área.

Las plataformas de gestión en la nube, como los controladores basados en panel web, registran dispositivos hacia afuera con nubes de proveedores. Los técnicos obtienen acceso desde navegador a la configuración, monitoreo y topología sin abrir huecos de firewall entrantes. Los diseños estilo Meraki popularizaron ese modelo. Las contrapartidas incluyen dependencia de suscripción, disponibilidad de la nube y cuestiones de residencia de datos. El registro saliente resuelve muchos problemas de cruce de NAT para sitios. El acceso por consola local sigue siendo el respaldo cuando fallan las rutas hacia la nube. Nombrar el plano de gestión en los registros de cambios evita confusiones durante las interrupciones.

### Recopilación automatizada: NMS, scripts y telemetría

Los sistemas de gestión de red sondean dispositivos para obtener estado de interfaces, datos de enrutamiento, valores ambientales y alarmas mediante protocolos como SNMP, con traps o informs enviando notificaciones de eventos. La recopilación produce evidencia de tendencias: picos de utilización, tasas de error e historiales de oscilación de enlace que las visitas puntuales pasan por alto. El reenvío de Syslog transmite registros de dispositivos a recolectores para su correlación. La telemetría de flujos exporta registros de tráfico para análisis de conversaciones. La evidencia de NMS responde preguntas sobre cuándo ocurrió algo, mientras las sesiones interactivas solo responden en tiempo presente.

Los scripts automatizan comprobaciones repetitivas de recopilación y configuración. Los scripts de Secure Shell que recogen salidas de comandos show en toda una flota reemplazan un fin de semana de inicios de sesión manuales. Los sistemas de gestión de configuración hacen cumplir estados aprobados e informan desviaciones. Los controladores orientados a API exponen acceso programático que los scripts consumen. La calidad de la automatización depende del manejo de credenciales, la revisión de cambios y los planes de reversión. Un script que inicia sesión con contraseñas compartidas en todo un sitio escala una fuga de credenciales con la misma eficiencia con la que escala el trabajo. Las bóvedas y credenciales por dispositivo pertenecen al diseño.

Elegir un método sigue criterios de alcance, sensibilidad y escala. Consola cuando la red está caída o la identidad no está comprobada. SSH a través de un jump host para trabajo interactivo en producción. VPN o intermediación de confianza cero para acceso humano remoto a través de rutas no confiables. Sondeo NMS para evidencia continua. Scripts para repetición en toda la flota con revisión. Telnet prácticamente nunca en redes de producción alcanzables. El examen premia esa jerarquía planteada como escenarios.

## Cómo funciona en la práctica

Recopile el mismo estado del dispositivo por dos rutas: consola primero cuando el acceso de gestión es sospechoso, y luego Secure Shell para obtener salida repetible mediante script.

```
Console recovery pattern
Connect USB console lead
Open terminal at device serial settings
Recover or verify management address

Repeatable collection pattern
ssh admin@192.168.20.1 show-running-tease omitted in ticket text

Linux scripted check
ssh -o BatchMode=yes ops@192.168.20.1 hostname
```

La ruta de consola funciona sin alcanzabilidad IP y demuestra el estado local del dispositivo. Secure Shell proporciona luego recopilación cifrada y repetible para tickets y scripts. Telnet nunca aparece porque la gestión en texto claro es un hallazgo de auditoría. La comprobación con script del nombre de host demuestra que la autenticación no interactiva funciona para la recolección programada de evidencia. Cada ruta responde una pregunta distinta de alcanzabilidad, y el ticket nombra qué puertas se probaron y en qué orden.

| Método | Cifrado | Mejor momento | Punto de vigilancia |
| --- | --- | --- | --- |
| Consola | Solo enlace físico | Recuperación con red caída | Requiere presencia o servidor de terminales |
| SSH | Sí, puerto 22 | Administración interactiva y scripts | Verifique claves de host |
| Telnet | Ninguno, puerto 23 | Solo laboratorios heredados | Credenciales legibles en la ruta |
| RDP | Sesiones cifradas, puerto 3389 | Administración gráfica de Windows | Disciplina de puerta de enlace y exposición |
| Túnel VPN | Cifrado de túnel | Acceso privado remoto | Alcance dividido frente a completo |
| Sondeo NMS | Depende de la versión del protocolo | Evidencia continua | Credenciales y brechas de cobertura |

## Errores comunes

- Usar telnet en una red de producción alcanzable por comodidad.
- Tratar los cables de consola como estorbo y descubrir su ausencia durante una caída.
- Exponer RDP directamente a internet sin una puerta de enlace.
- Ejecutar scripts sobre toda la flota con una sola contraseña compartida incrustada.
- Confundir el alcance de túnel dividido con la protección de túnel completo.

## Enfoque del examen

- SSH cifra y autentica la gestión sobre el puerto 22.
- Telnet va en texto claro y pertenece solo a laboratorios.
- La consola funciona fuera de banda cuando fallan las redes.
- Las VPN extienden rutas privadas a través de redes compartidas.
- NMS y scripts escalan la recopilación de evidencia de forma segura.

## Resumen

- El acceso de gestión es un diseño de seguridad, no un menú de conveniencia.
- Los jump hosts concentran y registran la administración.
- Los controladores en la nube intercambian puertas locales por registro saliente.
- La automatización escala tanto el valor como el riesgo de las credenciales.
- Nombre la ruta y el alcance del túnel en cada registro.
