---
id: ccst-l-1.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.1
lang: pt-br
title: Modelos, quadros, pacotes e endereçamento
summary: Explique os modelos TCP/IP e OSI e como quadros, pacotes, segmentos, endereçamento e portas transportam dados entre endpoints.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc826.txt
  title: Ethernet Address Resolution Protocol (RFC 826)
  checked: 2026-12-09
  expect:
  - Address Resolution Protocol
  - Ethernet address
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
Um chamado de suporte relata que um notebook consegue abrir uma pasta compartilhada em um servidor no mesmo escritório, mas não alcança o portal de um fabricante na internet. A primeira linha do chamado informa que o notebook possui um endereço IP válido. Um técnico iniciante fica tentado a reinstalar o navegador. Em vez disso, o técnico sênior pede o endereço do notebook, a máscara de sub-rede, o gateway padrão e o resultado de um ping até o gateway. Esses quatro dados apontam para um problema em camadas. Enviar dados exige uma cadeia de decisões: qual aplicação fala primeiro, qual protocolo de transporte carrega os bytes, qual endereço de rede encontra o host remoto e qual quadro local entrega cada salto. O trabalho de nível inicial na Cisco começa nomeando cada camada corretamente para que a falha seja posicionada na camada certa, em vez de ser adivinhada.
:::

## O que você precisa saber

### Dois modelos que descrevem o mesmo trabalho

O modelo OSI divide a comunicação em sete camadas chamadas Aplicação, Apresentação, Sessão, Transporte, Rede, Enlace de Dados e Física. O modelo TCP/IP usado na prática tem quatro camadas chamadas Aplicação, Transporte, Internet e Acesso à Rede. Questões de exame costumam trocar os nomes, portanto fixe o mapeamento: Aplicação, Apresentação e Sessão do modelo OSI ficam juntas dentro da camada de Aplicação do TCP/IP. Transporte do OSI corresponde a Transporte do TCP/IP. Rede do OSI corresponde a Internet do TCP/IP. Enlace de Dados e Física do OSI correspondem juntas a Acesso à Rede do TCP/IP. Os modelos são recursos didáticos. Protocolos reais nem sempre preenchem apenas uma caixa do OSI, e um único protocolo real pode abranger mais de uma camada na prática.

Recursos de memorização ajudam sob pressão de tempo, mas a função importa mais do que mnemônicos. As camadas superiores do OSI preparam os dados para usuários e aplicações. A camada de transporte move conversas entre processos. A camada de rede move pacotes entre redes. As camadas inferiores movem quadros por um único enlace local e transformam bits em sinais no meio físico. Quando uma questão mencionar um endereço MAC, pense em Enlace de Dados. Quando mencionar endereço IP e roteamento, pense em Rede. Quando mencionar portas e entrega confiável, pense em Transporte. Quando mencionar serviços HTTP, DNS ou DHCP, pense em Aplicação. Esse reflexo resolve a maioria dos itens de identificação de camadas.

Quadros, pacotes, segmentos e dados são nomes para os mesmos bytes em estágios diferentes. Uma aplicação cria dados. O TCP divide os dados em segmentos e adiciona cabeçalhos de transporte. O IP coloca cada segmento em um pacote com endereços IP de origem e destino. A Ethernet coloca cada pacote em um quadro com endereços MAC de origem e destino para o próximo salto na rede local. A palavra segmento pertence ao TCP, pacote pertence ao IP, quadro pertence à Ethernet e outras tecnologias de enlace, e bit pertence ao sinal físico. O UDP usa o termo datagrama no nível de transporte, embora opções de exame frequentemente aceitem pacote como termo geral.

### Endereçamento em cada camada

Toda camada que encaminha tráfego precisa de um endereço adequado ao seu escopo. Um endereço MAC é um endereço físico gravado em uma interface de rede, normalmente escrito como seis pares de dígitos hexadecimais, como 00:1A:2B:3C:4D:5E. Switches aprendem endereços MAC para encaminhar quadros dentro de uma LAN. Um endereço MAC é local ao enlace. Ele muda salto a salto conforme um pacote atravessa roteadores, porque cada roteador cria um novo quadro para o próximo enlace. Um endereço IP é lógico e hierárquico. Roteadores usam o endereço IP de destino para escolher a próxima rede, e o endereço IP de destino geralmente permanece o mesmo da origem até o host final.

