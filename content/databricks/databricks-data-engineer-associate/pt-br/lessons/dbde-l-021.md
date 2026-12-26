---
id: dbde-l-021
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-1
lang: pt-br
title: Revisar e promover alterações no workspace com pastas Git
summary: Use uma ramificação de recurso, um commit passível de revisão e uma solicitação de pull para conduzir o trabalho no workspace do Databricks
  pelos controles da equipe.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/repos/git-operations-with-repos
  title: Create and manage Git folders (Databricks)
  checked: '2026-12-13'
  expect:
  - create a new branch
  - Commit & Push
  - create a pull request
- url: https://docs.databricks.com/aws/en/repos/git-folders-concepts
  title: Databricks Git folders concepts (Databricks)
  checked: '2026-12-13'
  expect:
  - visually comparing diffs when committing
- url: https://docs.databricks.com/aws/en/repos/ci-cd
  title: CI/CD with Databricks Git folders (Databricks)
  checked: '2026-12-13'
  expect:
  - When a PR is merged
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
Uma empresa de logística tem um notebook de produção que calcula métricas de entrega das transportadoras. Um analista precisa atualizar uma regra de atraso, mas a ramificação padrão está protegida e um revisor deve aprovar as alterações antes do uso em produção. A equipe do workspace quer um caminho rastreável desde uma alteração isolada até uma mesclagem aprovada.
:::

## O que você precisa saber

### As pastas Git oferecem um cliente Git no workspace

As pastas Git do Databricks conectam arquivos do workspace a um repositório Git remoto. A pasta acompanha uma ramificação e oferece operações comuns, como clonar, buscar alterações, criar ramificações, revisar diferenças, fazer commit e enviar alterações. Isso permite que um engenheiro de dados edite notebooks e recursos compatíveis no workspace, mantendo as alterações no código-fonte sob controle de versão. Uma pasta Git não é, por si só, um sistema de aprovação de implantação. As proteções do repositório, as regras de revisão e a automação de lançamento são configuradas no provedor Git e no processo de implantação da equipe.

Use a própria pasta Git e a própria ramificação de trabalho de cada desenvolvedor para trabalhos independentes. Vários usuários que realizam operações Git na mesma pasta podem alterar a ramificação para todos que a compartilham e causar problemas de coordenação. Confirme o repositório remoto, a ramificação atual e o caminho do workspace antes de editar. Os objetos do workspace podem ter identificadores e permissões, então alternar ramificações pode afetar os recursos que aparecem na pasta. Trate as alterações de ramificação como alterações na visualização do workspace, não como uma simples mudança de rótulo sem consequências.

### Ramificação, commit, envio e solicitação de pull

Uma ramificação oferece uma linha de trabalho isolada com base em uma ramificação inicial escolhida. Crie uma ramificação de recurso antes de alterar um notebook compartilhado quando a ramificação padrão estiver protegida ou quando for necessária uma revisão. Mantenha a alteração restrita e inspecione as diferenças para que os revisores entendam a lógica do notebook e os arquivos de suporte. Um commit registra um instantâneo com uma mensagem. O envio transmite essa ramificação ao repositório remoto, onde o provedor Git pode executar verificações e hospedar uma solicitação de pull.

Uma solicitação de pull pede aos revisores que examinem e mesclem a ramificação proposta em uma ramificação de destino. As pastas Git do Databricks oferecem a edição no workspace e as operações Git; a interface do provedor disponibiliza o fluxo de trabalho da solicitação de pull quando commits diretos na ramificação padrão não são permitidos. Um envio bem-sucedido não significa que a solicitação de pull passou nas verificações ou foi mesclada. Da mesma forma, uma mesclagem, por si só, não comprova que um workspace de produção foi atualizado, a menos que uma automação ou etapa de implantação execute essa ação.

