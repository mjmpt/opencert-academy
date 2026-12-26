---
id: ccst-l-1.5b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.5
lang: pt-br
title: 'Serviços de nomes e endereços em profundidade: DNS e DHCP'
summary: Aprofunde o entendimento de DNS e DHCP, incluindo caches, tipos de registros, troca DORA, concessões, relay e assinaturas de falha.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc1035.txt
  title: Domain Names Implementation and Specification (RFC 1035)
  checked: 2026-12-09
  expect:
  - Domain Name System
  - resource records
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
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
Um notebook de filial inicializa toda manhã em um pequeno desastre. O endereço parece certo, o e-mail falha por nome e uma impressora antiga mantém um nome de rede desaparecido em um atalho. Três dias de chamados apontam para três culpados diferentes até que alguém alinha as evidências: o notebook renovou sua concessão (lease) a partir de um relay, o cache do resolvedor manteve uma resposta obsoleta e o registro da impressora apontava para um endereço desativado. Serviços de nomes e endereços falham silenciosamente e discutem por meio de caches. Profundidade em DNS e DHCP transforma essas discussões em vereditos de cinco minutos com nslookup e visualizações de concessões.
:::

## O que você precisa saber

### Troca DHCP, concessões e comportamento de relay

O DHCP começa com um Discover em broadcast enviado por um cliente sem concessão válida. Servidores respondem com mensagens Offer carregando um endereço proposto e parâmetros. O cliente transmite um Request em broadcast selecionando uma oferta e anunciando sua reivindicação. O servidor escolhido confirma com uma concessão contendo endereço, máscara, opções de gateway, servidores DNS, tempo de concessão e identidade do servidor. As iniciais DORA resumem essa dança. Requisições de renovação normalmente ocorrem em unicast na metade do tempo de vida da concessão, com rebinding em broadcast mais tarde caso a renovação falhe. O vencimento faz o cliente retornar ao comportamento de Discover e a possível fallback para 169.254 em sistemas Windows IPv4.

Agentes de relay resolvem a fronteira de broadcast. Uma interface de roteador ou switch voltada aos clientes pode encaminhar broadcasts DHCP em unicast para um servidor configurado, carimbando dados de identidade de circuito que ajudam o servidor a atribuir o escopo correto. Sem um relay, um servidor DHCP central não consegue ouvir broadcasts de clientes de outras sub-redes, e essas sub-redes ficam sem endereços apesar de um servidor saudável. Opções de escopo diferem por sub-rede, portanto o posicionamento de relay e o projeto de escopo caminham juntos. Reservas vinculam a identidade de hardware de um cliente a um endereço ofertado fixo para impressoras, servidores e interfaces de gerenciamento que precisam de nomes estáveis.

Evidências de concessão separam falhas de atribuição de falhas de serviço. ipconfig /all no Windows mostra o estado habilitado do DHCP, o endereço do servidor e os horários de obtenção e expiração da concessão. Visualizações do dhclient ou systemd network no Linux expõem concessões semelhantes. A detecção de endereço duplicado após a alocação protege contra conflitos, e logs de conflito explicam endereços recolhidos minutos depois da atribuição. O esgotamento da capacidade do servidor se apresenta como clientes novos falhando enquanto renovações têm sucesso, uma assinatura que revisões de dimensionamento de pool confirmam nas estatísticas do servidor.

### Registros DNS, caches e caminhos de resolvedor

Zonas DNS mantêm registros sob nomes. Registros A mapeiam nomes para endereços IPv4. Registros AAAA mapeiam nomes para endereços IPv6. Registros CNAME criam apelidos de nomes para nomes canônicos e não devem coexistir com outros dados no mesmo nó. Registros MX direcionam servidores de troca de e-mail com valores de preferência. Registros PTR dão suporte ao mapeamento reverso de endereços de volta para nomes. Registros SRV anunciam serviços com portas para sistemas de diretório e colaboração. Registros TXT carregam texto de política e verificação. Tarefas de suporte geralmente exigem fluência em A, AAAA, CNAME, MX e PTR, além do reconhecimento de SRV e TXT em cenários de descoberta de serviços.

