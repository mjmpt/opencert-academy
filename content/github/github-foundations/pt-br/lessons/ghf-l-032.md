---
id: ghf-l-032
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.2
lang: pt-br
title: Encontrando um caminho útil para contribuir
summary: Descreva como os recursos do GitHub ajudam as pessoas a descobrir projetos de código aberto, conhecer as expectativas do projeto e fazer
  contribuições que os responsáveis pela manutenção possam avaliar.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github
  title: Exploring projects on GitHub
  checked: '2026-12-13'
  expect:
  - Discover interesting projects on GitHub
  - contribute to open source by collaborating with other people
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/collaborating-with-maintainers-using-discussions
  title: Collaborating with maintainers using discussions
  checked: '2026-12-13'
  expect:
  - contribute to the goals, plans, health, and community
  - open forum for conversation among maintainers and the community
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
Uma agência municipal de transporte encontra uma pequena ferramenta de código aberto que converte alertas de serviço em formatos acessíveis. Uma analista quer ajudar a melhorar um guia de configuração confuso, enquanto um engenheiro identificou um defeito reproduzível. O projeto tem issues públicas e orientações para contribuições, mas nenhum dos funcionários já trabalhou com os responsáveis pela manutenção.
:::

## O que você precisa saber

### Descobrir é um ponto de partida
O GitHub oferece maneiras de descobrir repositórios, tópicos e comunidades. O Explore pode mostrar projetos populares ou relevantes, enquanto a pesquisa ajuda a restringir os resultados a uma tecnologia ou assunto. As estrelas permitem que os usuários salvem repositórios e tópicos para consultar novamente. Esses recursos ajudam as pessoas a encontrar projetos, mas a popularidade não comprova qualidade, segurança ou adequação. Uma equipe deve verificar a atividade recente, a documentação, as versões, o tratamento de issues, a licença e a compatibilidade com seus próprios requisitos.

Um projeto é mais do que seus arquivos de código-fonte. O README pode explicar o propósito e a configuração. As orientações para contribuições podem definir como relatar bugs, formatar uma alteração, executar testes ou se comunicar com os responsáveis pela manutenção. As issues podem revelar defeitos conhecidos e trabalhos planejados. As discussões podem ser um lugar melhor para uma pergunta ou proposta em aberto. O ponto de partida adequado depende das instruções do projeto e do tipo de contribuição.

### Faça contribuições que possam ser avaliadas
Uma contribuição útil começa com um problema claro. Para um defeito, inclua a versão, o ambiente, as etapas para reproduzi-lo, o resultado esperado e o resultado observado. Remova credenciais, dados privados e registros que não sejam pertinentes. Para uma alteração na documentação, identifique a tarefa do leitor e a etapa que falha atualmente. Uma proposta pequena e específica é mais fácil de avaliar do que uma reescrita ampla com várias alterações não relacionadas.

Muitas contribuições no GitHub usam um fork e um pull request. Um fork fornece uma cópia separada na conta do contribuidor. O contribuidor altera essa cópia e propõe a alteração ao repositório de origem. Os responsáveis pela manutenção podem revisar o diff, fazer perguntas e decidir se vão integrá-lo. A existência de um pull request não significa que o projeto tenha de aceitá-lo. O contribuidor deve seguir as orientações do repositório, responder de forma construtiva e atualizar a proposta quando necessário.

Issues e discussões têm finalidades diferentes. Uma issue pode acompanhar uma tarefa concreta, um defeito ou uma solicitação. Uma discussão dá suporte a uma conversa, pergunta ou ideia cujo resultado ainda não seja uma alteração de código definida. Se o repositório tiver uma categoria de discussões para perguntas, use-a para explorar o projeto em vez de registrar um bug especulativo. Se o projeto pedir que as pessoas abram uma issue antes de enviar um patch, faça isso primeiro para que o responsável pela manutenção possa confirmar o direcionamento.

### Saúde da comunidade e suporte ao projeto
Os recursos do GitHub podem ajudar os responsáveis pela manutenção a comunicar planos, coletar comentários, revisar contribuições e reconhecer os membros da comunidade. Um projeto pode usar discussões para perguntas e anúncios, issues para trabalhos que exigem ação, pull requests para alterações propostas e documentação para integração de novos participantes. Essas ferramentas dão suporte a um fluxo de trabalho, mas não substituem o julgamento dos responsáveis pela manutenção nem as políticas do próprio projeto.

Contribuir vai além da implementação. Uma pessoa pode melhorar a documentação, relatar um bug reproduzível, ajudar na triagem de issues, responder a perguntas, traduzir materiais ou orientar um novo contribuidor. Escolha um trabalho que corresponda às necessidades declaradas do projeto. Antes de assumir uma tarefa, verifique se ela já foi atribuída, se a issue ainda é válida e se os responsáveis pela manutenção solicitaram uma abordagem específica. Essa pequena verificação evita trabalho duplicado e reduz o esforço de revisão.

## Como funciona na prática