Buscar alterações incorpora mudanças remotas à pasta Git atual. Se as edições locais e remotas entrarem em conflito, resolva-as deliberadamente e inspecione o resultado antes de fazer commit. As operações de busca podem limpar o estado do notebook, então salve o trabalho necessário e não dependa de variáveis interativas como evidência duradoura. Rebase e reset exigem cuidado especial: o rebase pode reescrever o histórico e envolver um envio forçado, enquanto o reset pode descartar alterações. Em geral, a colaboração rotineira se beneficia de uma ramificação de recurso e de revisão hospedada pelo provedor, em vez de reescrever uma ramificação compartilhada.

### Credenciais e limites das alterações

A integração Git usa credenciais do provedor conectado. Use a identidade aprovada pela organização e o menor nível de privilégio necessário. Não coloque tokens em notebooks, arquivos de código-fonte ou mensagens de commit. As permissões do repositório e as permissões do workspace são controles separados. Um usuário pode ter acesso a uma pasta do workspace, mas não ter permissão para enviar alterações à ramificação remota, ou ter credenciais Git, mas não ter permissão para gerenciar a pasta. Identifique o limite que causou a falha em vez de copiar o token de um colega.

A revisão deve abranger mais do que a correção sintática. Em uma alteração de pipeline de dados, examine os nomes de entrada e saída, os filtros, as premissas de fuso horário, o modo de gravação e quaisquer efeitos sobre tabelas existentes. Mantenha saídas geradas e estados incidentais do notebook fora da alteração, a menos que a equipe decida versioná-los. Use uma descrição da solicitação de pull que indique o motivo operacional, o impacto esperado nos dados, a validação realizada e a abordagem de reversão. O registro da alteração deve identificar a ramificação e o commit que foram revisados.

| Etapa | Ação na pasta Git do Databricks | Ponto de revisão ou controle |
|---|---|---|
| Iniciar o trabalho | Clone ou abra o repositório pretendido | Confirme o repositório remoto e a ramificação base |
| Isolar a alteração | Crie e alterne para uma ramificação de recurso | Mantenha a ramificação padrão protegida |
| Registrar o trabalho | Inspecione as diferenças, faça commit e envie | Use uma mensagem clara e uma identidade aprovada |
| Solicitar revisão | Abra uma solicitação de pull no provedor Git | Execute verificações e obtenha a aprovação exigida |
| Promover | Faça a mesclagem conforme a política do provedor | Confirme que a automação de implantação atualizou o destino |

## Como funciona na prática

Para a alteração da métrica da transportadora, abra o navegador da pasta Git e inspecione o nome do repositório e a ramificação. Crie uma ramificação como `fix/late-arrival-window` a partir da ramificação de integração da equipe. Edite o notebook e qualquer código-fonte SQL associado e, em seguida, compare as diferenças com o chamado. Verifique o limite do carimbo de data e hora com linhas representativas, incluindo um registro imediatamente antes e outro imediatamente depois do limite. Salve o notebook no formato de código-fonte compatível com o repositório e exclua resultados exploratórios que não pertençam ao controle de versão.

Na caixa de diálogo do Git, adicione uma mensagem de commit que descreva a alteração de comportamento e use **Commit & Push**. Se a ramificação for enviada com sucesso, abra o provedor Git remoto e crie uma solicitação de pull para a ramificação de integração protegida. Inclua o chamado, as evidências de validação, um resumo do impacto e quaisquer ações posteriores necessárias para o job agendado. O revisor deve inspecionar tanto a alteração quanto o contexto de execução, incluindo qual tarefa do job faz referência ao notebook e se o ambiente de destino usa os mesmos parâmetros.

Depois que as verificações exigidas forem aprovadas e a solicitação de pull receber aprovação, faça a mesclagem de acordo com a política do repositório. Se a equipe implantar buscando a ramificação mesclada em uma pasta Git de produção, confirme que a automação foi concluída e verifique o commit implantado. Se outra pipeline gerenciar a implantação, consulte o registro de promoção dessa pipeline. Mantenha as credenciais de produção e o acesso aos dados fora do notebook de desenvolvimento. Uma mesclagem cria um estado aprovado do código-fonte; a implantação é um evento operacional separado cujo resultado deve ser observado.

