---
id: sap-l-1.4b
exam: sap-c03
lang: pt-br
title: "Projeto de rede segura: segmentação, balanceamento de carga e DNS"
summary: "['Grupos de segurança referenciam grupos, NACLs filtram sub-redes em ordem.', 'O ALB roteia HTTP de forma inteligente, o NLB encaminha TCP e UDP em escala.', 'Caminhos de teste de carga e de verificação de integridade devem refletir a condição real de prontidão do aplicativo.', 'O roteamento de failover só ajuda quando os valores de TTL permitem que os clientes se movam rapidamente.', 'A administração pertence atrás de acesso a sessão gerenciada, e não de portas abertas.']"
---

## Cenário

Uma equipe de plataforma descobre que todo servidor alcança todo outro servidor, o banco de dados aceita conexões de toda a VPC, e uma camada web pública está exposta por uma única instância com um endereço público. Picos de tráfego derrubam o site porque não há balanceador de carga, e usuários em dois continentes recebem respostas lentas de uma única origem. Você precisa de segmentação, balanceamento de carga e direcionamento de tráfego baseado em DNS que correspondam ao projeto de camadas.

## O que você precisa saber

### Segmentação com grupos de segurança e ACLs de rede

Grupos de segurança são firewalls virtuais com estado anexados a instâncias e interfaces de rede elásticas. O tráfego de retorno é permitido automaticamente, as regras referenciam outros grupos de segurança por identidade, e os grupos podem ser aplicados em camadas sobre instâncias e balanceadores de carga. Essa referência baseada em identidade é o que um projeto de camadas quer: o grupo de segurança do banco de dados permite a porta dele apenas a partir do grupo de segurança do aplicativo, e o grupo do aplicativo permite a porta dele apenas a partir do grupo do balanceador de carga. ACLs de rede são filtros sem estado no nível da sub-rede, com regras numeradas avaliadas em ordem e aplicadas nas duas direções, então o tráfego de retorno precisa de regras explícitas de portas efêmeras. NACLs são a ferramenta grosseira de fronteira de sub-rede, útil como uma barreira para uma camada inteira, enquanto os grupos de segurança carregam a política precisa de camada a camada.

Um projeto profissional de segmentação usa as duas camadas sem duplicar confusão. NACLs negam intervalos amplos indesejados nas bordas das sub-redes e bloqueiam origens conhecidas como ruins de forma barata. Grupos de segurança expressam intenção de aplicativo. O ingresso a partir da internet cai apenas sobre grupos de segurança do balanceador de carga via HTTPS. O acesso administrativo vai por janelas gerenciadas como o Systems Manager Session Manager ou por um bastion em uma sub-rede dedicada com origens restritas, nunca por uma regra SSH permanente aberta. O Web Application Firewall diante do balanceador de carga adiciona grupos de regras gerenciados para ataques web comuns na camada 7, o que nem grupos de segurança nem NACLs conseguem expressar. O exame distingue essas camadas por estado, escopo e referência de regras.

### Escolha do balanceador de carga por camada e protocolo

Um Application Load Balancer opera na camada 7 para HTTP e HTTPS, roteando por caminho, cabeçalho de host, string de consulta e cabeçalhos, com grupos de destino por versão de aplicativo. Ele é o padrão para camadas web porque permite roteamento baseado em caminho, trocas ponderadas entre versões durante a implantação, recursos de autenticação e associação ao WAF. Um Network Load Balancer opera na camada 4 para TCP e UDP, preservando opcionalmente o IP de origem do cliente, lidando com taxas de conexão muito altas, e ficando diante de protocolos não HTTP e de tráfego de jogos ou streaming. Um Gateway Load Balancer insere appliances virtuais de terceiros no fluxo na camada 3, o que atende projetos centralizados de inspeção em vez da entrega comum de aplicativos.

Balanceadores de carga transformam o projeto sem estado em disponibilidade. Verificações de integridade removem destinos com falha, grupos de destino através de zonas distribuem o risco, e configurações de desregistro permitem que implantações drenem conexões. Sessões fixas (sticky sessions) existem para aplicativos que não podem externalizar o estado, mas enfraquecem a liberdade de substituição e devem ser uma exceção documentada. Balanceamento de carga entre zonas, terminação TLS no balanceador de carga com certificados do ACM e regras de listener, tudo interage, então o projeto declara explicitamente o ponto de terminação, o tratamento de certificados e o caminho da verificação de integridade. A exposição pública por instância única falha no cenário em cada um desses pontos: sem remoção baseada em integridade, sem distribuição por zona, sem ponto central de certificado e sem anexação ao WAF.

### Direcionamento DNS com políticas do Route 53 e verificações de integridade

O Amazon Route 53 responde a consultas DNS com políticas de roteamento que direcionam os usuários para os endpoints certos. O roteamento simples devolve um endpoint. O roteamento ponderado divide o tráfego por proporção, o que suporta migração gradual e liberações canário. O roteamento baseado em latência envia cada usuário para a Region de menor latência medida. O roteamento de failover devolve um endpoint primário e um secundário quando as verificações de integridade falham. Políticas de geolocalização e de geoproximidade direcionam pela localização do usuário, e respostas multivalue combinam vários endpoints para seleção pelo lado do cliente. Registros de alias apontam nomes para recursos da AWS como balanceadores de carga e distribuições CloudFront sem gerenciar endereços IP.

