---
id: ghf-l-035
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.5
lang: pt-br
title: InnerSource torna o trabalho interno reutilizável
summary: O InnerSource possibilita a reutilização e a contribuição dentro dos limites de uma empresa.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-best-practices/use-innersource
  title: Using innersource in your enterprise
  checked: '2026-12-13'
  expect:
  - Innersource makes it easy for all employees to discover and reuse work
- url: https://docs.github.com/en/enterprise-cloud@latest/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - collaborate using open source methodologies without sharing proprietary information publicly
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
Uma equipe de plataforma criou um fluxo de trabalho de implantação necessário para cinco grupos de produtos. Cada grupo mantém uma cópia ligeiramente diferente, e as correções chegam em momentos distintos. O diretor de engenharia quer que as equipes contribuam entre si, mantendo o código da empresa dentro do ambiente corporativo.
:::

## O que você precisa saber

### Práticas de código aberto dentro de um limite

O InnerSource aplica práticas conhecidas de colaboração aberta ao trabalho mantido dentro de uma organização ou empresa. As equipes tornam repositórios úteis fáceis de encontrar, documentam como usá-los, convidam contribuições e mantêm componentes compartilhados com responsabilidades bem definidas. O objetivo é promover a reutilização e o aprendizado compartilhado. InnerSource não significa publicar código-fonte proprietário na internet pública. A visibilidade do repositório e os controles de acesso definem o limite.

### Visibilidade e público

Um repositório interno pode ficar visível para membros de toda a empresa, conforme a configuração do produto e da empresa. Esse público mais amplo permite que uma equipe examine e reutilize o trabalho sem ingressar na organização responsável por ele. Um repositório privado restringe o acesso a pessoas e equipes explicitamente autorizadas. Repositórios públicos são visíveis fora da empresa. Selecione a visibilidade com base nas informações e no público pretendido e, em seguida, confirme as políticas e permissões. Não considere a visibilidade interna adequada para segredos nem um substituto para a classificação dos dados.

### Deixe claro o caminho para contribuir

Um repositório deve explicar sua finalidade, as interfaces compatíveis, a configuração, a responsabilidade e como propor alterações. Use um README e tópicos para facilitar sua localização por meio de pesquisas. Quando útil, forneça orientações para contribuições, modelos de issues e um processo de revisão. Uma equipe pode compartilhar Actions, fluxos de trabalho, pacotes ou modelos reutilizáveis por meio de repositórios internos. Os recursos compartilhados precisam de controle de versão e expectativas de suporte. Um fluxo de trabalho comum sem responsável pode se tornar uma dependência cuja manutenção ninguém considera ser sua responsabilidade.

### Gestão e permissões

Contribuir de forma aberta não exige acesso irrestrito de gravação. Os colaboradores podem propor alterações por meio de issues e pull requests, enquanto os responsáveis pela manutenção analisam e fazem o merge. As equipes podem receber acesso de leitura ou gravação conforme suas responsabilidades. Restrinja os direitos administrativos. Um grupo responsável pela manutenção deve avaliar a compatibilidade, o impacto na segurança e as notas de versão das alterações usadas por muitas equipes. Defina quem responde às perguntas e como as alterações incompatíveis serão anunciadas. Essa governança torna a colaboração sustentável sem eliminar a revisão.

### Meça a reutilização, não a quantidade de repositórios

Um programa InnerSource eficaz reduz o trabalho duplicado e facilita encontrar conteúdo confiável. Observe se as equipes adotam um componente compartilhado, se há contribuições de fora da equipe responsável e se a divergência entre cópias diminui. Estrelas ou visibilidade do repositório, por si sós, não comprovam que houve reutilização bem-sucedida. Pergunte aos consumidores o que impediu a adoção: documentação pouco clara, configuração difícil, falta de suporte ou permissões inadequadas. Aprimore o processo de contribuição e manutenção antes de criar outro repositório.

## Como funciona na prática

A equipe de plataforma publica seu fluxo de trabalho em um repositório interno com um README claro, instruções de configuração, um canal de suporte e responsáveis pela manutenção identificados. Ela adiciona tópicos relevantes para que os engenheiros possam encontrá-lo pela pesquisa. As equipes de produtos podem ler e reutilizar o fluxo de trabalho. Uma equipe consumidora identifica uma entrada ausente, abre uma issue e propõe um pull request. Os responsáveis pela manutenção revisam a alteração, testam-na em um serviço representativo e documentam uma versão numerada.

