---
id: ccst-l-2.2b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.2
lang: es
title: 'Taller de subredes: dimensionamiento, división y verificación'
summary: Practicar el dimensionamiento, la división, las asignaciones de longitud variable y la verificación de subredes para redes IPv4 sin calculadora.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://www.rfc-editor.org/rfc/rfc1918.txt
  title: Address Allocation for Private Internets (RFC 1918)
  checked: 2026-12-09
  expect:
  - private address space
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Una empresa de cuatro sucursales necesita planes de direcciones antes de que lleguen los routers. La sede central necesita 180 hosts. Cada sucursal necesita 50 hosts. Las impresoras necesitan rangos estables. Los enlaces de router necesitan subredes diminutas. La reunión de diseño produce una pizarra llena de números y tres opiniones sobre cada límite. Un taller metódico resuelve el debate con tamaños de bloque, conteos de hosts y tablas escritas de redes. Las preguntas de subredes del examen son el mismo taller comprimido en preguntas individuales. La fluidez proviene de repetir un procedimiento verificado hasta que los límites se vuelvan visibles de un vistazo.
:::

## Lo que necesita saber

### Dimensionamiento de subredes a partir de requisitos de hosts

Comience por el requisito más grande. Se necesitan 180 hosts utilizables más puerta de enlace y margen de infraestructura. Sume mentalmente red y difusión al conteo: 182 direcciones como mínimo. Siete bits de host dan 128 direcciones totales, insuficientes. Ocho bits de host dan 256 totales y 254 utilizables, escrito /24. Por lo tanto, la sede central toma un /24. Cada sucursal necesita 50 hosts utilizables. Seis bits de host dan 64 totales y 62 utilizables, escrito /26. Un /27 da solo 30 utilizables y no cumple el requisito pese a parecer cercano en papel. Los enlaces de router necesitan 2 hosts utilizables. Dos bits de host dan 4 totales y 2 utilizables, escrito /30, salvo que un estándar del proveedor reserve enlaces punto a punto /31 por acuerdo de diseño.

El margen de crecimiento pertenece al requisito. Una sucursal con 50 hosts hoy que contrata con rapidez puede quedarse sin espacio en un /26 en un año, obligando a renumerar en medio de dolores de expansión. Los diseñadores experimentados preguntan por los planes de personal y añaden un escalón de tamaño donde abunda el espacio de direcciones. El espacio privado abunda en los bloques RFC 1918, por lo que gastar un bloque /24 en una sucursal en crecimiento es más barato que renumerar durante la expansión. La escasez de espacio público invierte el cálculo. Declare los supuestos en el plan para que el personal futuro pueda auditar la intención.

La asignación de bloques de direcciones desde una red padre debe respetar los límites. Desde 192.168.0.0/22, que abarca cuatro bloques de tamaño /24 en el tercer octeto con máscara 255.255.252.0, asigne 192.168.0.0/24 a la sede central, 192.168.1.0/26 y bloques /26 hermanos a las sucursales, y reserve el espacio restante para crecimiento y enlaces. Las asignaciones superpuestas son errores de diseño que luego se convierten en incidentes de enrutamiento. Una tabla de asignación escrita con red padre, prefijo, red, difusión, rango utilizable, puerta de enlace y propósito evita discusiones por superposición.

### División y diseño de longitud variable

Dividir una red en subredes hijas iguales toma prestados bits de host para subredes. Dividir 192.168.10.0/24 en cuatro redes /26 usa dos bits prestados y produce las redes .0, .64, .128 y .192 de 62 hosts utilizables cada una. Dividir en ocho redes /27 usa tres bits prestados. Las preguntas del examen indican el número de subredes hijas o su tamaño y esperan aritmética de bits prestados más listado de límites. Las subredes hijas desiguales necesitan enmascaramiento de subred de longitud variable (VLSM), donde las subredes más grandes se asignan primero en límites alineados y las subredes más pequeñas llenan los huecos restantes sin superposición.

