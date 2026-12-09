---
id: ccst-l-1.4
exam: ccst-net
lang: es
title: "Servicios en la nube y locales"
summary: "Comparar aplicaciones y servicios en la nube y locales, incluidas nubes públicas, privadas e híbridas además de SaaS, PaaS e IaaS."
---

## Escenario

Una escuela ejecuta su correo electrónico mediante un proveedor, guarda los expedientes de alumnos en un servidor dentro de un armario y permite que los docentes trabajen desde casa mediante una VPN. Durante una tormenta falla la línea de banda ancha. El correo sigue llegando a los teléfonos por datos celulares, el servidor del armario funciona para el personal dentro del edificio, pero los docentes en casa pierden el acceso a los expedientes. Un técnico que solo conoce la palabra red no puede explicar la división. El modelo de implementación la explica. La responsabilidad sobre hardware, sistemas operativos, actualizaciones y copias de seguridad se reparte entre la escuela y los proveedores según si un servicio es local (on premises), software como servicio, plataforma como servicio o infraestructura como servicio.

## Lo que necesita saber

### Nube pública, privada e híbrida

Los servicios de nube pública se ejecutan en centros de datos de proveedores y son compartidos por muchos clientes a través de una red. El proveedor posee edificios, energía, hardware y gran parte de la plataforma. El cliente alquila capacidad y configura inquilinos, identidades y aplicaciones. La nube privada está dedicada a una sola organización. Puede residir en el centro de datos de la organización o en una instalación alojada, pero la tenencia es exclusiva. La nube híbrida combina partes públicas y privadas bajo un mismo diseño operativo, conectándolas para que datos e identidades se muevan entre ellas de forma planificada.

Local (on premises) significa equipamiento ubicado y operado por la propia organización. El servidor del armario escolar es local incluso si su licencia de software proviene de un fabricante. El control es máximo y la responsabilidad también es máxima. El personal debe aplicar parches, hacer copias de seguridad, asegurar y reemplazar hardware. La nube pública traslada muchas tareas físicas al proveedor, pero el cliente sigue siendo dueño de la clasificación de datos, las credenciales de cuentas, las reglas de firewall y la configuración de aplicaciones. Responsabilidad compartida es la frase del examen que debe recordar: el proveedor protege la nube en sí, el cliente protege lo que coloca en la nube.

El trabajo híbrido es un patrón laboral, no un modelo de nube. El personal divide su tiempo entre oficina, casa y desplazamientos. La nube híbrida describe mezcla de infraestructura. La redacción del examen aprovecha los nombres similares. Una pregunta sobre personal que trabaja desde casa y la oficina en días distintos describe trabajo híbrido. Una pregunta sobre máquinas virtuales en un centro de datos de proveedor conectadas a un centro de datos privado mediante un enlace privado describe nube híbrida.

### Líneas de responsabilidad de SaaS, PaaS e IaaS

El software como servicio, o SaaS, entrega una aplicación terminada a través de la red, como el correo alojado o un sistema de reservas. El proveedor ejecuta la aplicación, la parchea y opera su base de datos. El cliente administra usuarios, permisos y entrada de datos. La plataforma como servicio, o PaaS, proporciona un entorno de ejecución administrado para código del cliente, como un alojamiento de aplicaciones con servicios de base de datos incluidos. El cliente escribe e implementa código y datos. El proveedor parchea el entorno de ejecución, la capa del sistema operativo inferior y la plataforma física.

La infraestructura como servicio, o IaaS, alquila hardware virtualizado: máquinas virtuales, redes y almacenamiento. El cliente elige y parchea el sistema operativo invitado y las aplicaciones. El proveedor opera las instalaciones, los hipervisores y la red física. La línea de responsabilidad desciende conforme los servicios se vuelven más básicos. Para el diagnóstico, esa línea indica qué consola contiene la evidencia. Los fallos de SaaS suelen estar en el estado del proveedor y los ajustes del inquilino. Los fallos de IaaS pueden encontrarse en la máquina virtual del cliente, su grupo de seguridad o su tabla de rutas.

Los ejemplos fijan las capas. El correo web en un navegador es SaaS. Una base de datos administrada ofrecida a desarrolladores es PaaS. Un servidor virtual alquilado donde el personal instala el sistema operativo es IaaS. Un servidor físico alquilado alojado en un edificio del proveedor pero administrado por completo por el cliente se asemeja a IaaS en responsabilidad aunque no intervenga un hipervisor. Las preguntas del examen vinculan el deber descrito con la capa de servicio en lugar de los nombres comerciales.

### Conectividad, identidad y comportamiento ante fallos

