---
exam: github-foundations
lang: pt-br
id: ghf-l-008
title: Dê funções operacionais distintas aos arquivos do repositório
summary: Use os arquivos README, LICENSE, CONTRIBUTING, CODEOWNERS e SECURITY para explicar um projeto, definir expectativas,
  direcionar revisões e relatar vulnerabilidades.
---

## Cenário

Uma cooperativa de software está preparando um repositório público para uma ferramenta interna que poderá aceitar contribuições externas no futuro. Novos usuários conseguem encontrar o código-fonte, mas não sabem como instalá-la, quais permissões a licença concede, onde relatar vulnerabilidades ou qual equipe revisa uma alteração. A pessoa responsável pela manutenção precisa de um pequeno conjunto de arquivos no repositório que responda a essas perguntas no lugar que os colaboradores já consultam.

## O que você precisa saber

### Um repositório é mais do que uma pasta de código

Um repositório do GitHub contém arquivos e seu histórico de revisões. Também pode reunir o contexto da colaboração, incluindo issues e pull requests. Os arquivos de um repositório são versionados junto com o projeto, então uma alteração nas orientações para colaboradores pode ser revisada e acompanhada como uma alteração no código. Cada arquivo comum de metadados resolve um problema diferente. Eles são úteis em conjunto, mas um não substitui o outro.

Um README apresenta o projeto e oferece aos leitores os primeiros passos práticos. Ele pode descrever a finalidade, os pré-requisitos, a instalação, o uso básico, os canais de suporte e links para documentação mais detalhada. Um README deve responder rapidamente se o projeto é relevante e como começar. Ele não é uma concessão de licença vinculante, um processo completo para incidentes de segurança nem uma política exaustiva para colaboradores.

Um arquivo LICENSE comunica os termos sob os quais outras pessoas podem usar, modificar e distribuir o projeto. Sem uma licença claramente escolhida, visitantes não devem presumir que têm permissão para reutilizar material protegido por direitos autorais só porque o repositório é público. A pessoa responsável pela manutenção deve selecionar uma licença adequada ao projeto e à organização e incluir o texto da licença conforme exigido por ela. Uma frase no README como “fique à vontade para usar” não substitui a escolha e a publicação dos termos efetivos.

As orientações CONTRIBUTING explicam como propor alterações. Elas podem abordar o relato de issues, as expectativas para branches e pull requests, testes, convenções de código, documentação e revisão. Elas reduzem os obstáculos ao tornar o processo esperado fácil de encontrar antes que alguém envie uma contribuição. As orientações devem refletir o fluxo de trabalho real do projeto. Uma instrução desatualizada para executar um comando de teste inexistente dificulta a contribuição e prejudica a confiança.

### Propriedade e segurança têm finalidades distintas

Um arquivo CODEOWNERS identifica as pessoas ou equipes responsáveis por caminhos do código. O GitHub pode usar essas informações para solicitar revisões dos responsáveis pelo código quando um pull request altera arquivos abrangidos, conforme a configuração do repositório e a proteção de branches. É um mecanismo de direcionamento. Por si só, ele não concede acesso de escrita, aprova uma alteração nem garante que um revisor esteja disponível. Mantenha os padrões e os nomes das equipes alinhados à responsabilidade real e evite atribuir todos os caminhos a uma única equipe sobrecarregada sem uma razão operacional.

Um arquivo SECURITY, comumente chamado SECURITY.md, informa como relatar uma vulnerabilidade. Ele pode direcionar quem relata para um canal privado e definir expectativas para a divulgação responsável. Uma issue pública costuma ser um local inadequado para divulgar uma vulnerabilidade ainda sem correção, pois os detalhes podem expor usuários antes que uma correção esteja pronta. Uma política de segurança deve fornecer um canal funcional e ser mantida quando a equipe ou o processo de resposta mudar. Ela não comprova que o projeto é seguro, não substitui o desenvolvimento seguro nem promete um prazo de resposta, a menos que as pessoas responsáveis pela manutenção possam cumpri-lo.

| Arquivo | Pergunta principal do leitor | O que ele não substitui |
|---|---|---|
| README | O que é este projeto e como começo? | Termos da licença ou política detalhada para relatar problemas de segurança |
| LICENSE | Quais permissões e condições de reutilização se aplicam? | Instruções de instalação ou fluxo de trabalho para colaboradores |
| CONTRIBUTING | Como devo propor e validar uma alteração? | Controle de acesso ou aprovação automática |
| CODEOWNERS | Quem deve revisar alterações nestes caminhos? | Funções do repositório ou proteção de branches |
| SECURITY | Como posso relatar uma vulnerabilidade de forma responsável? | Testes de segurança ou capacidade de resposta a incidentes |

