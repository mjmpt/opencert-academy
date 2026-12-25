---
id: itil-l-1.5b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: pt-br
title: "Clientes, usuários, patrocinadores e parceiros"
summary: "Diferenciar cliente, usuário, patrocinador e parceiro nas decisões de relacionamento de serviço."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Disputa sobre computação de pesquisa universitária
Uma universidade opera um serviço de computação de alto desempenho para pesquisa. Doutorandos o usam todos os dias; orçamentos das faculdades pagam pelo serviço; a vice-reitora adjunta o patrocina; e um parceiro externo de nuvem ajuda a operá-lo. Para reduzir gastos trimestrais, a liderança corta cotas de armazenamento da noite para o dia. A patrocinadora comemora a economia, mas pesquisadores perdem simulações em andamento e compram armazenamento pessoal não autorizado. O parceiro externo aponta violação de uma cláusula de compromisso mínimo. Antes de decidir uma troca no serviço, é essencial separar as perspectivas de **cliente**, **usuário**, **patrocinador** e **parceiro**.
:::

## Separar o lado consumidor: cliente, usuário e patrocinador

“Consumidor do serviço” é um termo geral para três papéis distintos. Em organizações grandes, suas prioridades podem entrar em conflito:

| Papel do consumidor | Exemplo na universidade | Perspectiva principal | Autoridade típica |
|---|---|---|---|
| **Usuário** | Doutorandos que executam simulações | Conclusão diária das tarefas, velocidade, confiabilidade e clareza | Usa o serviço, relata experiência e adota ou cria contornos |
| **Cliente** | Responsáveis pelos orçamentos das faculdades | Requisitos do serviço e resultados em relação ao gasto total | Define requisitos, escolhe ofertas e aprova financiamento departamental |
| **Patrocinador** | Vice-reitora adjunta que defende TI para pesquisa | Alinhamento estratégico, risco institucional e retorno do investimento | Autoriza orçamento geral e apoia o compromisso organizacional |

A **influência de compra** não é igual à **experiência de uso**. Um corte de cotas que agrada ao **patrocinador** em uma apresentação financeira pode destruir resultados dos **usuários**. Eles podem gastar com TI paralela, apagando a economia aparente. Quando doutorandos perdem trabalhos ativos durante a noite, não aceitam apenas uma pesquisa mais lenta: usam cartões de crédito dos laboratórios para comprar armazenamento externo não autorizado. Isso cria risco de segurança e governança de dados, além de custo duplicado.

Uma governança eficaz torna as perspectivas visíveis. Antes de aplicar uma mudança de orçamento, a pessoa responsável pelo serviço pode preparar uma mitigação para os usuários, por exemplo, níveis de arquivamento, prazo de tolerância para conclusão de tarefas e aviso de migração com **30 dias** de antecedência.

Separar essas três vozes evita três falhas de decisão:

- **Cortes de custo sem proteger o fluxo de trabalho:** o patrocinador aprova uma redução percentual, mas ninguém define como migrar trabalhos ativos sem perda.
- **Funcionalidades sem preço nem prioridade:** usuários pedem desempenho premium sem alinhar o orçamento com o cliente. Departamentos ficam sem recursos para pagar a operação contínua.
- **Falta de comunicação na transição:** clientes assinam a mudança de política com TI, mas usuários diários só descobrem a mudança quando o fluxo em produção quebra.

## Fornecedores e parceiros externos têm relações diferentes

Nem toda organização externa trabalha sob o mesmo modelo de governança:

- **Fornecedor:** entrega bens ou serviços bem delimitados sob contrato formal, com especificações, entregáveis e penalidades de nível de serviço. Exemplos incluem entrega de notebooks de linha ou circuitos de rede padronizados. Mudanças são tratadas principalmente por notificações contratuais e créditos de SLA.
- **Parceiro:** colabora com a organização para alcançar um **resultado de negócio compartilhado**. Em geral há planejamento conjunto, transparência de roadmap e regras de governança ou risco compartilhadas. Um parceiro estratégico de nuvem para pesquisa pode cocriar arquitetura do cluster, capacidade de pico e controles de residência de dados.

Tratar um **parceiro** estratégico como fornecedor transacional e distante elimina a solução conjunta de problemas e pode violar cláusulas de aviso ou compromisso mínimo. Tratar um **fornecedor** restrito como parceiro aberto cria expectativas informais que ninguém financiou no contrato. Antes de anunciar uma mudança de cota, camada ou arquitetura, a pessoa responsável pelo serviço verifica prazos contratuais e deveres de governança conjunta com Compras e com a liderança de conta do parceiro.

## A ênfase dos papéis muda durante o ciclo de vida do serviço

As mesmas pessoas podem ocupar papéis durante todo o ano, mas o peso de cada um muda conforme a fase:

1. **Estratégia e investimento:** **Patrocinador** e **Cliente** têm maior peso nas decisões de financiamento, prioridades e critérios de aceitação.
2. **Projeto e transição:** **Cliente**, representantes de **Usuários** e **Parceiros** moldam fluxos, cláusulas de aviso e verificações de prontidão.
3. **Operação e melhoria:** **Usuários** fornecem as evidências diárias mais claras por meio de adoção, defeitos e contornos. **Cliente** e **Patrocinador** revisam se o valor contínuo justifica o gasto.

