---
id: itil-l-5.2
exam: itil5f
lang: pt-br
title: "Mapeamento e gerenciamento de fluxos de valor"
summary: "Explique o propósito do mapeamento e do gerenciamento, a relação entre eles e os elementos de um mapa útil."
---

## Cenário

Uma equipe de alta hospitalar desenha seu fluxo em um quadro branco após um inverno de esperas por macas. A imagem mostra doze etapas e três filas, mas ninguém registra tempos, responsáveis ou onde os resumos de alta retornam para correções. Dois meses depois o cartaz está desatualizado e as esperas estão em outro lugar. O gerente de operações reinicia o trabalho corretamente: mapear o estado atual com tempos medidos de etapas, acordar o estado futuro e depois gerenciar o fluxo semanalmente contra métricas de fluxo para que o mapa permaneça uma ferramenta de trabalho em vez de decoração de parede.

## O que você precisa saber

### Mapeamento torna o fluxo visível e mensurável

O mapeamento de fluxos de valor registra as etapas que uma demanda segue, as filas entre etapas, as passagens e o tempo que cada etapa leva ou espera. Um bom mapa mede o tempo de trabalho separadamente do tempo de espera, porque as esperas geralmente dominam o tempo de fluxo e se escondem nas passagens. Ele também marca ciclos de retrabalho, onde informação ausente envia o trabalho para trás. O propósito é qualidade de decisão: o esforço de melhoria vai para a restrição medida em vez da reclamação mais alta.

Julgue um mapa por saber se tempos, filas e responsáveis estão registrados. Um diagrama de caixas sem medidas é uma opinião, não um mapa de estado atual.

### Gerenciamento mantém o fluxo melhorando após o mapa

O gerenciamento de fluxos de valor é a disciplina contínua que revisa métricas de fluxo, remove bloqueios e ajusta o fluxo à medida que demanda e capacidade mudam. O mapeamento responde onde estamos agora e onde queremos estar. O gerenciamento responde como o fluxo se desempenha nesta semana, o que mudou e qual restrição atacar em seguida. Equipes que mapeiam uma vez e nunca gerenciam geralmente veem a restrição migrar para uma nova etapa enquanto suas melhorias miram a antiga.

Escolha linguagem de gerenciamento quando um cenário envolve revisões semanais, gargalos que migram ou um mapa que parou de corresponder à realidade.

### Elementos de um mapa útil de fluxo de valor

Um mapa utilizável mostra o evento gatilho, cada etapa em sequência, o responsável por cada etapa, tamanhos de fila ou tempos de espera, tempos de trabalho, passagens e suas taxas de falha e a medida de resultado no final. Ele marca etapas de habilitação e fornecedores externos com o mesmo cuidado das etapas internas. Datas e fontes de dados importam, porque um mapa desenhado de memória em janeiro engana decisões em junho. O elemento final é o conjunto de medidas: tempo de fluxo, vazão, taxa de retrabalho e qualidade do resultado.

Quando uma opção do exame lista elementos de mapa, prefira o conjunto completo: etapas, responsáveis, esperas, passagens, retrabalho e métricas de resultado, cada um ligado a uma fonte de dados.

### O desenho do estado futuro segue a restrição medida

Depois que o estado atual é medido, a equipe desenha um estado futuro que ataca o bloco restritivo, o protege com critérios de entrada e limites de trabalho e declara o ganho esperado de tempo de fluxo. Mudanças pequenas e reversíveis testadas no fluxo real vencem redesenhos grandes desenhados em workshops. Cada mudança de estado futuro recebe um responsável e uma data de revisão, o que converte o mapa de análise em gerenciamento. O caso de alta hospitalar melhorou somente quando a qualidade do resumo na etapa da enfermaria foi medida e corrigida, cortando retornos que reabasteciam a fila.

Vincule cada afirmação de estado futuro a um valor medido do estado atual. Benefícios não medidos são esperanças, e respostas de exame raramente recompensam esperanças frente a evidência.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o fluxo de alta hospitalar e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Construa um mapa de estado atual para a alta hospitalar e depois desenhe e gerencie o estado futuro.

