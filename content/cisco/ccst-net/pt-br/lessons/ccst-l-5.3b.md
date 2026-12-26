---
id: ccst-l-5.3b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: pt-br
title: Lendo saídas de ping e traceroute como evidência
summary: Interpretar estatísticas de ping, valores de time to live, asteriscos do traceroute e comportamento dos saltos para localizar falhas
  e separar filtragem de queda.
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
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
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
Dois técnicos encaram o mesmo traceroute. Um declara que o terceiro salto morreu porque asteriscos aparecem logo depois dele. O outro abre a aplicação de destino com sucesso uma hora depois. Ambos têm certeza. A leitura correta da saída resolve a discussão: as sondagens do traceroute expiraram em roteadores intermediários que podem descartar mensagens de diagnóstico enquanto encaminham o tráfego real adiante. As estatísticas de ping ensinam a mesma lição pelo lado oposto. Tempos de ida e volta, porcentagens de perda e valores de time to live formam frases de evidência. A credibilidade no diagnóstico de nível básico vem de ler essas frases com precisão em vez de reagir a linhas isoladas dramáticas.
:::

## O que você precisa saber

### Anatomia da saída do ping

Cada linha de resposta no Windows relata bytes, tempo e TTL. Bytes é o tamanho da carga útil do eco, por padrão 32 bytes. Tempo é a duração de ida e volta em milissegundos, com respostas locais abaixo de um milissegundo às vezes exibidas como menor que um milissegundo no texto. TTL é o valor restante da contagem de saltos carregado no pacote de resposta. Um valor de TTL próximo de 255 sugere uma origem na mesma sub-rede ou próxima, após poucos decrementos. Um TTL próximo de 64 sugere um valor inicial de 64 no host que atravessou vários roteadores. Famílias iniciais de TTL costumam se agrupar em torno de 64, 128 e 255 por tradição do sistema operacional, portanto o TTL da resposta sugere distância e família do par sem provar nenhum dos dois.

A saída do ping no Linux acrescenta números de sequência por resposta, identificadores de sequência ICMP e estatísticas finais cobrindo pacotes transmitidos, recebidos, porcentagem de perda e valores mínimo, médio, máximo e de variação estilo jitter no relato moderno do iputils. Respostas duplicadas podem aparecer em peculiaridades de meios compartilhados quando números de sequência se repetem. Mensagens de expiração de time to live em saídas de caminho revelam loops de roteamento quando os mesmos saltos entram em ciclo. Contagens limitadas com a opção de contagem mantêm as colagens no chamado curtas e comparáveis entre execuções.

A porcentagem de perda exige disciplina amostral. Uma perda de 100 por cento em quatro sondagens durante uma política de filtragem é evidência fraca. Perda intermitente de 25 por cento ao longo de cem sondagens durante uma reclamação de voz é evidência forte. Registre contagem, tamanho de carga útil, intervalo, destino e janela de tempo ao lado de cada estatística. Cargas úteis grandes testam o comportamento de fragmentação e o tratamento de unidade máxima de transmissão do caminho, que padrões pequenos nunca alcançam. Ping com tamanhos variados pertence a caçadas de MTU conduzidas por engenheiros, e não a rotinas de primeiro atendimento.

### Mecânica e asteriscos do traceroute

O traceroute envia sondagens com valores crescentes de TTL ou hop limit. O primeiro roteador decrementa o TTL para zero, descarta a sondagem e retorna ICMP time exceeded trazendo seu endereço. O tracert do Windows envia sondagens estilo eco ICMP por padrão. O traceroute do Linux usa sondagens UDP para portas altas por padrão e aceita modos de eco ICMP por opção. Cada rodada registra até três tempos de sondagem por salto. O destino responde com resposta de eco ou porta inacessível dependendo do tipo de sondagem, encerrando o rastreamento. Os endereços dos saltos são interfaces do roteador que escolheram responder, muitas vezes a interface de entrada voltada para quem executa a sondagem.

