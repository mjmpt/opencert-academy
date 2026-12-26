---
id: ccst-l-1.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.3
lang: pt-br
title: Escopo de LAN, WAN, MAN, CAN, PAN e WLAN
summary: Distinga LAN, WAN, MAN, CAN, PAN e WLAN por geografia e propriedade e associe topologias físicas e lógicas comuns.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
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
Uma pequena varejista tem um caixa, um PC administrativo e um terminal de cartão em uma loja. Ela também tem uma segunda loja do outro lado da cidade na mesma rede do provedor e um servidor de depósito que a equipe acessa por meio de uma VPN. Um novato chama tudo de rede e pergunta por que o terminal de cartão funciona durante uma queda da internet enquanto o servidor do depósito não funciona. O escopo explica a diferença. O tráfego local dentro da loja permanece nos equipamentos locais. O tráfego remoto atravessa caminhos de provedor ou VPN. O exame espera termos precisos de escopo: PAN na mesa, LAN dentro de um prédio, CAN em um campus, MAN em uma cidade, WAN em áreas amplas e WLAN para cobertura local sem fio.
:::

## O que você precisa saber

### Palavras de escopo por geografia e controle

Uma rede pessoal, ou PAN, cobre alguns metros ao redor de uma pessoa, tipicamente enlaces Bluetooth entre telefone, fone, relógio e notebook. Uma rede local, ou LAN, cobre um prédio ou um site contíguo sob uma única administração. Uma rede de campus, ou CAN, interliga vários prédios de uma mesma organização, como um campus universitário com fibra própria entre os prédios. Uma rede metropolitana, ou MAN, abrange uma cidade, frequentemente construída por um provedor como serviço para vários clientes. Uma rede de longa distância, ou WAN, abrange regiões ou países e comumente usa circuitos de provedor, a internet ou túneis VPN sobre eles.

Escopo diz respeito a alcance e administração, não a uma única tecnologia. Uma LAN pode ser cabeada, sem fio ou ambas. Uma LAN residencial usa as mesmas ideias de encaminhamento que uma LAN corporativa. Um enlace WAN pode ser fibra alugada, internet banda larga, dados celulares ou um caminho por satélite. A propriedade importa para a solução de problemas. Dentro de uma LAN, a organização é dona dos switches, do cabeamento e do endereçamento. Em uma WAN, o provedor é dono de partes do caminho, portanto evidências devem ser coletadas nos pontos de entrega e os chamados devem nomear o circuito ou serviço.

WLAN significa LAN sem fio. É uma LAN cuja camada de acesso usa rádio, normalmente Wi-Fi IEEE 802.11. A palavra WLAN não significa área ampla, apesar de conter a letra W. Uma WLAN dentro de uma loja continua sendo uma LAN. Dados móveis celulares são um serviço de WAN sem fio de uma operadora. PAN Bluetooth, WLAN Wi-Fi, LAN Ethernet cabeada e WAN de provedor são quatro escopos diferentes que podem aparecer todos em um único notebook ao mesmo tempo.

### Topologia física versus topologia lógica

Topologia física descreve como dispositivos e cabos estão realmente dispostos. Topologia lógica descreve como os quadros fluem. Uma topologia física em estrela conecta cada dispositivo a um switch central, o que é o padrão normal em escritórios e residências. Uma topologia em barramento historicamente usava um único cabo compartilhado com terminadores. Um anel passa dados ao redor de um laço. Uma malha conecta muitos dispositivos com múltiplos caminhos. Topologia física e lógica podem diferir: dispositivos cabeados em estrela até um switch ainda compartilham um domínio de broadcast, portanto logicamente a Ethernet inicial se comportava como meio compartilhado mesmo quando o cabeamento parecia uma estrela.

Enlaces ponto a ponto transportam tráfego entre exatamente dois endpoints, como dois roteadores unidos por um circuito alugado ou dois prédios unidos por um par de fibras. Projetos multiponto compartilham um meio entre muitas estações. A Ethernet comutada moderna é multiponto na escala da LAN com um switch arbitrando quadros, enquanto cada enlace de acesso é logicamente ponto a ponto entre host e switch. Opções de exame costumam testar essa distinção com desenhos. Conte os cabos para o formato físico. Acompanhe o caminho do quadro para o comportamento lógico.

A escolha de topologia equilibra custo, resiliência e simplicidade. O cabeamento em estrela é barato para expandir e um ponto com defeito raramente prejudica outros pontos. Projetos em anel e malha adicionam redundância de caminho com custo e complexidade maiores. Encadeamentos em série (daisy chains) de switches pequenos são comuns embaixo de mesas, mas criam pontos únicos de falha nos quais um switch desconectado isola tudo o que está abaixo dele. Em um chamado, um diagrama que mostra switches de mesa encadeados explica quedas intermitentes de fileiras inteiras melhor do que qualquer configuração de host isolado.

### Dispositivos e fronteiras em cada escopo

Dentro de uma LAN, switches de camada 2 encaminham quadros por endereço MAC e dispositivos de camada 3 roteiam entre sub-redes. Pontos de acesso fazem a ponte entre clientes Wi-Fi e a LAN cabeada. Dentro de uma CAN, switches de prédios conectam-se por enlaces de backbone e o roteamento decide entre sub-redes do campus. Dentro de uma MAN ou WAN, roteadores do provedor e roteadores de borda do cliente se encontram em um ponto de demarcação. O cliente controla os equipamentos do lado próximo. O provedor controla o serviço além do ponto de entrega. Conhecer a fronteira indica ao técnico o que pode ser verificado localmente e o que deve ser escalado com detalhes do circuito.