El orden de asignación en VLSM importa. Asigne primero el requisito más grande. Coloque cada bloque en el siguiente límite alineado para su tamaño. Registre las direcciones de difusión para demostrar los huecos. Ejemplo desde 10.20.0.0/24: ventas necesita 100 hosts y toma 10.20.0.0/25 con utilizables .1 a .126. Soporte necesita 50 hosts y toma 10.20.0.128/26 con utilizables .129 a .190. Un grupo de impresoras necesita 20 hosts y toma 10.20.0.192/27 con utilizables .193 a .222. Un enlace de router toma 10.20.0.224/30 con utilizables .225 y .226. El espacio restante .228 a .255 queda reservado. Cada límite se alinea con su tamaño de bloque, lo que verifica el plan visualmente.

La supernetting o agregación viaja en dirección opuesta. Bloques adyacentes iguales y alineados pueden sumarizarse en un prefijo más grande para las tablas de enrutamiento, como cuatro redes /26 de sucursales dentro de un resumen /24 hacia la sede central. Los resúmenes deben cubrir cada subred hija y ningún espacio ajeno, o el tráfico hacia direcciones no relacionadas seguirá el resumen hacia un agujero negro. Los diseños internos sumarizan en límites de sitio. Los anuncios externos sumarizan en bordes de proveedor según la directiva de direccionamiento. Las preguntas de nivel inicial evalúan principalmente reconocer que los resúmenes necesitan bloques completos alineados.

### Ejercicios de verificación que detectan errores de límite

Verifique cada asignación con cuatro comprobaciones. La dirección de red equivale a bits de host en cero. La dirección de difusión equivale a bits de host en uno. La primera utilizable sigue a la red en uno. La última utilizable precede a la difusión en uno. Compruebe la alineación dividiendo el valor del octeto variable entre el tamaño de bloque y confirmando un cociente entero. Compruebe la superposición ordenando las redes numéricamente y confirmando que cada difusión termina antes de que comience la siguiente red. Compruebe que las direcciones de puerta de enlace se ubiquen dentro de rangos utilizables. Compruebe que los grupos DHCP excluyan dispositivos de red y bloques de infraestructura reservados.

Los patrones de práctica generan velocidad. Convierta máscara a prefijo contando los bits 1 a lo largo de los octetos. Convierta prefijo a cantidad de hosts restando de 32. Calcule el tamaño de bloque como 256 menos el octeto interesante de la máscara. Liste redes en un rango avanzando por tamaño de bloque. Decida local frente a remoto para pares de direcciones aplicando la máscara a ambas direcciones y comparando los resultados de red. Cada ejercicio responde a una familia de enunciados de examen. Los ejemplos resueltos en tickets desarrollan los mismos reflejos bajo presión real.

La documentación es el entregable del taller. Publique una tabla por sitio con bloque padre, asignaciones, puertas de enlace, rangos DHCP, reservas y reservas de crecimiento. Marque los bloques planificados como reservados para que una improvisación futura no colisione. Revise la tabla después de cada cambio. La mayoría de los incidentes de direccionamiento en producción se remontan a asignaciones no documentadas que parecían razonables localmente. El hábito de taller de escribir los límites convierte la división en subredes de un truco de examen en seguridad operativa.

## Cómo funciona en la práctica

Diseñe el plan de la empresa en texto. El bloque padre 192.168.0.0/22 atiende a todos los sitios. Verifique cada asignación mediante alineación y rangos utilizables.

```
Tabla de asignación
Sede central, 180 hosts: 192.168.0.0/24, puerta de enlace .1, utilizables .1 a .254
Sucursal A, 50 hosts: 192.168.1.0/26, puerta de enlace .1, utilizables .1 a .62
Sucursal B, 50 hosts: 192.168.1.64/26, puerta de enlace .65, utilizables .65 a .126
Reserva de crecimiento de sucursal C: 192.168.1.128/26 más 192.168.1.192/26
Enlaces del enrutador desde bloques 192.168.2.0/30, con incremento de 4
```

El /24 de la sede central satisface 180 hosts con margen de crecimiento. Los bloques /26 de sucursal satisfacen 50 hosts con 62 utilizables cada uno. El valor 1 del tercer octeto se divide por tamaño de bloque 64 en las redes .0, .64, .128 y .192, todas alineadas. Los bloques /30 de router avanzan de cuatro en cuatro dentro del tercer bloque del sitio. Las comprobaciones de superposición pasan porque las difusiones ordenadas preceden a las redes siguientes. El límite /22 padre en múltiplos de cuatro del tercer octeto contiene cada asignación. Una sola tabla responde dimensionamiento, división y verificación en un único artefacto.

