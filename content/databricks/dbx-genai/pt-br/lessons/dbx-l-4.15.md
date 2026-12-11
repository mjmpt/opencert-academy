---
id: dbx-l-4.15
exam: dbx-genai
lang: pt-br
title: "Desenvolver uma interface interativa apropriada para cenários de agente"
summary: "['Escolha de interface segue onde cada público já trabalha.', 'Databricks Apps hospedam superfícies interativas governadas para a equipe.', 'Integrações de chat precisam de mapeamento de identidade para direitos do espaço de trabalho.', 'APIs conversacionais servem consumidores programáticos, e não usuários humanos de chat.', 'Superfícies variam por público enquanto o backend governado permanece único.']"
---
## Cenário

Um agente de suporte deve alcançar usuários onde eles já trabalham. Executivos querem respostas dentro do chat da equipe, equipe de campo precisa de uma página web simples em dispositivos gerenciados e desenvolvedores querem uma interface programática para suas próprias ferramentas. A equipe debate construir uma interface e forçar cada público por ela. O engenheiro deve combinar opções de interface como Databricks Apps, integrações de chat e APIs conversacionais a cada cenário de uso.

## O que você precisa saber

### Escolha de interface segue a superfície de usuário já em uso

Agentes entregam valor na superfície que usuários habitam durante a tarefa. Chat de equipe serve a perguntas surgidas dentro de trabalho colaborativo, onde threads e menções são naturais. Um Databricks App serve a uma interface web governada em dispositivos gerenciados, com autenticação de espaço de trabalho e implantação ao lado do agente. Uma API conversacional programática serve a embutir o agente dentro de outro produto ou ferramenta de desenvolvedor. Forçar uma superfície a cada público troca adoção por arrumação interna. Enunciados de exame nomeiam o habitat do público em uma cláusula cada, como dentro do chat da equipe ou embutido em nosso próprio produto. Leia habitat como requisito de interface e combine a opção a ele.

### Databricks Apps hospedam front ends interativos governados

Databricks Apps fornecem um caminho de hospedagem para aplicações interativas, incluindo front ends de agentes, executando com governança de espaço de trabalho e integração de identidade. O aplicativo pode apresentar chat, formulários, citações e resultados estruturados chamando o endpoint governado do agente nos bastidores. Páginas estáticas e dashboards ad hoc de notebook carecem dessa história de implantação e identidade. Enunciados que descrevem uma interface web personalizada para a equipe, com login e dados governados atrás dela, apontam para o caminho Apps. O desenho declara ponto de entrada do aplicativo, o agente que ele chama e a identidade com que usuários autenticam. Interfaces de usuário em notebook são superfícies de desenvolvimento, e não front ends de produção.

### Integrações de chat herdam contexto de colaboração e limites

Integrações estilo Slack ou Teams encontram usuários em conversas encadeadas, preservando contexto da pergunta e permitindo interações de bot onde trabalho acontece. As trocas são restrições de plataforma em formatação, encadeamento e tratamento de eventos, mais mapeamento de identidade entre usuários de chat e permissões de espaço de trabalho. Interações pesadas em citações ou formulários podem caber mal em superfícies de chat e melhor em um aplicativo web. Desenho deve declarar como identidade do usuário mapeia pela integração de chat para acesso governado a recursos, seguindo a disciplina de endpoint de lições anteriores. Enunciados de exame que elogiam alcance de chat ignorando mapeamento de identidade escondem o risco avaliado. Nomeie o mapeamento e seus testes.

### APIs servem construtores, aplicativos e chat servem usuários

Uma API conversacional é a interface certa quando o consumidor é outro programa, como um front end personalizado de produto ou um agente orquestrador do domínio três. Públicos humanos geralmente precisam de uma superfície renderizada com histórico, citações e tratamento de erros, que Apps ou integrações de chat fornecem. Escolher uma API para usuários executivos de chat os força a construir seu próprio cliente, enquanto escolher um chatbot para integração de desenvolvedor embute uma superfície humana dentro de automação. Combine classe de interface com classe de consumidor. Enunciados que misturam públicos pedem um plano de interfaces por público sob um único backend governado de agente, e não uma superfície esticada por trabalhos incompatíveis.

## Como funciona na prática

O exemplo registra público, habitat e interface escolhida como tabela de planejamento. O backend de agente permanece comum, para governança e avaliação permanecerem fonte única enquanto superfícies variam.

```python
INTERFACES = [
    {'audience': 'executives in team chat', 'surface': 'chat integration'},
    {'audience': 'field staff on managed devices', 'surface': 'databricks app'},
    {'audience': 'internal product developers', 'surface': 'conversational api'},
]
```