Um número de porta identifica um processo ou serviço em um host, por exemplo a porta 443 para HTTPS ou a porta 53 para DNS. Os números de porta variam de 0 a 65535. Portas bem conhecidas ficam abaixo de 1024. Um endereço IP somado a uma porta costuma ser chamado de endpoint de socket. Uma conversa completa é identificada pelo par de endpoints e pelo protocolo de transporte. Essa distinção explica por que duas abas do navegador podem conversar com o mesmo endereço de servidor web ao mesmo tempo: o endereço IP do servidor é compartilhado, enquanto as portas de origem diferem. Questões sobre conexões simultâneas normalmente testam portas de origem.

O endereçamento também explica a sobrecarga de encapsulamento. Cada camada adiciona um cabeçalho, e algumas adicionam um trailer. A Ethernet adiciona um trailer para verificação do quadro. O TCP retransmite segmentos perdidos. A fragmentação IP pode dividir um pacote grande em pacotes menores quando um enlace não consegue transportar o tamanho original. A sobrecarga é o preço da confiabilidade, do roteamento e da entrega local. Em uma LAN de pequeno escritório, a sobrecarga raramente é a falha relatada. Em um enlace WAN restrito, ela pode importar para cálculos de taxa de transferência e para problemas de unidade máxima de transmissão (MTU).

### Encapsulamento em uma viagem através de um roteador

Acompanhe uma requisição web do notebook até o roteador e depois até o servidor. O navegador constrói uma requisição HTTP. O TCP segmenta a requisição e adiciona portas de origem e destino, além de informações de sequência. O IP adiciona endereços de origem e destino. O notebook compara o endereço IP de destino com sua própria sub-rede. Como o servidor é remoto, o notebook envia o quadro para o endereço MAC do gateway padrão, que ele descobre por meio do ARP. O roteador lê o pacote IP, decrementa o valor de tempo de vida (TTL), escolhe o próximo salto e constrói um novo quadro Ethernet em direção a esse salto. As camadas acima do IP permanecem intactas enquanto a camada de enlace é reconstruída em cada roteador.

Essa viagem explica uma regra comum de diagnóstico. Se um dispositivo alcança seu gateway, mas não a internet, o enlace local e a entrega de quadros funcionam, portanto a falha está no roteamento da camada de rede, na política de firewall, no NAT ou no caminho do provedor. Se um dispositivo não consegue alcançar seu gateway, a falha geralmente está no cabo, na associação Wi-Fi, na porta do switch, na VLAN ou na atribuição de endereço antes mesmo de o roteamento começar. A linguagem de camadas transforma uma falha vaga em uma lista curta. Cenários de exame recompensam esse posicionamento disciplinado.

Dispositivos também correspondem a camadas. Um hub repete bits e não entende endereços. Um switch encaminha quadros usando endereços MAC na camada de Enlace de Dados. Um roteador encaminha pacotes usando endereços IP na camada de Rede. Um switch de camada 3 roteia pacotes e comuta quadros. Um firewall que filtra por porta opera principalmente na camada de Transporte e acima, enquanto um dispositivo que filtra por endereço IP opera na camada de Rede. Nomear a camada do dispositivo evita respostas que usam tabelas MAC para rotear entre sub-redes ou roteamento IP para encaminhar quadros dentro de um único domínio de broadcast.

## Como funciona na prática

Você está em uma mesa com um notebook Windows que precisa alcançar um servidor de arquivos em 192.168.10.25 a partir do notebook em 192.168.10.40 com máscara 255.255.255.0. Você verifica o endereço com ipconfig e depois confirma a entrega local com ping e com o cache ARP.

```
Sessão de trabalho no Windows
ipconfig
ping 192.168.10.25
arp -a

Sessão de trabalho no Linux
ip address show
ping -c 4 192.168.10.25
ip neighbor show
```

A saída do ipconfig mostra o endereço IPv4, a máscara de sub-rede e o gateway padrão. Um ping bem-sucedido para um servidor na mesma sub-rede comprova a entrega IP e a entrega de quadros no enlace local. O cache ARP mostra o endereço MAC associado ao endereço IP do servidor, o que comprova que a resolução na camada de Enlace de Dados funcionou. ip neighbor show é o equivalente no Linux para o mesmo cache. Se o ping falhar na mesma sub-rede, verifique o estado do cabo ou do enlace Wi-Fi, o status da porta do switch, a associação de VLAN e se o endereço e a máscara pertencem à mesma sub-rede antes de culpar a aplicação do servidor.

