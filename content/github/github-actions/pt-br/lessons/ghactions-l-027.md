---
id: ghactions-l-027
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-2
lang: pt-br
title: Operação de executores hospedados e autohospedados
summary: Escolha e gerencie a capacidade dos executores conforme as necessidades de confiança, conectividade e manutenção
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/runners/github-hosted-runners
  title: GitHub-hosted runners reference
  checked: '2026-12-13'
  expect:
  - The list of GitHub Actions IP addresses returned by the API is updated once a week
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners
  title: Adding self-hosted runners
  checked: '2026-12-13'
  expect:
  - You can add a self-hosted runner to a repository, an organization, or an enterprise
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
Uma empresa de software de saúde executa verificações de solicitações de pull em executores Linux hospedados pelo GitHub. Seu fluxo de trabalho de implantação também precisa acessar um registro privado de pacotes e um serviço de migração de banco de dados. A pessoa responsável pela infraestrutura precisa escolher entre capacidade hospedada pelo GitHub e autohospedada, controlar a configuração das ferramentas e manter credenciais de produção longe dos trabalhos de teste gerais.
:::

## O que você precisa saber

### Execução hospedada e autohospedada

Um executor é a máquina ou o ambiente de execução que recebe um trabalho. Os executores hospedados pelo GitHub são gerenciados pelo GitHub. Um fluxo de trabalho seleciona um executor por meio de `runs-on`, geralmente com rótulos como `ubuntu-24.04` ou `windows-2025`. O GitHub provisiona uma máquina virtual nova para cada trabalho hospedado e a remove quando o trabalho termina. A equipe não precisa corrigir o sistema operacional nem manter o aplicativo do executor.

Executores autohospedados são máquinas operadas pela sua organização, empresa ou repositório. Podem ser servidores físicos, máquinas virtuais ou um ambiente de nuvem compatível. Sua equipe controla os softwares instalados, a localização na rede e o ciclo de vida da máquina. A equipe também é responsável por atualizações, capacidade, monitoramento e limpeza. O estado persistente em uma máquina autohospedada pode afetar trabalhos posteriores. Portanto, considere que todo trabalho pode ser influenciado por código executado anteriormente, a menos que o executor seja redefinido ou isolado.

Escolha com base nos limites da carga de trabalho. Um executor hospedado padrão geralmente é adequado para tarefas comuns de compilação e teste que podem usar a imagem e o alcance de rede disponíveis. Um executor autohospedado pode acessar um sistema interno ou usar hardware especializado, mas essa conveniência amplia o limite de confiança. Não envie código não confiável de solicitações de pull para uma máquina com acesso à produção ou credenciais persistentes.

### Rótulos e roteamento

Um executor autohospedado é registrado com rótulos. Os fluxos de trabalho solicitam rótulos em `runs-on`; um trabalho só pode ser agendado quando um executor disponível corresponde ao conjunto solicitado. O rótulo `self-hosted` identifica máquinas autohospedadas, enquanto os rótulos de sistema operacional e arquitetura podem restringir ainda mais o posicionamento. Adicione um rótulo personalizado para um recurso, como `internal-package-network`, somente quando esse recurso existir e estiver documentado.

Os rótulos são indicações de roteamento, não uma política de segurança. Um rótulo não comprova que a máquina esteja atualizada, que um segredo esteja protegido ou que um repositório esteja autorizado a executar trabalhos nela. Use grupos de executores e políticas de acesso para controlar quais repositórios podem usar um conjunto de executores. Em seguida, use rótulos para selecionar o sistema operacional, a arquitetura ou o perfil de carga de trabalho necessários. Mantenha os dois controles alinhados quando um repositório mudar de equipe.

