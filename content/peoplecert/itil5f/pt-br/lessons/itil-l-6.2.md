---
id: itil-l-6.2
exam: itil5f
lang: pt-br
title: "Governança e capacidade de IA"
summary: "Explique a governança de IA e use a avaliação de capacidade para crescer o uso de IA com responsabilidade dentro do sistema de valor."
---

## Cenário

Um banco permite que unidades de negócio adotem assistentes de IA em velocidade. Em um trimestre, uma unidade rascunha cartas a clientes sem revisão, outra alimenta dados de contratos em uma ferramenta não aprovada e uma terceira relata excelente economia de tempo que ninguém pode auditar. O diretor de risco não proíbe a IA. Em vez disso, o banco define governança de IA: casos de uso aprovados, regras de dados, responsabilidade humana, níveis de risco e evidência de capacidade por unidade. O uso de IA continua, mas agora cada unidade precisa mostrar capacidade para executar seu caso de uso com segurança antes que o escopo se amplie.

## O que você precisa saber

### Governança de IA direciona e controla o uso de IA

Governança de IA é o sistema de responsabilidades, políticas, controles de risco e evidência que direciona como a IA é selecionada, implantada e monitorada em produtos e serviços. Ela conecta decisões de IA à governança organizacional para que a velocidade não ultrapasse supervisão, responsabilidade, gestão de risco e confiança. A governança classifica casos de uso por dano potencial: rascunhar um resumo interno precisa de controle mais leve do que ações que afetam clientes, dinheiro ou registros regulados. A governança de IA não opera isoladamente; ela se liga à governança de serviços existente, ao gerenciamento de fornecedores e à melhoria contínua.

Selecione opções de governança que nomeiem responsáveis, níveis de risco, regras de dados e evidência de revisão. Rejeite proibições gerais e permissões gerais igualmente.

### O modelo de capacidade de IA avalia a prontidão para escalar

O Modelo de Capacidade de IA do ITIL (ITIL AI Capability Model) ajuda uma organização a julgar onde sua capacidade de IA é forte ou fraca antes de estender o uso de IA. A avaliação observa a capacidade prática de executar IA dentro de fluxos de valor reais: liderança e responsabilidade, qualidade de dados e regras de acesso, ferramentas sob controle, pessoas qualificadas e medição de resultados e riscos. As unidades pontuam sua capacidade atual, identificam o elemento mais fraco e melhoram esse elemento antes da adoção mais ampla. A avaliação de capacidade transforma a conversa sobre maturidade em um plano sequenciado de investimento.

Use linguagem de capacidade quando um cenário pergunta o que corrigir antes de escalar a IA. O elemento avaliado mais fraco define o ritmo, e não o mais forte.

### Governança se liga ao sistema de valor

As atividades de governança de IA se distribuem pelo sistema de valor. Princípios orientadores mantêm o uso alinhado ao valor e ao apetite de risco. A governança define política e limiares de escalonamento. As atividades da cadeia de valor aplicam controles onde a IA apoia o trabalho, da descoberta ao suporte. As práticas de gerenciamento são donas do detalhe: controles de fornecedores para provedores de modelos, revisões de segurança para fluxos de dados e melhoria contínua que amostra a qualidade da saída de IA e aposenta usos que falham. Essa distribuição impede que a governança se torne um gargalo central que as equipes contornam.

Rastreie um controle de IA até sua casa no sistema de valor. Política vive na governança. Execução vive nas atividades da cadeia e nas práticas. Aprendizado vive na melhoria contínua.

### Evidência mantém o uso de IA confiável

Uso confiável de IA produz evidência: inventários de casos de uso, decisões de nível de risco, amostras de precisão, registros de incidentes por falhas de IA e revisões periódicas de capacidade. A evidência permite que líderes ampliem o escopo onde os resultados se sustentam e o estreitem onde não se sustentam. O caso do banco substituiu a improvisação no nível da unidade por um registro de casos de uso, revisão por níveis e evidência trimestral de capacidade. Afirmações de economia de tempo sobreviveram somente onde a amostragem as apoiou, e dois usos de alto risco passaram à redação humana até que a qualidade dos dados melhorasse.

Prefira respostas que exijam registros, amostras e revisões a respostas que dependam de intenções ou afirmações de fabricantes.

