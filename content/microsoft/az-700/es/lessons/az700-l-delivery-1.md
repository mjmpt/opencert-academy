---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: es
title: Elige y configura Azure Load Balancer para el tráfico regional
summary: Adapta el ámbito y la SKU de Load Balancer a la carga de trabajo y define deliberadamente el frontend, el backend, el sondeo, el balanceo
  y el comportamiento de salida.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
Una plataforma regional de venta de entradas ejecuta su API en un Virtual Machine Scale Set. Una implementación debe mantener el servicio accesible mientras se reemplazan instancias, y el equipo de operaciones necesita una dirección de salida estable para la lista de permitidos de un socio de pagos. El ingeniero de redes debe elegir el ámbito de balanceo adecuado y definir el estado, la distribución de entrada y la traducción de salida como decisiones independientes.
:::

## Lo que debes saber

### El límite del servicio

Azure Load Balancer distribuye flujos TCP o UDP en la capa 4. No inspecciona rutas HTTP, no termina TLS ni toma decisiones a partir de un nombre de host. Un cliente llega a una dirección IP y un puerto de frontend. Una regla de balanceo asigna esa combinación del frontend a un grupo de backend y a un puerto de backend. El servicio usa un sondeo de estado para decidir qué miembros del grupo deben recibir nuevos flujos. El comportamiento de los flujos existentes y la persistencia de conexiones son independientes de la administración de sesiones de la aplicación. Por eso, un diseño que necesite enrutamiento por ruta o afinidad por cookies corresponde a un proxy de aplicación como Application Gateway.

La ruta de datos tiene cuatro componentes: configuración de IP de frontend, grupo de backend, sondeo de estado y regla. Una regla sin un backend en buen estado no puede servir tráfico. Un grupo de backend sin una regla no recibe flujos de clientes a través de ese frontend. Deja explícitos el puerto de escucha y el puerto de backend en los registros de cambios. Un frontend en TCP 443 puede asignarse a otro puerto de backend si el servicio realmente escucha allí, pero no descifra ni vuelve a cifrar TLS por sí mismo.

### Opciones de ámbito y SKU

Usa un Load Balancer regional cuando las instancias de backend estén en una región de Azure y necesites una IP virtual de capa 4 para esa región. Un Load Balancer entre regiones proporciona un frontend global que distribuye el tráfico a Load Balancers regionales. No reemplaza el plano de datos regional: cada región participante sigue necesitando una implementación regional adecuada y capacidad en buen estado. La distribución entre regiones es útil para la resiliencia regional o el ingreso global en la capa 4. No sustituye la selección de endpoints basada en DNS cuando los clientes deben resolver a distintos endpoints según políticas geográficas o de rendimiento.

Público e interno describen la accesibilidad del frontend. Un frontend público acepta tráfico de redes públicas, sujeto a los demás controles del diseño. Un frontend interno usa una dirección privada de una red virtual y atiende a clientes con conectividad privada. Interno no significa que no se necesiten controles de acceso ni de enrutamiento. La subred, los emparejamientos, las rutas y las reglas de seguridad de red siguen determinando si un cliente puede llegar al frontend.

La SKU Standard es la opción predeterminada adecuada para diseños nuevos. Admite el conjunto moderno de características y un comportamiento seguro de forma predeterminada. Los recursos de IP pública y Load Balancer de la SKU Basic se retiraron en 2025, por lo que una implementación nueva no debería basarse en Basic. La selección de SKU también afecta las características admitidas, los tipos de backend, el comportamiento de zonas y la compatibilidad de configuración. Confirma las restricciones regionales y del servicio vigentes antes de cambiar un frontend de producción, porque migrar una SKU puede requerir reemplazar el recurso en lugar de cambiarlo en el sitio.

### Reglas, sondeos y comportamiento de los flujos

Una regla de balanceo define el protocolo y el puerto del frontend, el puerto del backend, el grupo de backend, el sondeo y el comportamiento de distribución. El ajuste de distribución controla cómo se asignan los nuevos flujos. Un hash de cinco tuplas usa la IP de origen, el puerto de origen, la IP de destino, el puerto de destino y el protocolo. Un modo de afinidad de IP de origen usa menos campos y puede mantener a un cliente dirigido a un backend, pero puede distribuir el tráfico de forma desigual cuando muchos clientes comparten una dirección de origen. Ninguno de los modos garantiza el estado de sesión en la capa de aplicación. Almacena el estado de sesión en un servicio compartido o usa una característica de la capa de aplicación cuando esta lo requiera.

