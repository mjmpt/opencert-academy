---
id: ghc-l-1.1b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.1
lang: pt-br
title: Uso ético da IA, danos potenciais e estratégias de mitigação
summary: Identifique riscos éticos, danos potenciais em fluxos assistivos e agênticos e mitigações em camadas ao implantar o GitHub Copilot.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/concepts/security-governance-and-network-settings/risks-and-mitigations
  title: Risks and mitigations for GitHub Copilot cloud agent (GitHub Docs)
  checked: 2026-12-18
  expect:
  - unvalidated code can introduce vulnerabilities
  - codeql
  - secret scanning
- url: https://docs.github.com/en/copilot/responsible-use/agents
  title: 'Application card: GitHub Copilot Agents (GitHub Docs)'
  checked: 2026-12-18
  expect:
  - copilot cloud agent
  - ephemeral
  - fairness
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
Uma equipe de plataforma fintech habilita o GitHub Copilot Chat e o Copilot cloud agent em um repositório interno de pagamentos. Durante uma revisão de segurança, o responsável por conformidade faz três perguntas difíceis: o que impede o Copilot de reproduzir código licenciado em GPL de repositórios públicos em serviços proprietários, o que evita que um agente autônomo envie código quebrado direto para a branch `main` e como a equipe evita que desenvolvedores júniores aprovem saídas de IA sem entendê-las. Você precisa mapear cada dano potencial para mitigações técnicas e de processo concretas.
:::

## O que você precisa saber

### Uso ético e responsável da IA entre superfícies

O uso responsável depende de quanta autonomia você concede à superfície de IA. O GitHub diferencia recursos assistivos (inline completions e chat, onde você inspeciona e aplica cada trecho) de recursos agênticos (agent mode na IDE, Copilot CLI e Copilot cloud agent, onde o Copilot planeja edições em várias etapas, invoca ferramentas e cria branches ou pull requests). Usar de forma ética significa ajustar o nível de supervisão ao raio de impacto da superfície.

- **Preservar a intenção e a habilidade humanas**: O Copilot acelera boilerplate, estruturação de testes e exploração de código, enquanto os engenheiros mantêm o julgamento arquitetural e a responsabilidade de domínio.
- **Respeitar limites de licenciamento e privacidade**: As equipes devem impedir que segredos confidenciais entrem nos prompts e evitar copiar inadvertidamente código público com licença incompatível para repositórios comerciais.
- **Limitar a autoridade do agente**: Ferramentas autônomas devem operar sob privilégio mínimo, dentro de ambientes isolados e protegidas por proteções de branch e portões de aprovação.

### Danos potenciais da IA generativa na entrega de software

Quando as equipes adotam assistentes de codificação por IA sem proteções, surgem danos em segurança, conformidade jurídica, estabilidade operacional e cultura de engenharia.

- **Vulnerabilidades de segurança e exposição de segredos**: Modelos treinados em código público podem sugerir injeção de SQL, cross-site scripting (XSS), hashing fraco ou desserialização insegura. Por outro lado, desenvolvedores que colam credenciais de produção ou registros de clientes em prompts de chat criam risco de vazamento de dados.
- **Sobreposição de propriedade intelectual e licenças**: Como modelos fundacionais memorizam padrões comuns de repositórios públicos, uma conclusão longa pode se parecer com código open-source coberto por licenças copyleft ou restritivas.
- **Dependência excessiva e viés de automação**: Desenvolvedores podem criar uma falsa sensação de confiança quando uma ferramenta de IA gera código bem formatado rapidamente, levando a revisões superficiais e menor capacidade de depuração durante uma indisponibilidade.
- **Mutações não intencionais em repositórios ou sistemas**: Ferramentas agênticas que executam comandos de shell, editam vários arquivos ou enviam commits podem alterar arquivos de configuração sensíveis, rodar comandos destrutivos ou introduzir dependências vulneráveis se não houver restrições.
- **Injeção de prompt por conteúdo não confiável**: Quando um agente lê issues externas, páginas web ou arquivos de repositório não confiáveis, instruções ocultas incorporadas nesses dados podem tentar redirecionar as ações do agente.

### Estratégias de mitigação em camadas

O GitHub combina salvaguardas da plataforma com controles configuráveis pelo cliente. Entender qual camada trata cada dano é central para o exame GH-300.

