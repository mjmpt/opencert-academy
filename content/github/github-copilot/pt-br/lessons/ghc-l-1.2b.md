---
id: ghc-l-1.2b
exam: github-copilot
exam_version: skills measured as of August 7, 2026
objective_ids:
- ghc-1.2
lang: pt-br
title: Operando o GitHub Copilot com responsabilidade em fluxos de equipe
summary: Estabeleça governança de equipe, responsabilidade de revisão com humano no circuito, limites de aprovação de agentes e práticas de transparência
  para operações com o Copilot.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/tutorials/review-ai-generated-code
  title: Review AI-generated code (GitHub Docs)
  checked: 2026-12-18
  expect:
  - human expertise
  - pull requests
  - best practices
- url: https://docs.github.com/en/copilot/get-started/enterprise-ai-governance
  title: Adopting GitHub Copilot in your enterprise (GitHub Docs)
  checked: 2026-12-26
  expect:
  - governance controls
  - audit logs
  - getting approval of GitHub Copilot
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
Seis meses após implantar o GitHub Copilot Business, uma empresa de SaaS vê o volume de pull requests dobrar, enquanto os revisores reclamam de pull requests gigantes de 1.500 linhas assistidos por IA que misturam refatoração, novos recursos e testes gerados em um único commit. Um engenheiro também pergunta se o Copilot code review pode satisfazer a regra de conformidade de dois revisores do repositório para que revisores humanos não precisem olhar mudanças rotineiras. Você precisa definir práticas responsáveis de operação para a organização de engenharia.
:::

## O que você precisa saber

### Responsabilidade humana e propriedade da revisão

Operar o GitHub Copilot com responsabilidade significa manter engenheiros humanos responsáveis em cada ponto de decisão. Nem as sugestões inline do Copilot nem o Copilot cloud agent assumem propriedade jurídica, de segurança ou operacional do código mesclado. Em uma equipe, o autor do pull request continua responsável por compreender cada linha que envia, explicar por que o design se encaixa no sistema e confirmar que as verificações automatizadas refletem requisitos reais.

- **Padrões do Copilot code review**: Por padrão, o Copilot code review publica uma revisão `Comment` em vez de `Approve` ou `Request changes`, portanto não conta para as aprovações humanas exigidas nas proteções de branch. Mesmo quando configurado para aprovar, equipes reguladas mantêm obrigatórias as aprovações humanas de code owners para branches de produção.
- **Pull requests pequenos e revisáveis**: A codificação em alta vazão com IA facilita gerar diffs enormes. Equipes responsáveis aplicam pull requests pequenos e com escopo definido para que revisores humanos possam inspecionar de verdade a lógica, o tratamento de erros e os limites de segurança, em vez de passar os olhos por milhares de linhas.
- **Transparência nos fluxos de trabalho**: As equipes documentam onde a assistência de IA é aprovada, compartilham custom instructions no controle de versão (`.github/copilot-instructions.md`) e preservam a visibilidade de auditoria para ações agênticas.

### Controlando operações e permissões agênticas

À medida que as equipes passam de conclusões inline para agent mode, Copilot CLI e Copilot cloud agent, a operação responsável exige proteções operacionais explícitas.

- **Pontos de verificação com humano no circuito**: No agent mode da IDE e na Copilot CLI, os desenvolvedores revisam os planos propostos antes da execução (usando Plan mode ou `/plan`), inspecionam diffs de arquivos em streaming e confirmam comandos de terminal antes da execução, a menos que listas de permissão restritas sejam explicitamente aprovadas.
- **Ambientes com escopo para o cloud agent**: Para o Copilot cloud agent, rulesets de repositório governam branches protegidas, e administradores controlam configuração personalizada de ambiente, regras de firewall e listas de permissão de servidores MCP para que agentes não possam exfiltrar tokens nem chamar APIs externas não aprovadas.
- **Auditabilidade e governança de políticas**: Administradores da empresa e da organização monitoram alterações de políticas, atribuições de assentos e atividade de agentes no GitHub.com por meio do log de auditoria (retido por 180 dias e passível de envio em streaming para um SIEM), lembrando que prompts locais da IDE não são registrados no log de auditoria corporativo.