Executores maiores hospedados pelo GitHub oferecem mais capacidade computacional e recursos empresariais, como grupos de executores, dimensionamento automático e, para configurações compatíveis, intervalos de IP estáticos ou rede privada. Eles continuam sendo hospedados pelo GitHub. Um executor maior é um conjunto gerenciado que pode processar trabalhos simultâneos, e não uma máquina atribuída permanentemente. Portanto, um executor hospedado padrão e um executor maior têm recursos diferentes, mas ambos transferem para o GitHub a manutenção do sistema operacional.

### Provisionamento e capacidade

Para executores autohospedados, instale o aplicativo do executor em um sistema operacional compatível, registre-o no escopo pretendido de repositório, organização ou empresa e mantenha-o disponível para aceitar trabalhos. Planeje um processo de manutenção para atualizar os executores e os hosts. O monitoramento deve abranger o estado on-line, a pressão sobre o disco, o atraso na fila, a duração dos trabalhos e atividades inesperadas de processos ou da rede. Use executores efêmeros ou substituídos automaticamente em cargas de trabalho nas quais o estado persistente possa expor outro trabalho.

Escale de acordo com o trabalho enfileirado e a duração dos trabalhos. Uma única máquina sempre ligada pode ser suficiente para um repositório interno com pouco volume, mas cria uma fila e um ponto único de falha. Uma frota maior precisa de um limite máximo definido, responsabilidades claras e um mecanismo de dimensionamento automático ou substituição. Evite adicionar máquinas sem medir a demanda. Mais executores não corrigem um fluxo de trabalho que passa a maior parte do tempo baixando dependências ou aguardando serviços externos.

As imagens dos executores hospedados incluem ferramentas comuns, mas seu conteúdo pode mudar. Se um fluxo de trabalho depender de uma versão específica de uma ferramenta, instale-a ou selecione-a explicitamente e verifique a versão. Por exemplo, um trabalho de teste pode instalar uma versão fixada de um ambiente de execução usando a ação de configuração do fabricante e, em seguida, exibir a versão antes de executar a suíte. Uma imagem personalizada em um executor maior elegível pode reduzir o tempo gasto repetindo a configuração, mas a própria imagem precisa de correções, procedência verificável e uma frequência de reconstrução definida.

### Isolamento e permissões de trabalhos

Um executor executa código do fluxo de trabalho controlado pelo repositório. Um colaborador que pode modificar um fluxo de trabalho muitas vezes consegue fazer com que comandos sejam executados no executor. Isso é especialmente importante para máquinas autohospedadas conectadas a redes privadas. Separe os executores por nível de confiança. Não compartilhe um executor privilegiado de implantação com a validação de solicitações de pull públicas. Restrinja o acesso a grupos de executores aos repositórios que precisam dele e prefira conjuntos separados para implantação em produção, testes de integração internos e contribuições não confiáveis.

Use um `GITHUB_TOKEN` de curta duração com apenas as permissões necessárias ao trabalho. Defina permissões no nível do fluxo de trabalho ou do trabalho, como `contents: read`, e conceda uma permissão de implantação somente ao trabalho de implantação. Mantenha as credenciais de nuvem fora das imagens dos executores e das variáveis de ambiente do host. Prefira a federação OpenID Connect quando houver suporte do provedor de nuvem. Se um segredo for necessário, limite-o a um ambiente ou repositório e disponibilize-o somente ao trabalho que o utiliza.

### Tabela comparativa

| Opção | Uso típico | Responsabilidade operacional | Principal limite a revisar |
| --- | --- | --- | --- |
| Executor padrão hospedado pelo GitHub | Trabalhos gerais de compilação e teste | O GitHub mantém a imagem e o ciclo de vida do executor | Alterações na imagem, acesso à rede pública e intervalos de IP dos executores hospedados |
| Executor maior hospedado pelo GitHub | Maior demanda de recursos ou recursos de rede gerenciada | O GitHub gerencia o conjunto; a organização controla a configuração | Elegibilidade do plano, acesso ao grupo de executores e modo de rede |
| Executor autohospedado | Conectividade interna, hardware personalizado ou software especializado | Sua equipe corrige, monitora, escala e substitui os hosts | Confiança no repositório, alcance da rede, persistência e credenciais |