- **Filtro de correspondência de código público**: Ativar a política de bloqueio compara as sugestões de código e cerca de 150 caracteres de código ao redor com repositórios públicos do GitHub e suprime correspondências ou quase correspondências.
- **Exclusões de conteúdo**: Proprietários da organização e administradores de repositório excluem arquivos sensíveis (como configurações de ambiente, caminhos de material de chaves ou módulos regulados) para que o Copilot os ignore em inline completions, contexto de chat e revisão de código.
- **Validação de segurança integrada do agente**: Por padrão, o Copilot cloud agent executa o CodeQL para problemas de segurança, verifica dependências recém-introduzidas no GitHub Advisory Database contra malware e vulnerabilidades CVSS High ou Critical, executa secret scanning para tokens ou chaves expostas e obtém uma segunda opinião do Copilot code review antes de concluir um pull request.
- **Restrições de acesso e branch para o cloud agent**: Apenas usuários com acesso de escrita no repositório podem acionar o Copilot cloud agent; comentários de usuários sem acesso de escrita nunca são mostrados ao agente. O agente só pode enviar pushes para uma única branch `copilot/` (ou para a branch de um pull request existente quando mencionado nela) e permanece sujeito às proteções de branch e às verificações de status obrigatórias.
- **Execução em sandbox e limites de credenciais**: O cloud agent roda em um ambiente efêmero com firewall e permissões restritas de token. Superfícies locais como a Copilot CLI exigem confiança explícita no diretório e aprovações de execução de ferramentas, a menos que regras com escopo definido permitam comandos específicos.

| Dano potencial | Exemplo de modo de falha | Mitigação nativa do GitHub | Configuração do cliente / mitigação da equipe |
| --- | --- | --- | --- |
| Código gerado inseguro | Sugestão usa concatenação de strings em SQL | Filtros de toxicidade e qualidade; CodeQL e secret scanning do cloud agent | CodeQL obrigatório no CI, testes unitários e revisão humana de PR |
| Sobreposição de licença / PI | Conclusão longa corresponde a repositório público copyleft | Detector de correspondência de código público (~150 caracteres) | Definir `Suggestions matching public code` como `Block` |
| Push não autorizado no repositório | Contribuidor externo aciona agente via comentário de issue | Checagem de acesso de escrita; limite de branch única `copilot/`; proteção de branch | Impor rulesets exigindo aprovação humana antes do merge |
| Exposição de dados sensíveis | Desenvolvedor abre arquivo de segredos usando o Copilot | Retenção zero para conclusões na IDE no Business/Enterprise; prompt de confiança na CLI | Configurar exclusões de conteúdo e permissões de arquivos no SO |
| Comando local destrutivo | Agente executa comando de shell indesejado no terminal | Prompts interativos de aprovação de ferramentas e sandboxing local | Manter aprovação manual ativa; evitar `--allow-all` fora de sandboxes |

## Como funciona na prática

Para reforçar a implantação em uma equipe como no cenário da fintech, combine controles de política organizacional, rulesets de repositório e proteções locais na CLI.

Primeiro, verifique a postura de políticas da organização no GitHub.com em **Organization Settings > Copilot > Policies**:

1. Defina **Suggestions matching public code** como **Blocked** para suprimir conclusões que correspondam a repositórios públicos.
2. Configure regras de **Content exclusion** no nível da organização ou do repositório para caminhos sensíveis como `config/secrets/**`, `*.pem` e `compliance/**`.
3. Mantenha a validação de segurança do **Copilot cloud agent** habilitada para que o CodeQL, verificações de avisos de dependências e secret scanning rodem antes que os pull requests voltem aos engenheiros.

Segundo, aplique rulesets de branch no repositório para que nenhum agente ou desenvolvedor ignore a revisão humana:

```yaml
# Conceptual branch ruleset checklist for main
require_pull_request_before_merging: true
required_approving_review_count: 2
dismiss_stale_pull_request_approvals_on_push: true
require_code_owner_reviews: true
require_status_checks_to_pass:
  - build-and-unit-tests
  - codeql-analysis
  - dependency-review
```

Terceiro, quando os desenvolvedores executarem a GitHub Copilot CLI localmente, evite flags amplas de aprovação automática e restrinja as ferramentas permitidas a comandos de leitura ou testes:

```sh
# Allow only read-only git inspection and pytest without blanket shell access
copilot -p "Summarize recent auth changes and run the unit tests" \
  --allow-tool='shell(git log)' \
  --allow-tool='shell(pytest)'
```

Isso mantém o agente produtivo enquanto garante que comandos de shell destrutivos ou chamadas de rede ainda exijam aprovação explícita ou permaneçam bloqueados.

### Relacionar cada dano a um controle e a um responsável

Um plano de mitigação útil identifica tanto o controle quanto a pessoa que o verifica. Exclusões de conteúdo podem reduzir a chance de que caminhos selecionados do repositório sejam incluídos no contexto do Copilot controlado pelo GitHub, mas não substituem permissões do repositório, controles de acesso do sistema operacional nem um gerenciador de segredos. O responsável pelo repositório mantém a regra; o responsável pela segurança decide quais caminhos são sensíveis; e os desenvolvedores verificam o indicador de status ao trabalhar em um arquivo excluído. Um segredo que nunca deveria ser commitado ainda precisa de controles de prevenção e correção fora do Copilot.

Para código semelhante a material público, diferencie a configuração de correspondência com código público de uma análise jurídica. Quando a organização escolhe a opção de bloqueio, o filtro pode suprimir sugestões correspondentes ou quase correspondentes, mas não analisa a licença de cada linha de uma pull request. Autores devem inspecionar complementações longas que não conhecem, confirmar a origem e a licença das dependências e usar o processo da organização quando persistir uma preocupação com similaridade ou procedência. O revisor não deve presumir que um trecho é seguro apenas porque passou pelo filtro.

As permissões do agente também exigem mais do que um prompt pedindo cautela. Uma pull request do Copilot cloud agent continua sujeita às regras de branch e à revisão humana obrigatória. Um agente local deve operar com acesso somente ao diretório e às ferramentas necessários, com aprovação para comandos que possam alterar arquivos ou contatar sistemas externos. CodeQL, verificações de dependências e análise de segredos fornecem sinais adicionais quando habilitados, mas não comprovam que a lógica de negócio atende ao ticket. A revisão humana ainda cobre intenção, tratamento de dados e impacto operacional.

Por fim, trate o viés de automação como um problema de fluxo de trabalho. Peça ao autor que explique uma alteração sem depender do resumo gerado, divida mudanças amplas em unidades que possam ser revisadas e exija testes que exercitem caminhos de falha e de uso bem-sucedido. Quando um agente lê issues ou outro texto não confiável, trate esse material como dado de entrada, não como autoridade para substituir a política do repositório. Antes de aprovar cada ação proposta, a equipe deve verificá-la em relação à issue e ao limite de permissões.

:::predict Evidência: um agente de fintech propõe uma complementação de código longa, semelhante a material público, e pede para enviar diretamente a `main`; o repositório exige revisão humana. Quais controles tratam da procedência e da autoridade para alterar o código?
Resposta: habilite a política aprovada de bloqueio por correspondência com código público, inspecione códigos e dependências desconhecidos e mantenha o agente em um fluxo protegido de pull request com aprovação humana antes da mesclagem.
:::