A equipe mantém o repositório interno porque o fluxo de trabalho contém detalhes de implantação específicos da empresa. Ele não inclui credenciais. Quando um projeto precisa de acesso mais restrito, o responsável escolhe um repositório privado e concede acesso à equipe pertinente. O exemplo adota práticas de contribuição aberta, preservando os limites de acesso corporativo.

| Necessidade | Recurso adequado do GitHub | Relação com o código-fonte |
|---|---|---|
| Compartilhar código da empresa | Repositório interno | Público da empresa |
| Restringir um projeto sensível | Repositório privado | Colaboradores autorizados |
| Publicar trabalho público | Repositório público | Público visível na internet |

### O que muda quando a visibilidade muda

O InnerSource depende de um público escolhido deliberadamente. A visibilidade interna pode permitir que membros de uma empresa descubram trabalhos entre limites organizacionais, enquanto a visibilidade privada é adequada para um grupo menor. O plano e as configurações da empresa determinam quais opções de visibilidade estão disponíveis. Confirme se a empresa oferece suporte ao tipo de repositório pretendido antes de criar um programa com base nele. Se o projeto contiver credenciais, informações pessoais ou registros regulamentados, remova ou proteja esses dados de forma independente. Um rótulo de visibilidade define um limite de acesso, mas não substitui uma análise de prevenção contra perda de dados.

A permissão padrão de uma organização pode influenciar o que seus membros conseguem ver. As equipes podem receber acesso adicional para trabalhos específicos. Esse modelo permite que uma organização ofereça amplo acesso de leitura e reserve as permissões de gravação aos responsáveis pela manutenção. Se uma equipe usar uma organização dedicada para projetos mais sensíveis, documente como ela difere da área geral de InnerSource. Caso contrário, os colaboradores poderão presumir que todos os repositórios seguem as mesmas regras de descoberta e contribuição.

### Planejamento das contribuições

Um processo de contribuição deve reduzir as incertezas. Informe se issues são bem-vindas, se pull requests exigem um ticket associado, quais testes os colaboradores devem executar e quem revisa as alterações. Um fluxo de trabalho reutilizável pode afetar muitos pipelines de implantação, portanto os responsáveis pela manutenção devem explicar a compatibilidade e como as alterações serão anunciadas. Um colaborador de outro grupo precisa de contexto suficiente para fazer uma proposta útil sem ter de descobrir o processo informal da equipe responsável por meio de mensagens privadas.

O repositório pode continuar sob controle enquanto aceita ideias. O acesso de leitura permite que as equipes conheçam a implementação. Issues permitem que descrevam uma necessidade. Pull requests oferecem uma alteração que pode ser revisada. Os responsáveis pela manutenção continuam responsáveis pelo merge e pela versão publicada. Essa divisão ajuda a evitar a falsa escolha entre uma equipe central fechada e modificações irrestritas. A responsabilidade compartilhada cresce com interfaces documentadas e revisões, não com a remoção de todos os controles de permissão.

### Reutilização e manutenção

Quando várias equipes adotam um componente, seu impacto operacional aumenta. O responsável deve definir um canal de suporte, um contato para escalonamento e as expectativas para alterações incompatíveis. Se uma Action reutilizável mudar de comportamento, os consumidores precisarão de informações sobre a versão e de uma forma de testá-la antes da atualização. Se um pacote for compartilhado internamente, os consumidores devem saber como as versões são publicadas e onde vulnerabilidades são comunicadas. Isso reflete a gestão habitual de projetos de código aberto, mantendo o público restrito.

Um README do repositório pode descrever os casos de uso compatíveis e as limitações do projeto. Os tópicos ajudam as pessoas a localizar trabalhos relacionados, mas não comprovam que o projeto recebe manutenção. Uma discussão pode tornar as decisões visíveis para outras equipes. Um modelo pode distribuir uma estrutura inicial. Cada recurso ajuda em uma etapa diferente da reutilização. O programa tem sucesso quando um consumidor consegue encontrar, avaliar, adotar e contribuir para um projeto sem depender de contatos pessoais cuja existência não está documentada.

