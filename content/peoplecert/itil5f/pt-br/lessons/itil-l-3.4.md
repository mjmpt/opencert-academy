---
id: itil-l-3.4
exam: itil5f
lang: pt-br
title: "Atividades de transição"
summary: "Explique o trabalho de transição que move ofertas com segurança para o uso real."
---

## Cenário

Um grupo de escolas migra o cronograma de exames para uma nova plataforma durante as férias de verão. A construção passou nos testes em maio, o treinamento da equipe terminou em junho e o fornecedor declara prontidão em julho. O registro de agosto então expõe dados de salas ausentes, verificações de acessibilidade não testadas e um roteiro da central de ajuda escrito para o sistema antigo. O gerente de transição precisa explicar por que testar funcionalidades nunca foi o mesmo que fazer a transição de um serviço, e qual evidência de prontidão deveria ter condicionado a data de entrada em produção.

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

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para o portão de prontidão da transição da escola e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Reconstrua o plano de transição da escola com portões de prontidão que teriam capturado as falhas de agosto.

1. Reconcilie os dados migrados de salas, equipe e exames com aprovação de cada secretaria escolar.
2. Execute verificações de acessibilidade e de carga de pico com volumes reais de registro e ferramentas assistivas.
3. Treine a equipe de suporte nos novos roteiros e ensaie os principais tipos de incidente de registro.
4. Confirme a cobertura do fornecedor para a janela de registro, incluindo tempos de escalonamento e contatos.
5. Ensaie a reversão para o processo anterior de cronograma e ensaie o gatilho da decisão.
6. Alocque suporte inicial de vida diariamente durante o registro e depois reduza frente a medidas de resultado.

```text
gate evidence: data reconciled, accessibility passed, support trained
peak test: registration volumes and scripts
rollback: rehearsed trigger and owner
supplier cover: confirmed for registration window
early life: daily checks until outcomes stable
```

O plano reconstruído trata prontidão como evidência entre dimensões. Dados, pessoas, processo, tecnologia e cobertura de parceiros condicionam cada data. O suporte inicial de vida transforma a primeira semana de registro em aprendizado supervisionado em vez de falha pública, o que protege a confiança em um serviço que as escolas usam em seu momento de maior pressão.

| Área de prontidão | Evidência | Falha de agosto prevenida |
|---|---|---|
| Informação | Dados de salas e exames reconciliados | Registros de salas ausentes |
| Pessoas | Suporte e escolas treinados | Respostas confusas da central de ajuda |
| Processo | Roteiros atuais e reversão | Retorno de gambiarras antigas |
| Parceiros | Cobertura de pico confirmada | Atrasos de escalonamento do fornecedor |

## Armadilhas comuns

- **Equiparar testes de funcionalidades a prontidão.** O uso real também precisa de evidência de dados, pessoas, processo e parceiros.
- **Permitir que o calendário sobreponha os portões.** Datas sem evidência convertem otimismo em risco real.
- **Treinar usuários, mas não o suporte.** Centrais de ajuda falham publicamente quando os roteiros ficam atrás do novo serviço.
- **Pular o ensaio de reversão.** Reversão não ensaiada se torna improvisação durante a demanda de pico.
- **Encerrar a atenção no lançamento.** O suporte inicial de vida captura o ruído da transição antes que a desconfiança se instale.

## Foco do exame

- Separe prontidão de transição de teste de construção em todo cenário.
- Condicione datas de entrada em produção à evidência entre pessoas, processo, informação, tecnologia e parceiros.
- Ensaie a reversão e nomeie seu gatilho e responsável.
- Financie suporte inicial de vida adequado ao risco e aos picos de uso.

## Resumo

- O portão de prontidão da transição da escola: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Transição move um serviço para o uso real**: As atividades de transição preparam pessoas, processos, informação, tecnologia e parceiros para a operação real.
- **Portões de prontidão protegem a data de entrada em produção**: Um portão de prontidão revisa evidência frente a critérios acordados antes que uma publicação prossiga.
- **Transição aprende com evidência inicial real**: O suporte inicial de vida existe porque condições reais sempre ensinam algo que ambientes de teste perderam.
- **Suporte inicial de vida fecha o ciclo**: O suporte inicial de vida fornece atenção reforçada após a transição: pessoal extra, triagem rápida de defeitos, verificações diárias de resultado e escalonamento claro para os construtores.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