Caches existem em resolvedores stub, sistemas operacionais, navegadores e servidores recursivos. Cada resposta em cache carrega um tempo de vida (TTL) escolhido pela zona autoritativa. Respostas negativas para nomes inexistentes ficam em cache brevemente de acordo com a política da zona. Sucesso obsoleto e falha obsoleta, portanto, se corrigem seguindo cronogramas de TTL que usuários frustrados percebem como aleatoriedade. Limpar um cache local é um diagnóstico que comprova o envolvimento do cache quando a consulta seguinte muda. Correções permanentes moram nos dados autoritativos, nas escolhas de TTL e na configuração do resolvedor.

A seleção do resolvedor molda toda consulta. O DHCP pode entregar resolvedores organizacionais, proxies de roteador ou resolvedores públicos, dependendo do projeto. Listas de busca de sufixo de domínio expandem nomes curtos antes da consulta. Arquivos hosts substituem todo o DNS para os nomes listados em cada plataforma. Transportes DNS criptografados mudam quem pode observar consultas e qual resolvedor responde, com políticas corporativas controlando as escolhas em frotas gerenciadas. O nslookup contra um servidor nomeado ignora o cache local e a lógica de sufixo, razão pela qual sua linha de cabeçalho do servidor importa mais do que a resposta sozinha durante incidentes.

### Assinaturas de falha que separam os dois serviços

Assinaturas de falha de DHCP incluem endereços de fallback 169.254, conflitos de endereço duplicado, endereços corretos com gateways errados vindos de servidores não autorizados (rogue) e concessões do escopo errado após movimentações. Um servidor DHCP não autorizado em uma LAN disputa com o servidor legítimo e vence às vezes, explicando gateways errados intermitentes que não seguem padrão algum. Recursos de switch como DHCP snooping combatem servidores não autorizados em redes gerenciadas. Esgotamento de escopo e configuração incorreta de relay continuam sendo as causas constantes em projetos documentados.

Assinaturas de falha de DNS incluem sucesso por endereço com falha por nome, respostas de endereço erradas vindas de caches obsoletos ou edições no arquivo hosts, atrasos lentos de resolução que desaparecem para alvos por IP e falhas de um único nome que sobrevivem a trocas de resolvedor. Respostas IPv6 AAAA podem quebrar clientes dual stack quando caminhos IPv6 estão incompletos, gerando atrasos enquanto o IPv4 teria sucesso instantâneo. Testar ambas as famílias por nome evita declarar o DNS saudável a partir de uma resposta apenas IPv4 durante incidentes IPv6.

A ordem combinada de evidências é fixa. Leia primeiro a concessão para saber o endereço, o gateway e os resolvedores configurados. Faça ping no gateway por endereço para comprovar o caminho local. Faça ping no destino por endereço para comprovar o caminho roteado. Consulte o nome do destino com nslookup tanto contra o resolvedor configurado quanto contra um resolvedor sabidamente bom. Compare as respostas e os tipos de registro. Cada resultado inocenta um serviço e incrimina o outro com evidências sobre as quais um fabricante ou engenheiro sênior pode agir sem repetir a visita.

## Como funciona na prática

Execute a ordem combinada de evidências em um notebook Windows onde o e-mail por nome falha enquanto os testes por endereço passam.

```
Ordem das evidências no Windows
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 203.0.113.25
nslookup mail.example-office.test
nslookup mail.example-office.test 192.168.20.53
ipconfig /displaydns
```

A saída da concessão nomeia o resolvedor configurado. As respostas de endereço do gateway e do destino liberam a validade da atribuição DHCP e a alcançabilidade roteada. O nslookup padrão expõe o cabeçalho do servidor que respondeu para comparação com uma consulta direta ao resolvedor conhecido. A visualização do displaydns mostra respostas em cache e valores de TTL restantes. Respostas divergentes entre caminhos incriminam cache ou seleção de resolvedor. Respostas erradas idênticas em um servidor sabidamente bom incriminam dados da zona autoritativa. O DHCP é inocentado ou incriminado pelos campos da concessão antes de a teoria de DNS começar.