O endereçamento segue o escopo. Uma LAN usa intervalos de endereços privados entregues pelo DHCP local. Cada site em uma WAN precisa de um plano de roteamento para que suas sub-redes sejam alcançáveis e não sobrepostas. Duas filiais que usam 192.168.1.0/24 não conseguem rotear entre si apenas por IP sem artifícios de NAT. Projetos de VPN portanto atribuem sub-redes distintas por site. A dor de cabeça de renumeração durante fusões geralmente vem de intervalos privados sobrepostos escolhidos de forma independente em cada site.

Serviços em nuvem misturam a geografia sem remover o escopo. Um notebook na LAN de uma loja alcança uma aplicação em nuvem através de um caminho de WAN ou internet. Do assento do usuário parece local. Do assento da rede ele atravessa o gateway padrão, um firewall, NAT e um caminho de provedor. Palavras de escopo mantêm o diagnóstico honesto: declare qual escopo cada teste cobriu, como pareamento PAN, associação WLAN, comutação LAN ou roteamento WAN.

## How it works in practice

Desenhe o caminho da varejista em texto abaixo. O caixa alcança o terminal de cartão local na LAN da loja. O PC administrativo alcança o servidor do depósito através da VPN pela internet.

```
LAN da loja
Caixa 192.168.20.11
Terminal de cartão 192.168.20.12
PC do escritório 192.168.20.20 /24
Gateway padrão 192.168.20.1

Através da WAN
Servidor do armazém 10.30.0.25 dentro da VPN
Sub-rede remota 10.30.0.0/24
Par do túnel na borda do provedor
```

O caixa e o terminal de cartão compartilham um domínio de broadcast, portanto quadros locais não precisam de roteador. O servidor do depósito fica em uma sub-rede diferente atrás de um roteador e túnel, então o PC envia pacotes ao seu gateway padrão. Se o terminal de cartão falhar enquanto o switch da LAN da loja mostra luzes de link, teste o ponto de rede local e a porta do switch. Se apenas o servidor do depósito falhar, teste o gateway, o túnel, as regras de firewall e o caminho do provedor. Rótulos de escopo transformam uma reclamação vaga de rede em verificações separadas de LAN e WAN com responsáveis diferentes.

| Escopo | Alcance usual | Meio típico | Controle |
| --- | --- | --- | --- |
| PAN | Metros ao redor de uma pessoa | Rádio Bluetooth | Dispositivos pessoais |
| LAN | Um prédio ou site | Ethernet, Wi-Fi | Dono do site |
| CAN | Vários prédios próximos | Backbone de fibra | Uma organização |
| MAN | Área da cidade | Serviço de fibra do provedor | Provedor e cliente |
| WAN | Região, país, globo | Circuitos alugados, internet, VPN | Provedor e cliente |

### Análise guiada de chamado: identifique o escopo da rede antes de rastrear o caminho

O fato de o terminal de pagamento continuar funcionando durante uma interrupção da internet é compatível com um caminho local que não depende da conexão remota com o depósito. Os dispositivos da recepção e os equipamentos locais fazem parte da LAN da loja; a cobertura sem fio, quando usada, é WLAN. A segunda loja, do outro lado da cidade, pode se conectar por um caminho metropolitano gerenciado pelo provedor, enquanto o depósito acessado por VPN faz parte de uma conexão lógica de longa distância. Esses termos descrevem o escopo, mas não comprovam, por si só, a rota física. Desenhe os dispositivos e enlaces físicos separadamente do túnel lógico e da rede do provedor. Em seguida, registre qual serviço é local à loja e qual depende do provedor ou da VPN. Se a autorização do terminal também for concluída durante a interrupção, registre se ele usou um modo de transação local ou outro caminho, em vez de presumir que isso ocorreu. Uma explicação útil ao usuário informa qual limite falhou e qual continua disponível. Ela evita afirmar que todos os dispositivos estão na mesma rede só porque pertencem à mesma organização. Os rótulos de escopo ajudam a escolher a equipe adequada e a identificar onde deve começar o próximo teste.

:::predict O terminal de pagamento continua funcionando durante uma interrupção da internet, mas um servidor do depósito, acessado por VPN, fica indisponível. Que distinção o técnico deve explicar?
O terminal pode usar um caminho local da loja, enquanto o acesso ao depósito depende de um caminho remoto por VPN ou provedor. Identifique separadamente a LAN e a conexão lógica de longa distância e documente a topologia física à parte da sobreposição da VPN antes de atribuir o limite da falha.
:::

:::warning Armadilhas comuns
- Chamar todo serviço sem fio de WLAN, incluindo dados móveis de WAN celular.
- Ouvir a palavra estrela e responder barramento lógico sem verificar o comportamento do switch.
- Usar sub-redes sobrepostas em dois sites e depois culpar o túnel VPN.
- Escalar para o provedor uma falha em um ponto de rede local antes do ponto de entrega.
- Tratar uma aplicação em nuvem como local na LAN porque o ícone fica na área de trabalho.
:::

:::exam-lens Foco no exame
- PAN é alcance pessoal, LAN é um site, CAN é um campus, MAN é área metropolitana e WAN é área ampla.
- WLAN é uma LAN sem fio, limitada à cobertura local.
- Topologia física conta o cabeamento, topologia lógica acompanha o fluxo de quadros.
- Ethernet cabeada em estrela por meio de um switch é o padrão comum de LAN moderna.
- Planos de sub-rede devem permanecer únicos por site para roteamento WAN.
:::

## Resumo

- Geografia, propriedade e plano de endereçamento definem o escopo.
- Um notebook pode usar caminhos PAN, WLAN, LAN e WAN ao mesmo tempo.
- Alcançabilidade até o gateway testa a LAN. Alcançabilidade além dele testa roteamento e serviços WAN.
- Enlaces ponto a ponto unem dois endpoints, enquanto LANs comutadas compartilham um domínio de broadcast.
