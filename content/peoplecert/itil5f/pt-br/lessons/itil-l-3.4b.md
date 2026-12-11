---
id: itil-l-3.4b
exam: itil5f
lang: pt-br
title: "Atividades de operar, entregar e dar suporte"
summary: "Explique operar, entregar e dar suporte a serviços após a transição."
---

## Cenário

Um serviço de saneamento opera alertas de vazamento, mensagens a clientes e coordenação de equipes de campo por meio de uma única plataforma. Durante uma semana de tempestade, o volume de alertas triplica, os modelos de mensagem confundem os residentes e as equipes recebem trabalhos duplicados de duas filas. A própria plataforma permaneceu disponível, mas os clientes julgaram o serviço pelas visitas perdidas e pelas mensagens vagas. O gerente de plantão precisa separar operar a plataforma de entregar o resultado e apoiar as pessoas que dependem de ambos.

## O que você precisa saber

### Operação mantém as capacidades funcionando

A operação cobre a execução diária das capacidades: monitoramento, capacidade, confiabilidade, segurança e administração de rotina. Métricas de disponibilidade vivem aqui, junto com correção de falhas, verificação de backup e verificações de desempenho de fornecedores. A operação é necessária e frequentemente invisível quando funciona. Suas medidas descrevem a saúde da plataforma, o que é evidência importante, mas nunca a história completa do serviço.

Quando um cenário elogia a disponibilidade durante uma semana de resultado ruim, classifique a disponibilidade como evidência de operação e continue procurando evidência de entrega e de suporte ao lado dela.

### Entrega cria o resultado do consumidor

Entrega é a provisão contínua do resultado do serviço aos consumidores: alertas enviados corretamente, trabalhos coordenados uma vez, mensagens compreendidas e compromissos cumpridos nos horários prometidos. A entrega mede pontualidade do resultado, precisão e experiência sob condições normais e de pico. Trabalhos duplicados e modelos vagos são falhas de entrega mesmo quando os servidores zumbem satisfeitos ao fundo.

Julgue a entrega por registros de resultado do consumidor, e não por contagens internas de atividade. Equipes recebendo um trabalho correto e pontual provam mais do que um painel cheio de verificações verdes da plataforma.

### Fronteiras entre operar, entregar e dar suporte

Operar mantém a capacidade funcionando: capacidade, disponibilidade e saúde da plataforma. Entregar coloca o valor nas mãos dos consumidores: provisionamento, atendimento e entrega do resultado. Dar suporte ajuda as pessoas a ter sucesso e as recupera quando algo falha. Confundir esses deveres produz erros familiares, como equipes de suporte ajustadas para chamados enquanto defeitos de entrega continuam criando esses chamados. Fronteiras claras permitem que cada atividade meça o que é dela: saúde, recebimento do resultado e qualidade de recuperação, respectivamente.

Classifique o trabalho pelo seu objeto: a capacidade em execução, o resultado do consumidor ou a pessoa que precisa de ajuda. As três medidas diferem.

### A percepção do suporte deve chegar ao desenho

Equipes de suporte ouvem a primeira versão honesta de todo serviço. Quando chamados, reclamações e gambiarras permanecem dentro das métricas de suporte, desenho e construção repetem os mesmos defeitos no próximo lançamento. Rotas estruturadas de retorno encaminham temas recorrentes para a gestão de problemas e itens do backlog do produto com evidência anexada. A central de suporte então se torna um sensor para o ciclo de vida em vez de um sumidouro de seus defeitos, e os consumidores sentem correções em vez de explicações.

Acompanhe quantos temas de suporte se tornam itens de backlog. Uma organização de suporte cujas percepções nunca chegam ao desenho é um beco sem saída para o aprendizado.

### Suporte restaura e orienta pessoas

O suporte ajuda os consumidores a recuperar valor quando algo falha ou os confunde. Ele inclui tratamento de incidentes, atendimento de pedidos, orientação, gambiarras e comunicação honesta até a resolução. A qualidade do suporte molda a confiança tão fortemente quanto a falha original. Uma mensagem clara durante uma tempestade pode preservar a confiança enquanto as equipes de reparo trabalham, e é por isso que modelos de comunicação pertencem à prontidão de suporte.