1. Percorra vinte altas recentes de ponta a ponta e cronometre cada etapa e fila a partir dos registros do sistema.
2. Adicione responsáveis, contagens de falhas de passagem e razões de retorno a cada etapa do mapa.
3. Publique o estado atual com o tempo de fluxo dividido em tempo de trabalho e tempo de espera por etapa.
4. Desenhe o estado futuro em torno do maior bloco de espera, com critérios de entrada para essa etapa.
5. Atribua responsabilidade pelo fluxo e uma revisão semanal que acompanhe tempo de fluxo, vazão e retrabalho.
6. Atualize o mapa após cada mudança para que a próxima decisão sobre restrições use medidas novas.

```text
trigger: decision to discharge
steps: summary, pharmacy, transport, bed release (owners recorded)
measure per step: work minutes, queue minutes, bounce back rate
outcome measures: total flow time, discharges per day, readmission watch
review: weekly, stream owner accountable
```

Note como os elementos transformam um cartaz em um instrumento. Responsáveis tornam as etapas acionáveis, medidas de espera expõem a restrição real e o ritmo semanal de gerenciamento mantém o mapa honesto à medida que a restrição se move. A relação importa para o exame: o mapeamento diagnostica, o gerenciamento sustenta. Cenários que elogiam um exercício único de mapeamento, mas nunca revisam o fluxo, estão descrevendo gerenciamento incompleto de fluxos de valor.

| Elemento do mapa | O que registrar | Pergunta que ele responde |
|---|---|---|
| Etapas e responsáveis | Sequência mais equipe ou fornecedor responsável | Para onde vai o trabalho, e quem é dono de cada etapa? |
| Tempos e filas | Tempo de trabalho, tempo de espera, tamanho da fila por etapa | Onde o tempo de fluxo realmente se acumula? |
| Passagens e retrabalho | Contagens de falhas e razões de retorno | Onde a qualidade vaza entre etapas? |
| Medidas de resultado | Tempo de fluxo, vazão, qualidade do resultado | O fluxo está melhorando para o consumidor? |

## Armadilhas comuns

- **Desenhar etapas sem medidas.** O tempo de fluxo se esconde nas esperas, então mapas não medidos desviam o esforço.
- **Mapear uma vez e nunca gerenciar.** Restrições migram, então o cartaz logo descreve o trimestre passado.
- **Fazer médias que apagam os picos.** O comportamento das filas em horários movimentados decide o tempo de fluxo, e não médias silenciosas.
- **Redesenhar tudo de uma vez.** Teste mudanças na restrição medida, aprenda e depois estenda.
- **Deixar fornecedores fora do mapa.** Passagens externas definem esperas reais e taxas de retorno.

## Foco do exame

- Declare o propósito do mapeamento de fluxos de valor: visibilidade medida do fluxo.
- Declare o propósito do gerenciamento de fluxos de valor: revisão e ajuste sustentados do fluxo.
- Liste os elementos do mapa e associe cada elemento à decisão que ele apoia.
- Prefira remoção medida de restrição a exortações gerais para trabalhar mais rápido.

## Resumo

- O fluxo de alta hospitalar: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Mapeamento torna o fluxo visível e mensurável**: O mapeamento de fluxos de valor registra as etapas que uma demanda segue, as filas entre etapas, as passagens e o tempo que cada etapa leva ou espera.
- **Gerenciamento mantém o fluxo melhorando após o mapa**: O gerenciamento de fluxos de valor é a disciplina contínua que revisa métricas de fluxo, remove bloqueios e ajusta o fluxo à medida que demanda e capacidade mudam.
- **Elementos de um mapa útil de fluxo de valor**: Um mapa utilizável mostra o evento gatilho, cada etapa em sequência, o responsável por cada etapa, tamanhos de fila ou tempos de espera, tempos de trabalho, passagens e suas taxas de falha e a medida de resultado no final.
- **O desenho do estado futuro segue a restrição medida**: Depois que o estado atual é medido, a equipe desenha um estado futuro que ataca o bloco restritivo, o protege com critérios de entrada e limites de trabalho e declara o ganho esperado de tempo de fluxo.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
