---
id: ghf-l-018
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.2
lang: pt-br
title: Diferencie a assistência do Copilot, os agentes e a escolha do modelo
summary: Compare sugestões de código, modos de chat, tarefas autônomas de agente e seleção de modelo, mantendo a revisão humana das alterações
  geradas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/using-github-copilot/copilot-chat/asking-github-copilot-questions-in-your-ide
  title: Asking GitHub Copilot questions in your IDE
  checked: '2026-12-13'
  expect:
  - give you code suggestions, explain code, generate unit tests
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
  title: Using agent mode in your IDE
  checked: '2026-12-13'
  expect:
  - Give Copilot a task and let it work autonomously
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/change-the-chat-model
  title: Changing the AI model for GitHub Copilot Chat
  checked: '2026-12-13'
  expect:
  - Changing the AI model for GitHub Copilot Chat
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
Uma equipe de desenvolvimento está preparando um patch para corrigir um defeito de análise de datas relatado por um cliente. Uma pessoa desenvolvedora pede uma explicação da função existente, quer testes candidatos e, em seguida, precisa de ajuda para implementar uma alteração em vários arquivos. A equipe também tem acesso a mais de um modelo do Copilot e precisa decidir quando trocar de modelo e como revisar o trabalho resultante.
:::

## O que você precisa saber

### A assistência de código dá suporte a tarefas específicas de desenvolvimento

O GitHub Copilot pode sugerir código enquanto uma pessoa desenvolvedora trabalha, responder a perguntas sobre o código, explicar uma seleção, gerar testes unitários e sugerir correções. Em um IDE, o Copilot Chat pode usar o contexto do projeto e as referências exibidas na resposta. Uma pessoa desenvolvedora pode perguntar o que uma função faz, pedir um exemplo ou solicitar um caso de teste candidato. A resposta é uma assistência, não uma prova de que o código está correto ou é seguro.

Uma interação específica funciona melhor quando a pessoa desenvolvedora identifica o arquivo ou comportamento relevante e informa o resultado esperado. Em seguida, ela verifica a resposta em relação às convenções do projeto e executa as etapas normais de validação. O código gerado pode interpretar incorretamente um caso extremo, usar uma API indisponível ou omitir uma condição importante. A pessoa continua responsável por confirmar o comportamento, as implicações de licenciamento e segurança e se a alteração deve fazer parte da base de código.

### Os modos Ask, Agent e Plan realizam trabalhos diferentes

O modo Ask é otimizado para perguntas e sugestões. Ele é adequado quando a pessoa desenvolvedora quer entender o comportamento, explorar abordagens ou receber ajuda com uma tarefa de programação, mantendo o controle direto das edições. Isso não significa que o Copilot deva fazer sozinho uma alteração ampla.

O modo Agent recebe uma tarefa e pode executá-la de forma autônoma no editor. O GitHub documenta que um agente pode dividir uma tarefa de programação em etapas, usar ferramentas para ler arquivos, editar código e executar comandos, e então corrigir o próprio trabalho quando algo dá errado. Essa capacidade mais ampla pode ajudar em uma alteração delimitada que abrange vários arquivos. Também significa que o diff proposto e os comandos exigem uma revisão cuidadosa. A capacidade do agente de executar um comando não torna todo comando apropriado para um ambiente de produção.

O modo Plan se concentra em produzir um plano detalhado de implementação antes de fazer alterações. Ele é útil quando os requisitos precisam ser divididos em partes e verificados quanto à completude. Um plano ajuda no raciocínio, mas não aplica alterações. A pessoa desenvolvedora pode revisar as etapas propostas, corrigir suposições e, então, decidir se vai implementá-las com uma ferramenta ou manualmente.

O seletor de modo de chat e os recursos disponíveis podem depender do editor e das políticas da organização ou da empresa. Se um modo não estiver disponível, verifique o acesso e as políticas do administrador em vez de presumir que todas as interfaces do Copilot têm controles idênticos.

### A seleção de modelo altera o modelo usado no chat

O Copilot Chat permite escolher entre os modelos de IA disponíveis nos clientes compatíveis. O seletor de modelo permite que a pessoa usuária altere qual modelo atende à interação de chat. A disponibilidade pode variar conforme o plano, o cliente e as políticas da organização, e as opções de modelos podem mudar. Não dependa de uma lista fixa em materiais de treinamento procedimental sem conferi-la na documentação atual do produto.

A escolha do modelo é independente do modo da tarefa. Ask, Agent e Plan descrevem como a interação é conduzida. O modelo selecionado é o modelo subjacente ao trabalho de chat compatível. Um modelo diferente pode responder de outra forma, mas a seleção de modelo não concede permissões adicionais ao repositório nem elimina a necessidade de revisão. Ao trabalhar com código privado, as pessoas usuárias devem seguir os modelos aprovados e as políticas de dados da organização.