## Como funciona na prática

Uma equipe de plataforma começa movendo os testes comuns para um executor hospedado padrão. Um grupo separado de executores autohospedados executa testes de integração em um ponto de extremidade interno de preparação. O fluxo de trabalho deixa essa separação visível:

```yaml
name: Build and integration
on:
  pull_request:
  workflow_dispatch:

permissions:
  contents: read

jobs:
  unit:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-unit.sh

  integration:
    if: github.event_name == 'workflow_dispatch'
    runs-on: [self-hosted, linux, x64, staging-network]
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test-integration.sh
```

Este exemplo ilustra o roteamento, mas os fluxos de trabalho de produção devem fixar as ações de terceiros em SHAs completos de commits revisados, de acordo com a política da organização. A condição de acionamento manual não substitui os controles de acesso ao repositório. O trabalho de integração deve estar disponível somente para operadores e repositórios confiáveis, e seu executor não deve conter segredos de produção. Se as solicitações de pull precisarem de cobertura de integração, use um ambiente de preparação protegido e um conjunto de executores projetado para código não confiável ou disponibilize o serviço de teste por meio de uma rede de teste isolada.

Antes de registrar um executor, decida seu escopo. Um executor no nível do repositório é dedicado a um único repositório. Um executor no nível da organização pode atender repositórios selecionados por meio de grupos de executores. A administração no nível da empresa pode definir capacidade compartilhada e políticas entre organizações. Um escopo mais amplo aumenta a reutilização, mas também amplia o impacto de uma configuração incorreta. Registre quem pode alterar o acesso aos grupos, os rótulos, as imagens das máquinas e as regras de rede.

Para um executor autohospedado de implantação, use uma máquina efêmera ou um processo de redefinição confiável. O fluxo de trabalho deve obter a identidade de implantação imediatamente antes da implantação, usá-la na operação específica e descartá-la em seguida. A máquina não deve aceitar acesso interativo de grupos amplos de usuários. Restrinja o acesso de saída aos serviços necessários e mantenha um inventário da versão do executor e do estado das correções do host. Se a máquina ficar off-line, investigue o estado do serviço e o caminho de rede antes de aumentar os tempos limite do fluxo de trabalho.

Uma análise de capacidade deve considerar o tempo de espera na fila dos executores, a quantidade de trabalhos ativos e a utilização. Se os trabalhos esperarem enquanto todos os executores estiverem ocupados, aumente a capacidade ou reduza a demanda de trabalhos após verificar a causa. Se os executores estiverem ociosos, mas os trabalhos permanecerem na fila, examine a correspondência dos rótulos e o acesso aos grupos. Um trabalho que solicita `linux` e `arm64` não pode usar um executor que tenha apenas `linux` e `x64`. O histórico de execuções e os diagnósticos dos executores ajudam a distinguir falta de capacidade de incompatibilidade de roteamento.

:::predict Evidência: pull requests públicos precisam executar testes comuns, enquanto um operador confiável precisa que um job de integração acesse um serviço interno de staging; o runner self-hosted mantém estado persistente. Qual limite de runner é adequado?
Resposta: execute testes de pull requests não confiáveis em runners hospedados pelo GitHub e restrinja o grupo de runners self-hosted de staging a repositórios e operadores confiáveis, com execução limpa ou efêmera e sem credenciais de produção desnecessárias.
:::

