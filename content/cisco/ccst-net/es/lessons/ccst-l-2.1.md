---
id: ccst-l-2.1
exam: ccst-net
lang: es
title: "Direcciones IPv4 privadas y públicas y NAT"
summary: "Comparar direcciones IPv4 privadas y públicas, clases de direcciones y conceptos de NAT, incluido el alcance de traducción y la asignación de puertos."
---

## Escenario

Una oficina doméstica tiene doce laptops del personal detrás de un único router de banda ancha. Solo una dirección IPv4 pública pertenece al router en su lado de internet. Cada laptop muestra una dirección 192.168 hacia la red interna, y un proveedor solicita la dirección pública de una laptop específica para una verificación de licencia. El técnico debe explicar que las laptops no poseen cada una una dirección pública. Sus direcciones privadas se traducen en el router, de muchas a una, utilizando números de puerto para mantener separado el tráfico de respuesta. Esa única idea explica el uso compartido de internet en el hogar, el direccionamiento VPN de sucursales y por qué dos sitios pueden usar los mismos rangos privados internamente.

## Lo que necesita saber

### Las direcciones públicas se enrutan globalmente, las privadas son locales

Las direcciones IPv4 públicas se asignan desde el espacio unicast global y son enrutables a través de internet. Los proveedores de internet obtienen bloques mediante registros regionales y asignan direcciones o bloques más grandes a los clientes. Una dirección pública debe ser única en todo el mundo. Las direcciones IPv4 privadas de RFC 1918 están reservadas para uso local y nunca se enrutan a través de la internet pública como tales. Las organizaciones pueden reutilizar los mismos rangos privados en muchos sitios porque el espacio privado es libre de asignarse localmente sin registro.

Los tres bloques IPv4 privados son 10.0.0.0/8 que cubre de 10.0.0.0 a 10.255.255.255, 172.16.0.0/12 que cubre de 172.16.0.0 a 172.31.255.255 y 192.168.0.0/16 que cubre de 192.168.0.0 a 192.168.255.255. Observe que el bloque intermedio termina en 172.31, por lo que 172.32.0.0 es pública. El espacio de bucle invertido (loopback) 127.0.0.0/8 no es ni espacio privado ni de internet pública. El rango local de enlace 169.254.0.0/16 es para autoconfiguración en un solo enlace. Las preguntas del examen colocan direcciones muy cercanas como 172.32.1.1 para evaluar la precisión en los rangos.

Las clases de direcciones son un marco didáctico histórico. Clase A significaba originalmente un bit inicial 0 y una parte de red predeterminada /8, Clase B un patrón inicial 10 con /16, Clase C un patrón inicial 110 con /24, Clase D multidifusión y Clase E reservada. El enrutamiento moderno utiliza enrutamiento entre dominios sin clase (CIDR) con longitudes de prefijo, por lo que los nombres de clase sobreviven principalmente como vocabulario de examen y valores predeterminados en preguntas antiguas. Nunca deje que una etiqueta de clase anule una máscara de subred explícita. Una dirección 192.168 con máscara /25 son dos subredes, sin importar lo que sugiera su historia de clase.

### NAT traduce direcciones internas privadas a direcciones externas públicas

La traducción de direcciones de red (NAT) en un router doméstico o de oficina asigna direcciones y puertos privados internos a la dirección pública del router y números de puerto temporales. La forma común es la sobrecarga NAT, también llamada PAT, traducción de direcciones de puerto. Veinte laptops pueden compartir una dirección pública porque cada flujo saliente recibe un puerto de origen público distinto. El tráfico de retorno coincide con la entrada de la tabla de traducción por protocolo, dirección y puerto, y luego el router reescribe el destino de vuelta al host privado correcto. La tabla de traducción es estado guardado en la memoria del router y se borra cuando terminan los flujos o el router se reinicia.

NAT estático asigna una dirección privada a una dirección pública de forma permanente, típicamente para publicar un servidor interno. NAT dinámico toma direcciones de un grupo de direcciones públicas, una por cada host interno a la vez. NAPT sobrecarga muchos hosts internos sobre menos direcciones públicas mediante puertos. Doble NAT ocurre cuando dos routers aplican NAT en serie, algo común cuando un router de proveedor precede a un router del cliente. Doble NAT sigue dejando pasar tráfico saliente ordinario, pero el reenvío de puertos entrante y cierto tráfico VPN o de juegos necesitan entradas adicionales en ambas capas.

NAT también reescribe sumas de comprobación y rastrea sesiones para TCP y UDP. Algunos protocolos incrustan direcciones IP dentro de sus cargas útiles, como el antiguo modo activo de FTP y ciertos protocolos de voz. El NAT ordinario puede romper esas direcciones incrustadas a menos que intervenga una puerta de enlace de capa de aplicación. Esa fragilidad explica por qué los diseños modernos prefieren protocolos que toleran NAT, IPv6 sin NAT o proxies explícitos. Las preguntas de nivel inicial suelen evaluar la idea de dirección compartida y la distinción por puertos más que la reescritura de cargas útiles de protocolo.

