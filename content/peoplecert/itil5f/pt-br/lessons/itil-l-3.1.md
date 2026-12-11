---
id: itil-l-3.1
exam: itil5f
lang: pt-br
title: "O ciclo de vida de produto e serviço"
summary: "Explique o ciclo de vida, seus estágios e seu uso iterativo em decisões de gerenciamento."
---

## Cenário

Uma autoridade de transporte opera um serviço de informação ao passageiro que começou como um piloto em uma única cidade. Cinco anos depois, horários, alertas, links de bilhetagem e orientações de acessibilidade chegam de fornecedores diferentes, e nenhuma equipe consegue dizer qual estágio da vida do serviço vem a seguir. Uma grande mudança de horários força lançamentos semanais, mas incidentes graves ainda esperam um ciclo trimestral de planejamento. O responsável pelo serviço precisa mostrar o ciclo de vida completo, explicar onde a iteração acontece dentro dele e parar de tratar cada lançamento como reinício ou como crise.

## O que você precisa saber

### Estágios do ciclo de vida seguem o valor, não as datas do projeto

O ciclo de vida de produto e serviço descreve o período desde descobrir uma necessidade, passando por projetar, construir ou adquirir, fazer a transição, operar, entregar e dar suporte, até melhoria e encerramento. Os estágios se sobrepõem na prática porque o retorno da operação pode provocar redesenho enquanto o serviço ainda funciona. Decisões de aquisição, pessoal e governança diferem por estágio, então interpretar mal o estágio leva a aprovações erradas e medidas erradas. Um serviço estável precisa de medidas operacionais, enquanto uma oferta nova precisa de evidência de descoberta e desenho.

Localize o cenário no ciclo de vida antes de julgar a urgência. Um pedido para encerrar um canal de alerta duplicado pertence a um tipo de decisão diferente de um pedido para descobrir demanda por um canal novo.

### A iteração acontece dentro do ciclo de vida

Iteração significa repetir o trabalho de estágios em ciclos curtos usando retorno, em vez de concluir cada estágio uma vez em uma longa sequência. A descoberta pode ser revista depois que os dados operacionais chegam. O desenho pode ser ajustado após lições da transição. O trabalho de construção pode avançar em incrementos que os clientes testam cedo. A iteração não remove estágios; ela os agenda repetidamente em uma escala adequada ao risco e à velocidade do retorno. Lançamentos semanais de horários precisam de ciclos internos rápidos dentro de um quadro operacional estável.

Escolha iteração quando o retorno é frequente e a reversibilidade é alta. Escolha garantia mais completa quando risco, regulação ou custo de reversão são altos. As opções do exame testam esse julgamento de adequação.

### A responsabilidade pelo ciclo de vida sobrevive ao fim dos projetos

Projetos terminam; produtos e serviços persistem. O ciclo de vida precisa de um responsável que carregue a responsabilidade entre fronteiras de projeto: qualidade do resultado, experiência do consumidor, desempenho do fornecedor e momento do encerramento. Sem essa continuidade, cada projeto otimiza sua própria entrega e ninguém é dono do serviço que envelhece, das gambiarras que se acumulam ou da decisão de encerrar. O pensamento de ciclo de vida atribui a visão longa a um papel nomeado mesmo quando a entrega é organizada como projetos temporários.

Pergunte quem é dono da oferta depois que o projeto encerra. Responsabilidade órfã é a lacuna que o conceito de ciclo de vida existe para prevenir.

### O ciclo de vida evita responsabilidade órfã

Serviços órfãos aparecem quando equipes de construção se dissolvem no lançamento e operadores herdam escolhas não documentadas. O gerenciamento de ciclo de vida mantém responsabilidade, medidas e critérios de encerramento ligados à oferta entre os estágios. A melhoria contínua alimenta cada estágio, enquanto a governança observa transições de estágio onde custo e risco aumentam. A sustentabilidade também pertence aqui: encerrar canais duplicados reduz custo de fornecedor e confusão do usuário ao mesmo tempo.