Se o envio for rejeitado porque a ramificação remota avançou, busque ou atualize a ramificação de recurso, resolva os conflitos e leia novamente todas as diferenças resultantes. Não redefina a ramificação apenas para fazer o erro desaparecer. Se a pasta Git for compartilhada, coordene as operações de ramificação com seu responsável; para trabalhos independentes rotineiros, use uma pasta separada. Registre qualquer nova execução de validação feita após a resolução dos conflitos, pois o código mesclado pode ser diferente daquele testado originalmente.

:::predict Uma correção de notebook está na pasta Git de um desenvolvedor, mas não aparece na execução do job. Que comparação deve ser feita antes de outra edição?
Compare o commit revisado com a referência de origem e os detalhes da execução do job. Verifique se há alterações locais ainda não confirmadas. Reproduza a execução a partir da revisão exata aprovada.
:::

```oca-lab
{
  "id": "dbde-021-review",
  "type": "branch",
  "title": "Rastreie uma correção ausente no notebook",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "O job aponta para a ramificação de lançamento. A correção existe apenas em uma ramificação de funcionalidade. O que deve acontecer?",
      "choices": [
        {
          "label": "Revise e integre a correção pelo processo de lançamento.",
          "verdict": "best",
          "outcome": "A alteração passa a estar disponível na origem prevista.",
          "explain": "Uma ramificação local não atualiza a ramificação de lançamento.",
          "next": "second"
        },
        {
          "label": "Edite manualmente a cópia em execução.",
          "verdict": "avoid",
          "outcome": "A próxima implantação pode apagar a correção.",
          "explain": "A origem revisada ainda não contém a alteração."
        }
      ]
    },
    "second": {
      "prompt": "A próxima execução funciona. Que evidência vincula o resultado à correção?",
      "choices": [
        {
          "label": "Registre o commit resolvido e teste a entrada que falhou anteriormente.",
          "verdict": "best",
          "outcome": "A execução pode ser reproduzida usando uma revisão conhecida.",
          "explain": "Apenas o status de sucesso não identifica o caminho do código."
        },
        {
          "label": "Salve apenas o título do notebook.",
          "verdict": "avoid",
          "outcome": "Várias revisões têm o mesmo título.",
          "explain": "Um nome não comprova o histórico da origem."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- Editar diretamente na ramificação padrão protegida. Crie uma ramificação de recurso e use o processo de solicitação de pull.
- Presumir que Commit & Push cria uma solicitação de pull. Abra a solicitação no provedor Git e aguarde as verificações exigidas.
- Tratar uma solicitação de pull mesclada como prova de implantação. Verifique o fluxo de implantação e o commit de destino.
- Compartilhar uma pasta Git entre pessoas que alternam ramificações de forma independente. Forneça a cada colaborador uma pasta e uma ramificação isoladas.
- Resolver um conflito de envio com reset ou envio forçado sem revisar o efeito. Integre as alterações e inspecione as diferenças finais.
- Fazer commit de credenciais, resultados exploratórios ou arquivos sem relação com a alteração. Revise as alterações preparadas antes do commit.
:::

:::exam-lens Foco do exame
- Explique como as pastas Git conectam recursos do workspace a um repositório remoto.
- Escolha uma ramificação de recurso quando as permissões da ramificação padrão exigirem revisão.
- Diferencie commit e envio da aprovação e mesclagem de uma solicitação de pull.
- Identifique os riscos de colaboração no workspace quando vários usuários operam em uma pasta.
- Trate a implantação como uma etapa separada que exige confirmação.
:::

## Resumo

- As pastas Git oferecem suporte a operações Git comuns diretamente no workspace do Databricks.
- As ramificações de recurso isolam edições e permitem revisão antes de alterar a ramificação protegida.
- Commit e envio publicam uma ramificação; o provedor hospeda a solicitação de pull e as verificações de política.
- Busca, rebase e reset afetam o trabalho local de formas diferentes, portanto inspecione as alterações resultantes.
- Verifique a implantação após a mesclagem e mantenha as credenciais fora do conteúdo do repositório.
