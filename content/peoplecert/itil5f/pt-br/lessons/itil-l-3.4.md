---
id: itil-l-3.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: pt-br
title: "Atividades de transição"
summary: "Explique o trabalho de transição que move ofertas com segurança para o uso real."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Falha na transição do calendário de exames
Um grupo de escolas migra o cronograma de exames para uma nova plataforma durante as férias de verão. A construção passou nos testes em maio, o treinamento da equipe terminou em junho e o fornecedor declara prontidão em julho. O registro de agosto então expõe dados de salas ausentes, verificações de acessibilidade não testadas e um roteiro da central de ajuda escrito para o sistema antigo. O gerente de transição precisa explicar por que testar funcionalidades nunca foi o mesmo que fazer a transição de um serviço, e qual evidência de prontidão deveria ter condicionado a data de entrada em produção.
:::

## O que você precisa saber

### Transição move um serviço para o uso real

As atividades de transição preparam pessoas, processos, informação, tecnologia e parceiros para a operação real. O teste de publicação é uma parte, ao lado de verificações de migração de dados, conclusão de treinamento, prontidão de suporte, comunicação, planejamento de reversão e suporte inicial de vida. Cada elemento protege uma classe diferente de falha. Dados de salas ausentes são prontidão de informação, roteiros desatualizados são prontidão de processo e acessibilidade não testada é prontidão do consumidor.

Em um cenário, liste a prontidão por dimensão em vez de aceitar um único carimbo de pronto. O elemento ausente nomeia a lacuna de transição que a questão está testando.

### Portões de prontidão protegem a data de entrada em produção

Um portão de prontidão revisa evidência frente a critérios acordados antes que uma publicação prossiga. Os critérios podem incluir limites de defeitos, reconciliação de dados, cobertura de suporte treinada, comunicação enviada, reversão ensaiada e capacidade do fornecedor confirmada à demanda de pico. Portões não são burocracia quando os critérios rastreiam até modos de falha conhecidos. Eles impedem que o otimismo se converta diretamente em risco real durante a semana de registro.

Escolha evidência de portão em vez de pressão de calendário quando um cenário mistura ambos. Uma data sem evidência de prontidão é uma esperança com prazo anexado.

### Transição aprende com evidência inicial real

O suporte inicial de vida existe porque condições reais sempre ensinam algo que ambientes de teste perderam. Formas de volume, comportamento do usuário e tempos de resposta do fornecedor em produção diferem dos ensaios. Equipes de transição que instrumentam as primeiras semanas e as revisam diariamente podem corrigir treinamento, limites e capacidade antes que pequenas lacunas se tornem hábitos enraizados. Esse aprendizado alimenta a melhoria contínua e frequentemente retorna ao desenho ou à construção para o próximo lançamento.

Procure medidas de cuidado intensivo, revisões iniciais diárias e correções roteadas de volta para construção ou desenho. Nervosismo sozinho não é suporte inicial de vida.

### Suporte inicial de vida fecha o ciclo

O suporte inicial de vida fornece atenção reforçada após a transição: pessoal extra, triagem rápida de defeitos, verificações diárias de resultado e escalonamento claro para os construtores. Os achados alimentam a melhoria e às vezes devolvem o trabalho ao desenho ou à construção. Sem suporte inicial de vida, o ruído normal da transição se torna desconfiança do usuário, e a equipe reconstrói processos paralelos exatamente nas semanas em que o novo serviço mais precisa de uso honesto.

Adeque a intensidade do suporte inicial ao risco e à novidade. Uma plataforma usada uma vez por ano no registro merece cobertura intensa nessa janela e cobertura mais leve depois.


## Como funciona na prática

Reconstrua o plano de transição da escola com portões de prontidão que teriam capturado as falhas de agosto.

