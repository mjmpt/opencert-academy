---
id: ccst-l-5.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: pt-br
title: Comandos de diagnóstico e interpretação de resultados
summary: Executar ping, ipconfig ou ip, tracert ou traceroute e nslookup e interpretar resultados, incluindo a influência de firewalls no ICMP.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
  title: tracert (Windows Commands)
  checked: 2026-12-09
  expect:
  - tracert
  - Internet Control Message Protocol (ICMP) Echo Request
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
Um chamado diz que a intranet caiu em um escritório. O navegador mostra um erro de nome, um colega insiste que o servidor respondeu ao ping ontem e ninguém anotou qual endereço foi testado. Quatro pequenos comandos encerram a confusão em minutos quando executados em sequência. O ipconfig ou o ip revela o endereçamento local. O ping testa a alcançabilidade por eco em anéis crescentes. O tracert revela os saltos roteados. O nslookup consulta o DNS diretamente. A política de firewall está por trás de cada silêncio, porque o eco ICMP pode ser filtrado enquanto serviços reais passam. A disciplina de interpretação decide se o resultado de um comando informa ou engana.
:::

## O que você precisa saber

### Comandos de endereço primeiro: ipconfig e ip

No Windows, o ipconfig sem parâmetros mostra endereços IPv4 e IPv6, máscaras de sub-rede e gateways padrão por adaptador. O ipconfig /all acrescenta estado de DHCP, aquisição e expiração de concessão, servidores DNS, endereço MAC e detalhes de sufixo específico da conexão. No Linux, ip address show lista interfaces com estado de enlace, endereços, comprimentos de prefixo e flags. O comando ip route show revela rotas conectadas e a rota padrão com seu gateway e métrica. As visões do Terminal do macOS com route e ifconfig espelham os mesmos fatos. A evidência de endereço deve preceder a teoria de alcançabilidade porque a maioria dos anéis da sequência de testes depende dela.

Leia com atenção a linguagem de estado do enlace. Um estado interface down ou dormant invalida todo teste superior naquele adaptador. Uma flag de portadora DOWN no Linux indica falha de cabo ou de associação de rádio. O texto media disconnected no Windows carrega o mesmo significado. Um endereço 169.254 comprova associação sem sucesso de DHCP. Avisos de endereço duplicado nos logs de eventos explicam endereços que desaparecem sob regras de conflito. Corrija os fatos do adaptador local antes de encaminhar a falha para servidores ou provedores.

Múltiplos adaptadores multiplicam armadilhas. Um notebook com Wi-Fi, Ethernet, Ethernet de dock e adaptadores virtuais de VPN mantém vários endereços e possivelmente várias rotas padrão com métricas. O tráfego segue a rota de melhor métrica, que pode passar pela VPN inesperadamente. Registrar dados por adaptador e rotas ativas evita discutir com base na saída da interface errada. A sessão de comandos pertence ao chamado na íntegra quando a falha for sutil.

### Comandos de eco e caminho: ping e tracert

O ping envia requisições de eco ICMP e relata respostas, tempo em milissegundos, valores de time to live e estatísticas de perda. O ping do Windows usa como padrão quatro ecos com carga útil de 32 bytes. O ping do Linux executa até ser interrompido, a menos que uma contagem limite o envio, e a forma com -c aparece em exemplos de chamados porque uma saída limitada pode ser colada de forma limpa. Teste em anéis: primeiro o gateway, depois um host na mesma sub-rede, em seguida um endereço remoto por número e por fim um host remoto por nome. Cada sucesso valida um escopo maior. Cada falha localiza a quebra no segmento entre o último sucesso e a primeira falha.

O tracert no Windows e o traceroute no Linux descobrem saltos roteados enviando sondagens com valores crescentes de time to live. Cada roteador que expira uma sondagem retorna uma mensagem ICMP time exceeded revelando seu endereço. Asteriscos significam que nenhuma resposta chegou dentro do tempo limite naquela rodada, o que pode refletir filtragem, limitação de taxa, caminhos de retorno assimétricos ou perda real. O último salto que respondeu antes do silêncio marca o ponto aproximado da quebra. As rotas podem diferir por direção, portanto um traceroute a partir da outra ponta muitas vezes conta a história mais clara. Núcleos de provedores MPLS podem ocultar saltos completamente.

A influência de firewalls assombra ambas as ferramentas. Muitos firewalls descartam ou limitam a taxa de mensagens de eco ICMP e time exceeded enquanto permitem serviços TCP. Um ping silencioso com uma página HTTPS funcionando geralmente indica filtragem de eco, e não morte da rede. Por outro lado, um ping perfeito com uma aplicação quebrada aponta para uma falha de porta, serviço, DNS, certificado ou autenticação acima da camada de eco. O ping comprova tratamento de ICMP mais alcançabilidade IP para aquele protocolo. Ele nunca comprova saúde da aplicação por si só.