El sondeo de estado es una señal de disponibilidad, no una prueba sintética completa. TCP comprueba si se puede establecer una conexión. Los sondeos HTTP o HTTPS solicitan una ruta y evalúan la respuesta. La aplicación debería exponer una ruta que refleje su preparación para este tráfico. Si un sondeo solo comprueba que un proceso acepta TCP, puede marcar una instancia como disponible aunque sus dependencias no lo estén. Por el contrario, una comprobación de dependencias demasiado estricta puede retirar todos los backends durante una incidencia compartida en un servicio posterior. Elige el protocolo, el puerto, la ruta, el intervalo y el umbral de estado no disponible del sondeo según el comportamiento de recuperación del servicio.

Las reglas de NAT de entrada son distintas de las reglas de balanceo. Una regla de NAT asigna un puerto de frontend específico a una instancia y un puerto de backend específicos. Es útil para rutas directas de administración o resolución de problemas, aunque el acceso administrativo normalmente debería usar un servicio controlado como Bastion. Las reglas de NAT no distribuyen solicitudes entre un grupo. Evita asignar el mismo protocolo y puerto de frontend a reglas en conflicto.

La conectividad de salida también requiere un diseño independiente. Las reglas de salida explícitas definen cómo las instancias de backend usan un frontend público para SNAT. Esto hace que la dirección de origen de salida y la capacidad de puertos asignados sean más predecibles que si se depende de un comportamiento implícito. Calcula las conexiones de salida simultáneas y la demanda de puertos SNAT. Si la carga de trabajo necesita conectividad de salida predecible a gran escala, compara NAT Gateway con las reglas de salida de Load Balancer en lugar de suponer que una regla de entrada también proporciona salida.

### Comparación de decisiones

| Requisito | Opción de Load Balancer | Por qué encaja |
| --- | --- | --- |
| Los clientes privados necesitan un endpoint TCP regional | Frontend regional interno | Se puede acceder al frontend mediante enrutamiento privado |
| Los clientes de Internet necesitan un endpoint TCP regional | Frontend regional público | El frontend tiene una dirección pública |
| Un punto de entrada de capa 4 abarca varias regiones | Load Balancer entre regiones | Los Load Balancers regionales siguen siendo los backends regionales |
| Las solicitudes de los clientes necesitan enrutamiento por URL o host | Application Gateway | Load Balancer no inspecciona los datos de aplicaciones HTTP |
| Un backend necesita una asignación fija de puerto de entrada | Regla de NAT de entrada | NAT asigna un puerto de frontend a una instancia específica |
| Los backends necesitan un comportamiento SNAT estable y explícito | Regla de salida explícita o NAT Gateway | La salida se configura por separado de la distribución de entrada |

## Cómo funciona en la práctica

La plataforma de venta de entradas tiene dos instancias de API en un conjunto de escalado en East US. La API escucha en TCP 8443, mientras que los clientes se conectan por TCP 443. Un endpoint de preparación devuelve HTTP 200 solo después de que el proceso haya cargado su configuración y pueda atender solicitudes. Se necesita un frontend público Standard para el tráfico de clientes, y el socio de pagos exige una dirección de origen de salida conocida.

Primero, el operador crea un grupo de backend a partir del conjunto de escalado y luego crea el sondeo en el puerto de escucha real de la API y en la ruta de preparación. Una regla conecta TCP 443 del frontend con TCP 8443 del backend. Esta asignación explícita es valiosa: evita que un revisor suponga que la máquina virtual escucha en 443. En el portal, la secuencia equivalente es Load balancers, el recurso seleccionado, Backend pools, Health probes y Load balancing rules. El frontend se crea en Frontend IP configuration. Los nombres deberían identificar el entorno y la finalidad, como `fe-public-prod` y `probe-api-ready`.

Una configuración ilustrativa de Azure CLI para la regla es:

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

El comando supone que Load Balancer, el frontend, el grupo y el sondeo ya existen. Antes de aplicarlo, el ingeniero verifica que el frontend sea Standard, que el grupo contenga el conjunto de escalado previsto y que la ruta del sondeo sea accesible desde Load Balancer. Las reglas de seguridad de red de la subred del backend deben permitir el sondeo y los flujos de la aplicación. Una regla puede ser sintácticamente válida y aun así no tener miembros en buen estado si el sondeo está bloqueado o la aplicación devuelve un estado inesperado.