Note o que não varia no plano. Cada superfície chama o mesmo backend governado de agente, para prompts, direitos de recuperação, guardrails e avaliação permanecerem centralizados. O que varia é renderização, entrada de identidade e formato de interação por habitat. Uma superfície de chat deve mapear identidade de chat para direitos de espaço de trabalho. Uma superfície de aplicativo autentica a equipe diretamente. Uma superfície de API autentica serviços chamadores e espera tratamento programático de citações e recusas. Questões de exame sondam exatamente essas cláusulas de mapeamento. Quando um enunciado descreve uma interface forçada única para públicos mistos, a resposta correta divide superfícies por habitat mantendo um único backend governado. Essa divisão é o movimento de desenho avaliado neste objetivo final de implantação. Teste componentes em isolamento antes de testar a aplicação montada. Chame o recuperador com uma consulta fixa e inspecione os trechos. Chame o endpoint de modelo com um prompt fixo e inspecione a resposta bruta. Depois execute a cadeia. Essa ordem transforma uma reclamação vaga sobre qualidade de respostas em uma falha localizada em uma camada, e é a ordem que o exame espera quando um enunciado descreve um resultado correto de recuperação seguido de uma resposta final malformada. Revisões de implantação devem ensaiar as operações tediosas antes do lançamento empolgante. Teste rollback da versão do modelo, do alias de prompt e do vínculo de índice separadamente e depois teste reverter o conjunto coerente junto. Confirme que registros da versão anterior permanecem consultáveis após rollback, porque análise de incidentes precisa dos dois lados do limite. Verifique que permissões ainda negam usuários restritos no caminho revertido, pois concessões emergenciais de acesso feitas durante o lançamento têm hábito de virar permanentes. Uma equipe que ensaiou esses movimentos restaura o serviço em minutos. Uma equipe que os ensaia pela primeira vez durante um incidente visível a executivos os aprenderá a preço cheio. Lançamentos de interface precisam de testes de aceitação por superfície espelhando portões de backend. Superfícies de chat devem provar mapeamento de identidade com usuários restritos, superfícies de aplicativo devem provar login e renderização de citações e superfícies de API devem provar contratos de recusa e erro para chamadores programáticos. Avaliação de backend aprovada nada diz sobre falhas específicas de superfície, como perda de contexto em threads ou quebra de renderização móvel. Mantenha testes de superfície no pipeline do domínio quatro, pertencentes ao lado dos testes de backend. Cenários de exame às vezes deslocam culpa para o agente por falhas que vivem em um mapeamento de superfície. Evidência de aceitação por superfície separa comportamento de backend de falhas de apresentação com limpeza durante triagem e revisão.

### Comparação

| Habitat do público | Classe de interface | Dever de desenho pertencente ali |
| --- | --- | --- |
| Colaboração em chat de equipe | Bot de integração de chat | Mapeamento de identidade e tratamento de contexto de threads |
| Uso web em dispositivo gerenciado | Databricks App | Login de espaço de trabalho e hospedagem governada de front end |
| Outro programa chamando | API conversacional | Autenticação de serviço e contratos programáticos |
| Exploração em notebook | Interface de notebook | Apenas desenvolvimento, nunca a superfície de produção |

Um único backend governado pode servir várias superfícies. Públicos não devem ser forçados por um único habitat.

## Armadilhas comuns

- Forçar cada público por uma única interface que serve apenas a um habitat.
- Lançar uma interface de notebook como a experiência de produção do usuário.
- Adicionar um chatbot sem mapeamento de identidade para acesso governado a recursos.
- Oferecer APIs brutas a executivos que precisam de uma superfície colaborativa renderizada.
- Duplicar backends de agente por interface, em vez de governar um único backend.

## Foco do exame

- Combine classe de interface com habitat do público e tipo de consumidor.
- Hospede superfícies web da equipe como Databricks Apps governados onde login é exigido.
- Desenhe integrações de chat com mapeamento de identidade e regras de contexto de threads.
- Mantenha um único backend governado de agente atrás de cada superfície.

## Resumo

- Escolha de interface segue onde cada público já trabalha.
- Databricks Apps hospedam superfícies interativas governadas para a equipe.
- Integrações de chat precisam de mapeamento de identidade para direitos do espaço de trabalho.
- APIs conversacionais servem consumidores programáticos, e não usuários humanos de chat.
- Superfícies variam por público enquanto o backend governado permanece único.