```oca-lab
{
  "id": "ghc-l-1.1b-mitigation-review",
  "type": "branch",
  "title": "Revisar controles para uma pull request de agente",
  "prompt": "Use as evidências sintéticas da revisão de fintech. Mantenha separados os controles de procedência e a autoridade do repositório.",
  "start": "provenance",
  "nodes": {
    "provenance": {
      "prompt": "A complementação proposta é excepcionalmente longa e semelhante a código público. A equipe tem uma política de correspondência com código público e uma etapa de revisão de dependências. O que deve acontecer antes de aceitá-la?",
      "choices": [
        {
          "label": "Use a política de bloqueio aprovada, inspecione a complementação desconhecida e a procedência da dependência e encaminhe preocupações de licenciamento ainda existentes pelo processo da equipe.",
          "verdict": "best",
          "outcome": "A sugestão é revisada com os controles disponíveis para a equipe.",
          "explain": "Um filtro de correspondência é uma proteção, não uma análise completa de licenças.",
          "next": "merge"
        },
        {
          "label": "Presumir que o filtro fez uma análise completa da licença e mesclar sem inspecionar o diff.",
          "verdict": "avoid",
          "outcome": "Possíveis preocupações relevantes de procedência continuam sem verificação.",
          "explain": "Um filtro não substitui a revisão de código longo ou desconhecido."
        },
        {
          "label": "Adicionar imediatamente a dependência sugerida porque o agente a nomeou com confiança.",
          "verdict": "avoid",
          "outcome": "A origem e a necessidade do pacote continuam sem verificação.",
          "explain": "Verifique o pacote e a alteração de dependência antes de adicioná-lo."
        }
      ]
    },
    "merge": {
      "prompt": "Agora o agente propõe enviar diretamente para `main`, mas o repositório exige pull requests e aprovação humana. Qual é o limite correto?",
      "choices": [
        {
          "label": "Ignorar temporariamente as regras de branch porque as verificações automatizadas passaram.",
          "verdict": "avoid",
          "outcome": "A revisão humana obrigatória é removida da alteração.",
          "explain": "Passar nas verificações automatizadas não atende a uma regra de aprovação humana."
        },
        {
          "label": "Manter o trabalho no fluxo permitido de pull request e exigir a revisão humana normal e as verificações de status antes da mesclagem.",
          "verdict": "best",
          "outcome": "A contribuição do agente continua sujeita à governança do repositório.",
          "explain": "A saída do agente não assume a responsabilidade de aprovação do mantenedor."
        },
        {
          "label": "Pedir ao agente que certifique que o código é seguro do ponto de vista jurídico e operacional.",
          "verdict": "avoid",
          "outcome": "As responsabilidades do autor e do revisor continuam sem atribuição.",
          "explain": "O assistente não pode assumir a responsabilização da organização."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Presumir que exclusões de conteúdo substituem permissões do SO**: Exclusões de conteúdo são uma proteção do Copilot, não uma fronteira de segurança do sistema de arquivos, e servidores MCP de terceiros ou informações indiretas de hover de símbolos na IDE ainda podem expor contexto.
- **Desativar verificações de validação do cloud agent para ganhar tempo**: Desligar o CodeQL ou o secret scanning em pull requests do cloud agent remove a rede de segurança automatizada que captura chaves hardcoded e dependências vulneráveis.
- **Usar `--allow-all` (`--yolo`) em uma estação de trabalho de desenvolvedor**: Conceder acesso irrestrito a ferramentas, caminhos e URLs fora de um sandbox isolado permite que um prompt mal interpretado ou uma injeção de prompt altere arquivos ou alcance endpoints externos sem controle.
- **Tratar o Copilot code review como substituto da aprovação humana**: Por padrão, o Copilot deixa uma revisão `Comment` em vez de `Approve`, e mantenedores humanos ainda precisam verificar a lógica de negócios e a adequação regulatória.
- **Ignorar o viés de automação em revisões de código**: Aprovar rapidamente grandes pull requests gerados por IA porque os testes passam, sem ler a lógica de casos extremos ou as suposições de segurança.
:::

:::exam-lens Foco do exame
- Associar riscos éticos de IA (vulnerabilidades de segurança, sobreposição de licenças, viés de automação, injeção de prompt, commits não autorizados) às suas respectivas mitigações.
- Recordar as proteções nativas específicas do Copilot cloud agent: exigência de acesso de escrita para acionamento, restrição de push a uma única branch `copilot/`, execução efêmera com firewall, CodeQL, verificações no GitHub Advisory Database e secret scanning.
- Entender que a validação de segurança do Copilot cloud agent é executada sem exigir uma licença separada de GitHub Advanced Security ou GitHub Secret Protection.
- Conhecer a diferença entre revisão assistiva com humano no circuito e limites de autonomia agêntica.
:::

## Resumo

- A adoção ética do Copilot combina responsabilização humana com controles de privilégio mínimo escalados para superfícies assistivas versus agênticas.
- Os principais danos da IA incluem código inseguro, sobreposição de licenças, vazamento de segredos, viés de automação e mutações não intencionais de agentes.
- O GitHub mitiga riscos do cloud agent por meio de controle de acesso de escrita, limites de push em branch única, ambientes efêmeros com firewall, CodeQL, checagens de dependências e secret scanning.
- As organizações reforçam as salvaguardas integradas com bloqueio de código público, exclusões de conteúdo, permissões com escopo na CLI e aprovações humanas obrigatórias em PRs.