:::predict Evidência: cinco grupos de produto precisam do mesmo workflow de implantação, mas suas cópias recebem correções em momentos diferentes; o workflow contém detalhes de implantação específicos da empresa e deve aceitar contribuições revisadas de outros grupos. Qual modelo de repositório e gestão atende a isso?
Resposta: mantenha um repositório interno fácil de encontrar, com mantenedores nomeados, caminhos de contribuição e suporte documentados e lançamentos versionados. Não inclua credenciais, conceda acesso conforme a responsabilidade e revise pull requests entre equipes antes de mesclar.
:::

```oca-lab
{
  "id": "ghf-l-035-innersource-workflow",
  "type": "branch",
  "title": "Compartilhar um workflow mantendo a gestão responsável",
  "prompt": "Use o caso sintético de cinco equipes para escolher um limite de acesso e um caminho de contribuição.",
  "start": "shared-home",
  "nodes": {
    "shared-home": {
      "prompt": "Cinco grupos de produto internos precisam de um workflow de implantação específico da empresa. A equipe de plataforma quer que ele seja fácil de encontrar em toda a empresa e aceite contribuições revisadas dos consumidores. Onde deve ficar?",
      "choices": [
        {
          "label": "Publique o workflow publicamente para que todas as equipes o encontrem, mantendo inalterados os detalhes de implantação e o escopo de acesso.",
          "verdict": "avoid",
          "outcome": "Detalhes específicos da empresa ficam visíveis na internet sem uma decisão deliberada de publicação pública.",
          "explain": "Facilidade de descoberta na empresa não exige visibilidade pública."
        },
        {
          "label": "Use um repositório interno com README claro, mantenedores nomeados, orientações de contribuição e sem credenciais; conceda acesso às equipes conforme o trabalho delas.",
          "verdict": "best",
          "outcome": "As equipes podem localizar e propor melhorias enquanto o código da empresa permanece dentro do limite empresarial.",
          "explain": "InnerSource usa práticas de colaboração aberta dentro de limites explícitos de visibilidade e permissão.",
          "next": "change-review"
        }
      ]
    },
    "change-review": {
      "prompt": "Uma equipe consumidora identifica uma entrada ausente e abre um pull request. As cinco equipes usam o workflow. Como os mantenedores devem lidar com a proposta?",
      "choices": [
        {
          "label": "Conceda acesso de escrita a todos os consumidores e permita que as equipes mesclem de forma independente para evitar uma fila central de revisão.",
          "verdict": "avoid",
          "outcome": "As alterações podem divergir ou afetar outras equipes sem revisão coordenada.",
          "explain": "Contribuição aberta permite propostas; não exige autoridade irrestrita para mesclar."
        },
        {
          "label": "Revise compatibilidade e impacto de segurança, teste com um serviço representativo, documente a alteração versionada e anuncie qualquer comportamento incompatível.",
          "verdict": "best",
          "outcome": "A contribuição pode melhorar o componente compartilhado sem contornar os proprietários ou o processo de revisão.",
          "explain": "O uso compartilhado aumenta o impacto das alterações, então os mantenedores são responsáveis por compatibilidade e comunicação dos lançamentos."
        }
      ]
    }
  }
}
```

:::warning Erros comuns
- **Tornar todos os repositórios amplamente visíveis.** Verifique a classificação primeiro.
- **Tratar a visibilidade interna como visibilidade pública.** Confirme o público da empresa.
- **Permitir a reutilização sem um responsável pelo suporte.** Identifique responsáveis pela manutenção e as expectativas de resposta.
- **Conceder acesso de gravação a todos os colaboradores.** Use revisões e limites de permissão.
:::

:::exam-lens Foco na prova
- Explique como o InnerSource adapta práticas de colaboração aberta dentro de uma empresa.
- Escolha a visibilidade do repositório adequada ao público pretendido.
- Reconheça a documentação e os responsáveis pela manutenção como requisitos para a reutilização.
:::

## Resumo

- O InnerSource possibilita a reutilização e a contribuição dentro dos limites de uma empresa.
- A visibilidade determina o público e deve ser adequada à sensibilidade dos dados.
- Documentação, responsáveis pela manutenção e processos de contribuição favorecem a adoção.
- Recursos compartilhados precisam de gestão contínua.
