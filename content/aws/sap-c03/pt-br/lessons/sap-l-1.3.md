---
id: sap-l-1.3
exam: sap-c03
lang: pt-br
title: "Integração híbrida em nuvem: conectividade, identidade e operações consistentes"
summary: "['VPN é rápida e baseada na internet, Direct Connect é privado e previsível.', 'Um hub de transit gateway escala muitas VPCs e locais com tabelas de rotas segmentadas.', 'Links híbridos carregam tráfego, eles não concedem confiança por si sós.', 'Pessoas se federam pelo Identity Center, cargas de trabalho usam funções.', 'Toda carga de trabalho precisa de um comportamento definido quando o link falha.']"
---

## Cenário

Um grupo industrial mantém sistemas de controle de fábrica no local porque eles precisam de operação local durante interrupções de internet. Sistemas financeiros já rodam na AWS, e a empresa quer que os aplicativos da planta usem análise em nuvem sem mover o tráfego de controle, que compartilhem uma única experiência de login e que apliquem a mesma disciplina de logging e correção nos dois lados. Você precisa de um projeto híbrido com escolhas deliberadas de conectividade, identidade e operações.

## O que você precisa saber

### Escolhas de conectividade para links híbridos

O AWS Site-to-Site VPN conecta um roteador no local a um virtual private gateway ou a um transit gateway pela internet pública usando IPsec. Ele pode ser estabelecido rapidamente e atende locais de filial e caminhos de backup, com vazão e latência limitadas pela conexão de internet. O AWS Direct Connect oferece uma conexão física privada de uma instalação ou de um provedor de colocation para dentro da AWS, com desempenho mais previsível e opções de largura de banda ao custo de tempo de provisionamento e cobranças de porta. O tráfego do Direct Connect não usa a internet pública, e um Direct Connect gateway pode estender uma conexão para várias VPCs em várias Regions. Muitos projetos usam o Direct Connect como caminho primário estável e a VPN como backup ou para locais que não justificam um circuito físico.

O roteamento decide como a rede híbrida se comporta conforme ela cresce. Uma única VPC com um virtual private gateway basta para um local. Um transit gateway adiciona um hub que anexa muitas VPCs, conexões VPN e Direct Connect gateways, com tabelas de rotas que segmentam produção, desenvolvimento e serviços compartilhados. O BGP entre o roteador no local e a AWS propaga prefixos alcançáveis e suporta failover. O projeto de prefixos deve ser planejado antes que os links híbridos sejam construídos, porque intervalos CIDR sobrepostos no local e na AWS bloqueiam designs de peering e de transit até que tudo seja renumerado. O exame trata conectividade, roteamento e planejamento de CIDR como uma única decisão de projeto, e não como três compras independentes.

### Identidade que funciona dos dois lados

As pessoas precisam de uma história de identidade coerente. O IAM Identity Center pode se conectar a um provedor de identidade externo para que a equipe faça login na AWS com as mesmas credenciais e o mesmo MFA que usa em outros lugares, e conjuntos de permissões mapeiam funções de trabalho para contas da AWS. A identidade da carga de trabalho é diferente: um aplicativo no local que chama a AWS deve usar funções do IAM com credenciais temporárias obtidas por um caminho controlado, e não uma chave de acesso de longa duração copiada para um servidor de fábrica. Onde o Active Directory continua autoritativo no local, opções de integração de diretório como o AWS Managed AD ou a federação de identidade mantêm a associação a grupos significativa na AWS sem duplicar toda conta à mão.

As fronteiras de confiança precisam de projeto explícito. Um link híbrido é um caminho de rede, e não uma concessão de confiança. Grupos de segurança, ACLs de rede e tabelas de rotas devem permitir apenas os fluxos que o projeto pretende, por exemplo historiadores da planta replicando para o S3 e operadores alcançando um jump host, enquanto negam movimento leste-oeste geral entre sistemas de fábrica e cargas em nuvem. A conectividade privada por endpoints de VPC mantém o tráfego de serviço fora do caminho da internet, e a resolução de DNS para nomes híbridos precisa de regras do Route 53 Resolver para que zonas hospedadas privadas resolvam de forma consistente dos dois lados. Identidade, segmentação de rede e DNS são os três controles que o exame espera em uma resposta híbrida, ao lado do próprio link.

### Operações consistentes através da fronteira

Operações híbridas falham quando o lado em nuvem é observável e o lado no local é um ponto cego, ou o inverso. CloudTrail, Config e CloudWatch cobrem contas da AWS, enquanto o ambiente no local precisa de envio de logs equivalente, sincronização de horário e relatórios de correção para a mesma visão operacional onde for possível. O Systems Manager pode gerenciar instâncias híbridas por uma ativação híbrida, aplicando políticas de correção, coleta de inventário e runbooks de Automation com as mesmas definições usadas na AWS. O gerenciamento de configuração e a infraestrutura como código devem descrever os dois lados onde a ferramenta permite, para que a reconstrução de um local siga os mesmos templates revisados em vez de conhecimento tribal.

