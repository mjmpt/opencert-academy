---
id: ghf-l-001
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.1
lang: pt-br
title: Use o controle de versão para tornar útil o histórico de alterações
summary: Use um histórico de alterações compartilhado para revisar o trabalho, coordenar colaboradores e recuperar versões anteriores do projeto.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A version control system, or VCS, tracks the history of changes
  - Which changes were made?
- url: https://docs.github.com/en/get-started/using-github
  title: GitHub FAQ
  checked: '2026-12-13'
  expect:
  - You can discuss specific projects and changes
  - You can discuss specific projects and changes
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
Uma organização regional sem fins lucrativos implanta um pequeno serviço de agendamento usado por cinco escritórios. Depois que uma atualização feita às pressas altera a forma como os lembretes de consultas são enviados, a equipe relata notificações ausentes, e o administrador não consegue identificar qual arquivo foi alterado nem como restaurar o comportamento anterior. A equipe precisa de um registro confiável das edições e de uma forma de coordenar correções sem sobrescrever o trabalho uns dos outros.
:::

## O que você precisa saber

### O histórico responde a questões operacionais

O controle de versão registra alterações sucessivas em um projeto. Em vez de manter pastas com nomes definidos manualmente, como `release-final`, `release-final2` e `release-final-really-final`, os colaboradores fazem alterações em um repositório e as registram como commits. O histórico ajuda a responder a perguntas concretas: o que mudou, quem registrou a alteração, quando ela foi registrada e qual motivo foi informado. Essas evidências são úteis durante uma análise de incidente, uma transferência de manutenção ou uma discussão de aprovação.

O histórico também ajuda na recuperação. Se uma nova alteração interromper o envio de lembretes, a equipe poderá inspecionar versões anteriores e identificar uma implementação que se sabe estar funcionando. A recuperação não é automática: alguém ainda precisa diagnosticar o defeito, decidir o que deve ser restaurado e implantar uma correção. Porém, as versões registradas reduzem as suposições e permitem uma reversão deliberada ou uma alteração corretiva.

### Colaboração sem uma única janela de edição compartilhada

As pessoas costumam trabalhar em horários diferentes e em cópias separadas. Um sistema de controle de versão oferece aos colaboradores uma visão consistente do histórico registrado do projeto. Eles podem preparar o trabalho de forma independente e, em seguida, comparar e combinar alterações. Isso torna prático trabalhar em paralelo: uma pessoa pode atualizar os modelos de notificação enquanto outra corrige um erro de agendamento.

Git é um sistema distribuído de controle de versão. Cada clone contém os arquivos e o histórico do projeto, então um desenvolvedor pode inspecionar o histórico e criar commits locais sem uma conexão constante com o host central. É necessário acesso à rede para operações que trocam trabalho com um repositório remoto, como enviar commits ou buscar atualizações dos colegas. Portanto, um commit local não é o mesmo que uma alteração publicada no GitHub.

O controle de versão é útil para muito mais do que código-fonte. Um projeto pode incluir arquivos de configuração, documentação, scripts ou políticas. O principal benefício é o histórico gerenciado de alterações. As equipes ainda precisam de controles de acesso, práticas de revisão, backups e um processo de implantação adequado ao sistema. Um registro de commit, por si só, não prova que uma alteração estava correta, foi aprovada ou foi implantada.

### A visibilidade das alterações melhora a coordenação

Quando uma equipe consegue ver o trabalho em andamento, seus membros podem evitar edições conflitantes e dividir responsabilidades. O histórico dá contexto ao arquivo atual: um revisor pode ver a alteração junto com as versões anteriores, em vez de deduzir a intenção apenas pelo texto final. Uma mensagem de commit útil indica o objetivo, como `restore reminder retry handling`, em vez de dizer apenas `update`.

O histórico também pode ajudar a delimitar uma investigação. Suponha que uma interrupção comece após a publicação de terça-feira. A equipe pode comparar a versão implantada com commits anteriores e se concentrar nas alterações feitas desde a última publicação que se sabe estar funcionando. Isso não substitui logs ou monitoramento, pois um histórico de versões registra alterações no projeto, e não todos os eventos em tempo de execução. Ele complementa as evidências operacionais ao relacionar uma mudança de comportamento às edições que a originaram.

Há um limite prático para o que o histórico pode recuperar. Se uma equipe nunca controlou a versão de um arquivo, o excluiu antes do primeiro commit ou armazenou dados importantes fora do repositório, o Git não poderá recriar esse registro ausente. As equipes decidem quais arquivos pertencem ao controle de versão e quais devem ser gerenciados por outro sistema. Por exemplo, código-fonte e configurações de exemplo costumam ser controlados por versão, enquanto credenciais e grandes arquivos gerados exigem outro tipo de tratamento. Regras claras para o repositório ajudam os colaboradores a preservar um histórico útil sem expor dados privados nem enchê-lo de arquivos descartáveis.