### Consulta de nomes: nslookup e lógica do resolvedor

O nslookup consulta um servidor DNS diretamente e informa o servidor que respondeu além dos registros retornados. Ele ignora o comportamento do cache local do resolvedor, o que o torna decisivo quando caches mentem. Solicite registros A para IPv4, registros AAAA para IPv6, registros MX para roteamento de e-mail e consultas reversas estilo PTR disponíveis em cada implementação. Compare o servidor DNS usado por padrão pelo nslookup com o servidor configurado na saída de ipconfig /all. Uma resposta de resolvedor não autorizado ou desatualizado explica falhas no navegador enquanto consultas diretas ao servidor correto funcionam.

Os caches de resolvedor do sistema operacional adicionam uma segunda camada. No Windows, ipconfig /displaydns mostra respostas em cache com valores de time to live. Limpar o cache é um teste, nunca uma cura permanente, porque dados autoritativos errados retornam na próxima consulta. Arquivos hosts sobrescrevem o DNS em todas as plataformas e continuam sendo uma fonte clássica de falhas legadas e pegadinhas. Regras de sufixo de pesquisa podem reescrever nomes curtos em nomes totalmente qualificados inesperadamente. Cada camada é testada perguntando diretamente à camada seguinte.

Os tipos de registro direcionam os sintomas. Falha repetida de nome para um host enquanto outros nomes resolvem aponta para aquele registro ou seus dados de zona. Falha de todos os nomes aponta para configuração do resolvedor, alcançabilidade local do DNS ou caminho de rede até o resolvedor. Respostas de endereço erradas apontam para controles contra envenenamento de cache, edições no arquivo hosts ou erros nos dados do servidor. O chamado deve trazer colada a sessão exata do nslookup incluindo o cabeçalho do servidor. Análises futuras dependem de saber qual servidor respondeu.

## Como funciona na prática

Execute a sequência de anéis crescentes a partir de uma estação Windows em direção a um servidor de filial e, em seguida, repita a visão de endereço no Linux para comparação.

```
Sequência de verificações no Windows
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Sequência de endereços no Linux
ip address show
ping -c 4 192.168.20.1
```

Os anéis avançam para fora até que um limite falhe. A visão de endereço valida o endereçamento. As respostas do gateway e da mesma sub-rede validam a entrega local. O silêncio para o endereço remoto combinado com o tracert parando em um salto identificado localiza o roteamento. A falha de nome após o sucesso por endereço isola o DNS, confirmada pelo cabeçalho do servidor no nslookup. O eco filtrado por firewall continua sendo a explicação alternativa para o silêncio remoto, então o teste final é a conexão real do serviço por endereço ou nome no navegador. A ordem dos comandos transforma quatro ferramentas em uma única árvore de decisão.

| Comando | Camada ou serviço testado | Sucesso decisivo | Leitura errada clássica |
| --- | --- | --- | --- |
| ipconfig ou ip address | Atribuição de endereço | Endereço, máscara e gateway coerentes | 169.254 aceito como normal |
| ping gateway | Enlace local e primeiro salto | Respostas em milissegundos | Sucesso local lido como prova de internet |
| ping por endereço | Alcançabilidade IP | Respostas de ponta a ponta | Eco filtrado confundido com queda |
| tracert | Saltos do caminho roteado | Lista de saltos até o destino | Asteriscos lidos como um roteador morto |
| nslookup | Dados do servidor DNS | Resposta com cabeçalho do servidor | Cache presumido igual à verdade do servidor |

### Investigue uma falha de DNS em um escritório

Comece pela estação de trabalho exata, pelo adaptador afetado e pelo nome informado no chamado. Um comando de endereçamento pode mostrar se a estação tem endereço, prefixo, gateway padrão e servidor DNS na interface em uso. Se vários adaptadores estiverem ativos, registre cada um separadamente e verifique a seleção de rota. Um endereço correto em um adaptador de base de conexão que não está em uso não explica o tráfego que sai pelo Wi-Fi ou pela VPN. Corrigir um endereço com base na saída do adaptador errado pode criar uma segunda falha.

A resposta do gateway restringe o escopo do problema: o endereçamento local e uma parte do caminho local estão funcionando. Isso não mostra que o resolvedor está acessível ou retorna o registro correto. A resposta inesperada de `nslookup` é uma pista mais direta. Registre o cabeçalho do servidor e a resposta, compare o resolvedor configurado com um servidor aprovado e conhecido como correto, depois examine as respostas em cache e as substituições locais. Limpar o cache pode ser um teste controlado, mas não é uma correção duradoura se o resolvedor continuar retornando dados incorretos. Não edite arquivos hosts nem configurações de DNS antes de identificar a origem da divergência.