| Camada | Protocolo ou item típico | Endereço usado | Exemplo de dispositivo |
| --- | --- | --- | --- |
| Aplicação | HTTP, DNS, DHCP | Nome do serviço e porta | Processo de servidor web |
| Transporte | TCP, UDP | Número da porta | Pilha do sistema operacional |
| Rede | IPv4, IPv6, ICMP | Endereço IP | Roteador |
| Enlace de Dados | Ethernet, Wi-Fi | Endereço MAC | Switch |
| Física | Cobre, fibra, rádio | Sinal no meio físico | Cabo ou ponto de acesso |

### Análise guiada de chamado: siga a decisão sobre o destino na ordem

O notebook consegue abrir uma pasta compartilhada em um servidor local, portanto sua interface de rede não está simplesmente desconectada. Essa observação não comprova que o caminho até a internet funciona, pois um destino local e um portal de fornecedor podem usar endereços de destino e próximos saltos diferentes. Registre o endereço e a máscara do notebook e determine se o nome do portal do fornecedor é resolvido para um endereço. Verifique o gateway padrão e confirme que o notebook consegue alcançá-lo. Se o gateway estiver acessível, mas o endereço remoto não, pergunte se a rota além da rede local está disponível e se a falha também ocorre pelo endereço IP, além do nome. Relacione cada teste à camada que ele mede: repetir uma tentativa no aplicativo não corrige uma máscara incorreta, e um ping bem-sucedido ao gateway não comprova que o aplicativo remoto está funcionando. Um chamado claro registra o endereço de origem, o destino, o teste, o resultado e o horário. Essas evidências ajudam a definir o próximo responsável sem alterar a configuração antes da hora. Assim, o técnico pode distinguir um problema de endereçamento local, uma falha no caminho roteado e uma falha específica do aplicativo, em vez de reinstalar um navegador com base em um único sintoma.

:::predict O notebook abre a pasta compartilhada do escritório, mas não o portal do fornecedor. Ele tem um IP válido, mas o chamado não informa a máscara, o gateway nem o teste do gateway. O que o técnico deve coletar em seguida?
Registre toda a configuração de endereço, confirme se o gateway padrão está acessível e compare a resolução de nomes com um teste usando o IP remoto. Esses resultados distinguem falhas de endereçamento local e de próximo salto de problemas de DNS ou do aplicativo. O fato de a pasta compartilhada funcionar, por si só, não comprova o acesso à internet.
:::

:::warning Armadilhas comuns
- Chamar um quadro de pacote na camada de enlace, ou de segmento na camada de rede, o que faz perder pontos no exame.
- Presumir que o endereço MAC de destino permanece inalterado ao atravessar um roteador. Ele é reconstruído a cada salto.
- Confundir números de porta com endereços IP quando uma questão descreve duas abas usando um mesmo servidor.
- Tratar o modelo OSI como caixas fisicamente separadas por camada em um sistema operacional real.
- Culpar a camada de aplicação quando o ping para o próprio gateway já falha.
:::

:::exam-lens Foco no exame
- Indique as camadas do TCP/IP e mapeie cada camada do OSI para sua equivalente no TCP/IP.
- Nomeie a unidade de dados em cada camada: dados, segmento ou datagrama, pacote, quadro, bit.
- Associe endereços MAC a Enlace de Dados, endereços IP a Rede e portas a Transporte.
- Explique por que o IP de origem permanece constante entre roteadores enquanto os endereços MAC mudam por salto.
- Use a alcançabilidade do gateway para separar problemas de enlace de problemas de roteamento.
:::

## Resumo

- O TCP/IP tem quatro camadas: Aplicação, Transporte, Internet e Acesso à Rede.
- Dados do TCP viram segmentos, o IP transporta pacotes e a Ethernet transporta quadros.
- Um switch encaminha por endereço MAC, um roteador encaminha por endereço IP e um número de porta identifica um serviço em um host.
- Um pacote remoto é enquadrado para o endereço MAC do gateway no primeiro enlace.
- Cada roteador reconstrói o quadro enquanto mantém intacto o destino do pacote IP.