### Alinhando normas de equipe, custom instructions e feedback

A operação responsável funciona melhor quando os padrões vivem no repositório em vez de depender da memória informal. As equipes codificam regras arquiteturais, APIs proibidas, expectativas de testes e checklists de revisão em `.github/copilot-instructions.md` e `.github/instructions/*.instructions.md`. Quando o Copilot faz sugestões úteis ou inúteis no GitHub.com ou em IDEs compatíveis (quando a coleta de feedback é permitida pela política da organização), os engenheiros enviam avaliações de positivo ou negativo sem colar dados confidenciais, e os líderes analisam métricas de uso do Copilot junto com taxas de defeitos e tempos de ciclo de PR, em vez de medir linhas brutas de código geradas.

| Área operacional | Prática descontrolada de IA | Prática responsável de equipe com Copilot | Mecanismo de governança |
| --- | --- | --- | --- |
| Dimensionamento de pull request | Despejos de 1.500 linhas de IA misturando edições sem relação | PRs pequenos, de propósito único, com revisão humana de resumo | Templates de PR e normas de revisão da equipe |
| Autoridade de aprovação | Depender de revisão por IA para fazer merge na `main` | Aprovações humanas de code owners obrigatórias junto com checagens de CI | Rulesets de branch do repositório |
| Execução de agente | `--allow-all` amplo em terminais locais | Planejar primeiro, aprovações manuais ou `--allow-tool` com escopo restrito | Modos de permissão da CLI e configurações gerenciadas corporativas |
| Padrões de codificação da equipe | Cada desenvolvedor cria prompts de forma avulsa | Arquivos compartilhados de instruções e prompts no controle de versão | `.github/copilot-instructions.md` e `.github/prompts/` |
| Monitoramento de conformidade | Rastrear apenas taxa de aceitação ou linhas geradas | Revisar logs de auditoria, alertas de SIEM e métricas de defeitos e segurança | Log de auditoria corporativo (`180` dias) e streaming para SIEM |

## Como funciona na prática

Coloque operações responsáveis em ação por meio de padrões de repositório, templates de PR e checagens de governança administrativa.

Primeiro, adicione uma seção concisa em `.github/pull_request_template.md` para que os autores confirmem a validação de código assistido por IA antes de solicitar revisão:

```markdown
## Validation Checklist
- [ ] I reviewed all lines in this diff, including any AI-generated or agent-edited code.
- [ ] Unit and integration tests cover edge cases and failure paths, not just happy paths.
- [ ] No secrets, tokens, or new unvetted dependencies were introduced.
- [ ] Local build, linter, and security checks passed.
```

Segundo, padronize as expectativas da equipe em `.github/copilot-instructions.md` para que o Copilot respeite proteções operacionais automaticamente no VS Code, JetBrains, CLI e Copilot code review:

```markdown
# Team Engineering Standards
- Keep changes tightly scoped to the requested issue; avoid unrelated refactoring in the same diff.
- Require explicit error handling and structured logging without sensitive user fields.
- Flag any new external package or network call for security review before use.
```

Terceiro, verifique a prontidão organizacional e de auditoria usando a sintaxe de busca do log de auditoria do GitHub no GitHub.com (`Enterprise Settings > Audit log` ou `Organization Settings > Audit log`):

```text
action:copilot
actor:Copilot
```

Filtrar por `action:copilot` revela alterações de políticas ou assentos (como `copilot.cfb_seat_assignment_created`), enquanto `actor:Copilot` rastreia ações agênticas no GitHub.com. Enviar esses eventos em streaming para o seu SIEM preserva o histórico além da janela de retenção de 180 dias do log de auditoria do GitHub.

### Tornar a governança visível em cada transferência