1. Reconcilie os dados migrados de salas, equipe e exames com aprovação de cada secretaria escolar.
2. Execute verificações de acessibilidade e de carga de pico com volumes reais de registro e ferramentas assistivas.
3. Treine a equipe de suporte nos novos roteiros e ensaie os principais tipos de incidente de registro.
4. Confirme a cobertura do fornecedor para a janela de registro, incluindo tempos de escalonamento e contatos.
5. Ensaie a reversão para o processo anterior de cronograma e ensaie o gatilho da decisão.
6. Alocque suporte inicial de vida diariamente durante o registro e depois reduza frente a medidas de resultado.

```text
Prontidão para a transição do calendário de provas
- Dados: secretarias escolares conferiram e aprovaram 100% das tabelas de salas e candidatos.
- Pico e acesso: carga de 2 vezes o pico de inscrições e teste com leitor de tela aprovados.
- Suporte: novos roteiros disponíveis e simulação dos 10 incidentes mais frequentes concluída.
- Reversão: gatilho ensaiado e responsável pelo serviço autorizado a decidir se a mudança prossegue.
- Suporte inicial: reunião diária na semana de inscrições. Reduzir o acompanhamento só após 5 dias estáveis.
```

Se o teste de carga passar e a secretaria encontrar candidatos sem sala, o responsável pelo serviço deve adiar a implantação. Durante as inscrições, confira as divergências de cadastro junto com os chamados de acesso. Só reduza a equipe de apoio após o período de estabilidade combinado, mesmo que o primeiro dia termine sem incidentes.

| Área de prontidão | Evidência | Falha de agosto prevenida |
|---|---|---|
| Informação | Dados de salas e exames reconciliados | Registros de salas ausentes |
| Pessoas | Suporte e escolas treinados | Respostas confusas da central de ajuda |
| Processo | Roteiros atuais e reversão | Retorno de gambiarras antigas |
| Parceiros | Cobertura de pico confirmada | Atrasos de escalonamento do fornecedor |


:::predict Antes de conferir: o patrocinador diz que, como a suíte de QA do fornecedor passou em todos os testes funcionais, o service desk não precisa de scripts atualizados nem de ensaios de reversão antes do lançamento. Quais duas áreas de prontidão estão faltando?
**Prontidão operacional e capacidade de recuperação.** Atualize treinamento e scripts de suporte, e ensaie a reversão com critérios claros antes de expor consumidores ao serviço.
:::

:::warning Armadilhas comuns
- **Equiparar testes de funcionalidades a prontidão.** O uso real também precisa de evidência de dados, pessoas, processo e parceiros.
- **Permitir que o calendário sobreponha os portões.** Datas sem evidência convertem otimismo em risco real.
- **Treinar usuários, mas não o suporte.** Centrais de ajuda falham publicamente quando os roteiros ficam atrás do novo serviço.
- **Pular o ensaio de reversão.** Reversão não ensaiada se torna improvisação durante a demanda de pico.
- **Encerrar a atenção no lançamento.** O suporte inicial de vida captura o ruído da transição antes que a desconfiança se instale.
:::

:::exam-lens ITIL Foundation (Version 5), objetivo itil-3.4
- Separe prontidão de transição de teste de construção em todo cenário.
- Condicione datas de entrada em produção à evidência entre pessoas, processo, informação, tecnologia e parceiros.
- Ensaie a reversão e nomeie seu gatilho e responsável.
- Financie suporte inicial de vida adequado ao risco e aos picos de uso.
:::

## Resumo

- O portão de prontidão da transição da escola: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Transição move um serviço para o uso real**: As atividades de transição preparam pessoas, processos, informação, tecnologia e parceiros para a operação real.
- **Portões de prontidão protegem a data de entrada em produção**: Um portão de prontidão revisa evidência frente a critérios acordados antes que uma publicação prossiga.
- **Transição aprende com evidência inicial real**: O suporte inicial de vida existe porque condições reais sempre ensinam algo que ambientes de teste perderam.
- **Suporte inicial de vida fecha o ciclo**: O suporte inicial de vida fornece atenção reforçada após a transição: pessoal extra, triagem rápida de defeitos, verificações diárias de resultado e escalonamento claro para os construtores.
