---
id: pmp-l-prc-8b
exam: pmp
lang: pt-br
title: "Planejar e gerenciar o cronograma: analisar e controlar"
summary: "Execute o plano de gestão do cronograma, analise a variação e recupere o caminho crítico."
---

## Cenário

Na semana trinta, o programa do terminal relata atraso. O reforço do cais terminou duas semanas tarde. O projeto de dragagem entregou três dias tarde. A fabricação dos guindastes está no prazo. Os incrementos de software continuam estáveis. A operação do porto pergunta se o gate de comissionamento da semana quarenta e oito ainda se sustenta. O gerente de programa precisa analisar a variação do cronograma contra a baseline, identificar o caminho crítico a partir da lógica da rede e apresentar opções de recuperação que protejam o gate sem fingir que existe folga onde a rede diz que não existe.

## O que você precisa saber

### A análise do caminho crítico encontra onde o atraso realmente morde

**A análise do caminho crítico encontra onde o atraso realmente morde**: A análise de variação de cronograma começa pela lógica da rede, não pela atividade atrasada mais barulhenta. O segmento da cadeia dos guindastes vai da fabricação ao embarque, à prontidão do cais, à montagem e ao comissionamento. O atraso de duas semanas do cais está diretamente nesse caminho, então move o gate a menos que seja recuperado. O atraso da entrega da dragagem afeta as obras do berço, com folga disponível, então ameaça menos apesar de ser discutido primeiro nas reuniões. Calcular os comprimentos dos caminhos torna o argumento concreto: o caminho pelo cais e pela montagem dos guindastes totaliza o maior comprimento e impulsiona a data do gate. Esforço de recuperação gasto fora desse caminho é teatro desperdiçado, por mais ocupado que pareça nos relatórios semanais.

Julgue a análise se o impacto do atraso é calculado pela rede, caminho por caminho.

### A folga é propriedade compartilhada gasta deliberadamente

**A folga é propriedade compartilhada gasta deliberadamente**: A folga total em caminhos não críticos absorve pequenos atrasos sem mover marcos, e consumir folga é uma decisão gerenciada, não um acidente descoberto depois. A folga das obras do berço absorveu o atraso da dragagem, protegendo o marco da semana quarenta. O gerente acompanha o consumo de folga por caminho na atualização semanal, porque folga gasta silenciosamente por uma equipe vira criticidade imposta a todos. Caminhos quase críticos recebem status de vigilância: se sua folga cair abaixo do limite de relatório, eles entram na pauta de recuperação antes de virarem o caminho crítico. A disciplina da folga converte o relatório de cronograma de anúncios de datas em alerta precoce sobre onde o gate está realmente ameaçado.

Julgue a gestão da folga se o consumo é acompanhado por caminho, com limites de vigilância combinados.

### As opções de recuperação são precificadas contra o gate

**As opções de recuperação são precificadas contra o gate**: Recuperar um gate ameaçado significa escolher entre re-sequenciamento, recursos adicionais, faseamento de escopo e movimento de data aceito, cada um precificado em custo, risco e consequência de qualidade. As opções de recuperação do cais incluem trabalho noturno nos restos do reforço a custo premium, paralelizar a preparação da montagem e fasear o comissionamento para que a integração de software prossiga no berço um enquanto o berço dois termina. O gerente apresenta as opções contra o gate da semana quarenta e oito, com efeitos sobre a folga declarados. Comprimir trabalho crítico sem precificar o risco de qualidade na cura do concreto do cais repete o erro original em nova forma. Opções precificadas permitem à operação do porto escolher conscientemente entre dinheiro, disrupção do faseamento e movimento de data.

Julgue a recuperação se as opções declaram efeito no gate, custo e risco de qualidade antes de uma escolha ser pedida.

### Executar o plano mantém a variação visível semanalmente

**Executar o plano mantém a variação visível semanalmente**: A execução do cronograma sob o plano de gestão significa atualizações semanais a partir de inícios e fins reais, recálculo da rede e relatório de variação contra limites da baseline. Duas semanas de deslize do cais dispararam a pauta de recuperação dentro de um ciclo de atualização porque o limite foi definido em cinco dias para atividades do caminho crítico. O recálculo semanal também captura mudanças de lógica: se um predecessor termina cedo fora de sequência, os sucessores não são automaticamente puxados à frente sem verificações de recursos. A disciplina produz um cronograma que permanece um instrumento de previsão em vez de um ritual de relatório, e toda decisão de recuperação atualiza a baseline apenas por controle de mudanças, preservando o registro original de variação para as lições aprendidas.