Depois de corrigir a resolução de nomes, teste o serviço real pelo nome e pela porta esperados. Um ping bem-sucedido não substitui uma conexão com o aplicativo, pois o tráfego de eco e o serviço usam protocolos e políticas diferentes. Se o endereço funcionar, mas o nome não, continue a investigação em DNS. Se o endereço correto for resolvido, mas o aplicativo continuar falhando, registre o resultado do serviço e encaminhe o chamado ao responsável pela próxima fronteira. Essa sequência fornece evidências concretas a cada equipe, em vez de uma alegação genérica de que a rede está fora do ar.

:::predict Um escritório informa que `files.example.test` não funciona no navegador. `ipconfig /all` mostra um endereço e um gateway, o gateway responde e `nslookup` consulta o resolvedor configurado, que retorna um endereço inesperado. O que o técnico deve verificar em seguida?
Compare a resposta do resolvedor configurado com a de um resolvedor autoritativo aprovado ou conhecido como correto. Registre o servidor que respondeu e o resultado exato, e verifique o cache de resolução do host e as substituições no arquivo hosts antes de alterar as configurações. A resposta do gateway comprova a conectividade IP local, não a correção dos dados DNS. Teste o serviço real somente depois de entender o resultado da resolução do nome.
:::

```oca-lab
{
  "id": "ccst-net-dns-diagnostic-sequence",
  "type": "branch",
  "title": "Resolva a falha de nome antes de testar o serviço",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A estação de trabalho do escritório alcança o gateway, mas `nslookup` para `files.example.test` retorna um endereço inesperado do resolvedor configurado. O que o técnico deve verificar antes de editar o host?",
      "choices": [
        {
          "label": "Limpe o cache e altere imediatamente o endereço na estação de trabalho.",
          "verdict": "avoid",
          "outcome": "A alteração pode ocultar o sintoma por pouco tempo e deixar ativa uma resposta incorreta do resolvedor.",
          "explain": "Limpar o cache é um teste controlado, não um diagnóstico. Confirme as evidências do resolvedor, do cache e do arquivo hosts antes de alterar o endereçamento ou as configurações de nomes."
        },
        {
          "label": "Compare o resolvedor configurado com uma resposta aprovada e conhecida como correta, e verifique o cache local ou as substituições no arquivo hosts.",
          "verdict": "best",
          "outcome": "O técnico consegue identificar se o resultado inesperado vem dos dados DNS ou de uma substituição local antes de alterar as configurações.",
          "explain": "Alcançar o gateway não comprova que o DNS está correto. Registre o servidor que respondeu e o resultado, depois compare o registro e as camadas locais de resolução antes de aplicar uma alteração.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Agora o nome é resolvido para o endereço aprovado, mas o navegador ainda não consegue abrir o site. Qual verificação melhor isola a camada que continua com problema?",
      "choices": [
        {
          "label": "Teste a conexão com o serviço real pelo nome e pela porta esperados, e registre o erro e o horário.",
          "verdict": "best",
          "outcome": "Depois de confirmar a resolução do nome, o técnico pode encaminhar um resultado referente à camada do serviço.",
          "explain": "Com o endereço aprovado resolvido, a próxima evidência deve testar o caminho do aplicativo, em vez de repetir a verificação de nome ou de eco."
        },
        {
          "label": "Repita o ping até que o servidor responda ao eco.",
          "verdict": "avoid",
          "outcome": "A equipe ainda não sabe se o serviço do aplicativo aceita a conexão necessária.",
          "explain": "O eco ICMP é diferente do serviço web. Teste o serviço real pelo nome e pela porta esperados, depois registre o resultado do aplicativo e o horário."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- Fazer ping em um nome primeiro e culpar o DNS quando a associação nunca funcionou.
- Tratar o silêncio de ICMP filtrado como prova de que o servidor caiu.
- Ignorar qual adaptador e qual rota padrão o host realmente usou.
- Ler um único salto do tracert como toda a verdade do roteamento.
- Limpar caches como correção sem consultar o servidor diretamente.
:::

:::exam-lens Foco no exame
- Comandos de endereço estabelecem o escopo antes dos testes de alcançabilidade.
- O ping em anéis localiza quebras entre sucessos.
- O tracert revela saltos e pontos aproximados de quebra.
- O nslookup ignora o cache e identifica o servidor que respondeu.
- Firewalls filtram ICMP enquanto serviços ainda podem passar.
:::

## Resumo

- A sequência supera a quantidade de ferramentas no diagnóstico.
- Falhas no anel local permanecem locais na interpretação.
- O silêncio remoto exige um teste real de serviço ao lado dos testes de eco.
- A evidência de DNS deve nomear o servidor e o tipo de registro.
- Cole saídas limitadas de comandos nos chamados.