O autor, o revisor, o responsável pelo repositório e o administrador da organização têm responsabilidades diferentes. O autor entende e explica cada linha enviada. Os revisores avaliam o design e os testes. Os responsáveis pelo repositório configuram a proteção de branches e mantêm as instruções do repositório. Os administradores da organização decidem quais recursos do Copilot e configurações de feedback estão disponíveis. Um fluxo claro atribui cada verificação a um desses papéis, em vez de presumir que uma revisão de IA ou um status aprovado assumiu a responsabilidade.

Uma alteração de 1,500 linhas que mistura refatoração, recursos e testes gerados deve ser dividida, quando for prático, em pull requests que possam ser revisadas de forma independente. A divisão ajuda os revisores a relacionar cada alteração a um requisito e facilita localizar uma regressão. Se não for seguro separar o trabalho, o autor ainda pode agrupar commits relacionados, fornecer um resumo preciso e identificar os arquivos e testes de maior risco. Os testes gerados devem ser inspecionados para confirmar que verificam resultados importantes, e não apenas a saída atual do código.

Use instruções do repositório para manter expectativas estáveis, como versões de runtime compatíveis, bibliotecas aprovadas, comandos de build e registros proibidos. Use arquivos de instruções específicos por caminho quando diretórios diferentes precisarem de regras diferentes. Esses arquivos fornecem contexto ao Copilot, mas não substituem verificações do compilador, regras de branch ou controles de acesso. Um modelo de pull request pode pedir ao autor que confirme a leitura do diff, a execução das verificações relevantes e a declaração de novas dependências. Mantenha a lista curta o bastante para ser preenchida, não copiada mecanicamente.

Um registro de auditoria pode ajudar o administrador a revisar alterações de políticas, eventos de atribuição de licenças e atividade de agentes no GitHub.com. Ele não fornece uma transcrição de todos os prompts do IDE local. Evite definir um objetivo de monitoramento que presuma que esses prompts são capturados. Combine eventos de auditoria disponíveis com registros de revisão de pull request, resultados de CI, relatórios de defeitos e achados de segurança. As métricas devem ajudar a equipe a descobrir controles fracos, não recompensar mais linhas geradas ou mesclagens mais rápidas em detrimento de uma revisão cuidadosa.

:::predict Evidência: uma pull request de 1,500 linhas mistura refatoração e recursos, e o repositório exige duas aprovações humanas; a revisão do Copilot publica por padrão uma revisão `Comment`. O que a equipe deve fazer?
Resposta: divida o trabalho em alterações de escopo limitado sempre que prático, mantenha as aprovações humanas exigidas e peça ao autor e aos revisores que inspecionem o diff e as evidências de teste relevantes.
:::

