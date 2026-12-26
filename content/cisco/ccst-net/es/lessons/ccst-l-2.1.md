---
id: ccst-l-2.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.1
lang: es
title: Direcciones IPv4 privadas y públicas y NAT
summary: Comparar direcciones IPv4 privadas y públicas, clases de direcciones y conceptos de NAT, incluido el alcance de traducción y la asignación
  de puertos.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc1918.txt
  title: Address Allocation for Private Internets (RFC 1918)
  checked: 2026-12-09
  expect:
  - private address space
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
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
Una oficina doméstica tiene doce laptops del personal detrás de un único router de banda ancha. Solo una dirección IPv4 pública pertenece al router en su lado de internet. Cada laptop muestra una dirección 192.168 hacia la red interna, y un proveedor solicita la dirección pública de una laptop específica para una verificación de licencia. El técnico debe explicar que las laptops no poseen cada una una dirección pública. Sus direcciones privadas se traducen en el router, de muchas a una, utilizando números de puerto para mantener separado el tráfico de respuesta. Esa única idea explica el uso compartido de internet en el hogar, el direccionamiento VPN de sucursales y por qué dos sitios pueden usar los mismos rangos privados internamente.
:::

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
Comprobar la dirección interna en Windows
ipconfig

Concepto de traducción del enrutador mostrado como texto
dirección local interna 192.168.1.45 puertos 51234 a 51290
dirección pública en la interfaz WAN: una IPv4 del proveedor
Puerto 443 del servidor Web de destino
Tráfico de respuesta asociado mediante protocolo, dirección y puerto
```

La laptop posee únicamente la dirección privada. Los flujos web salientes tienen éxito porque el router crea entradas de traducción indexadas por dirección y puerto internos. Las respuestas regresan a la dirección pública compartida y se reescriben hacia la laptop correcta. Una licencia de proveedor vinculada a una dirección pública ve a la oficina como un solo host. El acceso entrante hacia la laptop desde internet falla de forma predeterminada porque no existe ninguna entrada. El reenvío de puertos, la VPN o un túnel saliente cambian ese comportamiento de forma deliberada.

| Rango | Bloque privado | Indicación de tamaño | Uso típico |
| --- | --- | --- | --- |
| 10.0.0.0/8 | 10.0.0.0 a 10.255.255.255 | Unos 16 millones | Grandes redes corporativas |
| 172.16.0.0/12 | 172.16.0.0 a 172.31.255.255 | Unos 1 millón | Redes medianas |
| 192.168.0.0/16 | 192.168.0.0 a 192.168.255.255 | 65536 direcciones | Hogar y pequeña oficina |
| 169.254.0.0/16 | Autoconfiguración local de enlace | Un solo enlace únicamente | Respaldo ante fallo de DHCP |

### Revisión de un ticket: responder al proveedor sin exponer un portátil

El router tiene la única dirección IPv4 pública visible desde el lado conectado a Internet; los portátiles usan direcciones privadas 192.168 dentro de la oficina doméstica. NAT traduce los flujos salientes y lleva un registro de la información de puertos para que las respuestas vuelvan al cliente interno correcto. Por tanto, si el proveedor pide una dirección pública, se refiere a la dirección compartida del router, no a una dirección enrutable globalmente exclusiva de un portátil. Antes de compartirla, confirma que la comprobación de licencia necesita la dirección pública que observa el sitio y registra la hora, porque la dirección que proporciona el ISP puede cambiar. No crees una regla de reenvío de puertos solo para que un portátil parezca tener una dirección pública propia. Si el proveedor realmente necesita conectividad entrante, aclara con el responsable de la red qué servicio admite y cuáles son los requisitos de seguridad antes de hacer cualquier cambio. Ten en cuenta también que dos oficinas pueden usar internamente los mismos rangos privados, lo que puede provocar solapamientos cuando se conecten más adelante mediante VPN; planifica rangos que no se solapen antes de establecer esa ruta. Esta explicación resuelve el ticket inmediato y mantiene clara la diferencia entre el direccionamiento privado, la traducción y los servicios publicados de forma intencional.

:::predict Doce portátiles usan direcciones 192.168 detrás de un router con una sola dirección IPv4 pública, y un proveedor pide la dirección pública de uno de los portátiles. ¿Qué debería proporcionar el equipo de soporte?
Proporcionar la dirección pública observada en el lado de Internet del router después de confirmar la solicitud del proveedor, y explicar que NAT la comparte entre los clientes privados mediante el estado de traducción. No inventar una dirección pública exclusiva para el portátil ni añadir un reenvío de puertos sin un requisito aprobado de servicio entrante.
:::
```oca-lab
{
  "id": "ccst-21-home-office-public-address",
  "type": "branch",
  "title": "Responder de forma segura a la solicitud de la dirección para la licencia",
  "start": "address",
  "nodes": {
    "address": {
      "prompt": "El proveedor pide la dirección IPv4 pública de un portátil. Doce portátiles muestran direcciones 192.168 detrás de un router que tiene una dirección pública. ¿Qué debería explicar el equipo de soporte?",
      "choices": [
        {
          "label": "Los portátiles tienen direcciones privadas; confirma y proporciona la dirección pública observada en el lado externo del router si eso es lo que necesita la comprobación de licencia.",
          "verdict": "best",
          "outcome": "El proveedor recibe la dirección visible desde la oficina y el técnico explica correctamente que se comparte.",
          "explain": "NAT traduce los flujos de clientes privados a través de la dirección pública del router y registra el tráfico de respuesta. El portátil no tiene esa dirección pública de forma individual.",
          "next": "followup"
        },
        {
          "label": "Elige la dirección 192.168 de cualquier portátil y preséntala como su dirección pública exclusiva.",
          "verdict": "avoid",
          "outcome": "El proveedor recibe una dirección privada que no es enrutable globalmente como identidad de la oficina en Internet.",
          "explain": "Las direcciones privadas se usan en redes locales y pueden reutilizarse en otros lugares. Son distintas de la dirección pública del router."
        }
      ]
    },
    "followup": {
      "prompt": "El proveedor dice que necesita una conexión entrante a un servicio en ese portátil. ¿Qué debe ocurrir antes de cambiar el router?",
      "choices": [
        {
          "label": "Aclara cuál es el servicio admitido y el requisito; luego obtén la aprobación del responsable de la red y revisa los controles de exposición.",
          "verdict": "best",
          "outcome": "El equipo determina si realmente se necesita conectividad entrante antes de publicar cualquier servicio.",
          "explain": "La pregunta inmediata sobre la dirección no autoriza una vía de acceso entrante. Antes de hacer un cambio, se necesita una necesidad de servicio documentada y una revisión de seguridad aprobada."
        },
        {
          "label": "Añade de inmediato una regla de reenvío de puertos porque NAT comparte actualmente la dirección pública.",
          "verdict": "avoid",
          "outcome": "Se crea una vía de acceso entrante sin revisión y sin confirmar el servicio, el responsable ni las necesidades de exposición.",
          "explain": "Compartir una dirección para el tráfico saliente mediante NAT no implica que deba habilitarse el acceso entrante. Primero aclara y aprueba el requisito."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Llamar privada a 172.32.0.0. El bloque privado termina en 172.31.255.255.
- Suponer que cada laptop detrás de NAT posee una dirección pública.
- Enrutar direcciones privadas a través de la internet pública. Los proveedores las descartan.
- Dejar que los valores predeterminados de clase anulen una máscara de subred explícita en un escenario.
- Omitir puertos y marcas de tiempo al informar abusos de traducción NAT.
:::

:::exam-lens Enfoque del examen
- Conozca con precisión los tres bloques RFC 1918 y el límite de 172.16/12.
- La sobrecarga NAT comparte una dirección pública usando puertos de origen distintos.
- El estado de la tabla de traducción empareja respuestas con hosts internos.
- NAT estático publica un host. NAT dinámico usa un grupo. La sobrecarga usa puertos.
- Las etiquetas de clase son historia. La longitud de prefijo decide en las preguntas modernas.
:::

## Resumen

- El espacio privado es reutilizable localmente y no se enruta en internet.
- El espacio público es único globalmente y enrutable.
- La sobrecarga NAT es el patrón predeterminado en hogares y oficinas.
- Los rangos privados superpuestos rompen el enrutamiento de sitio a sitio y exigen renumeración.
- Registre dirección, puerto, protocolo y hora para la trazabilidad NAT.