A verificação precisa de uma observação nova, e não de uma lembrança da mudança recém-feita. Reabra o registro do chamado para a implantação da governança de IA do banco e compare o valor anterior, a ação tomada e o valor posterior nos mesmos campos. Verifique também a persistência, além do resultado imediato: uma configuração salva no lugar errado, uma função concedida ao grupo errado ou um documento vinculado a partir do registro de serviço errado passarão em uma olhada rápida e falharão na próxima auditoria ou no próximo incidente. Olhe também para os vizinhos. Se um registro de fornecedor mudou, confirme que o registro do consumidor do serviço ainda aponta para o contrato vigente. Se um mapa de fluxo de valor mudou, confirme que o responsável e as contagens atuais de etapas ainda correspondem ao quadro da equipe. Se um guia de prática foi atualizado, confirme que o procedimento local aponta para a nova versão e não para uma cópia baixada da qual ninguém é mais responsável. Registre a fonte exata que você consultou, a data e o campo que provou o sucesso, para que um revisor possa repetir a verificação sem pedir que você faça login novamente. Esse hábito transforma uma resposta plausível em evidência, e é a evidência que as opções do exame recompensam quando duas escolhas parecem úteis, mas apenas uma corresponde ao objetivo, ao escopo e à restrição declarados.

## Como funciona na prática

Construa a governança de IA e uma linha de base de capacidade para unidades de negócio do banco que adotam assistentes.

1. Registre cada caso de uso de IA com responsável, atividade do ciclo de vida, dados usados e nível de risco.
2. Defina regras de aprovação por nível: o que pode executar automaticamente, o que precisa de revisão e o que precisa de aprovação executiva.
3. Avalie a capacidade por unidade em responsabilidade, dados, ferramentas, habilidades e medição.
4. Financie primeiro o elemento de capacidade mais fraco e retenha a implantação mais ampla até que a evidência melhore.
5. Amostre a qualidade da saída e registre incidentes de IA dentro dos registros normais de gerenciamento de serviços.
6. Revise o registro trimestralmente: aposente usos que falham, amplie os que são comprovados e publique a evidência.

```text
register: use case, owner, data, risk tier
rules per tier: auto-run, review, sign-off
capability baseline: accountability, data, tooling, skills, measurement
weakest element funded first
evidence: quality samples, incident log, quarterly review
```

O exemplo do banco mostra a governança como habilitadora em vez de freio. Regras por níveis permitem que a redação de baixo risco avance rápido enquanto usos que afetam clientes conquistam confiança por meio de evidência de capacidade. A avaliação de capacidade dá a sequência: corrija o elemento mais fraco, prove-o com amostras e depois amplie o escopo. Essa sequência espelha a melhoria contínua e mantém o crescimento da IA dentro do sistema de valor em vez de ao lado dele.

| Elemento de governança | Decisão que ele controla | Evidência que ele produz |
|---|---|---|
| Níveis de risco e aprovações | Quanta supervisão cada caso de uso precisa | Decisões de nível registradas por caso de uso |
| Avaliação de capacidade | Qual fraqueza corrigir antes de escalar | Pontuações de linha de base e ações financiadas |
| Monitoramento e melhoria | Se o uso de IA permanece, amplia ou para | Amostras de qualidade e tendências de incidentes |

## Armadilhas comuns

- **Governar por slogan.** Regras sem registros, níveis e amostras não mudam nada.
- **Centralizar cada aprovação.** Governança gargalo empurra equipes para ferramentas não aprovadas.
- **Escalar com base em afirmações de fabricantes.** Evidência de capacidade dos seus próprios dados decide o escopo.
- **Ignorar a IA de fornecedores.** Provedores de modelos precisam dos mesmos controles contratuais e de dados de qualquer fornecedor.
- **Nunca aposentar um uso que falhou.** A melhoria contínua precisa poder interromper um apoio de IA.

## Foco do exame

- Defina governança de IA como responsabilidade, política, controle de risco e evidência.
- Use o modelo de capacidade para encontrar o elemento mais fraco antes de escalar o uso de IA.
- Coloque controles de IA dentro de governança, atividades da cadeia, práticas e melhoria.
- Exija registros, amostras e revisões como base de evidência para confiança.

## Resumo

- A implantação da governança de IA do banco: comece pelo resultado declarado, nomeie o responsável e verifique o registro que prova o resultado.
- **Governança de IA direciona e controla o uso de IA**: Governança de IA é o sistema de responsabilidades, políticas, controles de risco e evidência que direciona como a IA é selecionada, implantada e monitorada em produtos e serviços.
- **O modelo de capacidade de IA avalia a prontidão para escalar**: O Modelo de Capacidade de IA do ITIL ajuda uma organização a julgar onde sua capacidade de IA é forte ou fraca antes de estender o uso de IA.
- **Governança se liga ao sistema de valor**: As atividades de governança de IA se distribuem pelo sistema de valor.
- **Evidência mantém o uso de IA confiável**: Uso confiável de IA produz evidência: inventários de casos de uso, decisões de nível de risco, amostras de precisão, registros de incidentes por falhas de IA e revisões periódicas de capacidade.
- Feche o chamado somente quando uma nova verificação corresponde ao objetivo e a evidência está escrita no registro.