Asteriscos significam que nenhuma resposta chegou dentro do tempo limite naquela rodada de sondagens. As causas incluem filtragem ou limitação de taxa de ICMP em um roteador, caminhos de retorno assimétricos cujas respostas morrem em outro ponto, túneis que ocultam saltos internos, anycast e balanceamento de carga espalhando sondagens por caminhos paralelos, além de falha real de encaminhamento. Asteriscos em saltos intermediários seguidos de saltos que respondem adiante provam que o encaminhamento continua após o salto silencioso para aquelas sondagens. Silêncio que começa em um salto e persiste até o fim localiza uma quebra perto daquele limite, sujeito à filtragem no lado do destino que pode imitar o padrão.

Núcleos MPLS e de provedores frequentemente ocultam saltos internos porque os roteadores do núcleo encaminham tráfego comutado por rótulos sem expor o comportamento ICMP salto a salto às sondagens de clientes. O rastreamento então pula da borda do cliente para a borda distante em um único passo aparente. Caminhos paralelos com balanceamento de carga podem intercalar endereços diferentes no mesmo número de salto entre rodadas de sondagem. Técnicas no estilo Paris traceroute mantêm os identificadores de fluxo constantes para manter as sondagens em um único caminho. A interpretação de nível básico anota a variabilidade do caminho em vez de confiar em um único rastreamento misturado.

### Localizando falhas e respeitando filtros

Combine anéis com rastreamentos. Falha de ping no gateway mais morte do rastreamento no salto um aponta para o acesso local. Falha de ping remoto com rastreamento respondendo até um salto de borda do provedor aponta para o caminho além daquela borda ou filtragem no lado distante. Destino respondendo no rastreamento enquanto o ping por nome falha aponta para o DNS após o sucesso do roteamento. Falha da aplicação com conclusão total do rastreamento aponta para portas, serviços, certificados ou identidade após a alcançabilidade IP ser suficiente para mensagens de eco e salto. Cada combinação reduz a lista de responsáveis a limites nomeados de dispositivos.

A doutrina de firewall exige humildade. O eco ICMP frequentemente recebe baixa prioridade ou política de descarte nas bordas porque varreduras abusam dele. Mensagens de time exceeded podem sofrer limitação de taxa para proteger planos de controle. Um rastreamento através de um núcleo silencioso até um destino responsivo é condição normal na internet. Por outro lado, um rastreamento perfeito até um host com uma porta de aplicação fechada comprova o roteamento enquanto o serviço continua quebrado. Sucesso na camada de eco e sucesso da aplicação são afirmações separadas que exigem testes separados, idealmente uma conexão real à porta real.

O texto do chamado deve citar evidências em frases completas. O rastreamento alcançou a borda do provedor no salto 6 e, em seguida, silenciou até o tempo limite. As respostas de eco do gateway tiveram média de 2 ms sem perda em 50 sondagens. O nome de destino resolveu para o endereço esperado no resolvedor do escritório. A porta da aplicação permaneceu sem resposta a partir de dois hosts de teste. Frases assim permitem que o próximo engenheiro aja sem refazer o trabalho da manhã. Afirmações dramáticas de uma linha desperdiçam visitas. Resumos comedidos conquistam confiança entre equipes.

## Como funciona na prática

Execute anéis limitados de ping e um rastreamento no Windows em direção a um servidor remoto. Leia dicas de TTL e comportamento dos saltos linha por linha.

```
Testes limitados no Windows
ping -n 20 192.168.20.1
ping -n 20 10.30.5.25
tracert -d 10.30.5.25

Testes limitados no Linux
ping -c 20 192.168.20.1
traceroute 10.30.5.25
```

Amostras com vinte sondagens dão contexto de perda que quatro sondagens não conseguem dar. Valores de TTL do gateway próximos à família inicial sugerem origem local. Respostas remotas chegam com valores de TTL decrementados comprovando caminhos de retorno roteados. Os saltos do rastreamento listam roteadores que responderam até o destino ou até um limite silencioso. Asteriscos antes de um destino que responde são registrados como comportamento de salto filtrado, e não como morte. A frase do chamado cita o último salto que respondeu, os tamanhos das amostras e o teste de aplicação que vem em seguida.