| Assinatura | Serviço provável | Teste decisivo | Direção da correção permanente |
| --- | --- | --- | --- |
| Endereço 169.254 | DHCP | Visualização da concessão não mostra atribuição | Servidor, relay, escopo, caminho de cabo |
| Gateway errado intermitentemente | DHCP não autorizado ou erro de escopo | Revisão da identidade do servidor da concessão | Remover servidor não autorizado, corrigir escopos e relays |
| Ping por IP funciona, por nome falha | DNS | nslookup versus ping por endereço | Dados do resolvedor ou correção de cache |
| Nome resolve incorretamente | Cache DNS ou arquivo hosts | Comparação com consulta direta ao servidor | Dados autoritativos, limpar cache como prova |
| Nomes lentos, endereços rápidos | Família DNS ou caminho | Consultas A e AAAA | Caminho do resolvedor e completude IPv6 |

### Análise guiada de chamado: diferencie uma concessão de um registro de nome

O endereço do notebook parece correto, mas isso apenas confirma a configuração que ele possui no momento. Verifique a origem da concessão e o horário da renovação para confirmar que o relay entregou uma oferta atual para a sub-rede correta. Em seguida, consulte o resolvedor configurado para obter a resposta do serviço de e-mail e compare-a com o registro atual esperado. Um cache local desatualizado pode manter um resultado antigo mesmo depois da alteração de um registro autoritativo. Portanto, anote se uma nova consulta feita de outro cliente ou resolvedor retorna um resultado diferente. O atalho da impressora é um problema separado de registro: se o nome aponta para um endereço desativado, limpar o cache do notebook não atualiza o registro nem corrige o endereço da impressora. Combine a correção com quem administra a zona e depois confirme a resposta do resolvedor da filial, após o tempo de vida do cache pertinente. Mantenha as evidências de DHCP e DNS em campos separados do chamado, pois uma renovação bem-sucedida não comprova a resolução de nomes, e uma resposta DNS correta não comprova que o host tem uma concessão válida. Assim, evitam-se reinicializações repetidas que apagam evidências sem corrigir a origem do problema.

:::predict O notebook da filial renovou a concessão por meio de um relay, o e-mail falha quando acessado pelo nome e o atalho da impressora é resolvido para um endereço desativado. O que deve ser verificado de forma independente?
Verifique a origem, a sub-rede e o estado de renovação da concessão do notebook. Depois, inspecione separadamente a resposta do e-mail no resolvedor e o registro da impressora. Compare os resultados antigos em cache com uma nova consulta e confirme a propagação do registro corrigido. Uma concessão DHCP válida não corrige os dados de DNS.
:::

:::warning Armadilhas comuns
- Culpar geradores de DNS quando o cliente nunca recebeu uma concessão.
- Limpar caches repetidamente como cura permanente para dados autoritativos errados.
- Ignorar servidores DHCP não autorizados por trás de gateways errados intermitentes.
- Testar apenas nomes IPv4 durante atrasos em ambiente dual stack.
- Deixar impressoras trocarem de endereço toda noite em vez de reservar concessões.
:::

:::exam-lens Foco no exame
- DORA resume Discover, Offer, Request, Acknowledgement.
- Relays transportam broadcasts DHCP através de fronteiras roteadas.
- Reservas estabilizam endereços de infraestrutura.
- Caches transformam respostas DNS em evidências cronometradas por TTL.
- nslookup contra um servidor nomeado separa cache de autoridade.
:::

## Resumo

- Evidências de concessão vêm antes de evidências de nome na ordem de investigação.
- Fontes de atribuição não autorizadas explicam falhas intermitentes de gateway.
- Famílias de registros importam em incidentes dual stack.
- Consultas diretas comprovam falhas de resolvedor ou de zona.
- Reservas eliminam confusão de renumeração para dispositivos fixos.