| Requisito | Elección de prefijo | Total y utilizables | Regla de límite |
| --- | --- | --- | --- |
| 180 hosts | /24 | 256 totales, 254 utilizables | El tercer octeto avanza de 1 en 1 |
| 50 hosts | /26 | 64 totales, 62 utilizables | El último octeto avanza de 64 en 64 |
| 20 hosts | /27 | 32 totales, 30 utilizables | El último octeto avanza de 32 en 32 |
| 2 hosts enlace de router | /30 | 4 totales, 2 utilizables | El último octeto avanza de 4 en 4 |

:::predict Evidencia: la oficina central necesita 180 hosts y cada sucursal necesita 50; el bloque propuesto para la sucursal es /27. ¿Cumple esa asignación la necesidad indicada?
Un /27 tiene 32 direcciones en total y 30 que normalmente se pueden usar, por lo que no alcanza para 50 hosts. Asigna a cada sucursal al menos un /26, que tiene 64 direcciones en total y 62 utilizables, y luego registra el límite de red, la reserva para la puerta de enlace y el intervalo DHCP. Mantén separada la asignación mayor de la oficina central y comprueba que cada bloque secundario esté dentro del intervalo principal y no se superponga con otro antes de configurar los routers.
:::
```oca-lab
{
  "id": "ccst-22b-branch-plan-v1",
  "type": "branch",
  "title": "Dimensiona y ubica la subred de la sucursal",
  "start": "size",
  "nodes": {
    "size": {
      "prompt": "Una sucursal debe admitir 50 hosts. ¿Qué prefijo debe reservar el plan de direcciones?",
      "choices": [
        {
          "label": "Reserva un /27 con 30 direcciones utilizables.",
          "verdict": "avoid",
          "outcome": "La sucursal no puede asignar direcciones a todos los hosts necesarios.",
          "explain": "Un /27 ofrece menos de las 50 direcciones utilizables solicitadas."
        },
        {
          "label": "Reserva un /26 con 62 direcciones utilizables.",
          "verdict": "best",
          "outcome": "El requisito de hosts indicado se cumple y queda espacio para la puerta de enlace.",
          "explain": "Un /26 tiene 64 direcciones en total y 62 que normalmente se pueden usar.",
          "next": "boundary"
        }
      ]
    },
    "boundary": {
      "prompt": "La red principal es 192.168.0.0/22 y hay disponible un /26 alineado y sin usar en 192.168.1.64. ¿Qué debe verificar el técnico antes de registrarlo?",
      "choices": [
        {
          "label": "Reutiliza la red de la oficina central porque ambos sitios pertenecen a la misma empresa.",
          "verdict": "avoid",
          "outcome": "Los sitios tienen espacios de red duplicados.",
          "explain": "Los sitios conectados por rutas necesitan asignaciones de subred que no se superpongan."
        },
        {
          "label": "Comprueba que el bloque esté dentro de la red principal y no se superponga con otra asignación.",
          "verdict": "best",
          "outcome": "La sucursal recibe una subred distinta dentro del intervalo aprobado.",
          "explain": "Registrar los límites y comprobar las superposiciones evita asignaciones en conflicto."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Dimensionar a partir del total de direcciones olvidando restar red y difusión.
- Colocar un bloque /26 en un desplazamiento no alineado como .32 dentro de su padre.
- Asignar el mismo rango dos veces a dos departamentos.
- No reservar espacio de crecimiento y renumerar durante la expansión.
- Dejar que los grupos DHCP incluyan puertas de enlace y direcciones de infraestructura.
:::

:::exam-lens Enfoque del examen
- Los hosts utilizables equivalen a dos elevado a los bits de host menos dos.
- El tamaño de bloque equivale a 256 menos el octeto interesante de la máscara.
- Asigne primero los bloques más grandes en diseños VLSM.
- Los límites deben alinearse con múltiplos del tamaño de bloque.
- Los resúmenes necesitan bloques hermanos completos alineados.
:::

## Resumen

- Las tablas de asignación escritas previenen incidentes de superposición.
- Los supuestos de margen pertenecen al plan.
- Las comprobaciones de alineación verifican los límites visualmente.
- La contención en el prefijo padre audita cada subred hija.
- Las exclusiones DHCP protegen la infraestructura fija.