### Implicaciones para el trabajo de soporte

Cuando un proveedor pide la dirección pública de una laptop detrás del NAT de la oficina, la respuesta honesta es la dirección pública de salida de la oficina en ese momento, compartida con todos los demás hosts. Los servicios de comprobación de dirección pública muestran la dirección de traducción del router, no la laptop. Para acceso entrante hacia un host interno, las opciones son reenvío de puertos en el router, una VPN hacia la LAN o un servicio de túnel. Cada opción tiene consecuencias de seguridad que deben documentarse en el ticket.

Los rangos privados en dos sucursales deben diferir cuando los sitios se interconectan por VPN o líneas dedicadas. Si la sede central usa 192.168.1.0/24 y una sucursal copió el mismo rango, el tráfico enrutado no puede distinguir las dos redes. El personal de soporte ve entonces éxito local en cada sitio y fallo cruzado en todas partes. La solución es renumerar un sitio a un bloque planificado como 192.168.31.0/24, no hacer ajustes de firewall. Los planes de direcciones previenen clases enteras de fallos.

Los eventos NAT pertenecen a los tickets. Anote dirección interna, puerto interno cuando sea relevante, dirección pública, protocolo, destino y marca de tiempo. Sin el puerto y la marca de tiempo, los registros del proveedor no pueden identificar qué host interno generó una incidencia. La sincronización de reloj respalda por tanto la trazabilidad NAT. Los escaneos entrantes no solicitados que nunca coinciden con una entrada de traducción son descartados por el comportamiento NAT con estado, razón por la cual los routers domésticos dan sensación de protección aunque NAT se diseñó para compartir direcciones y no como directiva de seguridad.

## Cómo funciona en la práctica

En el equipo de oficina, registre la dirección privada y la dirección pública del router mostrada por una página de comprobación externa. En el router, el concepto de tabla de traducción queda demostrado cuando los flujos salientes tienen éxito.

```
Windows inside address check
ipconfig

Router translation concept shown as text
inside local 192.168.1.45 ports 51234 to 51290
public address on WAN interface: one provider IPv4
Destination web server port 443
Return traffic matched by protocol, address, and port
```

La laptop posee únicamente la dirección privada. Los flujos web salientes tienen éxito porque el router crea entradas de traducción indexadas por dirección y puerto internos. Las respuestas regresan a la dirección pública compartida y se reescriben hacia la laptop correcta. Una licencia de proveedor vinculada a una dirección pública ve a la oficina como un solo host. El acceso entrante hacia la laptop desde internet falla de forma predeterminada porque no existe ninguna entrada. El reenvío de puertos, la VPN o un túnel saliente cambian ese comportamiento de forma deliberada.

| Rango | Bloque privado | Indicación de tamaño | Uso típico |
| --- | --- | --- | --- |
| 10.0.0.0/8 | 10.0.0.0 a 10.255.255.255 | Unos 16 millones | Grandes redes corporativas |
| 172.16.0.0/12 | 172.16.0.0 a 172.31.255.255 | Unos 1 millón | Redes medianas |
| 192.168.0.0/16 | 192.168.0.0 a 192.168.255.255 | 65536 direcciones | Hogar y pequeña oficina |
| 169.254.0.0/16 | Autoconfiguración local de enlace | Un solo enlace únicamente | Respaldo ante fallo de DHCP |

## Errores comunes

- Llamar privada a 172.32.0.0. El bloque privado termina en 172.31.255.255.
- Suponer que cada laptop detrás de NAT posee una dirección pública.
- Enrutar direcciones privadas a través de la internet pública. Los proveedores las descartan.
- Dejar que los valores predeterminados de clase anulen una máscara de subred explícita en un escenario.
- Omitir puertos y marcas de tiempo al informar abusos de traducción NAT.

## Enfoque del examen

- Conozca con precisión los tres bloques RFC 1918 y el límite de 172.16/12.
- La sobrecarga NAT comparte una dirección pública usando puertos de origen distintos.
- El estado de la tabla de traducción empareja respuestas con hosts internos.
- NAT estático publica un host. NAT dinámico usa un grupo. La sobrecarga usa puertos.
- Las etiquetas de clase son historia. La longitud de prefijo decide en las preguntas modernas.

## Resumen

- El espacio privado es reutilizable localmente y no se enruta en internet.
- El espacio público es único globalmente y enrutable.
- La sobrecarga NAT es el patrón predeterminado en hogares y oficinas.
- Los rangos privados superpuestos rompen el enrutamiento de sitio a sitio y exigen renumeración.
- Registre dirección, puerto, protocolo y hora para la trazabilidad NAT.
