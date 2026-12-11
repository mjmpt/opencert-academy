---
id: pmp-l-prc-7
exam: pmp
lang: pt-br
title: "Planejar e otimizar a qualidade: requisitos e processos"
summary: "Reúna requisitos de qualidade, planeje processos e ferramentas de qualidade e execute o plano de qualidade."
---

## Cenário

Um fornecedor de dispositivos médicos lança um dashboard de relatórios alimentado por instrumentos de laboratório. Os hospitais se importam mais com sinalizadores de precisão de resultados e trilhas de auditoria. Os reguladores se importam com registros de calibração e histórico de mudanças. Os clínicos se importam com o tempo de resposta da amostra ao relatório legível. A primeira versão passa nos testes funcionais, mas dois hospitais a rejeitam: os sinalizadores aparecem na convenção de cores errada e a trilha de auditoria não reconstrói quem alterou um resultado. O líder de qualidade precisa reunir requisitos de qualidade por parte interessada, planejar processos e ferramentas que capturem essas falhas antes da aceitação hospitalar e executar o plano como um sistema de trabalho em vez de uma fase de testes no fim.

## O que você precisa saber

### Os requisitos de qualidade vêm de cada parte interessada separadamente

**Os requisitos de qualidade vêm de cada parte interessada separadamente**: Requisitos de qualidade declaram as características que um entregável precisa ter e os padrões que precisa atender, reunidos por grupo de partes interessadas porque eles julgam atributos diferentes. Os hospitais exigem sinalizadores de precisão em sua convenção de cores e trilhas de auditoria completas. Os reguladores exigem rastreabilidade de calibração e registros controlados de mudanças. Os clínicos exigem resposta dentro de minutos definidos. Coletar isso como um objetivo único e misturado de satisfação do usuário teria perdido cada causa de rejeição, já que cada requisito vive com um dono diferente. Cada requisito registra sua fonte, padrão ou cláusula onde aplicável, medida e ponto de aceitação. Requisitos reunidos assim convertem a qualidade de uma aspiração vaga em critérios contra os quais tanto o plano de testes quanto a aceitação hospitalar podem executar.

Julgue os requisitos reunidos se cada um traz uma fonte de parte interessada, um padrão onde aplicável e um critério mensurável.

### A qualidade se planeja nos processos, não se testa no fim

**A qualidade se planeja nos processos, não se testa no fim**: Planejar a qualidade seleciona os processos e ferramentas que previnem defeitos e os detectam com eficiência: revisões de desenho para convenções de sinalizadores, verificação automatizada da trilha de auditoria, gates de calibração ligados à liberação e regras de amostragem para medir o tempo de resposta. As falhas do dashboard compartilham um padrão: ambas eram detectáveis cedo por processo, revisão da convenção de cores na fase de desenho e testes de reconstrução da trilha durante a construção, por uma fração do custo da rejeição hospitalar. A seleção de processos pondera o custo do defeito em cada etapa. Ferramentas de prevenção custam tempo de analista. Ferramentas de detecção custam tempo de execução. Falhas custam confiança hospitalar e retrabalho sob penalidades contratuais. O plano aloca esforço onde o custo total da qualidade cai, e não onde o hábito de testes aponta.

Julgue o plano de qualidade se cada requisito principal mapeia para um processo de prevenção ou detecção antes de a construção terminar.

### Ferramentas e técnicas correspondem ao modo de falha

**Ferramentas e técnicas correspondem ao modo de falha**: Ferramentas de qualidade são escolhidas pela falha que tratam. Folhas de verificação quantificam erros de sinalizadores por clínica. A análise de causa e efeito estrutura por que a reconstrução da auditoria falhou. Gráficos de controle acompanham a variação do tempo de resposta por hora. Fluxogramas tornam visível o caminho de alteração, para que a etapa de auditoria ausente fique óbvia. O líder resiste à moda de ferramentas e registra o motivo por seleção no plano de qualidade: esta ferramenta, para este requisito, produzindo esta evidência neste gate. A saída da ferramenta alimenta decisões. Um gráfico de controle mostrando variação de tempo de resposta concentrada em um turno de instrumento dispara revisão de pessoal, o que é gestão da qualidade produzindo mudança operacional em vez de apenas arquivar gráficos.

Julgue a seleção de ferramentas se cada ferramenta nomeia um modo de falha e a decisão que sua saída informa.

### Executar o plano produz evidência nos gates

**Executar o plano produz evidência nos gates**: Executar significa rodar os processos planejados e produzir evidência em cada gate: registros de revisão com ações encerradas, resultados de testes de reconstrução de auditoria, aprovações de gate de calibração ligadas a versões de liberação. Revisões contínuas de qualidade durante a construção capturam desvios cedo, e verificações de conformidade regulatória rodam contra as cláusulas de padrão coletadas no planejamento. A nova liberação do dashboard passa na aceitação hospitalar porque a evidência da revisão de convenção de sinalizadores e os resultados da reconstrução de auditoria chegam com a construção, e não como promessas. A disciplina de evidência também protege a equipe: quando um hospital questiona uma alteração de resultado meses depois, a evidência da trilha de auditoria produzida durante a execução responde em minutos em vez de disparar uma investigação.

