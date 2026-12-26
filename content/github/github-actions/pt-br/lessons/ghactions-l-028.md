---
id: ghactions-l-028
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-3
lang: pt-br
title: Projetar listas de permissão de IP dos executores e caminhos de rede
summary: Compatibilize a rede dos executores com os requisitos de endereço de origem e o acesso a recursos privados
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/runners/larger-runners
  title: Larger runners reference
  checked: '2026-12-13'
  expect:
  - By default, larger runners receive a dynamic IP address that changes for each job run
- url: https://docs.github.com/en/actions/concepts/runners/private-networking
  title: Private networking with GitHub-hosted runners
  checked: '2026-12-13'
  expect:
  - You can connect GitHub-hosted runners to resources on a private network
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
Uma equipe de serviços financeiros permite que o GitHub Actions faça implantações em uma API de preparação hospedada por um fabricante. O fabricante aceita tráfego somente de endereços de origem aprovados. Primeiro, a equipe adiciona os intervalos de IP publicados do GitHub Actions e, depois, descobre que a lista é extensa e muda com o tempo. O engenheiro de rede precisa escolher um projeto de rede sustentável para os executores e verificar se a lista de permissão protege a direção de tráfego pretendida.
:::

## O que você precisa saber

### Esclareça qual lado tem a lista de permissão

Uma lista de permissão de IP pode proteger recursos diferentes. Uma lista de permissão corporativa no GitHub restringe quais endereços de cliente podem acessar a empresa no GitHub. Uma lista de permissão de firewall em um fabricante externo controla quais origens podem acessar esse fabricante. Uma política de rede privada controla o acesso a serviços internos. São controles diferentes e exigem endereços diferentes.

Para que um executor auto-hospedado se comunique com o GitHub por meio de uma lista de permissão de IP corporativa, a organização precisa permitir o endereço ou intervalo público de saída do executor. Se o GitHub Actions precisar acessar uma API externa que tenha sua própria lista de permissão, essa API deverá permitir a origem de saída do executor. Por padrão, o endereço de origem de um executor hospedado pelo GitHub não é uma identidade estável por repositório. Primeiro, desenhe a direção da conexão, identifique quem administra o firewall e determine qual endereço o serviço receptor realmente observa.

### Intervalos de endereços de executores hospedados padrão

O GitHub publica intervalos usados por seus serviços, incluindo os intervalos do Actions por meio da chave `actions` da resposta da API REST `GET /meta`. O conjunto é amplo e atualizado periodicamente. Não é uma lista de endereços dedicada a um repositório ou organização. Adicionar todos os intervalos publicados do Actions a uma lista de permissão de recursos internos pode permitir cargas de trabalho não relacionadas nesses intervalos, enfraquecendo a restrição pretendida. Tarefas hospedadas elegíveis em Linux também podem usar um conjunto de computação multinuvem; por isso, uma política que pressuponha saída somente pelo Azure pode falhar.

Por esses motivos, o GitHub não recomenda usar o intervalo completo de executores hospedados padrão como lista de permissão para recursos internos. Se você tiver um requisito rigoroso de endereço de origem, considere um executor auto-hospedado com saída controlada ou um executor maior elegível configurado com um intervalo de IP estático. Verifique o plano atual e o suporte ao sistema operacional antes de escolher. O suporte a IP estático se aplica a executores maiores em configurações compatíveis. Executores maiores com macOS não oferecem suporte a endereços IP estáticos.

### IPs estáticos e conjuntos de executores maiores

Um executor maior pode receber um intervalo de IP público estático para uso em regras de firewall. O intervalo é associado a um conjunto de executores. O conjunto pode escalar para tarefas simultâneas, e as tarefas compartilham o intervalo atribuído. Configure o firewall receptor para permitir esse intervalo e, em seguida, restrinja quais repositórios podem acessar o conjunto. Um endereço de origem estável é útil, mas não autentica uma tarefa nem comprova que o código dela é confiável. Restrinja o acesso ao repositório e conceda ao fluxo de trabalho somente as permissões necessárias para segredos e tokens.

Endereços estáticos têm limites de disponibilidade e configuração. O GitHub documenta um limite para o número de conjuntos de executores com IP estático, e intervalos não utilizados podem ser removidos após um período prolongado. Consulte os limites atuais na referência de executores antes de projetar uma frota grande. Não copie para uma regra de firewall um intervalo de um chamado antigo sem verificar a configuração do executor ao qual ele pertence. Se o executor for excluído ou reconfigurado, valide o endereço e atualize o firewall por meio de uma alteração revisada.