As decisões de posicionamento seguem latência, resiliência e gravidade de dados. Malhas de controle que devem rodar durante uma interrupção de WAN ficam no local, possivelmente em racks do AWS Outposts que executam serviços da AWS localmente sob gerenciamento da AWS. Análise, computação em rajada e armazenamento de backup vão para a nuvem, onde a elasticidade ajuda. Dados que mudam com frequência e são lidos localmente ficam locais, com replicação para a nuvem para durabilidade. O projeto registra, para cada carga de trabalho, por que ela está onde está, o que acontece quando o link falha e como ela é monitorada nos dois estados. Uma arquitetura híbrida sem um comportamento para falha do link é apenas um diagrama, e não um projeto.

## Como funciona na prática

Parta do hub do transit gateway e anexe o local da fábrica com o Direct Connect como primário e a VPN como backup. O bloco de comandos cria o gateway e o cabeçalho de uma conexão VPN site a site.

```bash
aws ec2 create-transit-gateway --description "hybrid-hub" --region us-east-1
aws ec2 create-vpn-connection \
  --type ipsec.1 \
  --customer-gateway-id cgw-0123456789abcdef0 \
  --vpn-gateway-id vgw-0123456789abcdef0 \
  --options StaticRoutesOnly=false
```

Passo 1: aloque intervalos CIDR não sobrepostos para as redes no local e para cada VPC da AWS, e registre-os antes de qualquer peering ou anexação ao transit. Intervalos sobrepostos são o erro híbrido mais caro de corrigir depois.

Passo 2: solicite o Direct Connect para a planta principal por um provedor de colocation ou um local do Direct Connect, e construa a Site-to-Site VPN como um backup sempre disponível com BGP, para que as rotas façam failover sem mudanças manuais. Anexe ambos ao transit gateway na conta de rede e propague os prefixos no local apenas para as tabelas de rotas certas.

Passo 3: conecte o IAM Identity Center ao provedor de identidade corporativo e mapeie conjuntos de permissões por conta. Jump hosts da fábrica e operadores fazem login pelo mesmo provedor com MFA. Cargas de trabalho que precisam chamar a AWS a partir do local usam funções e credenciais de curta duração pelo caminho aprovado.

Passo 4: envie logs e inventário dos dois lados para a conta central. Configure o encaminhamento do Route 53 Resolver para domínios no local, teste a resolução de nomes a partir de um servidor da planta e de uma instância em nuvem, e ensaie uma falha de link retirando o caminho primário em uma janela de manutenção.

### Comparação

| Escolha | Melhor encaixe | Limite a lembrar |
| --- | --- | --- |
| Site-to-Site VPN | Rápida de estabelecer, locais de filial, caminho de backup | Desempenho limitado pelo caminho da internet |
| Direct Connect | Volume alto e estável, desempenho previsível | Tempo de provisionamento e custo de porta física |
| Hub de transit gateway | Muitas VPCs e locais com roteamento segmentado | O projeto da tabela de rotas se torna a política de rede |
| Outposts ou operação local | Cargas devem rodar durante interrupções de WAN | Planejamento de capacidade e de subconjunto de serviços |
| Federação pelo Identity Center | Um único login para pessoas em várias contas | Os conjuntos de permissões ainda precisam de projeto de privilégio mínimo |

A tabela é o atalho de decisão desta lição. Releia o cenário confrontando-o com ela e nomeie a linha que corresponde à restrição declarada no chamado, e não a linha que parece mais familiar.

## Armadilhas comuns

- Construir links híbridos antes de corrigir sobreposições de CIDR e depois descobrir que peering e anexações ao transit recusam os intervalos.
- Tratar o link privado como uma fronteira de confiança e permitir tráfego amplo da fábrica para a nuvem por padrão.
- Copiar chaves de acesso de longa duração para servidores no local em vez de usar funções com credenciais temporárias.
- Monitorar apenas o lado da AWS, de modo que o primeiro sinal de um problema no local é um alarme em nuvem sem contexto local.
- Colocar cargas de controle sensíveis à latência na nuvem sem um comportamento definido para uma interrupção de WAN.

## Foco do exame

- Escolha VPN para velocidade e backup, Direct Connect para largura de banda estável e previsível, transit gateway para escala.
- Planeje intervalos CIDR não sobrepostos antes de conectar qualquer coisa.
- Federar a identidade humana pelo Identity Center e dar às cargas funções com credenciais temporárias.
- Segmente o tráfego híbrido deliberadamente e resolva o DNS híbrido de forma consistente.
- Opere os dois lados com logging, correção compartilhados e um comportamento de falha de link ensaiado.

## Resumo

- VPN é rápida e baseada na internet, Direct Connect é privado e previsível.
- Um hub de transit gateway escala muitas VPCs e locais com tabelas de rotas segmentadas.
- Links híbridos carregam tráfego, eles não concedem confiança por si sós.
- Pessoas se federam pelo Identity Center, cargas de trabalho usam funções.
- Toda carga de trabalho precisa de um comportamento definido quando o link falha.