### Mantenha claro o limite da revisão

Trate a saída do Copilot como uma contribuição proposta. Inspecione os arquivos alterados, os testes gerados, a saída dos comandos e quaisquer dependências. Confirme se os testes cobrem o defeito relatado e se falham antes da correção, quando isso for viável. Verifique a presença de segredos acidentais, edições sem relação com a tarefa, comandos de shell inseguros e alterações que enfraqueçam a validação. No trabalho de agente, revise o diff completo, e não apenas o resumo final. Para sugestões de chat, teste o código no contexto real do projeto.

| Recurso | Finalidade típica | Foco da revisão humana |
|---|---|---|
| Sugestões em linha | Completar código durante a edição | Verificar o contexto, a correção e o estilo |
| Modo Ask | Explicar, responder e sugerir | Validar os fatos e os trechos sugeridos |
| Modo Plan | Dividir o trabalho em etapas de implementação | Verificar o escopo, as dependências e as omissões |
| Modo Agent | Executar uma tarefa delimitada usando ferramentas | Inspecionar edições, comandos, testes e efeitos colaterais |
| Seleção de modelo | Escolher um modelo disponível para o chat | Seguir as políticas de disponibilidade e de dados |

## Como funciona na prática

Para corrigir o defeito de análise de datas, comece com uma solicitação específica no modo Ask: descreva o formato da entrada, o comportamento esperado do fuso horário e a função relevante. Peça ao Copilot que identifique casos extremos e proponha testes. Compare os casos com o relato do defeito e, em seguida, adicione ou adapte testes ao estilo do projeto. Não cole dados de clientes se a política da organização proibir isso.

Se o defeito envolver um analisador, um auxiliar de validação e testes, use o modo Plan para solicitar uma sequência de alterações. Confirme se o plano inclui entradas inválidas, datas limite e requisitos de compatibilidade. Corrija as suposições antes de pedir ao modo Agent que implemente o plano delimitado. Restrinja a tarefa ao defeito e especifique quais arquivos ou comportamentos devem permanecer estáveis.

Quando o agente terminar, inspecione o diff. Confirme se ele alterou apenas os arquivos pretendidos, se os testes refletem o requisito e se não apareceram credenciais ou arquivos gerados sem relação com a tarefa. Revise cada comando executado pelo agente e execute novamente os comandos padrão de teste e análise estática no ambiente confiável do projeto. Se o código precisar de outro modelo compatível, use o seletor de modelo e repita a revisão. Uma suíte de testes aprovada é uma evidência sobre os casos testados, não uma garantia de correção geral.

:::predict Um assistente propõe uma alteração em três arquivos e informa que os testes passaram. Um arquivo muda regras de acesso fora do escopo solicitado. O que o revisor deve fazer antes da mesclagem?
Examine o diff completo, remova ou justifique a alteração sem relação e verifique os testes pertinentes na revisão final. Escolher outro modelo não demonstraria que a alteração de acesso pertence a este pull request.
:::

:::warning Armadilhas comuns
- Tratar uma sugestão plausível como código verificado. Confira-a no projeto e execute a validação relevante.
- Usar o modo Agent para um objetivo vago. Defina o escopo, o comportamento esperado e os limites antes de delegar a tarefa à ferramenta.
- Confundir o modo Plan com a implementação. Um plano descreve etapas; revisão e execução são decisões separadas.
- Presumir que a escolha do modelo altera os direitos de acesso. A seleção de modelo não substitui as permissões do repositório nem as políticas da organização.
- Revisar apenas o resumo do agente. Inspecione o diff completo e os comandos que afetaram o espaço de trabalho.
- Compartilhar código-fonte confidencial ou informações de clientes sem verificar as políticas. Use apenas clientes aprovados e siga as regras de tratamento de dados.
:::

:::exam-lens Foco do exame
- Reconheça formas comuns de assistência de código do Copilot, como sugestões, explicações, testes e correções.
- Diferencie os modos Ask, Agent e Plan pela finalidade.
- Identifique o modo Agent como trabalho autônomo que usa ferramentas, pode editar arquivos e executar comandos.
- Entenda a seleção de modelo como uma escolha entre modelos de chat disponíveis, sujeita ao cliente e às políticas.
- Mantenha a revisão humana e os testes no processo de desenvolvimento.
:::

## Resumo

- O Copilot oferece sugestões e assistência por chat para tarefas de código.
- O modo Ask responde e sugere, o modo Plan descreve o trabalho e o modo Agent pode executar uma tarefa com ferramentas.
- A seleção de modelo diz respeito ao modelo usado no chat, não à autorização do repositório.
- A disponibilidade depende de clientes compatíveis, planos e políticas da organização.
- As pessoas desenvolvedoras devem inspecionar as alterações geradas e validá-las no contexto do projeto.
