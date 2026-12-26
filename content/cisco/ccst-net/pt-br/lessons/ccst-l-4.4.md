---
id: ccst-l-4.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.4
lang: pt-br
title: Conceitos básicos de roteamento
summary: Explique gateways padrão, entrega local versus remota e switches de camada 2 versus camada 3 no roteamento básico.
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
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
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
Um atendente muda um notebook do térreo para uma mesa no primeiro andar. O cabo é mais longo, o ponto de parede é novo e o atendente telefona dizendo que a internet ainda funciona, mas o servidor de arquivos da equipe não. O servidor de arquivos fica na sub-rede do térreo. A nova mesa fica em uma sub-rede do primeiro andar cujo gateway é um switch de camada 3 para um setor legado. Metade da história é endereçamento. A outra metade é camada do dispositivo. O roteamento decide entre redes. A comutação decide dentro de uma. O exame cobra essa frase em muitos disfarces.
:::

## O que você precisa saber

### Entrega local não precisa de roteador

Um host compara o endereço IP de destino com seu próprio endereço e máscara. Se o destino cair dentro da rede local, o host resolve o endereço MAC de destino diretamente com ARP no IPv4 ou Neighbor Discovery no IPv6 e envia quadros direto para o par. Switches encaminham esses quadros dentro do domínio de broadcast. Nenhum gateway padrão participa. Servidores de arquivos, impressoras e access points na mesma sub-rede, portanto, continuam funcionando durante quedas de roteador, um fato útil de isolamento durante incidentes.

Se o destino cair fora da rede local, o host envia os pacotes para seu gateway padrão. O quadro do primeiro salto vai para o endereço MAC do gateway. O gateway lê o endereço IP de destino, consulta sua tabela de roteamento e encaminha o pacote em direção ao próximo salto. Cada roteador repete a decisão e reconstrói o cabeçalho da camada de enlace. O roteador final entrega o pacote na LAN de destino para o endereço MAC de destino ou gateway daquela LAN. Local versus remoto é uma comparação de máscara por pacote, não uma propriedade do dispositivo.

Erros de configuração de gateway padrão se apresentam exatamente como a lógica do cenário prevê. Um endereço de gateway errado envia tráfego remoto para um host ou espaço vazio que não sabe rotear. Um gateway ausente deixa o tráfego local funcionando enquanto tudo que é remoto falha. Um endereço de gateway dentro de uma sub-rede diferente da máscara do host viola o projeto básico mesmo quando alguns sistemas operacionais o aceitam. A prova no chamado é simples: faça ping no gateway, depois ping em um host remoto pelo endereço e depois teste o serviço nomeado.

### Tabelas de roteamento e decisões de próximo salto

Uma tabela de roteamento lista redes de destino, comprimentos de prefixo ou máscaras, endereços de próximo salto, interfaces de saída e valores de preferência chamados métricas ou distância administrativa dependendo da linguagem do fabricante. Rotas conectadas descrevem sub-redes ligadas diretamente. Rotas estáticas são digitadas por administradores para caminhos conhecidos. Protocolos dinâmicos aprendem rotas com vizinhos. A rota padrão `0.0.0.0/0` casa com qualquer destino não atendido por um prefixo mais longo. A correspondência pelo prefixo mais longo (longest prefix match) é a regra dominante: a rota mais específica vence independentemente da ordem em uma tabela impressa.

Roteadores encaminham entre domínios de broadcast e entre escopos de endereço da camada de rede. Eles decrementam o campo time to live do IPv4. Em zero, o pacote é descartado e uma mensagem ICMP time exceeded pode retornar, comportamento que o traceroute explora. O IPv6 usa hop limit com propósito paralelo. Roteadores também participam de NAT nas bordas e listas de controle de acesso que filtram tráfego roteado. Um dispositivo de camada 3, portanto, muda tanto o caminho quanto às vezes o tratamento do pacote, diferentemente de um switch puro.

A assimetria merece respeito. O tráfego de retorno precisa de uma rota de volta. Regras de firewall em sentido único, estado de NAT e caminhos assimétricos de provedores quebram a simetria da conversa mesmo quando pings de saída parecem partir corretamente. Chamados que registram apenas testes de saída deixam passar falhas no caminho de retorno. Teste ambos os sentidos com dispositivos finais nomeados e registre onde as respostas param. Traceroute de cada lado, coletado com orientação do engenheiro, transforma a assimetria de boato em coordenadas.

### Switches de camada 2 versus camada 3