```oca-lab
{
  "id": "ghc-l-1.2b-review-governance",
  "type": "branch",
  "title": "Manter revisáveis as alterações assistidas por IA",
  "prompt": "Use as evidências sintéticas da pull request e das aprovações do repositório para escolher um fluxo revisável.",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Uma pull request de 1,500 linhas mistura uma refatoração, um novo recurso e testes gerados. Os revisores não conseguem identificar rapidamente a alteração de comportamento. O que o autor deve fazer?",
      "choices": [
        {
          "label": "Manter o diff completo e pedir ao Copilot que o resuma como único material de revisão.",
          "verdict": "avoid",
          "outcome": "A lógica subjacente e as asserções de teste continuam sem exame.",
          "explain": "Um resumo ajuda na navegação, mas não substitui a leitura do diff."
        },
        {
          "label": "Dividir em pull requests de escopo limitado quando for seguro e explicar na descrição os arquivos e testes que não puderem ser separados.",
          "verdict": "best",
          "outcome": "Os revisores conseguem relacionar cada alteração ao requisito e às evidências.",
          "explain": "Um escopo menor ajuda os revisores a inspecionar o comportamento em vez de passar rapidamente por um diff sem relação.",
          "next": "approval"
        },
        {
          "label": "Remover os testes gerados para encurtar o diff sem verificar sua finalidade.",
          "verdict": "avoid",
          "outcome": "Uma cobertura útil pode ser perdida e o código continua sem verificação.",
          "explain": "Inspecione as asserções e mantenha testes que validem requisitos relevantes."
        }
      ]
    },
    "approval": {
      "prompt": "A revisão do Copilot publicou uma revisão `Comment`, mas as regras de branch exigem duas aprovações humanas. A pull request pode ser mesclada apenas com essa revisão?",
      "choices": [
        {
          "label": "Sim. Trate qualquer comentário automatizado de revisão como uma das aprovações humanas exigidas.",
          "verdict": "avoid",
          "outcome": "O requisito de aprovação configurado não foi atendido.",
          "explain": "O estado da revisão e a identidade do revisor são importantes para a regra de branch."
        },
        {
          "label": "Sim, se o CI estiver verde, pois as verificações automatizadas substituem a revisão.",
          "verdict": "avoid",
          "outcome": "A segunda revisão humana ainda está faltando.",
          "explain": "As evidências do CI e a aprovação humana cumprem funções diferentes."
        },
        {
          "label": "Não. Mantenha as duas aprovações humanas exigidas e verifique as checagens e a explicação do autor antes da mesclagem.",
          "verdict": "best",
          "outcome": "O limite de aprovação declarado pelo repositório é mantido.",
          "explain": "Uma revisão Comment padrão não satisfaz o requisito de aprovação humana."
        }
      ]
    }
  }
}
```

:::warning Armadilhas comuns
- **Medir o sucesso do Copilot apenas por linhas de código aceitas**: Alto volume de aceitação sem acompanhar bugs escapados, achados de segurança ou latência de revisão recompensa diffs inchados e não revisados.
- **Deixar o Copilot code review substituir a revisão humana por pares**: Revisões automatizadas por IA encontram muitos bugs rapidamente, mas não entendem o apetite a risco organizacional nem trade-offs de negócio.
- **Permitir que agentes rodem sem controle em arquivos não relacionados**: Pular `/plan` ou deixar de limitar conjuntos de trabalho produz diffs espalhados que esgotam a atenção do revisor.
- **Presumir que o log de auditoria corporativo captura prompts locais da IDE**: O log de auditoria registra mudanças de políticas, eventos de assentos e ações de agentes no GitHub.com, não os prompts individuais digitados no editor local do desenvolvedor.
- **Habilitar recursos em preview em repositórios regulados sem avaliação**: Recursos em preview podem mudar de comportamento ou não ter cobertura completa de políticas; teste-os primeiro em repositórios fora de produção.
:::

:::exam-lens Foco do exame
- Saber que desenvolvedores humanos mantêm a responsabilidade pelo código assistido por IA e que o Copilot code review publica por padrão revisões `Comment` que não contornam aprovações humanas obrigatórias.
- Identificar como as equipes operam o Copilot com segurança: PRs pequenos e com escopo definido, custom instructions compartilhadas, rulesets de branch, aprovações de agente com humano no circuito e logs de auditoria apoiados por SIEM.
- Distinguir o que o log de auditoria do GitHub registra (mudanças de políticas, atribuições de assentos, atividade de agentes no GitHub.com por 180 dias) do que ele exclui (texto de prompts locais na IDE).
- Entender por que planejar antes da execução do agente e manter proteções do repositório no controle de versão evita desvios na equipe.
:::

## Resumo

- A operação responsável do Copilot exige responsabilização humana, PRs pequenos e revisáveis e aprovações humanas obrigatórias em branches protegidas.
- As equipes codificam normas de arquitetura, segurança e testes em custom instructions compartilhadas do repositório e checklists de PR.
- Fluxos agênticos permanecem seguros por meio de prévias com `/plan`, permissões com escopo de ferramentas, rulesets de branch e ambientes em nuvem controlados.
- Administradores monitoram a postura de governança com logs de auditoria (`action:copilot`, `actor:Copilot`), streaming para SIEM e métricas de qualidade em vez de volume bruto de código.