Esses arquivos podem conter links uns para os outros. O README pode apontar para a licença, o guia de contribuição e a política de segurança. Um guia de contribuição pode explicar que os responsáveis pelo código em CODEOWNERS são solicitados automaticamente, observando que a aprovação obrigatória é configurada separadamente. Os links devem usar caminhos válidos a partir da raiz do repositório e devem ser verificados quando os arquivos forem movidos.

## Como funciona na prática

A cooperativa cria uma lista de verificação para a revisão da primeira versão do repositório. O README informa que a ferramenta coleta verificações da integridade dos serviços, identifica as plataformas compatíveis e apresenta um procedimento seguro de configuração local. Ele aponta para o guia de implantação em vez de duplicar todos os detalhes operacionais. O arquivo LICENSE contém o texto da licença selecionada depois que a organização confirma que tem autoridade para publicar essa escolha. CONTRIBUTING explica como abrir uma issue, criar uma branch, executar as ferramentas de formatação e os testes e enviar um pull request.

A equipe é responsável por `src/api/`, enquanto a equipe de plataforma é responsável por `deploy/`. Um arquivo CODEOWNERS pode expressar esses caminhos e equipes, por exemplo:

```text
/src/api/       @cooperative/api-maintainers
/deploy/        @cooperative/platform
```

Os identificadores exatos das equipes devem existir e estar visíveis para o repositório. A pessoa administradora verifica se as configurações de revisão do repositório exigem a aprovação desejada, caso esse seja um objetivo da política. Apenas adicionar CODEOWNERS não transforma todas as revisões solicitadas em aprovações obrigatórias. Em seguida, a equipe adiciona SECURITY.md com um canal privado de relato que monitora. Antes da publicação, as pessoas responsáveis pela manutenção testam todos os links e confirmam que o contato de segurança não leva a uma caixa de e-mail pessoal ou abandonada.

Essa configuração oferece a diferentes leitores uma ação inicial útil. Uma pessoa usuária lê o README. Uma pessoa desenvolvedora que busca reutilizar o projeto lê LICENSE. Uma pessoa colaboradora segue CONTRIBUTING. Uma pessoa revisora entende a responsabilidade pelos caminhos com CODEOWNERS. Uma pessoa pesquisadora de segurança usa SECURITY. Isso também oferece um histórico de auditoria: alterações nesses arquivos aparecem em commits comuns e podem ser revisadas durante um pull request.

### Mantenha as orientações fiéis à realidade

Revise os arquivos quando houver mudanças de responsabilidade, versões importantes e alterações de processo. Por exemplo, quando um repositório migra para um monorepo, padrões antigos de CODEOWNERS podem deixar silenciosamente de corresponder aos caminhos desejados. Quando um projeto muda as ferramentas de teste, atualize o comando das orientações para colaboradores. Se o canal de resposta mudar, atualize SECURITY.md antes de remover o canal antigo. Cada arquivo deve descrever um processo que alguém possa realmente seguir hoje.

## Erros comuns

- **Tratar a visibilidade pública como uma licença.** Publique uma licença explícita quando a reutilização for permitida.
- **Colocar todos os detalhes de configuração no README.** Mantenha a apresentação útil e inclua links para guias técnicos atualizados.
- **Presumir que CODEOWNERS exige aprovação por conta própria.** Configure as proteções de revisão do repositório para exigir aprovações.
- **Publicar uma política de segurança sem um canal monitorado.** Verifique se o canal privado de relato chega a uma equipe responsável.
- **Copiar instruções de contribuição de outro projeto.** Valide os comandos e as expectativas com base no fluxo de trabalho real deste repositório.

## Foco no exame

- Diferencie o público e a finalidade de README, LICENSE, CONTRIBUTING, CODEOWNERS e SECURITY.
- Reconheça que CODEOWNERS direciona solicitações de revisão, enquanto as configurações do repositório controlam as aprovações obrigatórias.
- Identifique por que a visibilidade pública não concede direitos de reutilização sem termos de licença.
- Associe as orientações para relatar vulnerabilidades a SECURITY.md, em vez de a um processo geral de contribuição.

## Resumo

- Os arquivos de metadados do repositório respondem a diferentes questões de usuários, legais, de contribuição, responsabilidade e segurança.
- Mantenha cada arquivo conciso, preciso e com links a partir do README quando isso for útil.
- CODEOWNERS ajuda a direcionar revisões; por si só, não concede acesso nem exige aprovação.
- SECURITY.md deve fornecer um canal privado funcional para relatar vulnerabilidades.
