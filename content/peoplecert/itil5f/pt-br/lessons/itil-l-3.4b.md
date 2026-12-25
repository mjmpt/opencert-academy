---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: pt-br
title: "Atividades de operar, entregar e dar suporte"
summary: "Explique operar, entregar e dar suporte a serviços após a transição."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisão do serviço de utilidade durante tempestade
Um serviço de saneamento opera alertas de vazamento, mensagens a clientes e coordenação de equipes de campo por meio de uma única plataforma. Durante uma semana de tempestade, o volume de alertas triplica, os modelos de mensagem confundem os residentes e as equipes recebem trabalhos duplicados de duas filas. A própria plataforma permaneceu disponível, mas os clientes julgaram o serviço pelas visitas perdidas e pelas mensagens vagas. O gerente de plantão precisa separar operar a plataforma de entregar o resultado e apoiar as pessoas que dependem de ambos.
:::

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


## Como funciona na prática

Execute a revisão da semana de tempestade entre operação, entrega e suporte e depois corrija a causa dos trabalhos duplicados.

1. Confirme os fatos de operação: disponibilidade, margem de capacidade e desempenho do fornecedor durante o pico da tempestade.
2. Meça os fatos de entrega: precisão de alertas, taxa de trabalhos duplicados, reclamações de clareza de mensagens e conclusão de visitas.
3. Revise os fatos de suporte: espera por contato, clareza de modelos, atualizações de resolução e contatos repetidos.
4. Rastree os trabalhos duplicados até as duas filas e atribua um único responsável pela fila, com uma regra de mesclagem.
5. Reescreva os modelos para residentes para condições de tempestade, com próximo passo claro e informações de tempo.
6. Defina gatilhos de modo de pico para que pessoal, modelos e regras de fila mudem juntos antes da próxima tempestade.

```text
Operação da companhia de água em tempestades quando os alertas superam 2 vezes a taxa normal
- Operar: conferir o escalonamento automático e a capacidade do gateway de SMS do fornecedor.
- Entregar: reunir os despachos em uma fila única e eliminar duplicatas.
- Apoiar: ativar a escala de reforço e os SMS com a próxima ação e a previsão de chegada em linguagem simples.
- Evidência: manter o acerto dos reparos na primeira visita e reduzir à metade as ligações repetidas sobre o andamento.
```

Compare os registros de despacho com os protocolos de atendimento. Se a rede entregou os SMS, mas as pessoas continuam ligando para saber quando a equipe chega, verifique se a mensagem traz uma previsão útil. Se duas equipes foram ao mesmo endereço, revise a regra que reúne os avisos antes de ampliar a capacidade do gateway.

| Atividade | Pergunta central | Evidência da semana de tempestade |
|---|---|---|
| Operar | As capacidades estão funcionando? | A plataforma permaneceu disponível |
| Entregar | O resultado está chegando às pessoas? | Trabalhos duplicados e visitas perdidas |
| Dar suporte | As pessoas estão orientadas para a recuperação? | Modelos vagos e chamadas repetidas |


:::predict Antes de conferir: durante uma interrupção causada por tempestade, a equipe restaura o banco de dados em 20 minutos, mas a satisfação cai porque os moradores não recebem atualizações por duas horas e congestionam o call center. Quais atividades ao vivo divergiram?
**A restauração técnica e a comunicação/entrega do serviço.** Recuperar um componente não garante que o serviço esteja funcionando para consumidores. Acompanhe também suporte, informação e resultado percebido.
:::

:::warning Armadilhas comuns
- **Relatar disponibilidade como sucesso do serviço.** Os clientes julgam visitas e mensagens, e não apenas a saúde do servidor.
- **Contar atividade interna como entrega.** Trabalhos criados duas vezes parecem ocupação enquanto os resultados falham.
- **Corrigir a tecnologia sem os modelos.** Os residentes precisam de orientação enquanto as equipes viajam para os reparos.
- **Executar o modo de pico por hábito.** Gatilhos de tempestade devem mudar pessoal, filas e mensagens juntos.
- **Ignorar filas duplicadas.** Duas filas de aparência correta ainda podem quebrar um único resultado.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-3.4
- Separe as medidas de operar, entregar e dar suporte em revisões de incidente.
- Julgue a entrega por pontualidade, precisão e experiência do resultado do consumidor.
- Trate a qualidade da comunicação como trabalho de suporte com necessidades de prontidão.
- Use gatilhos de pico que ajustam operação, entrega e suporte juntos.
:::

## Resumo

- **Operação mantém as capacidades funcionando**: A operação cobre a execução diária das capacidades: monitoramento, capacidade, confiabilidade, segurança e administração de rotina.
- **Entrega cria o resultado do consumidor**: Entrega é a provisão contínua do resultado do serviço aos consumidores: alertas enviados corretamente, trabalhos coordenados uma vez, mensagens compreendidas e compromissos cumpridos nos horários prometidos.
- **Fronteiras entre operar, entregar e dar suporte**: Operar mantém a capacidade funcionando: capacidade, disponibilidade e saúde da plataforma.
- **A percepção do suporte deve chegar ao desenho**: Equipes de suporte ouvem a primeira versão honesta de todo serviço.
- **Suporte restaura e orienta pessoas**: O suporte ajuda os consumidores a recuperar valor quando algo falha ou os confunde.