As verificações de integridade são o gatilho que torna o failover real. As verificações de integridade do Route 53 sondam endpoints, e verificações de integridade calculadas combinam verificações filhas para condições compostas, como exigir tanto um primário de Region quanto um sinal de prontidão. As escolhas de TTL controlam a rapidez com que os clientes honram uma mudança de DNS, então um projeto de failover com um TTL longo pode prender usuários em um endpoint com falha muito depois que as respostas DNS mudarem. O Global Accelerator é o serviço complementar para tráfego que precisa de um ponto de entrada anycast fixo direcionado pela backbone da AWS até um endpoint escolhido, com o próprio direcionamento de endpoint baseado em integridade. O failover baseado em DNS e o Global Accelerator resolvem problemas relacionados com mecanismos de direcionamento diferentes, e o exame espera essa distinção.

## Como funciona na prática

Substitua a instância exposta por um Application Load Balancer através de sub-redes públicas, grupos de segurança segmentados e uma verificação de integridade do Route 53 para o registro primário. O bloco de comandos cria a verificação de integridade que aciona o roteamento de failover.

```bash
aws route53 create-health-check --caller-reference primary-web-2026-12 \
  --health-check-config Type=HTTPS,FullName=www.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,MeasureLatency=true,RequestInterval=30
```

Passo 1: coloque o balanceador de carga nas sub-redes públicas com um grupo de segurança que permita HTTPS a partir da internet e apenas o tráfego de redirecionamento HTTP. Aponte o listener dele para o grupo de destino do aplicativo em sub-redes privadas e configure o caminho de verificação de integridade que o aplicativo realmente atende.

Passo 2: defina os grupos de segurança das camadas por referência. O grupo do aplicativo permite a porta dele apenas a partir do grupo do balanceador de carga. O grupo do banco de dados permite a porta de banco de dados dele apenas a partir do grupo do aplicativo. Remova toda regra administrativa aberta e mova a administração para o Session Manager.

Passo 3: adicione NACLs como barreiras de sub-rede que negam tráfego para a camada de dados a partir de sub-redes que não são de aplicativo, incluindo os intervalos efêmeros de retorno, e mantenha as regras precisas nos grupos de segurança, onde elas pertencem.

Passo 4: publique o nome público como um alias para o balanceador de carga, anexe uma verificação de integridade do Route 53 ao endpoint do aplicativo e configure registros de failover para a implantação na Region secundária. Teste falhando a verificação de integridade em uma janela e confirmando que o DNS e os usuários se movem no TTL escolhido.

### Comparação

| Controle | Camada e estado | Melhor uso |
| --- | --- | --- |
| Grupo de segurança | Nível da instância, com estado | Regras de camada a camada que referenciam outros grupos |
| ACL de rede | Nível da sub-rede, sem estado, ordenada | Barreiras grosseiras e bloqueios de origens conhecidas como ruins |
| Application Load Balancer | Camada 7, ciente de HTTP | Roteamento por caminho, trocas de versão, anexação ao WAF |
| Network Load Balancer | Camada 4, TCP e UDP | Taxas extremas de conexão e necessidades de IP de origem |
| Política de failover do Route 53 | Respostas DNS acionadas por verificações de integridade | Direcionar usuários para longe de um endpoint com falha |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Usar grupos de segurança para bloqueio amplo de sub-rede que pertence às ACLs de rede, ou a camada inversa por hábito.
- Deixar o banco de dados alcançável a partir de toda a VPC porque os grupos de segurança foram copiados de um tutorial.
- Escolher sessões fixas para evitar externalizar o estado e depois perder a substituição livre de instâncias.
- Definir valores longos de TTL de DNS em registros de failover, de modo que os usuários permanecem em endpoints com falha depois que as verificações de integridade disparam.
- Expor uma instância isolada publicamente em vez de colocar diante dela um balanceador de carga com verificações de integridade.

## Foco do exame

- Segmente com grupos de segurança com estado para regras de camada e NACLs sem estado como barreiras de sub-rede.
- Escolha o ALB para necessidades HTTP de camada 7, o NLB para escala de camada 4, o GWLB para inserção de appliances.
- Dê aos balanceadores de carga verificações de integridade significativas e grupos de destino através de zonas.
- Use políticas de roteamento do Route 53 com verificações de integridade e valores curtos de TTL de failover.
- Anexe o WAF ao balanceador de carga para proteção contra ataques web de camada 7.

## Resumo

- Grupos de segurança referenciam grupos, NACLs filtram sub-redes em ordem.
- O ALB roteia HTTP de forma inteligente, o NLB encaminha TCP e UDP em escala.
- Caminhos de teste de carga e de verificação de integridade devem refletir a condição real de prontidão do aplicativo.
- O roteamento de failover só ajuda quando os valores de TTL permitem que os clientes se movam rapidamente.
- A administração pertence atrás de acesso a sessão gerenciada, e não de portas abertas.
