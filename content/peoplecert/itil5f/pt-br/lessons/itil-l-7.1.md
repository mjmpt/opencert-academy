---
id: itil-l-7.1
exam: itil5f
lang: pt-br
title: "ITIL com DevOps"
summary: "Explique como ITIL e DevOps se complementam no ciclo de vida de produto e serviço."
---

## Cenário

Um grupo de software publica construções diárias enquanto a operação de serviços ainda executa conselhos mensais de mudança e aprovações em papel. As publicações passam pelo desenvolvimento sem problemas e depois emperram na introdução do serviço porque monitoramento, orientação de suporte e planos de reversão chegam tarde. Os dois líderes param de discutir qual processo vence. Eles mapeiam um único ciclo de vida onde práticas DevOps alimentam práticas ITIL: pipelines produzem evidência, as operações definem objetivos de serviço e incidentes fluem de volta como correções de produto em vez de culpa.

## O que você precisa saber

### Um ciclo de vida, forças complementares

ITIL e DevOps são complementares quando aplicados em um único ciclo de vida de produto e serviço. O DevOps contribui com retorno rápido, pipelines automatizados de construção e teste, infraestrutura como código e propriedade próxima dos resultados pelas equipes de produto. O ITIL contribui com objetivos de serviço, governança, disciplina de fornecedores e risco e práticas estruturadas para incidentes, problemas, mudanças e melhoria contínua. Nenhum substitui o outro. DevOps sem disciplina de serviço publica rápido em dívida operacional. ITIL sem retorno DevOps governa um pipeline lento que aprende tarde demais.

Escolha complementaridade em vez de substituição. Opções de exame que forçam uma escolha entre ITIL e DevOps geralmente descrevem a armadilha, e não a resposta.

### Onde as práticas se encaixam

As práticas ITIL se encaixam com rotinas DevOps em pontos concretos. A habilitação de mudanças consome evidência do pipeline, como testes automatizados, revisão por pares e histórico de implantação, em vez de coletar assinaturas. O gerenciamento de incidentes alimenta backlogs de produto com dados de causa de falha, enquanto a gestão de problemas transforma incidentes repetidos em correções de engenharia. Objetivos de nível de serviço definem metas de confiabilidade contra as quais os pipelines testam. Revisões de melhoria contínua combinam métricas de entrega com resultados de serviço, para que velocidade e estabilidade melhorem juntas em vez de trocar uma pela outra.

Nomeie o ponto de encaixe em um cenário: evidência do pipeline em decisões de mudança, dados de incidentes em itens de backlog, objetivos de serviço em testes do pipeline.

### Responsabilidade compartilhada vence muros de passagem

A propriedade no estilo DevOps significa que equipes de produto levam serviços para a operação com monitoramento, manuais de operação e prontidão de suporte incorporados. A propriedade de serviço ITIL significa que um responsável nomeado observa resultados, experiência e melhoria contínua entre fornecedores e equipes. A combinação remove o muro onde o desenvolvimento declara pronto e as operações herdam surpresas. Escalas de plantão, revisões sem culpa e objetivos de serviço de propriedade conjunta tornam o modelo compartilhado real. A governança então assegura resultados e risco sem reconstruir o muro em forma de papelada.

Prefira opções com propriedade conjunta, objetivos compartilhados e ciclos de retorno. Rejeite modelos de passagem onde cada lado otimiza apenas o seu estágio.

### Automação serve a resultados governados

A automação do pipeline se destaca em mecânica repetível: construir, testar, implantar e reverter. A governança ITIL decide quais resultados a automação precisa provar antes da publicação e quais riscos precisam de julgamento humano. Evidência automatizada permite que a habilitação de mudanças avance na velocidade do pipeline mantendo a qualidade de auditoria. Práticas de confiabilidade, como orçamentos de erro, transformam objetivos de serviço em decisões de publicação. O par funciona quando a automação fornece evidência e a governança fornece limiares, em vez de qualquer lado reivindicar todo o trabalho.

Combine cada afirmação de automação com o resultado governado que ela prova. Velocidade com evidência é o padrão complementar.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o emperramento de publicação do grupo de software e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Encaixe um pipeline DevOps com práticas ITIL para um serviço digital.

1. Defina objetivos de serviço e orçamentos de erro com o responsável pelo serviço antes que o trabalho do pipeline comece.
2. Conecte a evidência do pipeline (testes, revisões, histórico de implantação) às decisões de habilitação de mudanças.
3. Encaminhe incidentes e falhas repetidas para o backlog do produto, com dados de causa anexados.
4. Coloque monitoramento, manuais de operação e testes de reversão na definição de pronto para cada publicação.
5. Revise métricas de entrega ao lado de resultados de serviço em um único fórum de melhoria contínua.
6. Mantenha um responsável nomeado pelo serviço, responsável por resultados entre construção, execução e partes de fornecedores.

```text
service objectives: availability, response, error budget
pipeline evidence: tests, review, deploy history
change decision: evidence plus risk tier
feedback: incidents and problems into backlog
review: delivery metrics with service outcomes
```

Leia o padrão novamente: o DevOps fornece retorno rápido e evidenciado dentro do ciclo de vida. O ITIL fornece objetivos, governança e práticas que transformam esse retorno em resultados de serviço confiáveis. Cenários recompensam os pontos de encaixe: evidência em mudanças, falhas em backlog, objetivos em testes. Cenários punem muros de passagem e rivalidade de processos, porque ambos tornam o aprendizado mais lento enquanto os consumidores sentem o atraso.

| Capacidade | Contribuição DevOps | Contribuição ITIL |
|---|---|---|
| Decisões de publicação | Testes automatizados e evidência de implantação | Níveis de risco e governança de mudanças |
| Confiabilidade | Observabilidade e reversão rápida | Objetivos de serviço e orçamentos de erro |
| Ciclos de aprendizado | Revisões sem culpa e retorno rápido | Gestão de problemas e melhoria contínua |

## Armadilhas comuns

- **Enquadrar ITIL ou DevOps como vencedor.** O ciclo de vida precisa de velocidade de retorno e disciplina de serviço juntas.
- **Conselhos de mudança em papel sobre evidência do pipeline.** Decisões baseadas em evidência são mais rápidas e mais auditáveis.
- **Passar construções prontas por cima de muros.** A propriedade deve incluir operabilidade desde a primeira sprint.
- **Medir apenas contagens de implantação.** Combine métricas de entrega com resultados de serviço e experiência.
- **Permitir que incidentes morram em chamados.** Falhas repetidas precisam se tornar correções de backlog por meio da gestão de problemas.

## Foco do exame

- Explique a complementaridade: velocidade de retorno DevOps com disciplina de serviço ITIL.
- Nomeie encaixes concretos: evidência em mudanças, incidentes em backlog, objetivos em testes.
- Prefira propriedade compartilhada e objetivos conjuntos a muros de passagem.
- Combine automação com resultados governados e limiares.

## Resumo

- O emperramento de publicação do grupo de software: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Um ciclo de vida, forças complementares**: ITIL e DevOps são complementares quando aplicados em um único ciclo de vida de produto e serviço.
- **Onde as práticas se encaixam**: As práticas ITIL se encaixam com rotinas DevOps em pontos concretos.
- **Responsabilidade compartilhada vence muros de passagem**: A propriedade no estilo DevOps significa que equipes de produto levam serviços para a operação com monitoramento, manuais de operação e prontidão de suporte incorporados.
- **Automação serve a resultados governados**: A automação do pipeline se destaca em mecânica repetível: construir, testar, implantar e reverter.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