```text
Registro de troca entre partes (mudança de cota de armazenamento de pesquisa):
- Usuários (doutorandos):      trabalhos ativos interrompidos -> precisa de caminho de arquivamento em 30 dias
- Cliente (faculdades):        precisa de faixas previsíveis de cobrança por laboratório
- Patrocinador (vice-reitora): exige redução trimestral de 12 % nos custos de armazenamento
- Parceiro (nuvem):            compromisso mínimo exige aviso de 45 dias antes de reduzir a faixa
- Responsável final:           Service Owner de Pesquisa coordena implantação gradual sem perda de trabalhos
```

### Resolver a troca de armazenamento sem prejudicar pesquisa nem contrato

Com base no registro, a pessoa responsável pelo serviço de pesquisa organiza a mudança em quatro etapas, em vez de cortar cotas de uma noite para outra:

1. **Verificar primeiro o contrato do parceiro:** Confirmar aviso de **45 dias** na cláusula de capacidade mínima de nuvem. Assim a universidade evita penalidade que apagaria a economia-alvo de **12 %**.
2. **Proteger cargas de trabalho ativas:** Introduzir um nível de arquivamento frio e conceder aos doutorandos **30 dias** para migrar, com regras automáticas que protejam tarefas já em execução.
3. **Alinhar a cobrança do cliente:** Definir faixas previsíveis de cota por laboratório com responsáveis pelos orçamentos das faculdades. Laboratórios com maior crescimento pagam de forma justa, sem surpresa para os menores.
4. **Verificar a redução de TI paralela:** Acompanhar gastos com nuvem pessoal não autorizada e tickets nos **dois trimestres** seguintes. Isso prova que a redução de custo se manteve sem prejudicar resultados de pesquisa.

### Entender por que confusão de papéis amplia conflitos de fornecedor e orçamento

Quando uma executiva usa apenas o chapéu de Patrocinadora sem verificar os impactos para Cliente e Usuários, metas de custo se tornam ordens frágeis. Neste caso, a vice-reitora adjunta vê uma economia de **12 %** em uma apresentação trimestral. Os clientes das faculdades observam atrasos em prazos de bolsas, e usuários doutorandos ignoram a governança do campus. Ao mesmo tempo, o parceiro de nuvem invoca o aviso de **45 dias** previsto no compromisso mínimo. Um corte descoordenado de cotas vira disputa contratual.

Registrar as quatro perspectivas antes de mudar cota ou camada do serviço mantém disciplina financeira, continuidade da pesquisa e obrigações do parceiro alinhadas sob responsabilidade do Service Owner de Pesquisa.

### Diferenciar opções semelhantes sobre itil-1.5

Em cenários sobre partes interessadas, faça três verificações:

- Separe **Usuário** (executa tarefas diárias), **Cliente** (define requisitos e paga com orçamento departamental) e **Patrocinador** (autoriza investimento geral e direção estratégica).
- Separe **Fornecedor** (entregáveis contratuais delimitados) de **Parceiro** (planejamento conjunto, risco compartilhado e responsabilidade por resultado comum).
- Rejeite respostas em que a aprovação orçamentária do Cliente ou Patrocinador seja suficiente sem considerar tarefas dos Usuários e cláusulas contratuais do Parceiro sob responsabilidade do Service Owner.

:::predict Pense antes de conferir: uma pessoa responsável pelo orçamento de uma faculdade (**cliente**) aprova a remoção do chat ao vivo noturno para economizar, sem consultar doutorandos (**usuários**) que executam trabalhos no cluster durante a noite. Dois meses depois, eles compram créditos externos de computação com cartões dos laboratórios. Que erro de governança ocorreu?
**A autoridade de compra prevaleceu sobre a experiência dos usuários sem uma troca explícita nem plano de mitigação.** O cliente tem autoridade orçamentária, mas ignorar a tarefa do usuário cria contornos de TI paralela que prejudicam custo e governança.
:::

:::warning Armadilhas de mistura de papéis em decisões de governança
- **Deixar quem paga falar por quem usa:** aprovação executiva ou orçamentária não prova que tarefas reais continuam funcionando.
- **Deixar usuários comprometerem sozinhos o orçamento institucional:** frustração do usuário é evidência importante, mas decisões de financiamento pertencem a Cliente e Patrocinador.
- **Ignorar cláusulas vinculantes do parceiro:** uma relação colaborativa ainda tem regras contratuais de aviso, capacidade e consentimento.
- **Confundir Patrocinador e Service Owner:** patrocinador defende financiamento; Service Owner administra risco operacional e trocas equilibradas.
:::

:::exam-lens ITIL Foundation (Version 5), pontos de verificação de partes interessadas de itil-1.5
- Diferencie **Usuário** (consome no dia a dia), **Cliente** (define requisitos e paga) e **Patrocinador** (autoriza orçamento e defende investimento estratégico).
- Separe **Fornecedor** (entregáveis definidos em contrato) de **Parceiro** (planejamento colaborativo e responsabilidade compartilhada pelo resultado).
- Quando metas de custo do patrocinador conflitam com a experiência do usuário, escolha a resposta que reúne evidências, verifica cláusulas do parceiro e registra troca e mitigação sob a pessoa responsável.
:::
