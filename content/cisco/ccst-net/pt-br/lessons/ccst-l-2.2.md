---
id: ccst-l-2.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.2
lang: pt-br
title: Formatos de sub-rede IPv4 e notação de barra
summary: Identifique formatos de sub-rede IPv4 usando máscaras de sub-rede, notação de barra, endereços de rede e broadcast, domínios de broadcast
  e método de cálculo.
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

:::brief Cenário
Um técnico herda um armário de switches sem documentação. Um PC mostra 192.168.10.77 com máscara 255.255.255.0. Outro mostra 192.168.11.20 com a mesma máscara. Uma impressora em 192.168.10.250 recusa tráfego do segundo PC, mas funciona para o primeiro. Um júnior presume que a impressora está quebrada. A aritmética de sub-rede diz o contrário: o primeiro PC e a impressora compartilham uma rede, o segundo PC fica na rede vizinha e o tráfego entre eles precisa de um roteador. A notação de barra comprime essa aritmética em um único número, e o exame espera conversão fluente entre máscaras e comprimentos de prefixo.
:::

## O que você precisa saber

### Rede, broadcast e intervalo de hosts utilizáveis

Um endereço IPv4 tem 32 bits escritos como quatro octetos decimais. Uma máscara de sub-rede marca quais bits pertencem à parte de rede e quais pertencem à parte de host. Um bit 1 na máscara significa rede. Um bit 0 na máscara significa host. O endereço de rede tem todos os bits de host definidos como zero. O endereço de broadcast tem todos os bits de host definidos como um. Endereços utilizáveis de host ficam entre esses dois nas sub-redes comuns. Por exemplo, 192.168.10.0/24 tem máscara 255.255.255.0, rede 192.168.10.0, broadcast 192.168.10.255 e hosts utilizáveis de 192.168.10.1 até 192.168.10.254.

A notação de barra informa a contagem de bits de rede. /24 significa 24 bits de rede e 8 bits de host, fornecendo 256 endereços no total e 254 normalmente utilizáveis. /25 significa 25 bits de rede e 7 bits de host, fornecendo 128 endereços e 126 utilizáveis, dividindo uma antiga /24 nas redes .0 e .128. /16 fornece 65536 endereços. /30 fornece 4 endereços com 2 utilizáveis, um tamanho clássico de enlace ponto a ponto de roteador. Quantidades maiores de hosts exigem números de prefixo menores, porque menos bits da máscara são gastos na parte de rede.

Os hosts precisam concordar em endereço e máscara em conjunto. Um host em 192.168.10.77/24 acredita que 192.168.10.250 é local. Um host em 192.168.11.20/24 acredita que a mesma impressora é remota e envia seus quadros para um gateway padrão. Se não existir caminho de roteador, a comunicação falha mesmo com cabeamento perfeito. Máscaras incompatíveis são uma falha sutil clássica: um lado diz local, o outro lado diz remoto, e uma direção de tráfego pode até parecer funcionar por meio de um roteador enquanto a outra falha.

### Domínios de broadcast e o papel da máscara

Um domínio de broadcast é o conjunto de interfaces que recebem um quadro de broadcast da camada 2. Switches encaminham broadcasts por todas as portas na mesma VLAN. Roteadores não encaminham broadcasts comuns entre sub-redes. Uma sub-rede normalmente equivale a um domínio de broadcast, embora um projeto de VLAN possa mapear várias sub-redes em um único domínio de broadcast em más práticas. Requisições de broadcast DHCP, portanto, permanecem dentro da sub-rede local, a menos que um agente de relay as encaminhe. Um PC que funciona apenas depois que um endereço estático é configurado pode estar sofrendo falha na entrega de broadcast DHCP através de uma fronteira roteada sem relay.

A divisão em sub-redes quebra uma rede grande em domínios de broadcast menores para limitar o tráfego de broadcast, melhorar a estrutura de endereçamento e alinhar-se com locais físicos. Há custos envolvidos: cada nova sub-rede precisa de interfaces de roteador ou endereços de gateway, planos de endereçamento devem evitar sobreposição e a sumarização exige atenção para as tabelas de rotas. O mascaramento de sub-rede de comprimento variável (VLSM) atribui comprimentos de prefixo diferentes a necessidades diferentes, como /24 para uma VLAN de usuários, /27 para um pequeno grupo de servidores e /30 para enlaces de roteador. Itens de exame recompensam calcular o tamanho do bloco a partir do octeto interessante.

O octeto interessante é o primeiro octeto em que a máscara não é nem 0 nem 255. O tamanho do bloco equivale a 256 menos o valor da máscara naquele octeto. Com máscara 255.255.255.192 o tamanho do bloco é 64, portanto as redes começam em .0, .64, .128 e .192 no último octeto. Com máscara 255.255.224.0 o tamanho do bloco é 32 no terceiro octeto. Fronteiras de rede sempre caem em múltiplos do tamanho do bloco. Essa única regra resolve a maioria dos itens sem calculadora.

### Método de cálculo sem calculadora