Julgue a execução se existe evidência de gate por requisito, datada e ligada à liberação que aprovou.

A verificação precisa de uma observação nova, e não de uma lembrança da ação recém executada. Reabra o registro do plano de qualidade e do pacote de evidências de gate e compare o valor anterior, a decisão tomada e o valor posterior nos mesmos campos. Confira também a persistência, e não apenas o resultado imediato: um acordo guardado no lugar errado, uma data revisada que nunca chegou ao cronograma compartilhado ou uma nota de parte interessada arquivada no grupo errado passam em uma olhada rápida e falham na revisão seguinte. Olhe também para os vizinhos ao lado. Se um plano mudou, confirme que o registro, o backlog ou a lista de comunicação relacionados ainda apontam para a versão atual. Registre a fonte exata consultada, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você reconstrua o raciocínio. Esse hábito transforma uma resposta plausível em evidência, e evidência é o que as opções de cenário recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo declarado, à restrição e ao momento no ciclo de vida do projeto.

## Como funciona na prática

Planeje a qualidade do dashboard por requisitos das partes interessadas, seleção de processos, ferramentas e evidência de gate.

1. Colete requisitos de qualidade por grupo de partes interessadas, com fonte, padrão, medida e ponto de aceitação.
2. Mapeie cada requisito para processos de prevenção e detecção, considerando custos por etapa.
3. Selecione ferramentas por modo de falha e registre a decisão que cada saída de ferramenta precisa informar.
4. Construa evidência de gate no processo de liberação: revisões encerradas, testes de reconstrução, aprovações de calibração.
5. Rode a revisão da convenção de sinalizadores e o teste de reconstrução de auditoria na construção atual e registre achados.
6. Reemita aos hospitais com evidência de gate ligada à versão de liberação para aceitação.

```text
quality plan gate evidence (extract)
flag convention: design review signed, 2 colour faults fixed before build
audit trail: reconstruction test 40 of 40 amendments traced, evidence linked release 2.1
calibration: gate record per instrument, release blocked until complete
turnaround: control chart by hour, variance traced to night shift staffing
acceptance: hospitals accept release with evidence pack
```

A evidência de gate mostra a qualidade executada durante a construção em vez de afirmada depois dela. A revisão de sinalizadores capturou a convenção de cores na fase de desenho, onde a correção custou horas em vez de uma rejeição hospitalar. O teste de reconstrução prova o requisito de auditoria com uma contagem, e não uma opinião. Ligar a evidência à liberação 2.1 permite que uma consulta hospitalar posterior seja respondida contra a construção exata que produziu o resultado disputado.

| Requisito | Processo | Evidência de gate |
|---|---|---|
| Convenção de sinalizadores | Revisão de desenho | Revisão assinada, falhas encerradas |
| Trilha de auditoria | Teste de reconstrução | 40 de 40 rastreadas |
| Calibração | Gate de liberação | Aprovação por instrumento |

## Armadilhas comuns

- **Qualidade como teste final.** Defeitos detectáveis no desenho viram rejeições hospitalares ao custo máximo.
- **Objetivos de qualidade misturados.** Um desejo único de satisfação esconde os critérios por parte interessada que realmente falham na aceitação.
- **Seleção de ferramentas pela moda.** Gráficos sem um modo de falha ou decisão em mente viram exercícios de arquivamento.
- **Evidência prometida depois.** Alegações de gate sem registros datados ligando versões de construção colapsam na primeira consulta.
- **Revisões sem encerramento.** Achados registrados e ignorados ensinam às equipes que gates de qualidade são teatro.

## Foco do exame

- Reúna requisitos de qualidade por parte interessada, com padrões e critérios mensuráveis.
- Planeje processos de prevenção e detecção correspondentes ao custo do defeito por etapa.
- Selecione ferramentas por modo de falha, cada uma ligada a uma decisão que sua saída informa.
- Execute com evidência de gate datada ligada à versão de liberação aprovada.

## Resumo

- Os requisitos de qualidade vêm de cada parte interessada separadamente: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- A qualidade se planeja nos processos, não se testa no fim: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Ferramentas e técnicas correspondem ao modo de falha: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Executar o plano produz evidência nos gates: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Trabalhe o plano de qualidade e o pacote de evidências de gate em uma ordem fixa: observe, decida com as pessoas certas, registre e depois verifique com uma leitura nova.
- Escolha a opção que protege o objetivo do projeto e as pessoas que precisam usar o resultado, e não a opção que apenas parece ativa.
