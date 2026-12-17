---
exam: github-actions
lang: pt-br
domain_names:
  gha-author: "Criação e gestão de fluxos de trabalho"
  gha-consume: "Uso e diagnóstico de fluxos de trabalho"
  gha-actions: "Criação e manutenção de ações"
  gha-enterprise: "Gestão empresarial do GitHub Actions"
  gha-secure: "Segurança e otimização da automação"
level: Associado
summary: Crie, solucione problemas e proteja fluxos de trabalho do GitHub Actions e ações reutilizáveis entre repositórios.
audience: Administradores e desenvolvedores que estão se preparando para a certificação GitHub Actions e sabem ler YAML e
  revisar alterações em repositórios.
goal: Rastreie uma execução desde o evento que a aciona até seus artefatos e escolha controles que protejam executores compartilhados,
  credenciais e lançamentos.
topics:
- Eventos, sintaxe de fluxos de trabalho, tarefas e fluxos de trabalho reutilizáveis
- Registros de execução, artefatos e solução de problemas
- Metadados de ações, entradas, saídas e controle de versões
- Políticas da organização e gerenciamento de executores
- Permissões de token, controles da cadeia de suprimentos e eficiência dos fluxos de trabalho
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Learn how to avoid duplication when creating a workflow by reusing existing workflows
---

Um fluxo de trabalho de lançamento é executado em um repositório, mas falha em outro. Ambos usam a mesma ação. Comece pelo evento que aciona o fluxo, compare as entradas e as permissões do token e examine os registros do executor para localizar a primeira falha.

Você escreverá fluxos de trabalho, diagnosticará execuções não iniciadas ou com falha e decidirá quando agrupar etapas repetidas em uma ação. O curso também aborda a administração de executores compartilhados, políticas da organização, artefatos de compilação e controles de lançamento. Use um repositório de teste com permissões limitadas para verificar uma alteração antes de implantá-la em várias equipes.