| Elemento da saída | O que comprova | O que não comprova | Texto seguro no chamado |
| --- | --- | --- | --- |
| Valor de TTL da resposta | Retorno roteado com saltos restantes | Família exata do dispositivo isoladamente | TTL 117 nas respostas sugere retorno roteado |
| Porcentagem de perda | Taxa de falha de eco na amostra | Taxa de falha da aplicação | 20 sondagens, 0 respostas na janela de tempo |
| Salto com asterisco e respostas depois | Silêncio de diagnóstico naquele salto | Morte do encaminhamento naquele salto | Salto silencioso, caminho seguiu adiante |
| Silêncio do rastreamento até o fim | Quebra ou filtragem além do último salto | Identidade de um único roteador culpado | Último salto que respondeu foi o número 6 |
| Conclusão total do rastreamento | Caminho IP até o destino existe | Porta de serviço aberta | Roteamento comprovado, teste de serviço separado |

### Interprete um salto intermediário sem resposta

Os asteriscos indicam ausência de respostas às sondagens, não uma observação direta de que o roteador parou de encaminhar o tráfego dos usuários. Quando um salto posterior responde, as sondagens atravessaram o ponto silencioso o suficiente para chegar a esse dispositivo. Portanto, não há evidências para concluir que o salto está inativo. A resposta de retorno pode seguir outro caminho, e um provedor também pode suprimir mensagens de diagnóstico enquanto encaminha o tráfego normal. O rastreamento exato fornece evidências sobre as sondagens e suas respostas, não um mapa completo do caminho de todos os pacotes.

Compare o resultado com um rastreamento limitado feito de um local conhecido como correto ou em outro horário, se o chamado indicar uma alteração. Deixe claros o destino, o modo de sondagem e a janela de tempo. Se o destino responder e o serviço real funcionar, os asteriscos intermediários podem ser um comportamento normal da política. Se tanto o destino quanto o serviço falharem depois de uma fronteira consistente, encaminhe à equipe responsável por esse caminho a origem, o destino, o protocolo e o horário relevantes. Evite apontar um roteador específico como causa, a menos que os registros ou um teste controlado sustentem essa conclusão.

As estatísticas de ping também precisam do contexto da amostra. Quatro sondagens com uma expiração de tempo dão uma visão aproximada; não comprovam perda persistente. Para um problema relatado em uma sessão de voz ou interativa, faça um teste limitado durante um intervalo útil e registre a quantidade de pacotes, o destino, o horário e a perda. Mantenha separadas as afirmações sobre alcance por eco, comportamento das sondagens de rota e disponibilidade do aplicativo. Assim, o próximo técnico pode testar a camada que continua incerta, em vez de repetir um rastreamento impressionante, mas ambíguo.

:::predict Um rastreamento do escritório mostra respostas até o salto 4, três asteriscos no salto 5 e uma resposta do salto 6. Os usuários ainda conseguem abrir o serviço de destino. O que o rastreamento comprova?
Ele comprova que as sondagens chegaram a um salto que respondeu depois do salto silencioso. Portanto, não há comprovação de falha de encaminhamento no salto 5. O roteador pode filtrar ou limitar a frequência das respostas de tempo excedido, ou as sondagens podem seguir caminhos diferentes. Registre o padrão dos saltos e verifique o serviço real separadamente antes de atribuir uma falha.
:::

:::warning Armadilhas comuns
- Declarar morto um salto intermediário com asteriscos enquanto saltos posteriores respondem.
- Citar perda de três sondagens como taxa medida de indisponibilidade.
- Tratar o TTL da resposta como contador preciso de saltos sem conhecer o valor inicial.
- Afirmar saúde da aplicação apenas com base no sucesso do eco.
- Culpar um roteador do provedor pelo silêncio final sem testes a partir da outra ponta.
:::

:::exam-lens Foco no exame
- Respostas de ping trazem tamanho, tempo e TTL por eco.
- Estatísticas precisam de contexto de contagem e janela de tempo.
- O traceroute incrementa o TTL para expor saltos.
- Asteriscos significam sondagens sem resposta, não morte comprovada.
- Núcleos MPLS e filtros ocultam respostas de diagnóstico legitimamente.
:::

## Resumo

- Combine anéis, rastreamentos e testes de serviço como um único argumento.
- O último salto que respondeu é a unidade de localização.
- Prova de eco e prova de aplicação permanecem separadas.
- O tamanho da amostra transforma impressões em taxas.
- Frases de evidência substituem afirmações dramáticas.