Um switch de camada 2 encaminha quadros por endereço MAC dentro de um ou mais domínios de broadcast de VLAN. Ele aprende endereços MAC de origem por porta, inunda quadros unicast desconhecidos e de broadcast dentro da VLAN e filtra destinos conhecidos. Ele não mantém tabela de roteamento IP para sub-redes comuns de hosts, embora possa possuir um endereço de gerenciamento para administração. Esse endereço de gerenciamento serve para alcançar o switch, não para rotear tráfego de hosts. Confundir endereçamento de gerenciamento com serviço de gateway é um erro júnior recorrente.

Um switch de camada 3 roteia pacotes entre VLANs em hardware na velocidade do cabo em projetos modernos. Interfaces roteadas transportam sub-redes IP diretamente. Interfaces virtuais comutadas (SVIs) dão a cada VLAN um endereço de gateway no switch. Rotas estáticas conectam o switch a roteadores de núcleo ou firewalls. Portas de acesso continuam comutando quadros dentro de uma VLAN. Um único chassi, portanto, executa ambos os papéis em tipos diferentes de interface. Questões de exame perguntam qual dispositivo roteia entre VLANs. A resposta é o switch de camada 3 ou roteador que atende aos gateways dessas VLANs.

A escolha acompanha escala e política. Locais pequenos roteiam em um roteador ou firewall na borda e comutam tudo localmente na camada 2. Projetos de campus roteiam entre VLANs de prédios em switches de camada 3 na distribuição e mantêm switches de borda na camada 2. Projetos em nuvem colocam o roteamento em appliances virtuais e malhas de provedores. A regra de nível inicial permanece portátil: quadros dentro de um domínio de broadcast precisam de comutação, pacotes entre sub-redes precisam de roteamento e o endereço de gateway nomeia o dispositivo que executa o segundo trabalho.

## Como funciona na prática

Comprove a entrega local versus remota a partir de um PC Windows. Faça ping em uma impressora da mesma sub-rede, no gateway e em um servidor de escritório remoto pelo endereço.

```
Testes de entrega no Windows
ipconfig
ping 192.168.20.50
ping 192.168.20.1
ping 10.30.5.25
tracert 10.30.5.25
```

Uma resposta da impressora comprova entrega local sem roteador. Uma resposta do gateway comprova prontidão de roteamento do primeiro salto. Uma resposta de `10.30.5.25` comprova o caminho roteado completo e a rota de retorno. `tracert` mostra cada salto de roteamento por endereço, confirmando onde o pacote cruza redes. Se a impressora responde e o gateway não, cabeamento, VLAN ou endereçamento do gateway é o responsável pela falha. Se o gateway responde e o servidor remoto não, tabelas de roteamento, firewalls, túneis ou a LAN distante assumem as próximas verificações.

| Ponto de decisão | Comportamento do host | Dispositivo envolvido | Significado da falha |
| --- | --- | --- | --- |
| Destino na sub-rede local | Resolve MAC do par diretamente | Apenas switches | Falha de enlace, VLAN ou par |
| Destino remoto | Quadro para o MAC do gateway | Roteador ou switch camada 3 gateway | Falha de gateway ou roteamento |
| Gateway responde, remoto silencioso | Pacote sai corretamente | Dispositivos do caminho além do primeiro salto | Rota, firewall, túnel ou LAN distante |
| Local funciona durante queda de roteador | Nenhum gateway no caminho | Nenhum para esse fluxo | Comportamento esperado, use como evidência |

:::predict Um notebook acessa a impressora 192.168.20.50 e o gateway 192.168.20.1, mas o servidor remoto 10.30.5.25 não responde. Qual função de rede deve ser investigada em seguida?
Há evidências de que a comutação local e o primeiro salto funcionam. Por isso, investigue com o engenheiro de rede o caminho roteado, as políticas e a rota de retorno.
:::

:::warning Armadilhas comuns
- Enviar tráfego da mesma sub-rede para o gateway em explicações.
- Tratar um endereço IP de gerenciamento de switch como gateway de hosts.
- Esquecer rotas de retorno quando testes de saída têm sucesso.
- Ler tabelas de roteamento de cima para baixo em vez de prefixo mais longo primeiro.
- Culpar o cabo da mesa movida quando apenas o endereçamento remoto mudou.
:::

:::exam-lens Foco no exame
- A comparação de máscara decide local versus remoto por pacote.
- O gateway padrão recebe quadros para destinos remotos.
- A correspondência pelo prefixo mais longo escolhe a rota.
- Switches de camada 2 encaminham quadros dentro de VLANs.
- Switches de camada 3 roteiam entre VLANs e sub-redes.
:::

## Resumo

- Sucesso local durante queda de roteador é ouro diagnóstico.
- Gateway errado ou ausente quebra apenas o tráfego remoto.
- Tabelas de roteamento armazenam rotas conectadas, estáticas e aprendidas.
- Caminhos de retorno devem ser testados explicitamente.
- Traceroute localiza falhas roteadas salto a salto.