Pergunte qual estágio é dono da decisão atual e qual registro prova que a oferta pertence ali. Evidência de estágio ausente geralmente significa que responsabilidade, e não esforço, é a lacuna real.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o mapa de ciclo de vida da informação ao passageiro e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Mapeie o serviço de informação ao passageiro em seu ciclo de vida e defina regras de iteração para a mudança semanal de horários.

1. Coloque cada capacidade atual em descobrir, projetar, adquirir ou construir, transicionar, operar, entregar e dar suporte ou encerrar.
2. Marque capacidades com responsáveis ausentes ou medidas ausentes como riscos de ciclo de vida no registro.
3. Defina o ciclo semanal de iteração: verificação de dados de horários, lançamento pequeno, aviso ao usuário, monitoramento de incidente.
4. Defina o ciclo mais lento para mudanças de acessibilidade e de aquisição que precisam de garantia mais completa.
5. Defina critérios de encerramento para canais de alerta duplicados, com períodos de aviso ao consumidor.
6. Publique o mapa de ciclo de vida no registro do serviço e revise-o em cada reunião trimestral de planejamento.

```text
stages: discover, design, acquire/build, transition, operate/deliver/support, improve, retire
weekly loop: data check, small release, notice, watch
slow loop: accessibility, supplier terms, assurance
retire candidates: duplicate alert channels
owner: passenger information service owner
```

O mapa encerra o hábito de reinício. A mudança semanal se torna uma iteração planejada dentro da operação em vez de uma crise trimestral. Decisões lentas mantêm seu caminho de garantia. A responsabilidade por estágio sobrevive a mudanças de fornecedor porque o registro, e não a memória pessoal, carrega o histórico da oferta.

| Estágio do ciclo de vida | Decisão típica | Evidência necessária |
|---|---|---|
| Descobrir e projetar | Forma do problema e da solução | Evidência de demanda e viabilidade |
| Adquirir e construir | Fazer, comprar ou estabelecer parceria | Testes de custo, risco e adequação |
| Transição | Publicação em uso real | Prontidão e plano de reversão |
| Operar e dar suporte | Executar e melhorar | Medidas de resultado e experiência |

## Armadilhas comuns

- **Tratar o ciclo de vida como uma esteira de mão única.** O retorno legitimamente devolve trabalho para estágios anteriores.
- **Iterar tudo na mesma velocidade.** Mudanças de alto risco precisam de garantia mais completa do que correções de dados de horários.
- **Dissolver a responsabilidade no lançamento.** Operadores herdam custo e risco que construtores devem ajudar a prevenir.
- **Ignorar o encerramento.** Canais duplicados consomem dinheiro e confundem usuários até que alguém os encerre.
- **Confundir datas de projeto com estágios.** Um marco de calendário não prova prontidão de ciclo de vida.

## Foco do exame

- Localize o estágio da oferta antes de julgar qual decisão ou medida se encaixa.
- Adeque a velocidade de iteração à frequência do retorno e ao custo de reversão.
- Mantenha responsabilidade e critérios de encerramento ligados em todos os estágios.
- Rejeite descrições de ciclo de vida de passagem única nas opções do cenário.

## Resumo

- O mapa de ciclo de vida da informação ao passageiro: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Estágios do ciclo de vida seguem o valor, não as datas do projeto**: O ciclo de vida de produto e serviço descreve o período desde descobrir uma necessidade, passando por projetar, construir ou adquirir, fazer a transição, operar, entregar e dar suporte, até melhoria e encerramento.
- **A iteração acontece dentro do ciclo de vida**: Iteração significa repetir o trabalho de estágios em ciclos curtos usando retorno, em vez de concluir cada estágio uma vez em uma longa sequência.
- **A responsabilidade pelo ciclo de vida sobrevive ao fim dos projetos**: Projetos terminam; produtos e serviços persistem.
- **O ciclo de vida evita responsabilidade órfã**: Serviços órfãos aparecem quando equipes de construção se dissolvem no lançamento e operadores herdam escolhas não documentadas.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