Em cenários, separe corrigir a causa técnica de apoiar as pessoas afetadas. A resposta certa frequentemente faz ambos, nessa ordem de visibilidade para o consumidor.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para a revisão do serviço na semana de tempestade e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Execute a revisão da semana de tempestade entre operação, entrega e suporte e depois corrija a causa dos trabalhos duplicados.

1. Confirme os fatos de operação: disponibilidade, margem de capacidade e desempenho do fornecedor durante o pico da tempestade.
2. Meça os fatos de entrega: precisão de alertas, taxa de trabalhos duplicados, reclamações de clareza de mensagens e conclusão de visitas.
3. Revise os fatos de suporte: espera por contato, clareza de modelos, atualizações de resolução e contatos repetidos.
4. Rastree os trabalhos duplicados até as duas filas e atribua um único responsável pela fila, com uma regra de mesclagem.
5. Reescreva os modelos para residentes para condições de tempestade, com próximo passo claro e informações de tempo.
6. Defina gatilhos de modo de pico para que pessoal, modelos e regras de fila mudem juntos antes da próxima tempestade.

```text
operation: platform available, capacity held
 delivery: duplicate jobs, vague templates, missed visits
support: waits, updates, repeat contacts
fix: single job queue, storm templates, peak triggers
proof: visits completed once, messages understood
```

A revisão honra a operação sem permitir que ela reivindique o veredito completo. A evidência de entrega nomeia o dano ao consumidor, e a evidência de suporte nomeia o dano à confiança. Corrigir filas e modelos juntos mostra por que as três atividades precisam de um único gerente de plantão durante eventos de pico em vez de três relatórios separados.

| Atividade | Pergunta central | Evidência da semana de tempestade |
|---|---|---|
| Operar | As capacidades estão funcionando? | A plataforma permaneceu disponível |
| Entregar | O resultado está chegando às pessoas? | Trabalhos duplicados e visitas perdidas |
| Dar suporte | As pessoas estão orientadas para a recuperação? | Modelos vagos e chamadas repetidas |

## Armadilhas comuns

- **Relatar disponibilidade como sucesso do serviço.** Os clientes julgam visitas e mensagens, e não apenas a saúde do servidor.
- **Contar atividade interna como entrega.** Trabalhos criados duas vezes parecem ocupação enquanto os resultados falham.
- **Corrigir a tecnologia sem os modelos.** Os residentes precisam de orientação enquanto as equipes viajam para os reparos.
- **Executar o modo de pico por hábito.** Gatilhos de tempestade devem mudar pessoal, filas e mensagens juntos.
- **Ignorar filas duplicadas.** Duas filas de aparência correta ainda podem quebrar um único resultado.

## Foco do exame

- Separe as medidas de operar, entregar e dar suporte em revisões de incidente.
- Julgue a entrega por pontualidade, precisão e experiência do resultado do consumidor.
- Trate a qualidade da comunicação como trabalho de suporte com necessidades de prontidão.
- Use gatilhos de pico que ajustam operação, entrega e suporte juntos.

## Resumo

- A revisão do serviço na semana de tempestade: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Operação mantém as capacidades funcionando**: A operação cobre a execução diária das capacidades: monitoramento, capacidade, confiabilidade, segurança e administração de rotina.
- **Entrega cria o resultado do consumidor**: Entrega é a provisão contínua do resultado do serviço aos consumidores: alertas enviados corretamente, trabalhos coordenados uma vez, mensagens compreendidas e compromissos cumpridos nos horários prometidos.
- **Fronteiras entre operar, entregar e dar suporte**: Operar mantém a capacidade funcionando: capacidade, disponibilidade e saúde da plataforma.
- **A percepção do suporte deve chegar ao desenho**: Equipes de suporte ouvem a primeira versão honesta de todo serviço.
- **Suporte restaura e orienta pessoas**: O suporte ajuda os consumidores a recuperar valor quando algo falha ou os confunde.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