Outro limite é a interpretação. Um commit pode mostrar que uma linha mudou, mas não se o novo comportamento é aceitável no contexto do negócio. Os revisores precisam do tíquete, dos resultados dos testes e das restrições operacionais para avaliar isso. Uma alteração bem delimitada e uma mensagem significativa tornam o registro mais fácil de usar, mas uma revisão cuidadosa continua sendo responsabilidade humana.

| Necessidade | Como o controle de versão ajuda | O que ele não comprova por si só |
|---|---|---|
| Recuperar uma versão anterior de um arquivo | Mantém disponíveis snapshots anteriores registrados | Se essa versão é segura para implantação agora |
| Entender uma alteração | Mostra diferenças e o histórico associado | Se o autor tinha aprovação |
| Coordenar trabalho em paralelo | Permite que colaboradores desenvolvam separadamente e combinem alterações | Se duas alterações são logicamente compatíveis |
| Investigar uma regressão | Ajuda a identificar alterações entre versões | A causa em tempo de execução sem logs ou testes |

## Como funciona na prática

O administrador começa colocando os arquivos controlados do serviço em um repositório Git. A equipe concorda em manter segredos fora do repositório e registra um commit específico para cada unidade de trabalho compreensível. Para uma correção de notificações, a sequência poderia ser assim:

```text
git status
git diff
git add src/reminders.py tests/test_reminders.py
git diff --staged
git commit -m "restore reminder retry handling"
```

`git status` informa se os arquivos não estão sendo controlados, foram modificados ou estão na área de preparação. `git diff` mostra as edições ainda não preparadas. `git add` seleciona alterações para o próximo snapshot, e `git diff --staged` permite que o autor inspecione exatamente o que foi selecionado. `git commit` registra esse snapshot preparado no histórico local. Revisar as alterações preparadas antes do commit ajuda a evitar a inclusão de edições sem relação com a tarefa ou o registro acidental de uma configuração de depuração.

Em seguida, o desenvolvedor compartilha o commit no repositório remoto da equipe e abre uma revisão de acordo com a política da equipe. Outros responsáveis pela manutenção podem comparar o trabalho proposto com a versão existente, solicitar um teste e discutir o efeito operacional. Se um erro aparecer mais tarde, a equipe usa o histórico para identificar e corrigir a alteração relevante. O registro é mais útil quando as mensagens de commit e as discussões de revisão explicam por que a alteração foi necessária e quais evidências a sustentaram.

Para recuperar uma versão, primeiro determine qual publicação foi afetada e inspecione o histórico de alterações relevante. Reverter uma alteração geralmente cria uma nova alteração que desfaz seu efeito, preservando a trilha de auditoria. Reescrever o histórico pode remover ou alterar registros compartilhados, por isso exige cuidado e acordo da equipe. O método de recuperação adequado depende de a alteração já ter sido compartilhada e do fluxo de trabalho do repositório. Nunca trate uma operação destrutiva no histórico como um atalho rotineiro para lidar com incidentes.

:::predict Uma versão alterou um endereço em um guia de suporte. Dois commits posteriores corrigiram erros ortográficos sem relação com a mudança. Como o revisor pode recuperar o endereço anterior sem perder essas correções?
Compare as revisões em torno da alteração do endereço, confirme o valor anterior com o suporte e envie uma correção específica. Substituir o guia inteiro pela cópia antiga descartaria as correções ortográficas posteriores.
:::

:::warning Erros comuns
- **Tratar um commit como backup do computador inteiro.** Ele cobre apenas o conteúdo controlado naquele repositório. Mantenha backups adequados dos outros dados.
- **Presumir que o histórico de versões comprova aprovação.** Use controles de revisão e procedimentos de alteração para registrar a autorização.
- **Fazer commit de todos os arquivos do diretório de trabalho.** Inspecione o status e as diferenças preparadas para não incluir arquivos gerados, segredos ou trabalho sem relação com a tarefa.
- **Confundir o histórico do código-fonte com evidências em tempo de execução.** Durante um incidente, associe o histórico do código aos registros de implantação, logs e monitoramento.
- **Presumir que o trabalho local já foi compartilhado.** Um commit local permanece local até ser enviado a um repositório remoto.
:::

:::exam-lens Foco no exame
- Explique como o histórico ajuda a entender e recuperar alterações do projeto.
- Identifique como o controle de versão distribuído permite que as pessoas trabalhem sem uma conexão constante com um sistema central.
- Relacione os benefícios da colaboração a alterações visíveis e passíveis de revisão, sem presumir que o controle de versão concede aprovação.
:::

## Resumo

- O controle de versão registra as alterações de um projeto ao longo do tempo.
- O histórico ajuda as equipes a identificar o que mudou, quem registrou a alteração, quando e por quê.
- Repositórios Git distribuídos contêm o histórico local do projeto e permitem trabalho independente.
- Commits separados e diferenças passíveis de revisão facilitam a compreensão da colaboração.
- O histórico ajuda na recuperação, mas não substitui autorização, backups, testes ou monitoramento em tempo de execução.