Para la salida hacia el socio, el ingeniero documenta si la misma dirección pública es adecuada para SNAT y si la capacidad de puertos satisface la demanda de conexiones. Si se usa una regla de salida, su grupo de backend debe ser el previsto y la dirección pública del frontend debe ser la dirección aprobada por el socio. Si se elige NAT Gateway, se asocia en el nivel de subred y se revisan la capacidad de direcciones y las implicaciones de enrutamiento. El socio debe incluir en su lista de permitidos la dirección que realmente se usa en la ruta de salida, no simplemente el frontend de entrada de clientes por suposición.

La implementación se realiza por etapas. Primero, implementa el endpoint de estado y confirma su respuesta desde una red permitida. A continuación, agrega un backend y verifica el estado del sondeo. Luego, agrega la regla y prueba tanto el listener público como la salida hacia el socio. Por último, escala el grupo y observa el estado y la distribución de conexiones. Durante la reversión, elimina o deshabilita la nueva regla antes de cambiar el frontend existente; no elimines una IP pública compartida que siga usando otro servicio.

:::predict La API del sistema de tickets acepta tráfico de clientes en TCP 443 del frontend, escucha en TCP 8443 del backend y muestra todos los miembros del grupo como no disponibles después de agregar un sondeo nuevo. ¿Qué comprobaciones permiten aislar mejor la causa probable antes de cambiar la regla del balanceador?
Compruebe primero el protocolo, el puerto del backend, la ruta de disponibilidad, la respuesta esperada y las reglas de seguridad de red desde la subred de Load Balancer. La asignación de puertos del frontend al backend puede ser correcta aunque un sondeo dirigido al puerto o la ruta equivocados marque todas las instancias como no disponibles. Confirme que la aplicación devuelve su respuesta de disponibilidad documentada en la ruta configurada y que el grupo de backend contiene el conjunto de escalado previsto. Después, inspeccione el estado del sondeo y su asociación con la regla. No deduzca la disponibilidad del backend a partir del estado de encendido de la máquina virtual ni cambie SNAT de salida para corregir un resultado de estado de entrada. Cuando un miembro vuelva a estar disponible, pruebe el servicio de escucha para clientes y la salida hacia los socios como rutas independientes, porque la distribución de entrada y la traducción de origen de salida tienen configuraciones distintas.
:::

:::warning Errores comunes
- Elegir Load Balancer para el enrutamiento por URL. Ve tuplas de transporte, así que usa un servicio que entienda HTTP cuando el enrutamiento dependa del host o de la ruta.
- Tratar un sondeo como una transacción completa del usuario. Un sondeo debería indicar que el backend está preparado sin hacer que una interrupción de una dependencia externa retire todas las instancias.
- Suponer que una regla de entrada proporciona acceso de salida a las instancias. Configura y verifica SNAT por separado.
- Usar afinidad de IP de origen como sustituto del estado de sesión compartido. NAT, los proxies o las redes de operadores pueden concentrar a muchos usuarios detrás de una dirección.
- Seleccionar un frontend entre regiones sin Load Balancers regionales ni capacidad regional en buen estado detrás de él.
- Reutilizar un puerto del frontend de producción en una regla de NAT de entrada. Comprueba la unicidad del protocolo y el puerto antes de la implementación.
:::

:::exam-lens Enfoque del examen
- Asocia la distribución TCP o UDP de capa 4 con el ámbito de Load Balancer adecuado.
- Distingue los frontends públicos de los internos, y los diseños regionales de los que abarcan varias regiones.
- Identifica la función del grupo de backend, la regla, el frontend y el sondeo de estado.
- Separa los requisitos de balanceo, NAT de entrada y SNAT de salida.
- Reconoce cuándo el enrutamiento que entiende HTTP requiere Application Gateway.
:::

## Resumen

- Load Balancer distribuye flujos TCP y UDP en la capa 4.
- El frontend, el grupo de backend, el sondeo y la regla deben coincidir en puertos y protocolos.
- Las opciones públicas, internas, regionales y entre regiones responden a distintas necesidades de accesibilidad y resiliencia.
- Los sondeos determinan qué backends pueden recibir tráfico; deberían medir una preparación útil sin depender excesivamente de otros servicios.
- NAT de entrada asigna un puerto a una sola instancia, mientras que SNAT de salida requiere su propio diseño.
- Standard es la opción actual para nuevas implementaciones de Load Balancer.