Julgue a execução se o recálculo semanal move decisões de recuperação para dentro de um ciclo da violação do limite.

A verificação precisa de uma observação nova, e não de uma lembrança da ação recém executada. Reabra o registro da análise do caminho crítico e das opções de recuperação e compare o valor anterior, a decisão tomada e o valor posterior nos mesmos campos. Confira também a persistência, e não apenas o resultado imediato: um acordo guardado no lugar errado, uma data revisada que nunca chegou ao cronograma compartilhado ou uma nota de parte interessada arquivada no grupo errado passam em uma olhada rápida e falham na revisão seguinte. Olhe também para os vizinhos ao lado. Se um plano mudou, confirme que o registro, o backlog ou a lista de comunicação relacionados ainda apontam para a versão atual. Registre a fonte exata consultada, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você reconstrua o raciocínio. Esse hábito transforma uma resposta plausível em evidência, e evidência é o que as opções de cenário recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo declarado, à restrição e ao momento no ciclo de vida do projeto.

## Como funciona na prática

Analise a variação do cronograma do terminal na semana trinta e prepare opções precificadas de recuperação para o gate de comissionamento.

1. Recalcule a rede a partir dos reais e calcule comprimentos de caminhos para identificar o caminho crítico.
2. Aloque o atraso do cais e o atraso da dragagem aos seus caminhos e declare separadamente os efeitos no gate.
3. Acompanhe o consumo de folga por caminho e coloque caminhos quase críticos em status de vigilância.
4. Precifique opções de recuperação: trabalho noturno, preparação paralela, comissionamento faseado, movimento de data.
5. Apresente as opções à operação do porto, com consequências de custo, risco, qualidade e folga declaradas.
6. Registre a recuperação escolhida, atualize previsões semanalmente e mantenha intacto o registro de variação da baseline.

```text
critical path check (worked extract)
path via quay and erection: manufacture 30 + ship 6 + erection 6 + commissioning 2 = 44 weeks driving gate
path via berth works: total 42 weeks, float 2 weeks absorbs dredging delay
quay delay +2 weeks sits on driving path, gate at risk without recovery
options: night working +18k protects gate, phased commissioning protects gate with disruption
float watch: berth path float now 1 week, weekly review
```

O cálculo mostra por que a ordem da reunião importa: o atraso da dragagem discutido primeiro carrega proteção de folga, enquanto o atraso do cais move o gate. Totais de caminhos convertem ansiedade de cronograma em aritmética que o conselho de operações pode auditar. O status de vigilância de folga no caminho do berço significa que o atraso absorvido é monitorado em vez de esquecido. As opções de recuperação são precificadas antes do compromisso, incluindo o risco de qualidade que o trabalho noturno no concreto carregaria.

| Caminho | Comprimento | Efeito no gate |
|---|---|---|
| Cais e montagem | 44 semanas | Impulsiona, atraso move o gate |
| Obras do berço | 42 semanas | Folga de 2 semanas absorve o atraso |
| Incrementos de software | Alinhados à integração | Protegidos pela opção de faseamento |

## Armadilhas comuns

- **Atraso mais barulhento primeiro.** A atenção da reunião segue o volume de reclamação em vez da lógica da rede.
- **Folga gasta em silêncio.** Consumo não acompanhado torna caminhos saudáveis críticos sem aviso.
- **Recuperação sem precificação.** Compressão sem custo troca risco de cronograma por falha de qualidade.
- **Apenas atualizações mensais.** Violações de limite descobertas tarde perdem a janela barata de recuperação.
- **Apagar a variação com nova baseline.** Apagar as datas originais destrói responsabilidade e aprendizagem.

## Foco do exame

- Analise a variação pela lógica da rede e por comprimentos de caminhos calculados.
- Acompanhe a folga por caminho como propriedade compartilhada, com limites de vigilância.
- Precifique opções de recuperação contra o gate, com custo e risco de qualidade declarados.
- Atualize semanalmente a partir dos reais e mantenha a variação da baseline visível sob controle de mudanças.

## Resumo

- A análise do caminho crítico encontra onde o atraso realmente morde: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- A folga é propriedade compartilhada gasta deliberadamente: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- As opções de recuperação são precificadas contra o gate: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Executar o plano mantém a variação visível semanalmente: mantenha o dono nomeado, a evidência atual e o próximo ponto de revisão juntos em um único registro.
- Trabalhe a análise do caminho crítico e as opções de recuperação em uma ordem fixa: observe, decida com as pessoas certas, registre e depois verifique com uma leitura nova.
- Escolha a opção que protege o objetivo do projeto e as pessoas que precisam usar o resultado, e não a opção que apenas parece ativa.
