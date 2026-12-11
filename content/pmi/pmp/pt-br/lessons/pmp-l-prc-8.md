---
id: pmp-l-prc-8
exam: pmp
lang: pt-br
title: "Planejar e gerenciar o cronograma: construir e baselinear"
summary: "Prepare o cronograma para a abordagem escolhida, estime tarefas e estabeleça a baseline do plano."
---

## Cenário

Uma autoridade portuária planeja a expansão de um terminal abrangendo obras civis, compra de guindastes e um novo sistema operacional. As obras civis seguem janelas de clima e tábuas de marés. Os guindastes carregam um prazo de fabricação de dezoito meses. A equipe de software trabalha em incrementos ágeis, mas precisa integrar-se a datas fixas de comissionamento. O gerente de programa precisa construir um cronograma único honrando a espinha dorsal preditiva, estimar tarefas com evidência, coordenar-se com a operação do porto e com o projeto vizinho de dragagem, e baselinear o cronograma para que a variação posterior tenha algo honesto contra o que se medir.

## O que você precisa saber

### A preparação do cronograma segue a abordagem de desenvolvimento

**A preparação do cronograma segue a abordagem de desenvolvimento**: Preparar um cronograma começa da abordagem selecionada por componente. As obras civis recebem uma rede preditiva apoiada por restrições de maré e clima. Os guindastes recebem marcos de compras para trás a partir do prazo de fabricação. Os incrementos de software recebem planos de iteração presos a datas de integração em vez de fingir que o escopo de recursos está fixo trimestres à frente. A coerência híbrida vem das emendas: eventos de integração de software alinham-se às datas de entrega dos guindastes e de prontidão do berço na espinha dorsal. Um único artefato de cronograma carrega os três ritmos com seus horizontes de planejamento diferentes, detalhado no curto prazo e em nível de marco mais longe. Forçar detalhe uniforme em toda parte desperdiça esforço de planejamento em software distante e subcompromete as obras dependentes de clima, onde as datas são implacáveis.

Julgue a preparação se o ritmo de cronograma de cada componente corresponde à sua abordagem e as emendas alinham-se às datas da espinha dorsal.

### Estimar usa benchmarks, histórico e três pontos

**Estimar usa benchmarks, histórico e três pontos**: Estimativas de tarefas combinam durações de atividades, dependências, marcos e, onde relevante, pontos de história, fundamentados em dados históricos e benchmarks. A equipe do porto compara a montagem dos guindastes a dois terminais comparáveis e usa estimativas de três pontos onde a incerteza é ampla. Um pacote com otimista 10, mais provável 14 e pessimista 18 semanas estima em 10 mais 4 vezes 14 mais 18, tudo dividido por 6, resultando em 14 semanas. Taxas históricas de inatividade por maré ajustam as durações civis em vez de deixar o clima como ressalva verbal. Estimativas registradas com sua base permitem que a variação posterior seja diagnosticada como erro de estimativa, atraso de execução ou mudança de escopo, três causas que precisam de três respostas diferentes.

Julgue as estimativas se base, fonte histórica e valores de três pontos estão registrados por tarefa significativa.

### Dependências e coordenação expõem as restrições reais

**Dependências e coordenação expõem as restrições reais**: Criar o cronograma significa sequenciar por dependências, incluindo as externas: entrega do canal pelo projeto de dragagem, fechamentos de berços pela operação do porto e desvios de concessionárias pertencentes à cidade. Reuniões de coordenação com a operação fixam janelas de fechamento antes que a rede endureça em torno de desejos. A cadeia de dependência dos guindastes é implacável: fabricação, embarque, reforço do cais, montagem, comissionamento. Plotar essa cadeia revela as obras do cais como predecessor ritmador, então a atenção da gestão e a contingência ficam ali em vez de se espalharem uniformemente. Honestidade de dependências cedo converte surpresas depois em riscos monitorados, com donos já nomeados.

Julgue a rede se dependências externas trazem donos e datas confirmadas pelos donos.

### Baselinear congela a referência contra a qual a variação se mede

**Baselinear congela a referência contra a qual a variação se mede**: Baselinear o cronograma registra as datas aprovadas como referência de desempenho, após acordo das partes interessadas sobre marcos e propriedade da folga. A baseline do porto inclui a semana de entrega dos guindastes, o gate de prontidão do berço e os eventos de integração de software, versionada e distribuída à operação e ao projeto vizinho. A execução então gerencia contra a baseline, com um plano de gestão do cronograma declarando cadência de atualização, limites de variação e rotas de mudança. Sem baseline, toda conversa de previsão renegocia o que foi prometido. Com uma, o deslize é um número com causa, o consumo da folga é propriedade compartilhada visível, e opções de recuperação podem ser precificadas contra o compromisso original.