Passo um: decida a quantidade necessária de hosts. Adicione dois para rede e broadcast, a menos que o item informe um caso especial. Passo dois: escolha os bits de host de forma que dois elevado à quantidade de bits de host, menos dois, cubra a necessidade. Sessenta hosts precisam de sete bits de host porque 2 elevado a 7 menos 2 equivale a 126, enquanto seis bits fornecem apenas 62. Passo três: o comprimento do prefixo equivale a 32 menos os bits de host. Passo quatro: encontre a rede aplicando a máscara ao endereço, ou verifique uma rede candidata conferindo se ela é um múltiplo do tamanho do bloco.

Verificações de fronteira resolvidas evitam erros. O endereço 192.168.10.130 com máscara /25 pertence à rede 192.168.10.128, broadcast 192.168.10.255, utilizáveis de .129 a .254. O mesmo endereço com /24 pertence à rede 192.168.10.0. O endereço 10.20.30.40 com máscara 255.255.255.224 tem tamanho de bloco 32 no último octeto, então sua rede é .32 e o broadcast é .63. Escrever rede, broadcast, primeiro utilizável e último utilizável para cada sub-rede evita respostas erradas por um endereço no papel de exame e nas notas do chamado.

Hábitos de documentação espelham o método. Registre endereço, comprimento do prefixo, máscara, gateway, rede e broadcast para cada sub-rede. Registre quais endereços estão reservados para dispositivos de rede, servidores, impressoras e pools DHCP. Reserve intervalos para que o DHCP nunca entregue o endereço do gateway. A maioria dos incidentes de endereçamento em sites pequenos são falhas de documentação agravadas por um erro de digitação de máscara em um dispositivo. A calculadora de sub-rede é uma ferramenta de verificação, nunca uma substituta para entender fronteiras de bloco.

## Como funciona na prática

Use o Windows para ler um endereço e uma máscara em operação e depois aplique a regra do tamanho do bloco para encontrar seus endereços de rede e broadcast manualmente.

```
Verificar endereço no Windows
ipconfig

Cálculo manual para 192.168.10.130 com máscara 255.255.255.192
Tamanho do bloco no último octeto: 256 menos 192 é igual a 64
Redes: .0, .64, .128, .192
130 fica no bloco .128
Rede 192.168.10.128, broadcast 192.168.10.191
Intervalo utilizável .129 a .190
```

A máscara 255.255.255.192 é um /26. Os bits de host são seis, fornecendo 64 endereços no total e 62 utilizáveis. O endereço .130 fica dentro da rede .128. Um par em .70 fica na rede .64, portanto o tráfego entre .130 e .70 atravessa um roteador apesar de ambos estarem dentro do mesmo antigo hábito de intervalo /24. O cálculo explica o comportamento da impressora no cenário sem tocar na impressora. A saída ao vivo do ipconfig fornece as entradas de endereço e máscara. A aritmética de blocos fornece o veredito.

| Prefixo | Máscara | Total de endereços | Hosts utilizáveis |
| --- | --- | --- | --- |
| /16 | 255.255.0.0 | 65536 | 65534 |
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /30 | 255.255.255.252 | 4 | 2 |

:::predict Evidência: 192.168.10.77/24 alcança 192.168.10.250, mas 192.168.11.20/24 não. Qual dispositivo encaminha o tráfego do segundo PC para a impressora?
O segundo PC considera a impressora remota porque sua rede /24 é 192.168.11.0, enquanto a impressora está em 192.168.10.0/24. Ele envia o tráfego ao gateway padrão. Confirme se o gateway tem uma rota para a sub-rede da impressora e se o caminho de retorno da impressora usa um gateway válido. Os endereços e as máscaras já descartam uma comunicação na mesma sub-rede. Trocar a impressora não corrigiria a falta de uma rota.
:::

:::warning Armadilhas comuns
- Tratar o endereço de rede ou o endereço de broadcast como um endereço comum de host.
- Usar padrões de classe em vez da máscara informada.
- Esquecer a subtração de dois para rede e broadcast ao dimensionar sub-redes.
- Presumir que os mesmos três primeiros octetos sempre significam a mesma sub-rede. A máscara decide.
- Entregar endereços estáticos dentro do pool DHCP e criar falhas de endereço duplicado.
:::

:::exam-lens Foco no exame
- Bits 1 da máscara são bits de rede. Bits 0 da máscara são bits de host.
- O número após a barra conta os bits de rede de um total de 32.
- O tamanho do bloco equivale a 256 menos o valor da máscara no octeto interessante.
- Hosts utilizáveis normalmente equivalem ao total de endereços menos dois.
- Uma sub-rede normalmente equivale a um domínio de broadcast, e roteadores interrompem broadcasts.
:::

## Resumo

- Toda sub-rede precisa de rede, broadcast, primeiro utilizável e último utilizável identificados.
- Comprimento de prefixo e máscara são duas notações para uma mesma fronteira.
- O dimensionamento de hosts soma dois e depois arredonda para cima até uma potência de dois.
- Máscaras incompatíveis criam suposições locais unilaterais que falham na prática.
- Pools DHCP devem excluir gateways e endereços de infraestrutura reservados.