### Rede privada e endereços dinâmicos

Executores maiores hospedados pelo GitHub podem usar a rede privada do Azure para se conectar a recursos em uma rede virtual configurada. Isso oferece controle de políticas de rede e acesso privado sem expor o serviço privado à internet pública. O executor recebe um endereço da configuração da sub-rede do Azure. O GitHub documenta que a rede privada do Azure para executores hospedados não oferece suporte a endereços IP estáticos para executores maiores. Portanto, um fluxo de trabalho que exija um endereço fixo de saída pública não deve presumir que a injeção em VNET forneça um.

A rede privada atende às necessidades de acesso e segmentação. Ela não torna automaticamente privado todo o tráfego e não elimina a necessidade de restrições de grupos de executores ou verificações de identidade. Defina as regras de sub-rede, rota, DNS e saída com a equipe de rede. Confirme se os pontos de extremidade pertencentes ao GitHub e necessários ao executor continuam acessíveis. Confirme também se a tarefa tem acesso somente aos recursos internos de que precisa.

### Controle de saída de executores auto-hospedados

Um executor auto-hospedado pode usar um gateway NAT ou proxy fixo sob seu controle. Isso fornece um endereço estável para uma API externa, desde que o caminho de rede seja projetado para que toda a saída do executor use esse gateway. Configure regras de saída para a comunicação com o GitHub e as dependências de compilação necessárias. Evite abrir amplo acesso de entrada ao executor. Normalmente, um executor inicia conexões com o GitHub, e regras restritivas de firewall de entrada costumam ser preferíveis.

Um único endereço de saída pode simplificar uma lista de permissão de um fabricante, mas se torna um ponto de estrangulamento compartilhado. Monitore-o, planeje redundância e separe as cargas de trabalho que precisam dessa rota. Não roteie código não confiável de solicitações pull por uma rede que possa acessar sistemas sensíveis. Use grupos de executores, segmentos de rede e credenciais separados para implantações e compilações rotineiras.

### Tabela comparativa

| Requisito | Padrão adequado | Comportamento do endereço | Principal preocupação |
| --- | --- | --- | --- |
| Acessar serviço público sem requisito de origem fixa | Executor hospedado padrão | Intervalos compartilhados e variáveis | Não trate intervalos amplos como uma fronteira de identidade restrita |
| O fabricante precisa de uma origem pública estável | Executor maior com IP estático ou executor auto-hospedado atrás de NAT controlado | Intervalo estável configurado ou saída por NAT | Limite o acesso ao repositório e mantenha a regra de firewall |
| Acessar recursos privados do Azure | Executor maior com rede privada do Azure | Endereço da VNET configurada; dinâmico | Planeje sub-rede, rotas, DNS, política de saída e acesso ao grupo |
| Limitar os clientes que podem acessar o GitHub Enterprise | Lista de permissão de IP corporativa mais saída permitida do executor | Origem pública observada do seu executor | Isso protege a entrada no GitHub, não um serviço de terceiros |

## Como funciona na prática

A equipe tem duas políticas de rede independentes: o GitHub Enterprise permite que somente endereços corporativos e de executores acessem o GitHub, enquanto o fabricante do ambiente de preparação aceita solicitações somente do intervalo de saída da CI. A equipe provisiona um conjunto de executores maiores com Linux e suporte a IP estático, registra o intervalo atribuído e solicita ao fabricante que permita esse intervalo. A lista de permissão corporativa é atualizada separadamente com os endereços de saída do executor, se a política de acesso ao GitHub exigir isso.

Em seguida, o repositório recebe acesso ao grupo de executores. O fluxo de trabalho usa o executor nomeado como destino e um ambiente protegido para a implantação:

```yaml
name: Deploy staging
on:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  deploy:
    runs-on: [self-hosted, linux, staging-egress]
    environment: staging
    permissions:
      contents: read
      id-token: write
    steps:
      - uses: actions/checkout@v4
      - name: Request deployment identity
        run: ./scripts/deploy-staging.sh
```

Este fluxo de trabalho ilustrativo usa um rótulo de auto-hospedado; um executor maior configurado é selecionado usando o rótulo ou grupo de executor atribuído, conforme a configuração da organização. Em produção, fixe as ações em SHAs de commits revisados e configure os revisores obrigatórios do ambiente e a política de confiança do OIDC conforme apropriado. A lista de permissão controla o acesso pela rede, enquanto o ambiente e a política de identidade controlam quem pode implantar. Esses controles resolvem problemas diferentes.