A analista pesquisa o nome da ferramenta no GitHub e confirma o repositório usando a documentação de implantação já existente na agência. Ela revisa o README, a licença, o guia de contribuição, as versões recentes e as issues abertas. A página de configuração informa que falta uma variável de ambiente obrigatória na configuração de exemplo. A analista verifica se já existe uma issue relatando o problema e, em seguida, propõe uma correção concisa na documentação.

O engenheiro reproduz o defeito com um arquivo de entrada sanitizado e registra as etapas exatas. Antes de alterar o código, lê o guia de contribuição e verifica se a issue tem um responsável atribuído. O engenheiro cria um fork, trabalha em um branch pequeno, executa as verificações documentadas e abre um pull request vinculado à issue pertinente. A descrição informa o comportamento antes e depois da alteração e lista o teste realizado.

Uma contribuição pronta para revisão poderia resumir:

```text
Problem: parser drops an alert when the optional locale field is absent
Reproduction: sanitized fixture attached to the issue
Change: use the documented default locale for this input
Validation: unit tests pass with field present and absent
Scope: parser behavior only; no formatting changes
```

O responsável pela manutenção pode inspecionar o diff e as evidências dos testes. Se o comportamento proposto entrar em conflito com o direcionamento do projeto, ele poderá solicitar alterações ou fechar o pull request. O funcionário deve tratar essa decisão como parte da manutenção colaborativa, não como uma falha de serviço. Internamente, a agência mantém seus próprios controles de teste e implantação. A integração de uma alteração no repositório de origem não significa automaticamente que a agência deva implantá-la sem a revisão normal de versões.

## Comparação

| Atividade no GitHub | Mais indicada para | Resultado útil da contribuição |
|---|---|---|
| Pesquisa ou Explore | Encontrar repositórios, tópicos e comunidades | Lista de opções para avaliação |
| Adicionar estrela a um repositório | Salvar um projeto para consultar novamente | Lista pessoal de descobertas |
| Issue | Acompanhar um defeito ou uma tarefa concreta | Registro compartilhado e acionável |
| Discussão | Explorar uma pergunta ou proposta | Comentários e direcionamento da comunidade |
| Pull request | Revisar uma alteração proposta | Decisão dos responsáveis pela manutenção sobre um diff específico |

:::predict Evidência: um app de revisão de código foi solicitado para três repositórios piloto, mas a tela de instalação também oferece todos os repositórios e o app pede acesso a membros da organização sem relação declarada com a geração de achados. O que o revisor deve resolver antes da instalação?
Resposta: confirme o publicador e a finalidade do app, pergunte por que a permissão de membros é necessária e selecione apenas os repositórios piloto, se houver suporte. Pause a aprovação até que as permissões solicitadas correspondam a uma função documentada.
:::

:::warning Erros comuns
- **Escolher apenas pelo número de estrelas.** Avalie a manutenção, a licença, a segurança e a compatibilidade operacional.
- **Publicar segredos em um relato de reprodução.** Sanitize registros, dados de exemplo e configurações antes de compartilhá-los.
- **Abrir um pull request sem ler as orientações para contribuições.** Siga o processo e as verificações preferidos pelo projeto.
- **Usar uma issue para toda pergunta.** Verifique se as discussões ou a documentação existente são o lugar mais adequado.
- **Presumir que um patch proposto será aceito.** Os responsáveis pela manutenção decidem se e quando vão integrar as contribuições.
:::

:::exam-lens Foco do exame
- Relacione as ferramentas de descoberta à exploração geral, à pesquisa direcionada e ao salvamento de repositórios.
- Diferencie issues, discussões e pull requests de acordo com suas finalidades.
- Descreva como um fork pode fornecer uma cópia separada para uma contribuição proposta.
- Reconheça que etapas claras para reproduzir o problema e as orientações do projeto melhoram a revisão das contribuições.

### Respeitar os limites do projeto
Um projeto público não é uma fila de solicitações controlada por uma organização. Os responsáveis pela manutenção definem as prioridades, estabelecem os requisitos para contribuições e decidem se uma proposta pertence ao projeto. Uma empresa ainda pode planejar em torno de uma dependência mantendo uma alternativa testada, alocando tempo de engenharia ou escolhendo outro componente. Uma comunicação clara ajuda os responsáveis pela manutenção a entender o impacto, mas a urgência dentro de uma organização não altera automaticamente o roteiro do projeto.

Quando uma contribuição é aceita, mantenha o registro interno vinculado ao pull request de origem e à versão que a inclui. Isso facilita o rastreamento de atualizações futuras. Se os responsáveis pela manutenção sugerirem um projeto diferente, compare a alternativa com a necessidade original em vez de insistir na primeira implementação. O objetivo é resolver um problema de usuário ou operacional de uma maneira compatível com o projeto, mantendo os controles locais para testes e implantação.
:::

## Resumo

- Os recursos de descoberta ajudam as pessoas a localizar projetos, tópicos e comunidades.
- As estrelas salvam repositórios e tópicos para consulta posterior.
- Issues acompanham trabalhos acionáveis, enquanto as discussões dão suporte a conversas abertas.
- Um pull request propõe uma alteração específica para revisão dos responsáveis pela manutenção.
- A qualidade da contribuição inclui clareza, exemplos seguros, controle de escopo e respeito ao processo do projeto.