```oca-lab
{
  "id": "ghactions-l-027-runner-trust-boundary",
  "type": "branch",
  "title": "Separe a validação pública da integração interna",
  "prompt": "Use as evidências sintéticas de acesso ao runner e da carga de trabalho para escolher um limite de confiança.",
  "start": "pool",
  "nodes": {
    "pool": {
      "prompt": "Pull requests públicos precisam de testes comuns. Um operador confiável precisa de um job de integração na rede interna de staging, e o runner self-hosted mantém estado persistente. O que a equipe de plataforma deve fazer?",
      "choices": [
        {
          "label": "Use runners hospedados pelo GitHub para testes de pull requests não confiáveis e um grupo self-hosted separado e restrito para o job confiável de staging.",
          "verdict": "best",
          "outcome": "O caminho para a rede interna não fica exposto a código arbitrário de pull requests.",
          "explain": "Separe os pools de runner por nível de confiança e necessidade da carga de trabalho.",
          "next": "route"
        },
        {
          "label": "Execute as duas cargas no mesmo runner self-hosted porque ele já tem as ferramentas necessárias.",
          "verdict": "avoid",
          "outcome": "Código não confiável pode executar perto de conectividade interna e estado persistente.",
          "explain": "Conveniência não justifica compartilhar um limite de runner privilegiado."
        }
      ]
    },
    "route": {
      "prompt": "O job de staging continua na fila embora um runner self-hosted esteja online. O job solicita `linux`, `x64` e `staging-network`; o runner tem apenas `linux` e `x64`. O que deve ser verificado?",
      "choices": [
        {
          "label": "Remover todos os rótulos e conceder a todos os repositórios acesso ao grupo de runners.",
          "verdict": "avoid",
          "outcome": "O job pode ser encaminhado de forma ampla sem comprovar a capacidade de staging nem a confiança.",
          "explain": "Mantenha os rótulos de encaminhamento e o acesso dos repositórios restritos e alinhados."
        },
        {
          "label": "Verifique se o runner está autorizado por meio do grupo e tem todos os rótulos solicitados, inclusive a capacidade de staging documentada.",
          "verdict": "best",
          "outcome": "O descompasso de encaminhamento e o limite de acesso ao repositório são revisados.",
          "explain": "Todos os rótulos solicitados devem corresponder, e os rótulos não substituem a autorização do grupo de runners."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Tratar rótulos como controle de acesso. Os rótulos selecionam máquinas compatíveis, enquanto os grupos de executores e as políticas do repositório controlam quem pode usá-las.
- Executar código de bifurcações ou de solicitações de pull públicas em um executor interno persistente. Separe os limites de confiança e evite expor acesso à rede privada a trabalhos não confiáveis.
- Presumir que as imagens hospedadas pelo GitHub são imutáveis. Selecione ou instale explicitamente as versões necessárias das ferramentas e confira a versão no registro do trabalho.
- Instalar credenciais de produção em uma imagem de executor. Obtenha credenciais com escopo limitado durante a execução e prefira a federação de curta duração quando disponível.
- Escalar a frota antes de medir as filas. Verifique se os executores compatíveis estão on-line e se os fluxos de trabalho solicitam os rótulos corretos.
- Usar um único conjunto de executores para todos os ambientes. Separe o trabalho de implantação com alto nível de confiança do trabalho comum de compilação e teste.
:::

:::exam-lens Foco no exame
- Escolher execução hospedada ou autohospedada de acordo com os requisitos de gerenciamento, hardware e rede.
- Explicar o que os rótulos `runs-on` fazem e por que não substituem controles de acesso.
- Identificar as responsabilidades operacionais associadas aos executores autohospedados.
- Selecionar o escopo e os grupos de executores para limitar o acesso dos repositórios.
- Reconhecer por que máquinas efêmeras e conjuntos separados por nível de confiança reduzem a exposição entre trabalhos.
:::

## Resumo

- Os executores hospedados transferem para o GitHub o gerenciamento do sistema operacional e do ciclo de vida do executor.
- Os executores autohospedados oferecem controle e conectividade, com responsabilidades adicionais de correção e segurança.
- Os rótulos encaminham trabalhos para executores compatíveis; os grupos controlam o acesso dos repositórios.
- Proteja executores persistentes e conectados à rede contra código não confiável dos fluxos de trabalho.
- Meça as filas e a utilização antes de alterar a capacidade dos executores.