Julgue a baseline se as datas de marcos aprovadas estão versionadas, compartilhadas com partes dependentes e sob controle de mudanças.

A verificação precisa de uma observação nova, e não de uma lembrança da ação recém executada. Reabra o registro do cronograma baselineado com estimativas e dependências e compare o valor anterior, a decisão tomada e o valor posterior nos mesmos campos. Confira também a persistência, e não apenas o resultado imediato: um acordo guardado no lugar errado, uma data revisada que nunca chegou ao cronograma compartilhado ou uma nota de parte interessada arquivada no grupo errado passam em uma olhada rápida e falham na revisão seguinte. Olhe também para os vizinhos ao lado. Se um plano mudou, confirme que o registro, o backlog ou a lista de comunicação relacionados ainda apontam para a versão atual. Registre a fonte exata consultada, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você reconstrua o raciocínio. Esse hábito transforma uma resposta plausível em evidência, e evidência é o que as opções de cenário recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo declarado, à restrição e ao momento no ciclo de vida do projeto.

## Como funciona na prática

Construa e baselineie o cronograma da expansão do terminal abrangendo obras civis, guindastes e incrementos de software.

1. Planeje o ritmo de cada componente por abordagem, com detalhe de curto prazo e horizontes distantes em nível de marco.
2. Estime tarefas significativas a partir de benchmarks e histórico, usando valores de três pontos onde a incerteza é ampla.
3. Sequencie dependências incluindo entrega da dragagem, fechamentos de berços e desvios de concessionárias, com datas confirmadas pelos donos.
4. Rastreie a cadeia dos guindastes para encontrar o predecessor ritmador e concentre ali contingência e atenção.
5. Acorde marcos e propriedade da folga com as partes interessadas, e então baselineie e versione o cronograma.
6. Publique o plano de gestão do cronograma: cadência de atualização, limites de variação e rota de mudança.

```text
schedule baseline extract (extract)
civil berth works: predictive network, tide windows, milestone week 40
crane chain: manufacture 30 weeks, ship 6, quay ready week 34, erect weeks 38 to 44
commissioning gate: week 48, shared with port operations
software: increments every 3 weeks, integration event week 44
three point example: (10 + 4x14 + 18) / 6 = 14 weeks
baseline version 1.0, dependent dredging project notified
```

O extrato da baseline mostra o planejamento híbrido funcionando como um artefato único. O detalhe ágil do software fica no curto prazo enquanto seu evento de integração se prende à cadeia dos guindastes, para que nenhum lado finja que o outro ritmo não existe. O cálculo de três pontos é registrado com suas entradas, tornando a estimativa de quatorze semanas auditável quando os reais chegarem. Notificar o projeto vizinho de dragagem na baseline transforma coordenação de descoberta posterior em dependência gerenciada.

| Componente | Ritmo | Âncora principal |
|---|---|---|
| Obras civis | Rede preditiva | Marco de maré semana 40 |
| Guindastes | Marcos de compras | Cais pronto semana 34 |
| Software | Incrementos de 3 semanas | Integração semana 44 |

## Armadilhas comuns

- **Detalhe uniforme em toda parte.** Software distante superplanejado, obras de clima subprotegidas, esforço desperdiçado nos dois sentidos.
- **Estimativas sem base.** Variação posterior não diagnosticável desperdiça a conversa de recuperação.
- **Dependências externas presumidas.** Datas de entrega não confirmadas dos vizinhos viram surpresas críticas.
- **Contingência espalhada uniformemente.** Predecessores ritmadores precisam de proteção, não de partes iguais para todas as tarefas.
- **Sem baseline.** Deslize vira opinião porque nada foi fixado contra o que medir.

## Foco do exame

- Prepare ritmos de cronograma por abordagem, com emendas alinhadas em um único artefato.
- Estime a partir de histórico e benchmarks, com valores de três pontos registrados.
- Confirme dependências externas com donos e datas antes de baselinear.
- Baselineie marcos aprovados sob controle de mudanças, com um plano de gestão.

## Resumo

- A preparação do cronograma segue a abordagem de desenvolvimento: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Estimar usa benchmarks, histórico e três pontos: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Dependências e coordenação expõem as restrições reais: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Baselinear congela a referência contra a qual a variação se mede: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Trabalhe o cronograma baselineado com estimativas e dependências em uma ordem fixa: observe, decida com as pessoas certas, registre e depois verifique com uma leitura nova.
- Escolha a opção que protege o objetivo do projeto e as pessoas que precisam usar o resultado, e não a opção que apenas parece ativa.