Valide o caminho da tarefa até o destino. Revise a configuração do executor para confirmar o conjunto selecionado e o intervalo estático atribuído. Verifique os registros de firewall no limite do fabricante e confirme o endereço de origem observado. Faça um teste de conexão controlado a um ponto de extremidade de integridade que não altere dados. Depois, execute a implantação pelo ambiente protegido e verifique o registro de auditoria do destino. Se o acesso falhar, verifique a resolução de DNS, a seleção de rota, as configurações de proxy, as regras de firewall de saída e a lista de permissão do receptor, nessa ordem. Uma conexão bem-sucedida com o GitHub não comprova que o ponto de extremidade do fabricante aceite o mesmo caminho de saída.

Se a equipe usar executores hospedados padrão, poderá recuperar os intervalos atuais do Actions do ponto de extremidade de metadados REST para fins operacionais. Como os intervalos são compartilhados e atualizados periodicamente, um processo de sincronização automatizado precisa lidar com segurança com adições e remoções. Mesmo assim, um intervalo compartilhado amplo pode não atender a um requisito de identidade restrita da carga de trabalho. Um intervalo dedicado de executor estático ou uma saída controlada de executor auto-hospedado costuma ser mais adequado para listas de permissão rigorosas de fabricantes.

Para a injeção em VNET do Azure, planeje a sub-rede considerando a concorrência máxima das tarefas e a quantidade necessária de endereços disponíveis. Conecte o grupo de executores à configuração de rede pretendida e, em seguida, verifique o DNS privado e as rotas até o destino. Não adicione uma regra de permissão de IP público estático como substituto do roteamento privado. O modelo documentado pelo GitHub usa políticas de rede VNET e endereços dinâmicos para essa configuração.

:::predict Evidência: o firewall de um fornecedor exige um endereço de origem público estável, mas os intervalos dos runners hospedados padrão do GitHub são compartilhados e mudam com o tempo; o destino é staging público. Qual design de rede e verificação atendem ao requisito?
Resposta: use um runner maior elegível com intervalo estático configurado ou um runner self-hosted atrás de NAT controlado, restrinja o acesso ao grupo de runners e confirme o endereço de origem visto nos logs do firewall do fornecedor.
:::

:::warning Erros comuns
- Confundir uma lista de permissão de IP corporativa do GitHub com uma lista de permissão de firewall de um fabricante. Identifique quem recebe a conexão antes de alterar qualquer regra.
- Tratar os intervalos `actions` de `GET /meta` como dedicados a um repositório. Os intervalos são compartilhados e podem mudar.
- Presumir que todas as tarefas hospedadas em Linux têm origem no Azure. Tarefas multinuvem elegíveis podem usar outro provedor de nuvem.
- Presumir que a rede privada VNET do Azure fornece um IP público estático. O GitHub documenta endereços dinâmicos para esse modo.
- Acreditar que um endereço de origem estático autentica o código do fluxo de trabalho. Restrinja o acesso ao grupo de executores e proteja a identidade de implantação separadamente.
- Abrir portas de entrada para fazer um executor funcionar. Identifique os pontos de extremidade de saída necessários e restrinja o tráfego de entrada.
:::

:::exam-lens Foco no exame
- Diferencie listas de permissão para tráfego de saída de origem das regras que restringem o acesso ao próprio GitHub.
- Escolha intervalos estáticos de executores maiores ou saída controlada de executores auto-hospedados quando for necessária uma origem estável.
- Reconheça que os intervalos de IP dos executores hospedados padrão são amplos, compartilhados e variáveis.
- Escolha a rede privada quando o requisito for acesso e segmentação de recursos privados.
- Combine controles de rede com permissões de grupo de executores, ambiente e tokens.
:::

## Resumo

- Desenhe a direção da conexão antes de escolher uma lista de permissão de IP.
- Os intervalos de executores hospedados padrão são compartilhados, amplos e sujeitos a atualizações.
- Executores maiores podem fornecer intervalos de IP estáticos em configurações compatíveis.
- A rede privada do Azure usa endereços dinâmicos e oferece acesso à rede privada.
- Uma saída estável restringe as regras de rede, mas não substitui a autorização do repositório nem a identidade da tarefa.