Las aplicaciones locales fallan con la energía del edificio, la red local o el propio servidor. Un usuario de LAN alcanza dispositivos vecinos sin internet, siempre que la conmutación y el direccionamiento sigan funcionando. El SaaS entregado por internet falla para un sitio cuando cae la ruta de banda ancha o el DNS, aunque los usuarios de teléfonos en datos celulares puedan seguir trabajando. IaaS y PaaS dependen de planos de control del proveedor para aprovisionamiento y a menudo de la ruta de datos a través de redes del proveedor. Las páginas de estado y las comprobaciones de salud del inquilino pasan a formar parte de la evidencia de mesa de ayuda para fallos en la nube.

La identidad sigue al servicio. Los inquilinos de SaaS autentican contra el almacén de identidades del proveedor. Los diseños híbridos pueden federar el inicio de sesión para que un directorio sirva a sistemas de oficina y en la nube. La nube privada suele reutilizar el mismo directorio corporativo. Contraseñas perdidas, inscripciones multifactor vencidas y reglas de acceso condicional pueden parecer caídas de red. Antes de revisar cables, compruebe los registros de inicio de sesión y el estado del servicio. La habilidad de mesa de ayuda es el control del alcance: separar pruebas de alcanzabilidad de red de pruebas de identidad y salud de aplicaciones.

El trabajo remoto e híbrido añade variedad de puntos finales. Los routers domésticos realizan NAT. El Wi-Fi doméstico varía. Una VPN corporativa o agentes de acceso de confianza cero median las rutas hacia recursos privados. Las preguntas de soporte deben capturar ubicación, tipo de conexión y si otro personal del mismo sitio observa el mismo fallo. Un fallo que sigue a un usuario en casa probablemente pertenece al alcance del punto final o de la red doméstica. Un fallo que afecta a todos los usuarios de oficina apunta a la LAN del sitio, a la WAN o a la identidad compartida.

## Cómo funciona en la práctica

Registre el entorno escolar con notas de alcanzabilidad estilo llamada telefónica. Cada línea indica dónde corre el servicio y quién parchea cada capa.

```
Email SaaS: browser mail works on cellular data, fails in school during broadband outage
Records server on premises: works in building, home VPN path down during outage
Rented virtual server IaaS: provider console reachable, guest patching owned by school
Managed app platform PaaS: runtime patched by provider, school code owned by school
```

El comportamiento dividido coincide con el alcance de implementación. Los teléfonos celulares esquivan la línea de banda ancha caída de la escuela y alcanzan directamente al proveedor SaaS, por lo que la continuidad del correo dice poco sobre la LAN escolar. El servidor local de expedientes funciona en el edificio porque la conmutación y el direccionamiento LAN sobreviven a una caída de internet. Los docentes en casa fallan porque su ruta cruza la línea de banda ancha escolar y la VPN. La evidencia se mantiene limpia cuando cada prueba nombra la ruta: celular hacia SaaS, LAN hacia servidor local e internet doméstico mediante banda ancha hacia VPN.

| Modelo | Quién ejecuta la aplicación | Quién parchea el SO invitado | Ejemplo típico |
| --- | --- | --- | --- |
| SaaS | Proveedor | Proveedor | Correo alojado |
| PaaS | Entorno del proveedor, código del cliente | Capa de plataforma del proveedor | Alojamiento administrado de aplicaciones |
| IaaS | Cliente sobre recursos alquilados | Cliente | Servidor virtual alquilado |
| Local | Cliente | Cliente | Servidor en armario |
| Nube híbrida | Combinación bajo un diseño | Depende de cada parte | Servidor privado más respaldo público |

## Errores comunes

- Suponer que el cliente parchea servidores de aplicaciones SaaS porque posee una cuenta de administrador.
- Confundir patrones de trabajo híbrido con infraestructura de nube híbrida.
- Declarar caída la LAN porque un sitio SaaS es inalcanzable durante una caída de banda ancha.
- Olvidar fallos de identidad que imitan fallos de red en inicios de sesión en la nube.
- Culpar al proveedor por un sistema operativo invitado sin parches en IaaS.

## Enfoque del examen

- La nube pública es tenencia compartida del proveedor, la nube privada es dedicada y la híbrida combina ambas.
- SaaS traslada el deber de aplicación al proveedor, PaaS traslada el deber del entorno de ejecución e IaaS deja los deberes del invitado al cliente.
- La responsabilidad compartida separa la seguridad de la plataforma de la seguridad de los datos y la configuración.
- Las pruebas de ruta en la nube deben nombrar por separado banda ancha, celular, VPN y alcance LAN.
- El trabajo híbrido describe a personas, la nube híbrida describe infraestructura.

## Resumen

- Las líneas de responsabilidad son el núcleo de las comparaciones entre SaaS, PaaS e IaaS.
- El control local conlleva deberes de parcheo, respaldo y hardware.
- El alcance del fallo sigue a la implementación: LAN, ruta de banda ancha, proveedor o almacén de identidades.
- Las páginas de estado y los registros de inicio de sesión son evidencia de soporte de red para servicios en la nube.
